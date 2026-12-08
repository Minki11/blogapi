package handlers

import (
	"blogapi/internal/models"
	"blogapi/internal/repository"
	"encoding/json"
	"net/http"
	"strconv"
)

type PostHandler struct {
	repo *repository.PostRepo
}

func NewPostHandler(repo *repository.PostRepo) *PostHandler {
	return &PostHandler{
		repo: repo,
	}
}

func (u *PostHandler) CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		WriteError(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var req models.CreatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, "error decoder", http.StatusBadRequest)
		return
	}

	post, err := u.repo.CreatePost(userID, req.Title, req.Content)
	if err != nil {
		WriteError(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(post)
}

func (u *PostHandler) GetUserPostsHandler(w http.ResponseWriter, r *http.Request) {
	limit := 10
	offset := 0

	url:=r.URL.Query()

	if url.Get("limit")!=""{
		var err1 error
		limit, err1 = strconv.Atoi(url.Get("limit"))
		if err1 !=  nil{
			WriteError(w, "invalide value limit", http.StatusBadRequest)
			return
		}
	}

	if url.Get("offset")!=""{
		var err2 error
		offset, err2 = strconv.Atoi(url.Get("offset"))
		if err2 !=  nil{
			WriteError(w, "invalide value offset", http.StatusBadRequest)
			return
		}
	}

	if limit <= 0||limit >100||offset<0{
		WriteError(w, "Limit must be 1-100, offset >= 0", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		WriteError(w, "bad request", http.StatusBadRequest)
		return
	}

	list, err := u.repo.ListByUserPost(userID, limit, offset)
	if err != nil {
		WriteError(w, "user not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(list)
}

func (u *PostHandler) GetUserPostHandler(w http.ResponseWriter, r *http.Request) {
	postID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		WriteError(w, "bad request", http.StatusBadRequest)
		return
	}
	res, err := u.repo.GetByIDPost(postID)
	if err != nil {
		WriteError(w, "post not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (u *PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	postID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		WriteError(w, "bad request", http.StatusBadRequest)
		return
	}
	if err := u.repo.Delete(postID); err != nil {
		WriteError(w, "not found post", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (u *PostHandler) ListsAllPostsHandler(w http.ResponseWriter, r *http.Request){
	posts, err:=u.repo.ListPostsWithAuthors()
	if err != nil{
		WriteError(w, "error get posts", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(posts)
}