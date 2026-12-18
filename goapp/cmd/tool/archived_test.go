package main

import (
	"bytes"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/hibiken/asynq"
	"github.com/zetaoss/zengine/goapp/worker/registry"
)

type fakeArchiveInspector struct {
	queues  []string
	tasks   map[string]map[string]*asynq.TaskInfo // queue -> id -> TaskInfo
	deleted []string
}

func newFakeArchiveInspector(queues []string) *fakeArchiveInspector {
	tasks := make(map[string]map[string]*asynq.TaskInfo, len(queues))
	for _, q := range queues {
		tasks[q] = make(map[string]*asynq.TaskInfo)
	}
	return &fakeArchiveInspector{queues: queues, tasks: tasks}
}

func (f *fakeArchiveInspector) add(queue, id, taskType string, state asynq.TaskState, lastErr string) {
	f.tasks[queue][id] = &asynq.TaskInfo{
		ID:      id,
		Queue:   queue,
		Type:    taskType,
		State:   state,
		LastErr: lastErr,
	}
}

func (f *fakeArchiveInspector) Queues() ([]string, error) {
	return append([]string(nil), f.queues...), nil
}

func (f *fakeArchiveInspector) ListArchivedTasks(queue string, opts ...asynq.ListOption) ([]*asynq.TaskInfo, error) {
	byID, ok := f.tasks[queue]
	if !ok {
		return nil, asynq.ErrQueueNotFound
	}
	var archived []*asynq.TaskInfo
	for _, t := range byID {
		if t.State == asynq.TaskStateArchived {
			archived = append(archived, t)
		}
	}
	sort.Slice(archived, func(i, j int) bool { return archived[i].ID < archived[j].ID })

	pageSize, page := 30, 1
	for _, opt := range opts {
		s := fmt.Sprintf("%T:%v", opt, opt)
		var n int
		if _, err := fmt.Sscanf(s, "asynq.pageSizeOpt:%d", &n); err == nil {
			pageSize = n
		}
		if _, err := fmt.Sscanf(s, "asynq.pageNumOpt:%d", &n); err == nil {
			page = n
		}
	}
	start := (page - 1) * pageSize
	if start >= len(archived) {
		return nil, nil
	}
	end := min(start+pageSize, len(archived))
	return archived[start:end], nil
}

func (f *fakeArchiveInspector) GetTaskInfo(queue, id string) (*asynq.TaskInfo, error) {
	byID, ok := f.tasks[queue]
	if !ok {
		return nil, asynq.ErrQueueNotFound
	}
	t, ok := byID[id]
	if !ok {
		return nil, asynq.ErrTaskNotFound
	}
	copyTask := *t
	return &copyTask, nil
}

func (f *fakeArchiveInspector) DeleteTask(queue, id string) error {
	byID, ok := f.tasks[queue]
	if !ok {
		return asynq.ErrQueueNotFound
	}
	t, ok := byID[id]
	if !ok {
		return asynq.ErrTaskNotFound
	}
	if t.State == asynq.TaskStateActive {
		return fmt.Errorf("cannot delete active task %s", id)
	}
	delete(byID, id)
	f.deleted = append(f.deleted, queue+"/"+id)
	return nil
}

func TestArchivedDryRunDefaultPreservesAll(t *testing.T) {
	reg := registry.New()
	ins := newFakeArchiveInspector([]string{"default", "runbox"})
	ins.add("default", "d-01", "runbox-pruner", asynq.TaskStateArchived, "db down")
	ins.add("default", "d-02", "common-report", asynq.TaskStateArchived, "timeout")
	ins.add("runbox", "r-01", "runbox", asynq.TaskStateArchived, "oom")

	var out bytes.Buffer
	if err := runArchivedWithWriter(&out, reg, ins, []string{"--page-size", "30"}); err != nil {
		t.Fatalf("dry-run failed: %v", err)
	}
	if len(ins.deleted) != 0 {
		t.Fatalf("expected 0 deletions in dry-run, got %d", len(ins.deleted))
	}
	if !strings.Contains(out.String(), "[dry-run] total=3 allowlisted=1 preserved=2") {
		t.Fatalf("unexpected output: %s", out.String())
	}
}

func TestArchivedPaginationOver30AndSelectivePreservation(t *testing.T) {
	reg := registry.New()
	ins := newFakeArchiveInspector([]string{"default", "runbox"})

	// 75 tasks across 3 pages of size 30: 65 allowlisted + 10 preserved (5 common-report + 5 runbox).
	for i := 1; i <= 60; i++ {
		ins.add("default", fmt.Sprintf("p-%03d", i), "runbox-pruner", asynq.TaskStateArchived, "err")
	}
	for i := 61; i <= 65; i++ {
		ins.add("default", fmt.Sprintf("p-%03d", i), "stat-mw-daily", asynq.TaskStateArchived, "err")
	}
	for i := 1; i <= 5; i++ {
		ins.add("default", fmt.Sprintf("cr-%02d", i), "common-report", asynq.TaskStateArchived, "err")
		ins.add("runbox", fmt.Sprintf("rb-%02d", i), "runbox", asynq.TaskStateArchived, "err")
	}

	var out bytes.Buffer
	if err := runArchivedWithWriter(&out, reg, ins, []string{"--page-size", "30", "--apply"}); err != nil {
		t.Fatalf("--apply failed: %v", err)
	}
	if len(ins.deleted) != 65 {
		t.Fatalf("expected 65 deleted allowlisted tasks, got %d", len(ins.deleted))
	}
	if !strings.Contains(out.String(), "archived applied: deleted=65 skipped_changed=0 skipped_not_found=0 preserved=10") {
		t.Fatalf("unexpected summary: %s", out.String())
	}
	if len(ins.tasks["default"]) != 5 || len(ins.tasks["runbox"]) != 5 {
		t.Fatalf("expected preserved counts default=5 runbox=5, got %d and %d", len(ins.tasks["default"]), len(ins.tasks["runbox"]))
	}
}

func TestArchivedSkipsStateChangedBetweenListAndDelete(t *testing.T) {
	reg := registry.New()
	base := newFakeArchiveInspector([]string{"default", "runbox"})
	base.add("default", "t-keep-pending", "runbox-pruner", asynq.TaskStateArchived, "err")
	base.add("default", "t-gone", "runbox-pruner", asynq.TaskStateArchived, "err")
	base.add("default", "t-delete", "runbox-pruner", asynq.TaskStateArchived, "err")

	wrapper := &raceMutatingInspector{
		fakeArchiveInspector: base,
		onFirstGet: func() {
			// Simulate operator manually re-running t-keep-pending and deleting t-gone after listing.
			base.tasks["default"]["t-keep-pending"].State = asynq.TaskStatePending
			delete(base.tasks["default"], "t-gone")
		},
	}

	var out bytes.Buffer
	if err := runArchivedWithWriter(&out, reg, wrapper, []string{"--apply"}); err != nil {
		t.Fatalf("apply failed: %v", err)
	}
	if len(base.deleted) != 1 || base.deleted[0] != "default/t-delete" {
		t.Fatalf("expected only default/t-delete deleted, got %v", base.deleted)
	}
	if !strings.Contains(out.String(), "archived applied: deleted=1 skipped_changed=1 skipped_not_found=1 preserved=0") {
		t.Fatalf("unexpected summary: %s", out.String())
	}
	if _, ok := base.tasks["default"]["t-keep-pending"]; !ok {
		t.Fatalf("expected re-enqueued task t-keep-pending to remain intact")
	}
}

func TestArchivedRejectsDisallowedTypes(t *testing.T) {
	reg := registry.New()
	ins := newFakeArchiveInspector([]string{"default", "runbox"})
	ins.add("default", "d-01", "runbox-pruner", asynq.TaskStateArchived, "err")
	ins.add("default", "d-02", "stat-mw-daily", asynq.TaskStateArchived, "err")
	ins.add("default", "cr-01", "common-report", asynq.TaskStateArchived, "err")
	ins.add("runbox", "rb-01", "runbox", asynq.TaskStateArchived, "err")

	var out bytes.Buffer
	if err := runArchivedWithWriter(&out, reg, ins, []string{"--apply", "--types", "runbox,common-report"}); err == nil {
		t.Fatalf("expected error for protected types runbox,common-report")
	}
	if len(ins.deleted) != 0 {
		t.Fatalf("expected 0 deletions on rejected --types, got %d", len(ins.deleted))
	}

	out.Reset()
	if err := runArchivedWithWriter(&out, reg, ins, []string{"--apply", "--types", "unknown-legacy-type"}); err == nil {
		t.Fatalf("expected error for unknown-legacy-type")
	}
	if len(ins.deleted) != 0 {
		t.Fatalf("expected 0 deletions on unknown --types, got %d", len(ins.deleted))
	}

	// Subsetting within DefaultRevocableTypes succeeds and deletes only the requested revocable type.
	out.Reset()
	if err := runArchivedWithWriter(&out, reg, ins, []string{"--apply", "--types", "runbox-pruner"}); err != nil {
		t.Fatalf("expected valid revocable subset to succeed, got %v", err)
	}
	if len(ins.deleted) != 1 || ins.deleted[0] != "default/d-01" {
		t.Fatalf("expected only default/d-01 deleted, got %v", ins.deleted)
	}
	if _, ok := ins.tasks["default"]["d-02"]; !ok {
		t.Fatalf("expected non-selected revocable task d-02 to be preserved")
	}
	if _, ok := ins.tasks["default"]["cr-01"]; !ok {
		t.Fatalf("expected protected task cr-01 to be preserved")
	}
	if _, ok := ins.tasks["runbox"]["rb-01"]; !ok {
		t.Fatalf("expected protected task rb-01 to be preserved")
	}
}

func TestArchivedRejectsExplicitEmptyFilters(t *testing.T) {
	reg := registry.New()
	cases := [][]string{
		{"--apply", "--types="},
		{"--apply", "--types=,"},
		{"--apply", "--types=   "},
		{"--apply", "--queue="},
		{"--apply", "--queue=,"},
		{"--apply", "--queue= , , "},
	}
	for _, args := range cases {
		ins := newFakeArchiveInspector([]string{"default", "runbox"})
		ins.add("default", "d-01", "runbox-pruner", asynq.TaskStateArchived, "err")
		ins.add("default", "d-02", "stat-mw-daily", asynq.TaskStateArchived, "err")

		var out bytes.Buffer
		if err := runArchivedWithWriter(&out, reg, ins, args); err == nil {
			t.Fatalf("expected error for explicit empty filter args %v", args)
		}
		if len(ins.deleted) != 0 {
			t.Fatalf("expected 0 deletions for %v, got %d", args, len(ins.deleted))
		}
	}
}

func TestArchivedAllowUnregisteredLegacyTypes(t *testing.T) {
	reg := registry.New()

	newFixtures := func() *fakeArchiveInspector {
		ins := newFakeArchiveInspector([]string{"default", "runbox"})
		ins.add("default", "leg-1", "ai-edit", asynq.TaskStateArchived, "retired")
		ins.add("default", "leg-2", "ai-edit-nanny", asynq.TaskStateArchived, "retired")
		ins.add("default", "rev-1", "runbox-pruner", asynq.TaskStateArchived, "db down")
		ins.add("default", "cr-1", "common-report", asynq.TaskStateArchived, "timeout")
		ins.add("runbox", "rb-1", "runbox", asynq.TaskStateArchived, "oom")
		return ins
	}

	// 1-3: invalid flag combinations fail and delete nothing.
	rejectCases := [][]string{
		{"--allow-unregistered"},
		{"--allow-unregistered", "--apply"},
		{"--allow-unregistered", "--types="},
		{"--allow-unregistered", "--types= , "},
		{"--allow-unregistered", "--apply", "--types=runbox"},
		{"--allow-unregistered", "--apply", "--types=common-report"},
	}
	for _, args := range rejectCases {
		ins := newFixtures()
		var out bytes.Buffer
		if err := runArchivedWithWriter(&out, reg, ins, args); err == nil {
			t.Fatalf("expected error for %v", args)
		}
		if len(ins.deleted) != 0 {
			t.Fatalf("expected 0 deletions for %v, got %d", args, len(ins.deleted))
		}
	}

	// 4: dry-run marks legacy types allow-delete and registered preserved types preserve.
	ins := newFixtures()
	var out bytes.Buffer
	if err := runArchivedWithWriter(&out, reg, ins, []string{"--allow-unregistered", "--types=ai-edit,ai-edit-nanny"}); err != nil {
		t.Fatalf("dry-run failed: %v", err)
	}
	if len(ins.deleted) != 0 {
		t.Fatalf("expected 0 deletions in dry-run, got %d", len(ins.deleted))
	}
	got := out.String()
	for _, want := range []string{
		"queue=default type=ai-edit count=1 action=allow-delete",
		"queue=default type=ai-edit-nanny count=1 action=allow-delete",
		"queue=default type=common-report count=1 action=preserve",
		"queue=runbox type=runbox count=1 action=preserve",
		"[dry-run] total=5 allowlisted=2 preserved=3",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected %q in output:\n%s", want, got)
		}
	}

	// 5: --apply deletes only explicitly named unregistered legacy types.
	out.Reset()
	if err := runArchivedWithWriter(&out, reg, ins, []string{"--allow-unregistered", "--apply", "--types=ai-edit,ai-edit-nanny"}); err != nil {
		t.Fatalf("--apply failed: %v", err)
	}
	sort.Strings(ins.deleted)
	if strings.Join(ins.deleted, ",") != "default/leg-1,default/leg-2" {
		t.Fatalf("unexpected deleted tasks: %v", ins.deleted)
	}
	if !strings.Contains(out.String(), "archived applied: deleted=2 skipped_changed=0 skipped_not_found=0 preserved=3") {
		t.Fatalf("unexpected apply summary: %s", out.String())
	}
	for _, keep := range []struct{ q, id string }{
		{"default", "rev-1"},
		{"default", "cr-1"},
		{"runbox", "rb-1"},
	} {
		if _, ok := ins.tasks[keep.q][keep.id]; !ok {
			t.Fatalf("expected %s/%s to remain intact", keep.q, keep.id)
		}
	}
}

type raceMutatingInspector struct {
	*fakeArchiveInspector
	mutated    bool
	onFirstGet func()
}

func (r *raceMutatingInspector) GetTaskInfo(queue, id string) (*asynq.TaskInfo, error) {
	if !r.mutated {
		r.mutated = true
		r.onFirstGet()
	}
	return r.fakeArchiveInspector.GetTaskInfo(queue, id)
}
