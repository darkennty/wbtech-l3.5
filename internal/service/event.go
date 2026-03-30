package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"WBTech_L3.5/internal/model"
	"WBTech_L3.5/internal/repository"
)

type EventService struct {
	repo repository.Event
}

func NewEventService(r repository.Event) *EventService {
	return &EventService{repo: r}
}

func (s *EventService) CreateEvent(ctx context.Context, event model.Event) (int, error) {
	if strings.TrimSpace(event.Name) == "" {
		return 0, errors.New("no event name given")
	}

	if event.EventDate.Before(time.Now()) {
		return 0, errors.New("can't set event date to past")
	}

	if event.TotalTickets <= 0 {
		return 0, errors.New("tickets number must be greater than zero")
	}

	return s.repo.CreateEvent(ctx, event)
}

func (s *EventService) GetEventDetails(ctx context.Context, eventID int) (*model.EventDetails, error) {
	return s.repo.GetEventWithBookings(ctx, eventID)
}

func (s *EventService) GetAllEvents(ctx context.Context) ([]model.Event, error) {
	return s.repo.GetAllEvents(ctx)
}

func (s *EventService) BookPlace(ctx context.Context, eventID int) (int, error) {
	return s.repo.CreateBooking(ctx, eventID)
}

func (s *EventService) ConfirmBooking(ctx context.Context, eventID, bookingID int) error {
	return s.repo.ConfirmBooking(ctx, eventID, bookingID)
}
