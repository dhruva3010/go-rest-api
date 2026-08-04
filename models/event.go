package models

import (
	"encoding/json"
	"fmt"
	"time"

	"example.com/events-api/db"
)

type Event struct {
	ID          int
	Name        string    `json:"name" binding:"required"`
	Description string    `json:"description" binding:"required"`
	DateTime    time.Time `json:"dateTime" binding:"required"`
	Location    string    `json:"location" binding:"required"`
	UserID      int64
}

func (e *Event) UnmarshalJSON(data []byte) error {
	type Alias Event
	aux := &struct {
		DateTime string `json:"dateTime"`
		*Alias
	}{
		Alias: (*Alias)(e),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	formats := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
	}
	for _, format := range formats {
		if t, err := time.Parse(format, aux.DateTime); err == nil {
			e.DateTime = t
			return nil
		}
	}
	return fmt.Errorf("invalid dateTime %q; use e.g. 2026-06-12T12:10:55.002 or 2026-06-12T12:10:55Z", aux.DateTime)
}

func (e *Event) Save() {
	query := "INSERT INTO events (name, description, dateTime, location, userId) VALUES (?, ?, ?, ?, ?)"
	result, err := db.DB.Exec(query, e.Name, e.Description, e.DateTime, e.Location, e.UserID)
	if err != nil {
		panic("Failed to save event: " + err.Error())
	}
	id, err := result.LastInsertId()
	if err != nil {
		panic("Failed to get last insert id: " + err.Error())
	}
	e.ID = int(id)
}

func (e Event) Update() error {
	query := "UPDATE events SET name = ?, description = ?, dateTime = ?, location = ? WHERE id = ?"
	_, err := db.DB.Exec(query, e.Name, e.Description, e.DateTime, e.Location, e.ID)
	return err
}

func (e Event) Delete() error {
	query := "DELETE FROM events WHERE id = ?"
	_, err := db.DB.Exec(query, e.ID)
	return err
}

func GetAllEvents() ([]Event, error) {
	query := "SELECT * FROM events"
	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []Event
	for rows.Next() {
		var id int
		var name string
		var description string
		var dateTime time.Time
		var location string
		var userId int64
		rows.Scan(&id, &name, &description, &dateTime, &location, &userId)
		events = append(events, Event{ID: id, Name: name, Description: description, DateTime: dateTime, Location: location, UserID: userId})
	}

	return events, nil
}

func GetEventById(id int64) (*Event, error) {
	query := "SELECT * FROM events WHERE id = ?"
	row := db.DB.QueryRow(query, id)
	var event Event
	if err := row.Scan(&event.ID, &event.Name, &event.Description, &event.DateTime, &event.Location, &event.UserID); err != nil {
		return nil, err
	}
	return &event, nil
}

func (e *Event) Register(userID int64) error {
	query := "INSERT INTO registrations (eventId, userId) VALUES (?, ?)"
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(e.ID, userID)
	return err
}

func (e *Event) CancelRegistration(userID int64) error {
	query := "DELETE FROM registrations WHERE eventId = ? AND userId = ?"
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(e.ID, userID)
	return err
}
