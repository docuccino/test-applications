package inspections

import (
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type inspection struct {
	Inspector   string    `json:"inspector"`
	InspectedAt string    `json:"inspected_at"`
	NextOn      string    `json:"next_on"`
	SignedAt    *string   `json:"signed_at"`
	Grade       int       `json:"grade"`
	Findings    []finding `json:"findings"`
	Climate     *climate  `json:"climate"`
}

type finding struct {
	Area     string   `json:"area"`
	Severity int      `json:"severity"`
	Note     *string  `json:"note"`
	Position []int    `json:"position"`
	Actions  []string `json:"actions"`
	Repair   *repair  `json:"repair"`
}

type repair struct {
	Repairer string `json:"repairer"`
	Hours    int    `json:"hours"`
	MaxHours int    `json:"max_hours"`
}

type climate struct {
	Low  float64 `json:"low"`
	High float64 `json:"high"`
}

func (f *inspection) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Inspector, rule.Bail, rule.Required, rule.DoesntStartWith("temp-"), rule.Max(80)),
		rule.Field(&f.InspectedAt, rule.Required, rule.DateFormat(time.RFC3339, "2006-01-02 15:04")),
		rule.Field(&f.NextOn, rule.Date, rule.AfterToday),
		rule.Field(&f.SignedAt, rule.DateTime),
		rule.Field(&f.Grade, rule.Required, rule.Between(1, 5)),
		rule.Field(&f.Findings,
			rule.When(f.Grade >= 4, rule.Required.Message("A grade of 4 or 5 needs at least one finding.")),
			rule.Max(10),
		),
	)
}

func (f *finding) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Area, rule.Required, rule.In("case", "screen", "power")),
		rule.Field(&f.Severity, rule.Required, rule.Between(1, 3)),
		rule.Field(&f.Note, rule.When(f.Severity == 3, rule.Required, rule.Min(10))),
		rule.Field(&f.Position, rule.Size(2), rule.Each(rule.Min(0))),
		rule.Field(&f.Actions,
			rule.DoesntContain("discard"),
			rule.When(f.Severity == 3, rule.Contains("photograph")),
			rule.Each(rule.In("photograph", "clean", "isolate"), rule.Distinct),
		),
		rule.Field(&f.Repair, rule.When(f.Severity == 1, rule.Prohibited)),
	)
}

func (f *repair) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Repairer, rule.Required),
		rule.Field(&f.Hours, rule.Required, rule.LT(&f.MaxHours)),
		rule.Field(&f.MaxHours, rule.Required),
	)
}

func (c *climate) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.Low, rule.Required),
		rule.Field(&c.High, rule.Required, rule.GT(&c.Low)),
	)
}

// Store keeps the report of an inspection.
func Store(r *web.Request) *web.Response {
	device, err := model.FromRoute[models.Device](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[inspection]()
	if err != nil {
		return web.Fail(err)
	}

	at, err := time.Parse(time.RFC3339, form.InspectedAt)
	if err != nil {
		if at, err = time.Parse("2006-01-02 15:04", form.InspectedAt); err != nil {
			return web.Fail(err)
		}
	}
	findings := make([]models.Finding, len(form.Findings))
	for i, f := range form.Findings {
		findings[i] = models.Finding{Area: f.Area, Severity: f.Severity, Note: f.Note, Actions: f.Actions}
		copy(findings[i].Position[:], f.Position)
	}

	filed := models.Inspection{
		Inspector:   form.Inspector,
		Grade:       form.Grade,
		Findings:    db.NewJSON(findings),
		InspectedAt: at,
	}
	if err := model.CreateRelated(r, &device, &filed, "inspections"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(filed).WithStatus(http.StatusCreated)
}
