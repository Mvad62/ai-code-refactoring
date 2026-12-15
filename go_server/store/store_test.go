package store

import (
	"path/filepath"
	"sync"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	st, err := New(path)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestCreateAndGetUser(t *testing.T) {
	st := newTestStore(t)

	id, err := st.CreateUser("Alice")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if id != 1 {
		t.Fatalf("id = %d, want 1", id)
	}

	name, err := st.GetUserBy(id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if name != "Alice" {
		t.Fatalf("name = %q, want Alice", name)
	}
}

func TestGetUserNotFound(t *testing.T) {
	st := newTestStore(t)

	_, err := st.GetUserBy(42)
	if err == nil {
		t.Fatal("expected error")
	}
	if !IsNotFound(err) {
		t.Fatalf("err = %v, want not found", err)
	}
}

func TestCreateUserTwice(t *testing.T) {
	st := newTestStore(t)

	id1, err := st.CreateUser("A")
	if err != nil {
		t.Fatalf("create1: %v", err)
	}
	id2, err := st.CreateUser("B")
	if err != nil {
		t.Fatalf("create2: %v", err)
	}
	if id2 != id1+1 {
		t.Fatalf("ids = %d, %d", id1, id2)
	}
}

func TestAddActiveUser(t *testing.T) {
	st := newTestStore(t)

	snap := st.AddActiveUser("1")
	if len(snap) != 1 || snap[0] != "1" {
		t.Fatalf("snap = %v", snap)
	}

	snap = st.AddActiveUser("2")
	if len(snap) != 2 {
		t.Fatalf("snap = %v", snap)
	}
}

func TestAddActiveUserCap(t *testing.T) {
	st := newTestStore(t)

	for i := 0; i < MaxActive+10; i++ {
		st.AddActiveUser(string(rune('a'+i%26)) + string(rune('0'+i%10)))
	}

	snap := st.ActiveSnapshot()
	if len(snap) != MaxActive {
		t.Fatalf("len = %d, want %d", len(snap), MaxActive)
	}
}

func TestAddActiveUserConcurrent(t *testing.T) {
	st := newTestStore(t)

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			st.AddActiveUser("u")
		}(i)
	}
	wg.Wait()

	snap := st.ActiveSnapshot()
	if len(snap) != MaxActive {
		t.Fatalf("len = %d, want %d", len(snap), MaxActive)
	}
}

func TestActiveSnapshotIsCopy(t *testing.T) {
	st := newTestStore(t)
	st.AddActiveUser("1")

	snap := st.ActiveSnapshot()
	snap[0] = "mutated"

	if st.ActiveSnapshot()[0] != "1" {
		t.Fatal("snapshot must be a copy")
	}
}
