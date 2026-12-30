package models

import (
	"database/sql/driver"
	"fmt"
	"net/netip"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type Kind string

const (
	Router  Kind = "router"
	Printer Kind = "printer"
	Phone   Kind = "phone"
	Monitor Kind = "monitor"
)

type Maker struct {
	model.Model

	ID        int64      `json:"id"`
	Name      string     `json:"name" search:"text"`
	SortName  string     `json:"-"`
	Country   string     `json:"country" search:"filterable"`
	FoundedOn date.Date  `json:"founded_on"`
	ClosedOn  *date.Date `json:"closed_on"`
	Website   *string    `json:"website"`
	CreatedAt time.Time  `json:"-"`
	UpdatedAt time.Time  `json:"-"`

	Devices          []Device     `json:"devices,omitzero" model:"has_many"`
	Deployed         []Device     `json:"deployed,omitzero" model:"has_many,scope=InUse"`
	Inspections      []Inspection `json:"inspections,omitzero" model:"has_many_through,through=devices.inspections"`
	LatestInspection *Inspection  `json:"latest_inspection,omitzero" model:"has_one_through,through=devices.inspections,of_many=latest"`

	DevicesCount     *int     `json:"devices_count,omitzero" model:"count"`
	DeployedCount    *int     `json:"deployed_count,omitzero" model:"count"`
	HasDevices       *bool    `json:"devices_exists,omitzero" model:"exists=devices"`
	ReplacementTotal *float64 `json:"replacement_total,omitzero" model:"sum=devices.replacement_value"`
	AverageHeight    *float64 `json:"average_height_cm,omitzero" model:"avg=devices.dimensions_height_cm"`
	SmallestWidth    *float64 `json:"smallest_width_cm,omitzero" model:"min=devices.dimensions_width_cm"`
	LargestWidth     *float64 `json:"largest_width_cm,omitzero" model:"max=devices.dimensions_width_cm"`
	InspectionsCount *int     `json:"inspections_count,omitzero" model:"count"`
	HasInspections   *bool    `json:"has_inspections,omitzero" model:"exists=inspections"`
	HasDeployed      *bool    `json:"has_deployed,omitzero" model:"exists=deployed"`
}

// Colors are the main colors of a device, stored as "#rrggbb #rrggbb".
type Colors []string

func (p Colors) Value() (driver.Value, error) {
	return strings.Join(p, " "), nil
}

func (p *Colors) Scan(src any) error {
	switch src := src.(type) {
	case nil:
		*p = nil
	case string:
		*p = strings.Fields(src)
	case []byte:
		*p = strings.Fields(string(src))
	default:
		return fmt.Errorf("models: cannot scan %T into colors", src)
	}

	return nil
}

type Dimensions struct {
	HeightCm float64 `json:"height_cm"`
	WidthCm  float64 `json:"width_cm"`
}

type Device struct {
	model.Model

	ID               uuid.UUID       `json:"id" db:",uuid"`
	MakerID          int64           `json:"maker_id"`
	StoreroomID      *string         `json:"storeroom_id"`
	SerialNumber     string          `json:"serial_number"`
	Name             string          `json:"name"`
	Kind             Kind            `json:"kind"`
	Dimensions       Dimensions      `json:"dimensions" db:",embed"`
	ReplacementValue numeric.Decimal `json:"replacement_value"`
	Colors           Colors          `json:"colors"`
	PhotoPath        *string         `json:"-"`
	Partner          *string         `json:"-"`
	PurchasedOn      *date.Date      `json:"purchased_on,omitempty"`
	InService        bool            `json:"in_service"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`

	Maker           *Maker       `json:"maker,omitzero" model:"belongs_to"`
	Storeroom       *Storeroom   `json:"storeroom,omitzero" model:"belongs_to"`
	Inspections     []Inspection `json:"inspections,omitzero" model:"has_many"`
	FirstInspection *Inspection  `json:"first_inspection,omitzero" model:"has_one,of_many=oldest"`
	Loans           []Loan       `json:"-" model:"has_many"`
	CurrentLoan     *Loan        `json:"current_loan,omitzero" model:"has_one,of_many=max:due_on,scope=Running"`
	Topics          []Topic      `json:"topics,omitzero" model:"morph_to_many,name=topicable"`
}

func (Device) MorphName() string { return "device" }

// InUse keeps the devices that customers can use now.
func (Device) InUse(devices *model.Builder[Device]) *model.Builder[Device] {
	return devices.WhereEq("in_service", true).OrderBy("name")
}

// A Reading is the climate of a storeroom.
type Reading struct {
	Temperature float32 `json:"temperature"`
	Humidity    float32 `json:"humidity"`
}

type Storeroom struct {
	model.Model

	ID            string                  `json:"id" db:",ulid"`
	Name          string                  `json:"name"`
	Floor         int8                    `json:"floor"`
	SensorAddress *netip.Addr             `json:"sensor_address"`
	Calibration   []byte                  `json:"calibration"`
	Settings      db.JSON[map[string]any] `json:"settings"`
	Climate       Reading                 `json:"climate" db:",embed"`
	CreatedAt     time.Time               `json:"-"`
	UpdatedAt     time.Time               `json:"updated_at"`

	Devices []Device `json:"devices,omitzero" model:"has_many"`
}

type Finding struct {
	Area     string   `json:"area"`
	Severity int      `json:"severity"`
	Note     *string  `json:"note,omitempty"`
	Position [2]int   `json:"position"`
	Actions  []string `json:"actions"`
}

type Inspection struct {
	model.Model

	ID          int64              `json:"id"`
	DeviceID    uuid.UUID          `json:"device_id"`
	Inspector   string             `json:"inspector"`
	Grade       int                `json:"grade"`
	Findings    db.JSON[[]Finding] `json:"findings"`
	InspectedAt time.Time          `json:"inspected_at"`
	CreatedAt   time.Time          `json:"-"`
	UpdatedAt   time.Time          `json:"-"`
}

type Loan struct {
	model.Model

	ID          int64     `json:"id"`
	DeviceID    uuid.UUID `json:"device_id"`
	Borrower    string    `json:"borrower"`
	CourierCode string    `json:"courier_code"`
	StartsOn    date.Date `json:"starts_on"`
	DueOn       date.Date `json:"due_on"`
	CreatedAt   time.Time `json:"-"`
	UpdatedAt   time.Time `json:"-"`

	Device *Device `json:"device,omitzero" model:"belongs_to"`
}

// Running keeps the loans of today. The device is back after the last day.
func (Loan) Running(q *model.Builder[Loan]) *model.Builder[Loan] {
	return q.WhereTodayOrBefore("starts_on").WhereTodayOrAfter("due_on")
}
