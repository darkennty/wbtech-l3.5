package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"WBTech_L3.5/internal/model"
	"github.com/wb-go/wbf/dbpg"
	"github.com/wb-go/wbf/zlog"
)

var ErrNotFound = errors.New("event not found")

type EventRepository struct {
	db     *dbpg.DB
	logger zlog.Zerolog
}

func NewEventRepository(db *dbpg.DB, logger zlog.Zerolog) *EventRepository {
	return &EventRepository{db: db, logger: logger}
}

func (r *EventRepository) CreateEvent(ctx context.Context, event model.Event) (int, error) {
	query := `INSERT INTO events (name, event_date, total_tickets, available_tickets) 
              VALUES ($1, $2, $3, $4) RETURNING id`
	var id int
	err := r.db.QueryRowContext(ctx, query, event.Name, event.EventDate, event.TotalTickets, event.TotalTickets).Scan(&id)
	return id, err
}

func (r *EventRepository) GetEventWithBookings(ctx context.Context, eventID int) (*model.EventDetails, error) {
	var eventDetails model.EventDetails
	eventDetails.Bookings = make([]model.Booking, 0)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func(tx *sql.Tx) {
		rollbackErr := tx.Rollback()
		if rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			r.logger.Error().Err(rollbackErr).Msg("error rolling back transaction")
		}
	}(tx)

	eventQuery := `SELECT id, name, event_date, total_tickets, available_tickets FROM events WHERE id = $1`
	err = tx.QueryRowContext(ctx, eventQuery, eventID).Scan(
		&eventDetails.ID, &eventDetails.Name, &eventDetails.EventDate, &eventDetails.TotalTickets, &eventDetails.AvailableTickets,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("event with ID %d not found", eventID)
		}
		return nil, err
	}

	bookingsQuery := `SELECT id, event_id, created_at, confirmed FROM bookings WHERE event_id = $1`
	rows, err := tx.QueryContext(ctx, bookingsQuery, eventID)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		closeErr := rows.Close()
		if closeErr != nil {
			r.logger.Error().Err(closeErr).Msg("error closing rows")
		}
	}(rows)

	for rows.Next() {
		var b model.Booking
		if err = rows.Scan(&b.ID, &b.EventID, &b.CreatedAt, &b.Confirmed); err != nil {
			return nil, err
		}
		eventDetails.Bookings = append(eventDetails.Bookings, b)
	}

	return &eventDetails, tx.Commit()
}

func (r *EventRepository) GetAllEvents(ctx context.Context) ([]model.Event, error) {
	query := `SELECT id, name, event_date, total_tickets, available_tickets FROM events ORDER BY event_date DESC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		closeErr := rows.Close()
		if closeErr != nil {
			r.logger.Error().Err(closeErr).Msg("error closing rows")
		}
	}(rows)

	var events []model.Event

	for rows.Next() {
		var e model.Event
		if err = rows.Scan(&e.ID, &e.Name, &e.EventDate, &e.TotalTickets, &e.AvailableTickets); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil
}

func (r *EventRepository) CreateBooking(ctx context.Context, eventID int) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func(tx *sql.Tx) {
		rollbackErr := tx.Rollback()
		if rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			r.logger.Error().Err(rollbackErr).Msg("error rolling back transaction")
		}
	}(tx)

	var availableTickets int
	lockQuery := `SELECT available_tickets FROM events WHERE id = $1 FOR UPDATE`
	if err = tx.QueryRowContext(ctx, lockQuery, eventID).Scan(&availableTickets); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("event not found")
		}
		return 0, err
	}

	if availableTickets <= 0 {
		return 0, fmt.Errorf("no available tickets")
	}

	updateQuery := `UPDATE events SET available_tickets = available_tickets - 1 WHERE id = $1`
	if _, err = tx.ExecContext(ctx, updateQuery, eventID); err != nil {
		return 0, err
	}

	var bookingID int
	insertQuery := `INSERT INTO bookings (event_id) VALUES ($1) RETURNING id`
	if err = tx.QueryRowContext(ctx, insertQuery, eventID).Scan(&bookingID); err != nil {
		return 0, err
	}

	return bookingID, tx.Commit()
}

func (r *EventRepository) ConfirmBooking(ctx context.Context, eventID, bookingID int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func(tx *sql.Tx) {
		rollbackErr := tx.Rollback()
		if rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			r.logger.Error().Err(rollbackErr).Msg("error rolling back transaction")
		}
	}(tx)

	var confirmed bool
	checkQuery := `SELECT confirmed FROM bookings WHERE id = $1 AND event_id = $2`
	err = tx.QueryRowContext(ctx, checkQuery, bookingID, eventID).Scan(&confirmed)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("booking with id %d not found", bookingID)
		}
		return err
	}

	if confirmed {
		return fmt.Errorf("booking with id %d is already confirmed", bookingID)
	}

	updateQuery := `UPDATE bookings SET confirmed = TRUE WHERE id = $1`
	_, err = tx.ExecContext(ctx, updateQuery, bookingID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *EventRepository) DeleteExpiredBookings(ctx context.Context, ttl time.Duration) (int64, error) {
	query := `
		WITH deleted_rows AS (
			DELETE FROM bookings 
			WHERE confirmed = FALSE AND created_at < $1
			RETURNING event_id
		),
		updated_events AS (
			UPDATE events 
			SET available_tickets = events.available_tickets + counts.cnt
			FROM (SELECT event_id, COUNT(*) as cnt FROM deleted_rows GROUP BY event_id) AS counts
			WHERE events.id = counts.event_id
		)
		SELECT COUNT(*) FROM deleted_rows;
	`

	var deletedCount int64
	cutoff := time.Now().Add(-ttl)

	err := r.db.QueryRowContext(ctx, query, cutoff).Scan(&deletedCount)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, err
	}

	return deletedCount, nil
}
