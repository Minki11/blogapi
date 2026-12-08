package middleware

import (
	"blogapi/internal/handlers"
	"log"
	"net/http"
	"time"
)

type ResponseWriter struct {
	http.ResponseWriter
	status int
}

func (u *ResponseWriter) WriteHeader(status int) {
	u.status = status
	u.ResponseWriter.WriteHeader(u.status)
}

func LogginMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		res := &ResponseWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(res, r)
		dur := time.Since(start)
		log.Printf("[%s] %s - %d - %v", r.Method, r.URL.Path, res.status, dur)
	})
}

func RecoverHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("PANIC: %v", err)
				handlers.WriteError(w, "Error internal server", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func CorsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
