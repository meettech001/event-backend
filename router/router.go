package router

import (
	"event-book-api/handlers"
	"event-book-api/middleware"
	"event-book-api/services"
	"net/http"

	"gorm.io/gorm"
)

func RegisterRoutes(db *gorm.DB) {
	userService := services.NewUserService(db)
	userHandler := handlers.NewUserHandler(userService)

	eventService := services.NewEventService(db)
	eventHandler := handlers.NewEventHandler(eventService)

	http.HandleFunc("/register", middleware.LogMiddleware(userHandler.Register))
	http.HandleFunc("/login", middleware.LogMiddleware(userHandler.Login))
	http.HandleFunc("/feature-events", middleware.LogMiddleware(eventHandler.GetRandomEvents))
}
