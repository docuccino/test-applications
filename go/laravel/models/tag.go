package models

import (
	"encoding/hex"
	"errors"
	"strings"

	"go.laravel.com/model"
)

// A Color is a red, green and blue value, written like #1e90ff.
type Color struct {
	R, G, B uint8
}

func (c Color) MarshalText() ([]byte, error) {
	return []byte("#" + hex.EncodeToString([]byte{c.R, c.G, c.B})), nil
}

func (c *Color) UnmarshalText(text []byte) error {
	raw, err := hex.DecodeString(strings.TrimPrefix(string(text), "#"))
	if err != nil || len(raw) != 3 {
		return errors.New("a color looks like #1e90ff")
	}

	c.R, c.G, c.B = raw[0], raw[1], raw[2]

	return nil
}

type Tag struct {
	model.Model

	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Color Color  `json:"color"`
	Timestamps

	Tickets      []Ticket  `json:"tickets,omitzero" model:"morphed_by_many,name=taggable,scope=Current"`
	TicketsCount *int      `json:"tickets_count,omitzero" model:"count"`
	Articles     []Article `json:"articles,omitzero" model:"morphed_by_many,name=taggable"`
}
