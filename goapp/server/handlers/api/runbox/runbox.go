package runbox

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	"github.com/zetaoss/zengine/goapp/server/serverctx"
	"github.com/zetaoss/zengine/goapp/tasks/runbox"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const unfinishedTTL = 24 * time.Hour

type result struct {
	Hash      string     `json:"hash"`
	Phase     string     `json:"phase"`
	UserID    int        `json:"user_id"`
	PageID    int        `json:"page_id"`
	Type      string     `json:"type"`
	Outs      *string    `json:"outs"`
	CPU       *float32   `json:"cpu" gorm:"column:cpu"`
	Mem       *float32   `json:"mem"`
	Time      *float32   `json:"time"`
	UpdatedAt *time.Time `json:"updated_at"`
}

func Show(c *serverctx.Context) {
	hash := strings.TrimSpace(c.R.PathValue("hash"))
	if hash == "" {
		http.NotFound(c.W, c.R)
		return
	}

	var row result
	if err := c.DB.Table("runboxes").
		Select("hash, phase, user_id, page_id, type, outs, cpu, mem, time, updated_at").
		Where("hash = ?", hash).
		Take(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(app.H{"phase": "none", "outs": nil})
			return
		}
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	if expired(row.Phase, row.UpdatedAt, time.Now()) {
		c.JSON(app.H{"phase": "none", "outs": nil})
		return
	}
	c.JSON(row)
}

func expired(phase string, updatedAt *time.Time, now time.Time) bool {
	if phase != "failed" && phase != "pending" {
		return false
	}
	return updatedAt != nil && now.Sub(*updatedAt) > unfinishedTTL
}

func Store(c *serverctx.Context) {
	var body struct {
		Hash    string `json:"hash"`
		UserID  int    `json:"user_id"`
		PageID  int    `json:"page_id"`
		Type    string `json:"type"`
		Payload app.H  `json:"payload"`
	}
	if err := json.NewDecoder(c.R.Body).Decode(&body); err != nil {
		c.JSONError(http.StatusUnprocessableEntity, "Invalid payload")
		return
	}
	if body.Hash == "" || body.PageID < 1 || (body.Type != "lang" && body.Type != "notebook") || body.Payload == nil {
		c.JSONError(http.StatusUnprocessableEntity, "Invalid payload")
		return
	}

	now := time.Now()
	created, err := createPending(c.DB, app.H{
		"hash":       body.Hash,
		"phase":      "pending",
		"user_id":    0,
		"page_id":    body.PageID,
		"type":       body.Type,
		"payload":    toJSON(body.Payload),
		"outs":       nil,
		"cpu":        nil,
		"mem":        nil,
		"time":       nil,
		"created_at": now,
		"updated_at": now,
	}, now)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	if !created {
		c.JSONStatus(http.StatusAccepted, map[string]string{"phase": "pending"})
		return
	}

	if _, err := runbox.Enqueue(context.Background(), c.AppContext, body.Hash); err != nil {
		markEnqueueFailed(c, body.Hash, err)
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	c.JSONStatus(http.StatusAccepted, map[string]string{"phase": "pending"})
}

func createPending(db *gorm.DB, row app.H, now time.Time) (bool, error) {
	renewed := db.Table("runboxes").
		Where("hash = ? AND phase IN ? AND updated_at < ?", row["hash"], []string{"failed", "pending"}, now.Add(-unfinishedTTL)).
		Updates(row)
	if renewed.Error != nil || renewed.RowsAffected > 0 {
		return renewed.Error == nil, renewed.Error
	}
	inserted := db.Table("runboxes").
		Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{"hash": gorm.Expr("hash")})}).
		Create(map[string]any(row))
	return inserted.Error == nil && inserted.RowsAffected > 0, inserted.Error
}

func Rerun(c *serverctx.Context) {
	hash := strings.TrimSpace(c.R.PathValue("hash"))
	if hash == "" {
		http.NotFound(c.W, c.R)
		return
	}
	var row struct {
		Hash string `gorm:"column:hash"`
	}
	if err := c.DB.Table("runboxes").Select("hash").Where("hash = ?", hash).Take(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.NotFound(c.W, c.R)
			return
		}
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	_ = c.DB.Table("runboxes").Where("hash = ?", hash).Updates(app.H{"phase": "pending", "updated_at": time.Now()}).Error
	if _, err := runbox.Enqueue(context.Background(), c.AppContext, hash); err != nil {
		markEnqueueFailed(c, hash, err)
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	c.JSON(map[string]bool{"ok": true})
}

// markEnqueueFailed marks the job failed with a page-safe reason; the enqueue error may name internal hosts
// (Redis), so it is only logged.
func markEnqueueFailed(c *serverctx.Context, hash string, err error) {
	log.Printf("failed to enqueue runbox task: hash=%s error=%v", hash, err)
	result := c.DB.Table("runboxes").Where("hash = ? AND phase = ?", hash, "pending").Updates(app.H{
		"phase":      "failed",
		"outs":       toJSON(app.H{"error": runbox.ReasonUnavailable}),
		"updated_at": time.Now(),
	})
	if result.Error != nil {
		// The original enqueue error is still returned to the caller; log only
		// the best-effort state update failure here.
		log.Printf("failed to mark runbox enqueue error: hash=%s error=%v", hash, result.Error)
	}
}

func toJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
