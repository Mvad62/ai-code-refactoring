package store

import (
	"path/filepath"
	"testing"
)

func TestNewEmptyPath(t *testing.T) {
	if _, err := New(""); err == nil {
		t.Fatal("expected error for empty path")
	}
}

func TestNewBadDriver(t *testing.T) {
	old := driverName
	driverName = "no-such-driver"
	t.Cleanup(func() { driverName = old })

	if _, err := New("any.db"); err == nil {
		t.Fatal("expected error for unknown driver")
	}
}

func TestNewCreateTableError(t *testing.T) {
	old := createUsersSQL
	createUsersSQL = "THIS IS NOT VALID SQL"
	t.Cleanup(func() { createUsersSQL = old })

	if _, err := New(filepath.Join(t.TempDir(), "x.db")); err == nil {
		t.Fatal("expected create table error")
	}
}

func TestNewInvalidPath(t *testing.T) {
	// каталог вместо файла БД
	_, err := New(t.TempDir())
	if err == nil {
		t.Fatal("expected error for directory as db path")
	}
}

func TestNewMissingParentDir(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "sub", "test.db")
	if _, err := New(path); err == nil {
		t.Fatal("expected error for missing parent dir")
	}
}

func TestCreateUserAfterClose(t *testing.T) {
	st := newTestStore(t)
	if err := st.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	if _, err := st.CreateUser("Alice"); err == nil {
		t.Fatal("expected error after close")
	}
}

func TestGetUserByAfterClose(t *testing.T) {
	st := newTestStore(t)
	if err := st.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	if _, err := st.GetUserBy(1); err == nil {
		t.Fatal("expected error after close")
	}
}

func TestIsNotFoundOtherErrors(t *testing.T) {
	if IsNotFound(nil) {
		t.Fatal("nil should not be not-found")
	}
	if IsNotFound(errSome()) {
		t.Fatal("generic error should not be not-found")
	}
}

type simpleErr struct{}

func (simpleErr) Error() string { return "boom" }

func errSome() error { return simpleErr{} }
