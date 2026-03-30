package service

import (
	"context"

	"WBTech_L3.5/internal/model"
	"WBTech_L3.5/internal/repository"
)

type Event interface {
	CreateEvent(ctx context.Context, event model.Event) (int, error)
	GetEventDetails(ctx context.Context, eventID int) (*model.EventDetails, error)
	GetAllEvents(ctx context.Context) ([]model.Event, error)
	BookPlace(ctx context.Context, eventID int) (int, error)
	ConfirmBooking(ctx context.Context, eventID, bookingID int) error
}

type Service struct {
	Event
}

func NewService(repo *repository.Repository) *Service {
	return &Service{
		Event: NewEventService(repo),
	}
}
