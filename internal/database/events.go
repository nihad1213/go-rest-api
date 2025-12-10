package database

import (
	"database/sql"
	"errors"
)

type EventModel struct {
	DB *sql.DB
}

type Event struct {
	Id          int    `json:"id"`
	OwnerId     int    `json:"ownerId" binding:"required"`
	Name        string `json:"name" binding:"required,min=3"`
	Description string `json:"description" binding:"required,min=10"`
	Date        string `json:"date" binding:"required,datetime=2006-01-02"`
	Location    string `json:"location" binding:"required,min=3"`
}

func (m *EventModel) Insert(event Event) (int, error) {
	query := `
		INSERT INTO events (owner_id, name, description, date, location)
		VALUES (?, ?, ?, ?, ?)
		RETURNING id;
	`

	var id int
	err := m.DB.QueryRow(query,
		event.OwnerId,
		event.Name,
		event.Description,
		event.Date,
		event.Location,
	).Scan(&id)

	return id, err
}

func (m *EventModel) Get(id string) (*Event, error) {
	query := `
		SELECT id, owner_id, name, description, date, location
		FROM events
		WHERE id = ?;
	`

	var ev Event

	err := m.DB.QueryRow(query, id).Scan(
		&ev.Id,
		&ev.OwnerId,
		&ev.Name,
		&ev.Description,
		&ev.Date,
		&ev.Location,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &ev, nil
}

func (m *EventModel) GetAll() ([]Event, error) {
	query := `
		SELECT id, owner_id, name, description, date, location
		FROM events
		ORDER BY id DESC;
	`

	rows, err := m.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := []Event{}

	for rows.Next() {
		var ev Event

		err := rows.Scan(
			&ev.Id,
			&ev.OwnerId,
			&ev.Name,
			&ev.Description,
			&ev.Date,
			&ev.Location,
		)

		if err != nil {
			return nil, err
		}

		events = append(events, ev)
	}

	return events, nil
}

func (m *EventModel) Update(id string, event Event) error {
	query := `
		UPDATE events
		SET owner_id = ?, name = ?, description = ?, date = ?, location = ?
		WHERE id = ?;
	`

	result, err := m.DB.Exec(query,
		event.OwnerId,
		event.Name,
		event.Description,
		event.Date,
		event.Location,
		id,
	)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (m *EventModel) Delete(id string) error {
	query := `DELETE FROM events WHERE id = ?;`

	result, err := m.DB.Exec(query, id)
	if err != nil {
		return err
	}

	n, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if n == 0 {
		return sql.ErrNoRows
	}

	return nil
}
