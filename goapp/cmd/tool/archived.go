package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/hibiken/asynq"
	"github.com/zetaoss/zengine/goapp/worker/registry"
)

type archiveInspector interface {
	Queues() ([]string, error)
	ListArchivedTasks(queue string, opts ...asynq.ListOption) ([]*asynq.TaskInfo, error)
	GetTaskInfo(queue, id string) (*asynq.TaskInfo, error)
	DeleteTask(queue, id string) error
}

type schedulerInspector interface {
	SchedulerEntries() ([]*asynq.SchedulerEntry, error)
}

type archivedCandidate struct {
	queue        string
	id           string
	expectedType string
	lastErr      string
}

type archivedTypeSummary struct {
	queue     string
	taskType  string
	count     int
	allowed   bool
	sampleErr string
}

func runArchived(reg *registry.Registry, inspector archiveInspector, args []string) error {
	return runArchivedWithWriter(os.Stdout, reg, inspector, args)
}

func runArchivedWithWriter(out io.Writer, reg *registry.Registry, inspector archiveInspector, args []string) error {
	fs := flag.NewFlagSet("archived", flag.ContinueOnError)
	fs.SetOutput(out)
	apply := fs.Bool("apply", false, "delete allowlisted archived tasks (default is dry-run)")
	queueFlag := fs.String("queue", "", "comma-separated queues to inspect (default: all registered consume queues)")
	typesFlag := fs.String("types", "", "comma-separated task types allowed for deletion (default: revocable periodic tasks)")
	allowUnregistered := fs.Bool("allow-unregistered", false, "allow explicitly named unregistered legacy task types in --types (requires --types)")
	pageSize := fs.Int("page-size", 100, "page size when scanning archived tasks")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected positional arguments: %s", strings.Join(fs.Args(), " "))
	}
	if *pageSize < 1 {
		return fmt.Errorf("--page-size must be >= 1")
	}

	queueSet, typesSet := false, false
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "queue":
			queueSet = true
		case "types":
			typesSet = true
		}
	})

	queues, err := resolveArchivedQueues(reg, inspector, *queueFlag, queueSet)
	if err != nil {
		return err
	}
	allowSet, err := resolveArchivedAllowlist(reg, *typesFlag, typesSet, *allowUnregistered)
	if err != nil {
		return err
	}
	if len(allowSet) == 0 {
		return fmt.Errorf("no allowlisted task types specified")
	}

	candidates, err := collectAllArchivedTasks(inspector, queues, *pageSize)
	if err != nil {
		return err
	}

	summaries, allowlistedCount, preservedCount := summarizeArchivedCandidates(candidates, allowSet)
	for _, s := range summaries {
		action := "preserve"
		if s.allowed {
			action = "allow-delete"
		}
		_, _ = fmt.Fprintf(out, "queue=%s type=%s count=%d action=%s sample_err=%q\n",
			s.queue, s.taskType, s.count, action, compactArchivedErr(s.sampleErr))
	}

	if !*apply {
		_, _ = fmt.Fprintf(out, "[dry-run] total=%d allowlisted=%d preserved=%d (re-run with --apply to delete allowlisted archived tasks)\n",
			len(candidates), allowlistedCount, preservedCount)
		return nil
	}

	// GetTaskInfo and DeleteTask are separate non-atomic calls in Asynq v0.26.0, and DeleteTask
	// allows deleting pending/scheduled/retry tasks. Do not run --apply concurrently with manual
	// archive re-runs.
	deleted, skippedChanged, skippedNotFound := 0, 0, 0
	for _, c := range candidates {
		if !allowSet[c.expectedType] {
			continue
		}
		info, err := inspector.GetTaskInfo(c.queue, c.id)
		if errors.Is(err, asynq.ErrTaskNotFound) {
			skippedNotFound++
			_, _ = fmt.Fprintf(out, "skip not_found queue=%s id=%s type=%s\n", c.queue, c.id, c.expectedType)
			continue
		}
		if err != nil {
			return fmt.Errorf("get task info %s/%s: %w", c.queue, c.id, err)
		}
		if info.State != asynq.TaskStateArchived || info.Type != c.expectedType || !allowSet[info.Type] {
			skippedChanged++
			_, _ = fmt.Fprintf(out, "skip changed queue=%s id=%s expected_type=%s actual_type=%s actual_state=%s\n",
				c.queue, c.id, c.expectedType, info.Type, info.State.String())
			continue
		}
		if err := inspector.DeleteTask(c.queue, c.id); err != nil {
			if errors.Is(err, asynq.ErrTaskNotFound) {
				skippedNotFound++
				_, _ = fmt.Fprintf(out, "skip not_found_on_delete queue=%s id=%s type=%s\n", c.queue, c.id, c.expectedType)
				continue
			}
			return fmt.Errorf("delete archived task %s/%s: %w", c.queue, c.id, err)
		}
		deleted++
	}

	_, _ = fmt.Fprintf(out, "archived applied: deleted=%d skipped_changed=%d skipped_not_found=%d preserved=%d\n",
		deleted, skippedChanged, skippedNotFound, preservedCount)
	return nil
}

func resolveArchivedQueues(reg *registry.Registry, inspector archiveInspector, queueFlag string, queueSet bool) ([]string, error) {
	allQueues, err := inspector.Queues()
	if err != nil {
		return nil, err
	}
	existing := make(map[string]struct{}, len(allQueues))
	for _, q := range allQueues {
		existing[q] = struct{}{}
	}

	requested := splitCSV(queueFlag)
	if queueSet && len(requested) == 0 {
		return nil, fmt.Errorf("--queue must specify at least one queue")
	}
	if !queueSet {
		requested = registry.ConsumeQueues(reg.AllSpecs())
	}

	var result []string
	for _, q := range requested {
		if _, ok := existing[q]; ok {
			result = append(result, q)
		}
	}
	sort.Strings(result)
	return result, nil
}

func resolveArchivedAllowlist(reg *registry.Registry, typesFlag string, typesSet bool, allowUnregistered bool) (map[string]bool, error) {
	specs := reg.AllSpecs()
	registered := make(map[string]bool, len(specs))
	for _, spec := range specs {
		registered[spec.Type] = true
	}

	revocable := registry.DefaultRevocableTypes(specs)
	maxAllowed := make(map[string]bool, len(revocable))
	for _, t := range revocable {
		maxAllowed[t] = true
	}

	if allowUnregistered && !typesSet {
		return nil, fmt.Errorf("--allow-unregistered requires explicit --types")
	}

	types := splitCSV(typesFlag)
	if typesSet && len(types) == 0 {
		if allowUnregistered {
			return nil, fmt.Errorf("--types must specify at least one task type")
		}
		return nil, fmt.Errorf("--types must specify at least one revocable task type")
	}
	if !typesSet {
		return maxAllowed, nil
	}

	set := make(map[string]bool, len(types))
	for _, t := range types {
		if maxAllowed[t] {
			set[t] = true
			continue
		}
		if allowUnregistered && !registered[t] {
			set[t] = true
			continue
		}
		if registered[t] {
			return nil, fmt.Errorf("task type %q is a registered preserved type and cannot be deleted", t)
		}
		return nil, fmt.Errorf("task type %q is not in the revocable allowlist (%s); pass --allow-unregistered to delete retired legacy types", t, strings.Join(revocable, ", "))
	}
	return set, nil
}

// collectAllArchivedTasks gathers every archived task across all pages before any deletion
// so deleting items cannot shift later pages and skip entries.
func collectAllArchivedTasks(inspector archiveInspector, queues []string, pageSize int) ([]archivedCandidate, error) {
	seen := make(map[string]struct{})
	var candidates []archivedCandidate
	for _, q := range queues {
		for page := 1; ; page++ {
			batch, err := inspector.ListArchivedTasks(q, asynq.PageSize(pageSize), asynq.Page(page))
			if errors.Is(err, asynq.ErrQueueNotFound) {
				break
			}
			if err != nil {
				return nil, fmt.Errorf("list archived %s page %d: %w", q, page, err)
			}
			if len(batch) == 0 {
				break
			}
			for _, task := range batch {
				key := q + "\x00" + task.ID
				if _, dup := seen[key]; dup {
					continue
				}
				seen[key] = struct{}{}
				candidates = append(candidates, archivedCandidate{
					queue:        q,
					id:           task.ID,
					expectedType: task.Type,
					lastErr:      task.LastErr,
				})
			}
			if len(batch) < pageSize {
				break
			}
		}
	}
	return candidates, nil
}

func summarizeArchivedCandidates(candidates []archivedCandidate, allowSet map[string]bool) ([]archivedTypeSummary, int, int) {
	type key struct {
		queue    string
		taskType string
	}
	byKey := make(map[key]*archivedTypeSummary)
	allowCount, preserveCount := 0, 0
	for _, c := range candidates {
		allowed := allowSet[c.expectedType]
		if allowed {
			allowCount++
		} else {
			preserveCount++
		}
		k := key{queue: c.queue, taskType: c.expectedType}
		s, ok := byKey[k]
		if !ok {
			s = &archivedTypeSummary{
				queue:     c.queue,
				taskType:  c.expectedType,
				allowed:   allowed,
				sampleErr: c.lastErr,
			}
			byKey[k] = s
		}
		s.count++
		if s.sampleErr == "" && c.lastErr != "" {
			s.sampleErr = c.lastErr
		}
	}

	out := make([]archivedTypeSummary, 0, len(byKey))
	for _, s := range byKey {
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].queue != out[j].queue {
			return out[i].queue < out[j].queue
		}
		if out[i].count != out[j].count {
			return out[i].count > out[j].count
		}
		return out[i].taskType < out[j].taskType
	})
	return out, allowCount, preserveCount
}

func runSchedulerEntries(out io.Writer, inspector schedulerInspector) error {
	entries, err := inspector.SchedulerEntries()
	if err != nil {
		return err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })
	for _, e := range entries {
		taskType := ""
		if e.Task != nil {
			taskType = e.Task.Type()
		}
		_, _ = fmt.Fprintf(out, "%s\t%s\t%s\n", e.ID, e.Spec, taskType)
	}
	return nil
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	var out []string
	for _, p := range parts {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func compactArchivedErr(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	const maxLen = 100
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
