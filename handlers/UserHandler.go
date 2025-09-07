package handlers

import (
	"encoding/json"
	"event-book-api/filters"
	"event-book-api/models"
	"event-book-api/services"
	"event-book-api/utils"
	"net/http"
)

type UserHandler struct {
	Service *services.UserService
}

func NewUserHandler(service *services.UserService) *UserHandler {
	return &UserHandler{Service: service}
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var user models.User

	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		utils.JSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil, nil)
		return
	}

	err = h.Service.CreateUser(&user)
	if err != nil {
		utils.JSONResponse(w, http.StatusUnprocessableEntity, false, err.Error(), nil, nil)
		return
	}

	utils.JSONResponse(w, http.StatusOK, true, "User created successfully", user, nil)

}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.JSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil, nil)
		return
	}

	user, err := h.Service.Login(req.Email, req.Password)
	if err != nil {
		utils.JSONResponse(w, http.StatusUnauthorized, false, err.Error(), nil, nil)
		return
	}

	utils.JSONResponse(w, http.StatusOK, true, "Login successful", user, nil)
}

func (s *Server) Users(w http.ResponseWriter, r *http.Request) {
	var users []filters.User
	rows, err := s.DB.Query("SELECT id, name, email, created_at, updated_at FROM users")
	if err != nil {
		utils.JSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil, nil)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var user filters.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt, &user.UpdatedAt); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		users = append(users, user)
	}
	utils.JSONResponse(w, http.StatusOK, true, "Records fetched sucessfully", users, nil)

}
