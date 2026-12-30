package webhooks

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/delivery"
	"app/models"
)

// Handler manages the webhooks of the signed-in user.
type Handler struct {
	limit int
	send  func(r *web.Request) *delivery.Sender
}

func New(limit int, send func(r *web.Request) *delivery.Sender) *Handler {
	return &Handler{limit: limit, send: send}
}

type SaveWebhook struct {
	URL     string                `json:"url"`
	Secret  string                `json:"secret"`
	Events  []models.WebhookEvent `json:"events"`
	Headers map[string]string     `json:"headers"`
	Active  *bool                 `json:"active"`
}

func (f *SaveWebhook) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.URL, rule.Required, rule.URLSchemes("https"), rule.Max(255), rule.Func(delivery.PublicURL)),
		rule.Field(&f.Secret, rule.Required, rule.Between(16, 64)),
		rule.Field(&f.Events, rule.Required, rule.Each(rule.Distinct, rule.In(models.WebhookEvents...))),
		rule.Field(&f.Headers, rule.Max(5), rule.Func(ownHeaders), rule.Each(rule.Max(200))),
	)
}

var ownHeader = regexp.MustCompile(`^X-[A-Za-z0-9-]+$`)

// ownHeaders keeps people from setting headers that mean something to HTTP or to us.
func ownHeaders(_ context.Context, field validation.Field) error {
	headers, _ := field.Value.(map[string]string)
	for name := range headers {
		if !ownHeader.MatchString(name) || strings.HasPrefix(strings.ToLower(name), "x-webhook-") {
			return field.Fail("The :attribute may only have names of your own that start with X-.")
		}
	}

	return nil
}

func (h *Handler) Index(r *web.Request) *web.Response {
	webhooks, err := model.Query[models.Webhook]().WhereEq("user_id", models.CurrentUser(r).ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(webhooks)
}

func (h *Handler) Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveWebhook]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	webhook := models.Webhook{UserID: user.ID}
	fill(&webhook, form)
	err = db.Transaction(r, func(ctx context.Context) error {
		// The lock makes a second request wait, which would count the same otherwise.
		if _, err := model.Query[models.User]().LockForUpdate().Find(ctx, user.ID); err != nil {
			return err
		}
		count, err := model.Query[models.Webhook]().WhereEq("user_id", user.ID).Count(ctx)
		if err != nil {
			return err
		}
		if count >= h.limit {
			return web.Errorf(http.StatusUnprocessableEntity, "You can have at most %d webhooks.", h.limit)
		}

		return model.Create(ctx, &webhook)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(webhook)
}

func (h *Handler) Update(r *web.Request) *web.Response {
	webhook, err := h.find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaveWebhook]()
	if err != nil {
		return web.Fail(err)
	}

	fill(&webhook, form)
	if err := model.Save(r, &webhook); err != nil {
		return web.Fail(err)
	}

	return web.JSON(webhook)
}

func (h *Handler) Destroy(r *web.Request) *web.Response {
	webhook, err := h.find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &webhook); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Test sends an event to a webhook, to see whether it arrives.
func (h *Handler) Test(r *web.Request) *web.Response {
	webhook, err := h.find(r)
	if err != nil {
		return web.Fail(err)
	}

	receipt, err := h.send(r).Send(r, &webhook, webhook.Events.V[0])
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(receipt)
}

func (h *Handler) find(r *web.Request) (models.Webhook, error) {
	return model.Query[models.Webhook]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r)
}

func fill(webhook *models.Webhook, form SaveWebhook) {
	webhook.URL = form.URL
	webhook.Secret = form.Secret
	webhook.Events = db.NewJSON(form.Events)
	webhook.Active = form.Active == nil || *form.Active
	webhook.Headers = nil
	if len(form.Headers) > 0 {
		webhook.Headers = new(db.NewJSON(form.Headers))
	}
}
