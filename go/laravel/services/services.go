package services

import (
	"context"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/billing"
	"app/delivery"
)

type Services struct {
	Billing  *billing.Client
	Delivery *delivery.Sender

	// IntegrationKey is for the mail server and the payment terminals.
	IntegrationKey string
	// PaymentsSecret is what the payment provider signs its events with.
	PaymentsSecret string
	// PartnerKeys has the key of each partner, by the name in its domain.
	PartnerKeys map[string]string
	// ScreenKey lets in the screens at the service desks.
	ScreenKey string

	CarrierURL string
	// ReportDelay is how long the reporting service takes to answer.
	ReportDelay time.Duration
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Billing:        billing.NewClient(billing.NewSandbox()),
		Delivery:       delivery.NewSender(env.String("WEBHOOK_USER_AGENT", "Helpdesk/1.0")),
		IntegrationKey: env.String("INTEGRATION_KEY"),
		PaymentsSecret: env.String("PAYMENTS_SECRET"),
		PartnerKeys:    pairs(env.String("PARTNER_KEYS")),
		ScreenKey:      env.String("SCREEN_KEY"),
		CarrierURL:     env.String("CARRIER_URL", "https://status.example.com/v1"),
		ReportDelay:    env.Value("REPORT_DELAY", 0, time.ParseDuration),
	}
}

// pairs reads "one:key,two:key".
func pairs(text string) map[string]string {
	keys := map[string]string{}
	for pair := range strings.SplitSeq(text, ",") {
		if name, key, found := strings.Cut(strings.TrimSpace(pair), ":"); found {
			keys[name] = key
		}
	}

	return keys
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
