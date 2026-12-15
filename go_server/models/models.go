package models

// User — модель пользователя.
type User struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// AddUserRequest — тело POST /adduser.
type AddUserRequest struct {
	Name string `json:"name"`
}

// ActivateResponse — ответ /activate/{id}.
type ActivateResponse struct {
	Status string   `json:"status"`
	Active []string `json:"active"`
}

// AddUserResponse — ответ POST /adduser.
type AddUserResponse struct {
	Status string `json:"status"`
	ID     int64  `json:"id"`
	Name   string `json:"name"`
}

// StatusMessage — простой ответ {"status": "..."}.
type StatusMessage struct {
	Status string `json:"status"`
}

// ErrorMessage — ответ об ошибке {"error": "..."}.
type ErrorMessage struct {
	Error string `json:"error"`
}

// WrongResponse — ответ /wrong.
type WrongResponse struct {
	Msg    string `json:"msg"`
	Detail string `json:"detail,omitempty"`
}
