package middleware

import (
	"log"
	"net/http"
)

// Middleware function
func LogMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")

		log.Printf("Request: %s %s", r.Method, r.URL.Path)
		next(w, r)
		log.Println("After handler")
	})
}
