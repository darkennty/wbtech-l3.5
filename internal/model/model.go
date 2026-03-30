package model

import "time"

type Event struct {
	ID               int       `json:"id"`
	Name             string    `json:"name"`
	EventDate        time.Time `json:"event_date"`
	TotalTickets     int       `json:"total_tickets"`
	AvailableTickets int       `json:"available_tickets"`
}

type Booking struct {
	ID        int       `json:"id"`
	EventID   int       `json:"event_id"`
	CreatedAt time.Time `json:"created_at"`
	Confirmed bool      `json:"confirmed"`
}

type EventDetails struct {
	Event
	ID               int       `json:"id"`
	Name             string    `json:"name"`
	EventDate        time.Time `json:"event_date"`
	TotalTickets     int       `json:"total_tickets"`
	AvailableTickets int       `json:"available_tickets"`
	Bookings         []Booking `json:"bookings"`
}
