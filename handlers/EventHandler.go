package handlers

import (
	"event-book-api/services"
	"event-book-api/utils"
	"fmt"
	"net/http"
)

type EventHandler struct {
	EventService *services.EventService
}

func NewEventHandler(service *services.EventService) *EventHandler {
	return &EventHandler{EventService: service}
}

func (h *EventHandler) GetRandomEvents(w http.ResponseWriter, r *http.Request) {
	limit := 3 // Example limit, can be parameterized
	events, err := h.EventService.GetRandomEvents(limit)
	if err != nil {
		utils.JSONResponse(w, http.StatusInternalServerError, false, "Failed to fetch events", nil, nil)
		return
	}
	fmt.Println("Fetched events:", events)
	utils.JSONResponse(w, http.StatusOK, true, "Events fetched successfully", events, nil)
}
