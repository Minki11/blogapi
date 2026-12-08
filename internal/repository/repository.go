package repository

import (
	"blogapi/internal/models"
	"database/sql"
	"errors"

	"github.com/lib/pq"
)

type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (u *UserRepo) Create(name, email string) (models.User, error) {
	var user models.User
	query := `
	INSERT INTO users (name, email)
	VALUES ($1, $2)
	RETURNING id, name, email, created_at`

	err := u.db.QueryRow(query, name, email).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" {
				return models.User{}, errors.New("email already exists")
			}
		}
		return models.User{}, err
	}
	return user, nil
}

func (u *UserRepo) GetByID(id int) (models.User, error) {
	var user models.User

	err := u.db.QueryRow(`SELECT id, name, email, created_at FROM users WHERE id = $1`, id).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, errors.New("user not found")
		}
		return models.User{}, err
	}
	return user, nil
}

func (u *UserRepo) List(limit, offset int) ([]models.User, error) {
	query := `SELECT id, name, email, created_at FROM users ORDER BY id ASC LIMIT $1 OFFSET $2`
	row, err := u.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer row.Close()

	list := make([]models.User, 0)
	for row.Next() {
		var user models.User
		err := row.Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, user)
	}
	if err := row.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

func (u *UserRepo) Delete(id int) error {
	query := `DELETE FROM users WHERE id = $1`
	res, err := u.db.Exec(query, id)
	if err != nil {
		return err
	}
	rowAffected, _ := res.RowsAffected()
	if rowAffected == 0 {
		return errors.New("user not found")
	}
	return nil
}

type PostRepo struct {
	db *sql.DB
}

func NewPostRepo(db *sql.DB) *PostRepo {
	return &PostRepo{db: db}
}

func (u *PostRepo) CreatePost(userID int, title, content string) (models.Post, error) {
	query := `INSERT INTO posts (user_id, title, content)
	VALUES ($1, $2, $3)
	RETURNING id, user_id, title, content, created_at`
	var post models.Post
	err := u.db.QueryRow(query, userID, title, content).Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.CreatedAt)
	if err != nil {
		if pqErr, ok := err.(*pq.Error);ok{
			if pqErr.Code=="23503"{
				return models.Post{}, errors.New("user not found")
			}
		}
		return models.Post{}, err
	}
	return post, nil
}
func (u *PostRepo) GetByIDPost(id int) (models.Post, error) {
	query := `
	SELECT id, user_id, title, content, created_at
	FROM posts
	WHERE id = $1`
	var post models.Post
	err := u.db.QueryRow(query, id).Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Post{}, errors.New("not fount rows")
		}
		return models.Post{}, err
	}
	return post, nil
}
func (u *PostRepo) ListByUserPost(userID int, limit, offset int) ([]models.Post, error) {
	row, err := u.db.Query(`SELECT id, user_id, title, content, created_at FROM posts WHERE user_id = $1 OFFSET $2 LIMIT $3`, userID, offset, limit)
	if err != nil {
		return nil, err
	}

	defer row.Close()
	list := make([]models.Post, 0)
	for row.Next() {
		var post models.Post
		err := row.Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, post)
	}
	if row.Err() != nil {
		return nil, row.Err()
	}
	return list, err
}
func (u *PostRepo) Delete(id int) error {
	query := `
	DELETE FROM posts
	WHERE id = $1`
	res, err := u.db.Exec(query, id)
	if err != nil {
		return err
	}

	affected, _ := res.RowsAffected()
	if affected == 0 {
		return errors.New("post not found")
	}
	return nil
}

// Тест транзакции
func (u *UserRepo) CreateUserAndPost(name, email, title, content string) error {
	tx, err := u.db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	var userID int
	queryUser := `INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id`
	err = tx.QueryRow(queryUser, name, email).Scan(&userID)
	if err != nil {
		return err
	}

	queryPost := `INSERT INTO posts (user_id, title, content) VALUES ($1, $2, $3)`
	_, err = tx.Exec(queryPost, userID, title, content)
	if err != nil {
		return err
	}

	return tx.Commit()
}

//join
func (u *PostRepo) ListPostsWithAuthors()([]models.PostWithAuthor, error){
	query := `
	SELECT p.id, p.title, p.content, u.name AS author_name, p.created_at
	FROM posts p
	JOIN users u on p.user_id = u.id
	ORDER BY p.id ASC
	`

	rows, err := u.db.Query(query)
	if err != nil{
		return nil, err
	}
	defer rows.Close()

	list:=make([]models.PostWithAuthor, 0)
	for rows.Next(){
		var post models.PostWithAuthor
		err:=rows.Scan(&post.ID, &post.Title, &post.Content, &post.AuthorName, &post.CreatedAt)
		if err != nil{
			return nil, err
		}
		list = append(list, post)
	}
	if rows.Err()!=nil{
		return nil, rows.Err()
	}
	return list, nil
}
