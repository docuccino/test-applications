package inbound

import (
	"net/http"
	"net/netip"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/ticketing"
)

type InboundEmail struct {
	MessageID  string     `json:"message_id"`
	From       string     `json:"from" transform:"lowercase"`
	Subject    string     `json:"subject"`
	Text       string     `json:"text"`
	ReceivedAt time.Time  `json:"received_at"`
	SenderIP   netip.Addr `json:"sender_ip"`
	SpamScore  *float64   `json:"spam_score"`
}

func (f *InboundEmail) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MessageID, rule.Required, rule.UUID),
		rule.Field(&f.From, rule.Required, rule.Email),
		rule.Field(&f.Subject, rule.Required, rule.Max(150)),
		rule.Field(&f.Text, rule.Required),
		rule.Field(&f.ReceivedAt, rule.Required),
		rule.Field(&f.SenderIP, rule.Required),
		rule.Field(&f.SpamScore, rule.Between(0, 10)),
	)
}

// Store turns an email into a ticket, and the same one again into nothing new. Spam is thrown away without a word.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[InboundEmail]()
	if err != nil {
		return web.Fail(err)
	}
	if form.SpamScore != nil && *form.SpamScore > 5 {
		return web.NoContent()
	}

	customer, err := models.Customers().WhereEq("email", form.From).First(r)
	if db.IsNotFound(err) {
		return web.Abortf(http.StatusUnprocessableEntity, "Nobody here goes by %s.", form.From)
	}
	if err != nil {
		return web.Fail(err)
	}

	ticket := models.Ticket{
		CustomerID: customer.ID,
		Subject:    form.Subject,
		Body:       form.Text,
		Priority:   models.PriorityNormal,
		Channel:    models.ChannelEmail,
	}
	if err := ticketing.OpenFromMail(r, &ticket, form.MessageID); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"reference": ticket.Reference}).WithStatus(http.StatusAccepted)
}
