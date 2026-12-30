package models

import (
	"encoding/json"
	"fmt"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/model"
)

// A Stage is stored as a number and read as a word.
type Stage int

const (
	StageDraft Stage = iota
	StageAnnounced
	StageOpen
	StageClosed
)

var stages = [...]string{"draft", "announced", "open", "closed"}

func (s Stage) String() string {
	if s < 0 || int(s) >= len(stages) {
		return fmt.Sprintf("Stage(%d)", int(s))
	}

	return stages[s]
}

func (s Stage) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

type Course struct {
	model.Model

	ID        int64     `json:"id"`
	Slug      string    `json:"slug"`
	Title     string    `json:"title"`
	Summary   *string   `json:"summary"`
	Stage     Stage     `json:"stage"`
	StartsOn  date.Date `json:"starts_on"`
	EndsOn    date.Date `json:"ends_on"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`

	Devices       []KitDevice `json:"devices,omitzero" model:"belongs_to_many"`
	Slots         []Slot      `json:"slots,omitzero" model:"has_many"`
	FirstSlot     *Slot       `json:"first_slot,omitzero" model:"has_one,of_many=min:starts_at"`
	Bookings      []Booking   `json:"bookings,omitzero" model:"has_many_through,through=slots.bookings,scope=Kept"`
	Topics        []Topic     `json:"topics,omitzero" model:"morph_to_many,name=topicable"`
	BookingsCount *int        `json:"bookings_count,omitzero" model:"count"`
	Seats         *int        `json:"seats_sold,omitzero" model:"sum=bookings.seats"`
}

// Announced leaves out the courses that nobody should hear of yet.
func (Course) Announced(q *model.Builder[Course]) *model.Builder[Course] {
	return q.Where("stage", ">", int(StageDraft))
}

// Courses begins every lookup of a course for somebody who does not plan them.
func Courses() *model.Builder[Course] {
	return model.Query[Course]().Scope(Course{}.Announced)
}

// Slots begins every lookup of a slot. A course that is not announced has none.
func Slots() *model.Builder[Slot] {
	return model.Query[Slot]().HasWhere("course", Course{}.Announced)
}

func (Course) MorphName() string { return "course" }

// A KitPlace says when a course uses a device, and how.
type KitPlace struct {
	Position     int       `json:"position"`
	Instructions *string   `json:"instructions"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type KitDevice struct {
	Device
	Join KitPlace `json:"place" model:"join"`
}

type Topic struct {
	model.Model

	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`

	Devices []Device `json:"devices,omitzero" model:"morphed_by_many,name=topicable"`
	Courses []Course `json:"courses,omitzero" model:"morphed_by_many,name=topicable,scope=Announced"`
}

type Slot struct {
	model.Model

	ID         int64     `json:"id"`
	CourseID   int64     `json:"course_id"`
	StartsAt   time.Time `json:"starts_at"`
	Capacity   int       `json:"capacity"`
	PriceCents int       `json:"price_cents"`
	CreatedAt  time.Time `json:"-"`
	UpdatedAt  time.Time `json:"-"`

	Course   *Course   `json:"course,omitzero" model:"belongs_to"`
	Bookings []Booking `json:"bookings,omitzero" model:"has_many,scope=Kept"`
	Taken    *int      `json:"taken,omitzero" model:"sum=bookings.seats"`
}

type BookingStatus string

const (
	BookingConfirmed BookingStatus = "confirmed"
	BookingCancelled BookingStatus = "cancelled"
)

type Booking struct {
	model.Model

	ID        string                   `json:"id" db:",ulid"`
	SlotID    int64                    `json:"slot_id"`
	UserID    *int64                   `json:"user_id"`
	Name      string                   `json:"name"`
	Email     string                   `json:"email"`
	Phone     *crypt.Encrypted[string] `json:"-"`
	Seats     int                      `json:"seats"`
	Status    BookingStatus            `json:"status" db:",default"`
	CreatedAt time.Time                `json:"created_at"`
	UpdatedAt time.Time                `json:"updated_at"`

	Slot *Slot `json:"slot,omitzero" model:"belongs_to"`
}

// Kept leaves out the bookings that were cancelled, which take no places.
func (Booking) Kept(q *model.Builder[Booking]) *model.Builder[Booking] {
	return q.WhereEq("status", BookingConfirmed)
}
