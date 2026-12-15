package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"demo-user-api/models"
	"demo-user-api/store"
	"demo-user-api/utils"
)

// API — HTTP-хендлеры поверх Store.
type API struct {
	Store *store.Store
}

// Register регистрирует маршруты на mux.
func (a *API) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /adduser", a.AddUser)
	mux.HandleFunc("GET /user/{id}", a.GetUser)
	mux.HandleFunc("GET /activate/{id}", a.Activate)
	mux.HandleFunc("POST /activate/{id}", a.Activate)
	mux.HandleFunc("GET /slow", a.Slow)
	mux.HandleFunc("GET /wrong", a.Wrong)
}

// AddUser — POST /adduser.
func (a *API) AddUser(w http.ResponseWriter, r *http.Request) {
	var req models.AddUserRequest
	if err := utils.DecodeJSON(r, &req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, models.ErrorMessage{Error: "invalid_name"})
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		utils.WriteJSON(w, http.StatusBadRequest, models.ErrorMessage{Error: "invalid_name"})
		return
	}

	id, err := a.Store.CreateUser(name)
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, models.ErrorMessage{Error: "db_error"})
		return
	}

	utils.WriteJSON(w, http.StatusCreated, models.AddUserResponse{
		Status: "ok",
		ID:     id,
		Name:   name,
	})
}

// GetUser — GET /user/{id}.
func (a *API) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		utils.WriteJSON(w, http.StatusNotFound, models.ErrorMessage{Error: "not_found"})
		return
	}

	name, err := a.Store.GetUserBy(id)
	if store.IsNotFound(err) {
		utils.WriteJSON(w, http.StatusNotFound, models.ErrorMessage{Error: "not_found"})
		return
	}
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, models.ErrorMessage{Error: "db_error"})
		return
	}

	utils.WriteJSON(w, http.StatusOK, models.User{ID: id, Name: name})
}

// Activate — GET/POST /activate/{id}.
func (a *API) Activate(w http.ResponseWriter, r *http.Request) {
	uid := r.PathValue("id")
	if _, err := strconv.ParseInt(uid, 10, 64); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, models.ErrorMessage{Error: "invalid_id"})
		return
	}

	active := a.Store.AddActiveUser(uid)
	utils.WriteJSON(w, http.StatusOK, models.ActivateResponse{
		Status: "ok",
		Active: active,
	})
}

// Slow — GET /slow (тяжёлая задача в фоне).
func (a *API) Slow(w http.ResponseWriter, r *http.Request) {
	go SlowTask(200_000)
	utils.WriteJSON(w, http.StatusAccepted, models.StatusMessage{Status: "scheduled"})
}

// Wrong — GET /wrong (демонстрация обработки ошибки).
func (a *API) Wrong(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if rec := recover(); rec != nil {
			utils.WriteJSON(w, http.StatusInternalServerError, models.WrongResponse{
				Msg:    "error",
				Detail: "division by zero",
			})
		}
	}()

	var zero int
	_ = 1 / zero
	utils.WriteJSON(w, http.StatusOK, models.WrongResponse{Msg: "ok"})
}

// SlowTask — тяжёлый синхронный расчёт.
func SlowTask(n int) int {
	result := 0
	for i := 0; i < n; i++ {
		result += i * i
	}
	return result
}
