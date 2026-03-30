package handler

import (
	"errors"
	"net/http"
	"strconv"

	"WBTech_L3.5/internal/model"
	"WBTech_L3.5/internal/repository"

	"github.com/gin-gonic/gin"
)

func (h *Handler) handleCreateEvent(c *gin.Context) {
	var event model.Event
	if err := c.ShouldBindJSON(&event); err != nil {
		ReturnErrorResponse(c, h.logger, http.StatusBadRequest, "invalid request body")
		return
	}

	id, err := h.services.CreateEvent(c.Request.Context(), event)
	if err != nil {
		ReturnErrorResponse(c, h.logger, http.StatusInternalServerError, err.Error())
		return
	}

	ReturnResultResponse(c, http.StatusCreated, gin.H{"id": id})
}

func (h *Handler) handleGetEvent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		ReturnErrorResponse(c, h.logger, http.StatusBadRequest, "invalid event ID")
		return
	}

	eventDetails, err := h.services.GetEventDetails(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			ReturnErrorResponse(c, h.logger, http.StatusNotFound, "event not found")
		} else {
			ReturnErrorResponse(c, h.logger, http.StatusInternalServerError, err.Error())
		}
		return
	}

	ReturnResultResponse(c, http.StatusOK, eventDetails)
}

func (h *Handler) handleGetAllEvents(c *gin.Context) {
	events, err := h.services.GetAllEvents(c.Request.Context())
	if err != nil {
		ReturnErrorResponse(c, h.logger, http.StatusInternalServerError, err.Error())
		return
	}
	ReturnResultResponse(c, http.StatusOK, events)
}

func (h *Handler) handleBookPlace(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		ReturnErrorResponse(c, h.logger, http.StatusBadRequest, "invalid event ID")
		return
	}

	bookingID, err := h.services.BookPlace(c.Request.Context(), id)
	if err != nil {
		ReturnErrorResponse(c, h.logger, http.StatusConflict, err.Error())
		return
	}

	ReturnResultResponse(c, http.StatusCreated, gin.H{"booking_id": bookingID})
}

func (h *Handler) handleConfirmBooking(c *gin.Context) {
	idStr := c.Param("id")
	eventID, err := strconv.Atoi(idStr)
	if err != nil {
		ReturnErrorResponse(c, h.logger, http.StatusBadRequest, "invalid event ID")
		return
	}

	var payload struct {
		BookingID int `json:"booking_id"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		ReturnErrorResponse(c, h.logger, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.services.ConfirmBooking(c.Request.Context(), eventID, payload.BookingID); err != nil {
		ReturnErrorResponse(c, h.logger, http.StatusConflict, err.Error())
		return
	}

	ReturnResultResponse(c, http.StatusOK, gin.H{"status": "confirmed"})
}

func (h *Handler) handleGetConfig(c *gin.Context) {
	ReturnResultResponse(c, http.StatusOK, gin.H{"booking_ttl_minutes": h.ttl})
}
