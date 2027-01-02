package reply

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"io"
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

type stubDB struct {
	rows    [][]driver.Value
	created string
}

func (s *stubDB) Connect(context.Context) (driver.Conn, error) { return s, nil }
func (s *stubDB) Driver() driver.Driver                        { return nil }
func (s *stubDB) Prepare(string) (driver.Stmt, error)          { return nil, errors.New("not supported") }
func (s *stubDB) Begin() (driver.Tx, error)                    { return nil, errors.New("not supported") }
func (s *stubDB) Close() error                                 { return nil }

func (s *stubDB) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	_, list, _ := strings.Cut(query, "(")
	list, _, _ = strings.Cut(list, ")")
	values := map[string]driver.Value{}
	for i, name := range strings.Split(list, ",") {
		values[strings.Trim(name, "` ")] = args[i].Value
	}
	created, ok := values["created_at"].(string)
	if !ok {
		return nil, errors.New("created_at is not a string")
	}
	s.created = created
	createdAt, err := time.Parse("2006-01-02 15:04:05", created)
	if err != nil {
		return nil, err
	}
	id := int64(len(s.rows) + 1)
	row := []driver.Value{id, values["post_id"], values["user_id"], values["user_name"], values["body"], createdAt}
	s.rows = append([][]driver.Value{row}, s.rows...)
	return stubResult(id), nil
}

func (s *stubDB) QueryContext(context.Context, string, []driver.NamedValue) (driver.Rows, error) {
	return &stubRows{rows: s.rows}, nil
}

type stubResult int64

func (r stubResult) LastInsertId() (int64, error) { return int64(r), nil }
func (r stubResult) RowsAffected() (int64, error) { return 1, nil }

type stubRows struct{ rows [][]driver.Value }

func (r *stubRows) Columns() []string {
	return []string{"id", "post_id", "user_id", "user_name", "body", "created_at"}
}
func (r *stubRows) Close() error { return nil }
func (r *stubRows) Next(dest []driver.Value) error {
	if len(r.rows) == 0 {
		return io.EOF
	}
	copy(dest, r.rows[0])
	r.rows = r.rows[1:]
	return nil
}

func TestReplyCreatedAtIsUTC(t *testing.T) {
	local := time.Local
	time.Local = time.FixedZone("KST", 9*60*60)
	t.Cleanup(func() { time.Local = local })

	stub := &stubDB{rows: [][]driver.Value{{int64(1), int64(1), int64(1), "Tester", "no date", nil}}}
	conn := sql.OpenDB(stub)
	t.Cleanup(func() { _ = conn.Close() })
	db, err := gorm.Open(mysql.New(mysql.Config{Conn: conn, SkipInitializeWithVersion: true}), &gorm.Config{
		DisableAutomaticPing:   true,
		SkipDefaultTransaction: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	request := func(method, body string) (*serverctx.Context, *httptest.ResponseRecorder) {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, "/api/posts/1/replies", strings.NewReader(body))
		r.SetPathValue("postId", "1")
		c := &serverctx.Context{DB: db, W: w, R: r}
		c.SetUser(models.MWUser{ID: 1, Name: "Tester"})
		return c, w
	}

	before := time.Now().Truncate(time.Second)
	c, w := request(http.MethodPost, `{"body":"hello"}`)
	Store(c)
	after := time.Now()
	if w.Code != http.StatusOK {
		t.Fatalf("store status = %d, body = %s", w.Code, w.Body)
	}
	var created models.ForumReply
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	stored := stub.created
	storedAt, err := time.Parse("2006-01-02 15:04:05", stored)
	if err != nil {
		t.Fatalf("stored created_at = %q, want YYYY-MM-DD HH:MM:SS", stored)
	}
	if storedAt.Before(before) || storedAt.After(after) {
		t.Fatalf("stored created_at = %q, want the current time in UTC", stored)
	}
	if want := storedAt.Format("2006-01-02T15:04:05Z"); created.CreatedAt != want {
		t.Fatalf("response created_at = %q, want %q", created.CreatedAt, want)
	}

	c, w = request(http.MethodGet, "")
	Index(c)
	if w.Code != http.StatusOK {
		t.Fatalf("index status = %d, body = %s", w.Code, w.Body)
	}
	var list []models.ForumReply
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("index returned %d replies, want 2", len(list))
	}
	if list[0] != created {
		t.Fatalf("index reply = %+v, want the stored response %+v", list[0], created)
	}
	if list[1].CreatedAt != "" {
		t.Fatalf("created_at of a NULL row = %q, want empty", list[1].CreatedAt)
	}
}
