package models

import (
	"encoding/json"
	"testing"
)

func TestUserJSON(t *testing.T) {
	u := User{ID: 1, Name: "Alice"}
	b, err := json.Marshal(u)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var got User
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got != u {
		t.Fatalf("got %+v want %+v", got, u)
	}
}

func TestAddUserRequestDecode(t *testing.T) {
	var req AddUserRequest
	if err := json.Unmarshal([]byte(`{"name":"Bob"}`), &req); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if req.Name != "Bob" {
		t.Fatalf("name = %q, want Bob", req.Name)
	}
}

func TestErrorMessageShape(t *testing.T) {
	b, err := json.Marshal(ErrorMessage{Error: "invalid_name"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(b) != `{"error":"invalid_name"}` {
		t.Fatalf("json = %s", b)
	}
}

func TestAddUserResponseShape(t *testing.T) {
	b, err := json.Marshal(AddUserResponse{Status: "ok", ID: 7, Name: "Carol"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	want := `{"status":"ok","id":7,"name":"Carol"}`
	if string(b) != want {
		t.Fatalf("json = %s, want %s", b, want)
	}
}

func TestActivateResponseShape(t *testing.T) {
	b, err := json.Marshal(ActivateResponse{Status: "ok", Active: []string{"1", "2"}})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	want := `{"status":"ok","active":["1","2"]}`
	if string(b) != want {
		t.Fatalf("json = %s, want %s", b, want)
	}
}
