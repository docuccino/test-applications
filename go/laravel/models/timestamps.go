package models

import "time"

// Timestamps are the columns that table.Timestamps() adds.
type Timestamps struct {
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
