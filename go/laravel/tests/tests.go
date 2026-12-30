// Package tests boots the application for a test.
package tests

import (
	"encoding/base64"
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

// Env is what the application reads in a test. Laravel fills what is missing
// here from your .env, so everything of .env.example has to be here. Otherwise
// the answers would be others on your machine than on mine.
var Env = map[string]string{
	"APP_NAME":  "Helpdesk",
	"APP_ENV":   "testing",
	"APP_DEBUG": "true",
	"APP_URL":   "http://localhost",
	// It protects nothing: tests keep no secrets.
	"APP_KEY": "base64:" + base64.StdEncoding.EncodeToString([]byte("not a secret, only for the tests")),

	"BCRYPT_ROUNDS":        "4",
	"BROADCAST_CONNECTION": "discard",
	"CACHE_STORE":          "memory",
	"DATABASE_URL":         "sqlite::memory:",
	"FEATURE_STORE":        "memory",
	"FILESYSTEM_DISK":      "local",
	"LOG_CHANNEL":          "",
	"LOG_LEVEL":            "",
	"MAIL_FROM_ADDRESS":    "desk@example.com",
	"MAIL_FROM_NAME":       "Helpdesk",
	"MAIL_MAILER":          "log",
	"OTEL_SDK_DISABLED":    "true",
	"QUEUE_CONNECTION":     "sync",
	"SEARCH_ENGINE":        "database",
	"SESSION_DRIVER":       "memory",
	"SMS_SENDER":           "log",
	"WORKFLOW_STORE":       "memory",

	"ANTHROPIC_API_KEY":    "test",
	"CARRIER_URL":          "https://status.example.com/v1",
	"GOOGLE_CLIENT_ID":     "test",
	"GOOGLE_CLIENT_SECRET": "test",
	"INTEGRATION_KEY":      "integration-key",
	"PARTNER_KEYS":         "riverside:riverside-key,hillside:hillside-key",
	"PAYMENTS_SECRET":      "payments-secret",
	"SCREEN_KEY":           "desk-7",
	"SLACK_SIGNING_SECRET": "slack-secret",
	"WEBHOOK_USER_AGENT":   "Helpdesk/1.0",
}

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{laraveltest.Env(Env), laraveltest.RefreshDatabase}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
