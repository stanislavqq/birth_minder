package bevent

import (
	"database/sql"
	"encoding/json"
)

type BirthEvents []BirthEvent

type BirthEvent struct {
	ID        int32          `db:"id" json:"id"`
	FirstName string         `db:"firstname" json:"first_name"`
	LastName  string         `db:"lastname" json:"last_name"`
	Day       int32          `db:"day" json:"day"`
	Month     int32          `db:"month" json:"month"`
	Year      sql.NullInt32  `db:"year" json:"year"`
	Comment   sql.NullString `db:"comment" json:"comment"`
}

type birthEventJSON struct {
	ID        int32   `json:"id"`
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	Day       int32   `json:"day"`
	Month     int32   `json:"month"`
	Year      *int32  `json:"year"`
	Comment   *string `json:"comment"`
}

func (e BirthEvent) MarshalJSON() ([]byte, error) {
	payload := birthEventJSON{
		ID:        e.ID,
		FirstName: e.FirstName,
		LastName:  e.LastName,
		Day:       e.Day,
		Month:     e.Month,
	}
	if e.Year.Valid {
		year := e.Year.Int32
		payload.Year = &year
	}
	if e.Comment.Valid {
		comment := e.Comment.String
		payload.Comment = &comment
	}
	return json.Marshal(payload)
}

func (e *BirthEvent) UnmarshalJSON(data []byte) error {
	var payload birthEventJSON
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}

	e.ID = payload.ID
	e.FirstName = payload.FirstName
	e.LastName = payload.LastName
	e.Day = payload.Day
	e.Month = payload.Month
	if payload.Year != nil {
		e.Year = sql.NullInt32{Int32: *payload.Year, Valid: true}
	} else {
		e.Year = sql.NullInt32{}
	}
	if payload.Comment != nil {
		e.Comment = sql.NullString{String: *payload.Comment, Valid: true}
	} else {
		e.Comment = sql.NullString{}
	}

	return nil
}

func (e *BirthEvent) GetFullName() string {
	return e.FirstName + " " + e.LastName
}
