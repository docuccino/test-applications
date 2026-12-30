// Package delivery tells other applications what happened here.
package delivery

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/signature"
)

type Sender struct {
	agent string
}

func NewSender(agent string) *Sender {
	return &Sender{agent: agent}
}

// A Receipt is how the other application answered.
type Receipt struct {
	WebhookID int64               `json:"webhook_id"`
	Event     models.WebhookEvent `json:"event"`
	Status    int                 `json:"status"`
	Delivered bool                `json:"delivered"`
}

// Send posts an event to the webhook's address, signed with its secret. It
// follows no redirects, which could lead somewhere that was never checked.
func (s *Sender) Send(ctx context.Context, webhook *models.Webhook, event models.WebhookEvent) (*Receipt, error) {
	now := date.Now(ctx)
	body, err := json.Marshal(map[string]any{"event": event, "sent_at": now})
	if err != nil {
		return nil, err
	}

	client := httpclient.Transport(limited{transport}).
		Timeout(10 * time.Second).
		CheckRedirect(func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }).
		UserAgent(s.agent)
	if webhook.Headers != nil {
		client = client.Headers(webhook.Headers.V)
	}
	res, err := client.
		Header("X-Webhook-Signature", signature.Sign(webhook.Secret, now, body)).
		Body(body, "application/json").
		Post(ctx, webhook.URL)
	if err != nil {
		return nil, &web.Error{
			Status:  http.StatusBadGateway,
			Message: "The address of the webhook did not answer. Check it, or try again later.",
			Err:     fmt.Errorf("sending %s to webhook %d: %w", event, webhook.ID, err),
		}
	}

	receipt := &Receipt{WebhookID: webhook.ID, Event: event, Status: res.Status, Delivered: res.Successful()}
	if !receipt.Delivered {
		return receipt, nil
	}
	if err := model.Update(ctx, webhook, db.Values{"last_delivered_at": date.Now(ctx)}); err != nil {
		return nil, err
	}

	return receipt, nil
}
