package main

import (
	"blogapi/internal/database"
	"blogapi/internal/handlers"
	"blogapi/internal/middleware"
	"blogapi/internal/repository"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Подключаемся к БД
	db, err := database.Connect()
	if err != nil {
		log.Fatal("DB error:", err)
	}
	defer db.Close() // Закрываем при выключении сервера

	userRepo := repository.NewUserRepo(db)
	userHandler := handlers.NewUserhandler(userRepo)

	postRepo := repository.NewPostRepo(db)
	postHandler := handlers.NewPostHandler(postRepo)

	//fmt.Println("Транзакции")
	//err = userRepo.CreateUserAndPost("Transactional", "tx@mail.com", "My First Post", "Hello")
	//if err != nil {
	//	fmt.Println("Ошибка транзакции:", err)
	//} else {
	//	fmt.Println("Транзакция прошла успешно")
	//}

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/users", userHandler.CreateHandler)
	mux.HandleFunc("GET /api/users", userHandler.ListHandler)
	mux.HandleFunc("GET /api/users/{id}", userHandler.GetByIDHandler)
	mux.HandleFunc("DELETE /api/users/{id}", userHandler.DeleteHandler)
	mux.HandleFunc("GET /", handlers.NotFoundHandler)

	mux.HandleFunc("POST /api/users/{id}/posts", postHandler.CreatePostHandler)
	mux.HandleFunc("GET	/api/users/{id}/posts", postHandler.GetUserPostsHandler)
	mux.HandleFunc("GET	/api/posts/{id}", postHandler.GetUserPostHandler)
	mux.HandleFunc("DELETE /api/posts/{id}", postHandler.DeletePost)
	mux.HandleFunc("GET /api/posts", postHandler.ListsAllPostsHandler)

	handler := middleware.LogginMiddleware(middleware.RecoverHandler(middleware.CorsMiddleware(mux)))

	srv := &http.Server{
		Addr:    ":8080",
		Handler: handler,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Error srv %v", err)
		}
	}()

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	<-ch
	fmt.Println("SignalOK")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Error %v", err)
	}
}
