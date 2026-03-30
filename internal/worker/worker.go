package worker

import (
	"context"
	"log"
	"time"

	"WBTech_L3.5/internal/repository"
	"github.com/robfig/cron/v3"
)

type Worker struct {
	repo       *repository.Repository
	bookingTTL time.Duration
}

func New(r *repository.Repository, ttl time.Duration) *Worker {
	return &Worker{repo: r, bookingTTL: ttl}
}

func (w *Worker) Start() {
	c := cron.New()
	c.AddFunc("@every 10s", w.cleanupExpiredBookings)
	log.Println("Starting cleanup worker (every 10s)...")
	c.Start()
}

func (w *Worker) cleanupExpiredBookings() {
	log.Println("Running cleanup job for expired bookings...")
	deletedCount, err := w.repo.DeleteExpiredBookings(context.Background(), w.bookingTTL)
	if err != nil {
		log.Printf("Error cleaning up expired bookings: %v", err)
		return
	}
	if deletedCount > 0 {
		log.Printf("Successfully deleted %d expired bookings.", deletedCount)
	} else {
		log.Println("No expired bookings found.")
	}
}
