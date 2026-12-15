package store

import (
	"database/sql"
	"errors"
	"fmt"
	"sync"

	_ "modernc.org/sqlite"
)

const MaxActive = 50

// driverName — имя SQL-драйвера (подменяется в тестах).
var driverName = "sqlite"

// createUsersSQL — DDL таблицы users (подменяется в тестах).
var createUsersSQL = `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY,
		name TEXT
	)
`

// Store — доступ к SQLite и пулу активных пользователей.
type Store struct {
	db *sql.DB

	activeMu sync.Mutex
	active   []string
}

// New открывает БД и создаёт схему.
func New(dbPath string) (*Store, error) {
	if dbPath == "" {
		return nil, fmt.Errorf("open db: empty path")
	}

	db, err := sql.Open(driverName, dbPath)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("open db: %w", err)
	}

	if _, err := db.Exec(createUsersSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("create table: %w", err)
	}

	return &Store{db: db}, nil
}

// Close закрывает соединение с БД.
func (s *Store) Close() error {
	return s.db.Close()
}

// CreateUser вставляет пользователя и возвращает id.
func (s *Store) CreateUser(name string) (int64, error) {
	res, err := s.db.Exec(`INSERT INTO users(name) VALUES (?)`, name)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetUserBy возвращает имя пользователя по id.
func (s *Store) GetUserBy(id int64) (string, error) {
	var name string
	err := s.db.QueryRow(`SELECT name FROM users WHERE id = ?`, id).Scan(&name)
	if err != nil {
		return "", err
	}
	return name, nil
}

// IsNotFound проверяет, что ошибка — отсутствие записи.
func IsNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

// AddActiveUser добавляет uid в пул и возвращает снимок.
func (s *Store) AddActiveUser(uid string) []string {
	s.activeMu.Lock()
	defer s.activeMu.Unlock()

	s.active = append(s.active, uid)
	if len(s.active) > MaxActive {
		s.active = s.active[len(s.active)-MaxActive:]
	}

	out := make([]string, len(s.active))
	copy(out, s.active)
	return out
}

// ActiveSnapshot возвращает текущий снимок активных.
func (s *Store) ActiveSnapshot() []string {
	s.activeMu.Lock()
	defer s.activeMu.Unlock()

	out := make([]string, len(s.active))
	copy(out, s.active)
	return out
}
