package models

import (
	"encoding/json"
	"fmt"

	"go.laravel.com/model"
)

// Minutes is a length of time, stored as a whole number of minutes.
type Minutes int64

// MarshalJSON writes the number beside text a person can read.
func (m Minutes) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Minutes int64  `json:"minutes"`
		Label   string `json:"label"`
	}{int64(m), fmt.Sprintf("%dh %02dm", m/60, m%60)})
}

// A ServiceLevel is how fast a team promises to answer.
type ServiceLevel struct {
	model.Model

	ID            int64    `json:"id"`
	TeamID        int64    `json:"team_id"`
	FirstResponse Minutes  `json:"first_response" db:"first_response_minutes"`
	Resolution    *Minutes `json:"resolution" db:"resolution_minutes"`
	BusinessHours bool     `json:"business_hours"`
	Timestamps
}

func (ServiceLevel) TableName() string {
	return "sla_policies"
}
