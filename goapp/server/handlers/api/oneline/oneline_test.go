package oneline

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zetaoss/zengine/goapp/models"
	"github.com/zetaoss/zengine/goapp/server/serverctx"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestStoreReturnsCreatedInUTC(t *testing.T) {
	local := time.Local
	time.Local = time.FixedZone("KST", 9*60*60)
	t.Cleanup(func() { time.Local = local })

	conn, err := sql.Open("mysql", "test@tcp(127.0.0.1:1)/test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	db, err := gorm.Open(mysql.New(mysql.Config{Conn: conn, SkipInitializeWithVersion: true}), &gorm.Config{
		DryRun:                 true,
		DisableAutomaticPing:   true,
		SkipDefaultTransaction: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	c := &serverctx.Context{DB: db, W: w, R: httptest.NewRequest(http.MethodPost, "/api/onelines", strings.NewReader(`{"message":"hello"}`))}
	c.SetUser(models.MWUser{ID: 1, Name: "Tester"})
	before := time.Now().UTC().Truncate(time.Second)
	Store(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body)
	}
	var got struct {
		Created string `json:"created"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	created, err := time.Parse("2006-01-02T15:04:05Z", got.Created)
	if err != nil {
		t.Fatalf("created = %q, want whole seconds in UTC with Z", got.Created)
	}
	if created.Before(before) || created.After(time.Now()) {
		t.Fatalf("created = %s, want about %s", created, before)
	}
}
