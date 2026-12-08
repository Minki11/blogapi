package handlers

import (
	"blogapi/internal/models"
	"blogapi/internal/repository"
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
)

// Повторение тестов _test.go
//type UserStore interface {
//	Create(name, email string) (models.User, error)
//	GetByID(id int) (models.User, error)
//	List(limit, offset int) ([]models.User, error)
//	Delete(id int) error
//}

// валидация
var emailRegex = regexp.MustCompile(`^[A-Za-z0-9._%\+-]+@[a-z0-9]+\.[a-z]{2,4}$`)

type UserHandler struct {
	//repo UserStore
	repo *repository.UserRepo
}

func NewUserhandler(repo *repository.UserRepo) *UserHandler {
	return &UserHandler{repo: repo}
}

func (u *UserHandler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, "Invalide request", http.StatusBadRequest)
		return
	}

	if req.Name == "" || req.Email == "" {
		WriteError(w, "Error name request", http.StatusBadRequest)
		return
	}

	if !emailRegex.MatchString(req.Email) {
		WriteError(w, "invalid email format", http.StatusBadRequest)
		return
	}

	user, err := u.repo.Create(req.Name, req.Email)
	if err != nil {
		WriteError(w, "Invalide create user", http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (u *UserHandler) GetByIDHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		WriteError(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user, err := u.repo.GetByID(id)
	if err != nil {
		WriteError(w, "Invalid get user ID", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
}

func (u *UserHandler) ListHandler(w http.ResponseWriter, r *http.Request) {
	limit := 10
	offset := 0

	url := r.URL.Query()

	if url.Get("limit") != "" {
		var err1 error
		limit, err1 = strconv.Atoi(url.Get("limit"))
		if err1 != nil {
			WriteError(w, "Error get limit", http.StatusBadRequest)
			return
		}
	}

	if url.Get("offset") != "" {
		var err2 error
		offset, err2 = strconv.Atoi(url.Get("offset"))
		if err2 != nil {
			WriteError(w, "Error get offset", http.StatusBadRequest)
			return
		}
	}

	if limit <= 0 || limit > 100 || offset < 0 {
		WriteError(w, "Limit must be 1-100, offset >= 0", http.StatusBadRequest)
		return
	}
	list, err := u.repo.List(limit, offset)
	if err != nil {
		WriteError(w, "error create list", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(list)
}

func (u *UserHandler) DeleteHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		WriteError(w, "Invalid get ID", http.StatusBadRequest)
		return
	}

	if err := u.repo.Delete(id); err != nil {
		WriteError(w, "Invalid delete", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
