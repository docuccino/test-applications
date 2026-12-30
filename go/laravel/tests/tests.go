package tests

import (
	"encoding/base64"
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

// key is 32 bytes, as Laravel wants. It protects nothing: tests keep no secrets.
var key = "base64:" + base64.StdEncoding.EncodeToString([]byte("not a secret, only for the tests"))

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_NAME":             "Helpdesk",
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"APP_KEY":              key,
			"ANTHROPIC_API_KEY":    "test",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"GOOGLE_CLIENT_ID":     "test",
			"GOOGLE_CLIENT_SECRET": "test",
			"INTEGRATION_KEY":      "integration-key",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"PARTNER_KEYS":         "riverside:riverside-key,hillside:hillside-key",
			"PAYMENTS_SECRET":      "payments-secret",
			"QUEUE_CONNECTION":     "sync",
			"SCREEN_KEY":           "desk-7",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SLACK_SIGNING_SECRET": "slack-secret",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
