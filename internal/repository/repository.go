package repository

import (
	"context"
	"time"

	"WBTech_L3.5/internal/model"
	"github.com/wb-go/wbf/dbpg"
	"github.com/wb-go/wbf/zlog"
)

type Event interface {
	CreateEvent(ctx context.Context, event model.Event) (int, error)
	GetEventWithBookings(ctx context.Context, eventID int) (*model.EventDetails, error)
	GetAllEvents(ctx context.Context) ([]model.Event, error)
	CreateBooking(ctx context.Context, eventID int) (int, error)
	ConfirmBooking(ctx context.Context, eventID, bookingID int) error
	DeleteExpiredBookings(ctx context.Context, ttl time.Duration) (int64, error)
}

type Repository struct {
	Event
}

func NewRepository(db *dbpg.DB, logger zlog.Zerolog) *Repository {
	return &Repository{
		Event: NewEventRepository(db, logger),
	}
}
