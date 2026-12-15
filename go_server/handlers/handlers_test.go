package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"demo-user-api/models"
	"demo-user-api/store"
)

func newTestAPI(t *testing.T) (*API, *http.ServeMux) {
	t.Helper()
	st, err := store.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	api := &API{Store: st}
	mux := http.NewServeMux()
	api.Register(mux)
	return api, mux
}

func doJSON(t *testing.T, mux *http.ServeMux, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestAddUserOK(t *testing.T) {
	_, mux := newTestAPI(t)
	rec := doJSON(t, mux, "POST", "/adduser", `{"name":"Alice"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("code = %d body=%s", rec.Code, rec.Body.String())
	}
	var resp models.AddUserResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Name != "Alice" || resp.ID == 0 || resp.Status != "ok" {
		t.Fatalf("resp = %+v", resp)
	}
}

func TestAddUserInvalid(t *testing.T) {
	_, mux := newTestAPI(t)

	cases := []string{"", `{"name":""}`, `{"name":"   "}`, `{"name":123}`, `{`}
	for _, body := range cases {
		rec := doJSON(t, mux, "POST", "/adduser", body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("body=%q code=%d want 400", body, rec.Code)
		}
	}
}

func TestGetUserOK(t *testing.T) {
	_, mux := newTestAPI(t)
	doJSON(t, mux, "POST", "/adduser", `{"name":"Bob"}`)

	rec := doJSON(t, mux, "GET", "/user/1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d", rec.Code)
	}
	var u models.User
	if err := json.Unmarshal(rec.Body.Bytes(), &u); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if u.ID != 1 || u.Name != "Bob" {
		t.Fatalf("user = %+v", u)
	}
}

func TestGetUserNotFound(t *testing.T) {
	_, mux := newTestAPI(t)
	rec := doJSON(t, mux, "GET", "/user/999", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("code = %d", rec.Code)
	}
}

func TestGetUserInvalidID(t *testing.T) {
	_, mux := newTestAPI(t)
	rec := doJSON(t, mux, "GET", "/user/abc", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("code = %d", rec.Code)
	}
}

func TestActivate(t *testing.T) {
	_, mux := newTestAPI(t)
	rec := doJSON(t, mux, "GET", "/activate/7", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d", rec.Code)
	}
	var resp models.ActivateResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Status != "ok" || len(resp.Active) != 1 || resp.Active[0] != "7" {
		t.Fatalf("resp = %+v", resp)
	}

	rec = doJSON(t, mux, "POST", "/activate/8", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("post activate code = %d", rec.Code)
	}
}

func TestActivateInvalidID(t *testing.T) {
	_, mux := newTestAPI(t)
	rec := doJSON(t, mux, "GET", "/activate/xyz", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("code = %d", rec.Code)
	}
}

func TestSlow(t *testing.T) {
	_, mux := newTestAPI(t)
	rec := doJSON(t, mux, "GET", "/slow", "")
	if rec.Code != http.StatusAccepted {
		t.Fatalf("code = %d", rec.Code)
	}
	var msg models.StatusMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &msg); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if msg.Status != "scheduled" {
		t.Fatalf("status = %q", msg.Status)
	}
}

func TestWrong(t *testing.T) {
	_, mux := newTestAPI(t)
	rec := doJSON(t, mux, "GET", "/wrong", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("code = %d", rec.Code)
	}
	var resp models.WrongResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Msg != "error" || resp.Detail != "division by zero" {
		t.Fatalf("resp = %+v", resp)
	}
}

func TestSlowTask(t *testing.T) {
	if got := SlowTask(0); got != 0 {
		t.Fatalf("SlowTask(0) = %d", got)
	}
	if got := SlowTask(3); got != 5 { // 0+1+4
		t.Fatalf("SlowTask(3) = %d, want 5", got)
	}
}

func TestAddUserTrimsName(t *testing.T) {
	_, mux := newTestAPI(t)
	rec := doJSON(t, mux, "POST", "/adduser", `{"name":"  Alice  "}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("code = %d body=%s", rec.Code, rec.Body.String())
	}
	var resp models.AddUserResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Name != "Alice" {
		t.Fatalf("name = %q, want Alice (trimmed)", resp.Name)
	}
}

func TestAddUserAndGetMany(t *testing.T) {
	_, mux := newTestAPI(t)
	names := []string{"Ann", "Bob", "Carol"}
	for i, name := range names {
		body := `{"name":"` + name + `"}`
		rec := doJSON(t, mux, "POST", "/adduser", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %s: code=%d", name, rec.Code)
		}
		rec = doJSON(t, mux, "GET", "/user/"+strconv.Itoa(i+1), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("get %d: code=%d", i+1, rec.Code)
		}
		var u models.User
		if err := json.Unmarshal(rec.Body.Bytes(), &u); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if u.Name != name {
			t.Fatalf("user %d name=%q want %q", u.ID, u.Name, name)
		}
	}
}

func TestActivateConcurrent(t *testing.T) {
	_, mux := newTestAPI(t)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			doJSON(t, mux, "GET", "/activate/1", "")
		}()
	}
	wg.Wait()

	rec := doJSON(t, mux, "GET", "/activate/1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d", rec.Code)
	}
}

func TestAddUserContentTypeIgnored(t *testing.T) {
	_, mux := newTestAPI(t)
	req := httptest.NewRequest("POST", "/adduser", strings.NewReader(`{"name":"Zed"}`))
	req.Header.Set("Content-Type", "text/plain")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("code = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAddUserDBError(t *testing.T) {
	api, mux := newTestAPI(t)
	_ = api.Store.Close()

	rec := doJSON(t, mux, "POST", "/adduser", `{"name":"Alice"}`)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("code = %d body=%s", rec.Code, rec.Body.String())
	}
	var msg models.ErrorMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &msg); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if msg.Error != "db_error" {
		t.Fatalf("error = %q", msg.Error)
	}
}

func TestGetUserDBError(t *testing.T) {
	api, mux := newTestAPI(t)
	_ = api.Store.Close()

	rec := doJSON(t, mux, "GET", "/user/1", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("code = %d body=%s", rec.Code, rec.Body.String())
	}
	var msg models.ErrorMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &msg); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if msg.Error != "db_error" {
		t.Fatalf("error = %q", msg.Error)
	}
}
