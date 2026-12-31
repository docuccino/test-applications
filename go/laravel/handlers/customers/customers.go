package customers

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	querybuilder "github.com/spatie/laravel-query-builder-go"

	"app/accounts"
	"app/models"
	"app/policies"
	"app/queries"
	"app/responses"
)

// SaveCustomer is the whole customer, sent to store one and to replace one.
type SaveCustomer struct {
	Name          string          `json:"name"`
	Email         string          `json:"email" transform:"lowercase"`
	Phone         *string         `json:"phone"`
	Website       *string         `json:"website"`
	Plan          models.Plan     `json:"plan"`
	CreditLimit   numeric.Decimal `json:"credit_limit"`
	CustomerSince *date.Date      `json:"customer_since"`
	Address       Address         `json:"address"`
	// Notes stay as they are when they are not sent: no answer shows them, so
	// nobody can know that there are any.
	Notes validation.Sometimes[*string] `json:"notes"`
}

func (f *SaveCustomer) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.Customer]()
	if r.PathValue("customer") != "" {
		customer, err := models.Customers().FromRoute(r)
		if err != nil {
			return validation.Rules{}, err
		}
		unique = unique.Ignore(customer)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Between(2, 120)),
		rule.Field(&f.Email, rule.Bail, rule.Required, rule.Email, rule.Max(255), unique),
		rule.Field(&f.Phone, rule.Regex(`^\+[1-9][0-9]{6,14}$`)),
		rule.Field(&f.Website, rule.URL),
		rule.Field(&f.Plan, rule.Required, rule.In(models.PlanFree, models.PlanStandard, models.PlanPremium)),
		rule.Field(&f.CreditLimit, rule.DecimalBetween(0, 2), rule.Between(0, 100000)),
		rule.Field(&f.CustomerSince, rule.TodayOrBefore),
		rule.Field(&f.Address, rule.Required),
		rule.Field(&f.Notes, rule.Max(2000)),
	), nil
}

type Address struct {
	Line1      string  `json:"line1"`
	Line2      *string `json:"line2"`
	City       string  `json:"city"`
	PostalCode string  `json:"postal_code"`
	Country    string  `json:"country" transform:"uppercase"`
}

func (a *Address) Rules() validation.Rules {
	return validation.For(a,
		rule.Field(&a.Line1, rule.Required, rule.Max(120)),
		rule.Field(&a.Line2, rule.Max(120)),
		rule.Field(&a.City, rule.Required, rule.Max(80)),
		rule.Field(&a.PostalCode, rule.Required, rule.Max(12), rule.When(a.Country == "NL", rule.Regex(`^[0-9]{4} ?[A-Z]{2}$`))),
		rule.Field(&a.Country, rule.Required, rule.Size(2), rule.Alpha),
	)
}

// includes are those the caller may read. The relations also have a count and an
// "exists" each.
func includes(ctx context.Context) (offered []querybuilder.Include[models.Customer], relations []string, err error) {
	if accounts.CanRead(ctx, "tickets") {
		relations = append(relations, "tickets")
		offered = append(offered,
			querybuilder.Relationship[models.Customer]("latestTicket", "latest_ticket"),
			querybuilder.Count[models.Customer]("ticketsCount", "tickets"))
	}

	billing, err := auth.Can(ctx, policies.ManageInvoices())
	if billing && accounts.CanRead(ctx, "billing") {
		relations = append(relations, "invoices")
		offered = append(offered,
			querybuilder.Exists[models.Customer]("hasInvoices", "invoices"),
			querybuilder.Aggregate[models.Customer]("largestInvoice", "max", "invoices", "total"))
	}

	return offered, relations, err
}

// Index lists the customers. What can be included depends on what the caller may read.
func Index(r *web.Request) *web.Response {
	input, err := queries.From(r, querybuilder.From(r))
	if err != nil {
		return web.Fail(err)
	}

	offered, relations, err := includes(r)
	if err != nil {
		return web.Fail(err)
	}

	customers, err := querybuilder.For(models.Customers(), input).
		Config(querybuilder.From(r)).
		AllowedFilters(
			querybuilder.Partial[models.Customer]("name"),
			querybuilder.Exact[models.Customer]("email"),
			querybuilder.Exact[models.Customer]("plan"),
			querybuilder.Exact[models.Customer]("country", "address_country"),
		).
		AllowedSorts(
			querybuilder.FieldSort[models.Customer]("name"),
			querybuilder.FieldSort[models.Customer]("since", "customer_since"),
		).
		DefaultSorts(querybuilder.FieldSort[models.Customer]("name")).
		AllowedIncludes(offered...).
		IncludeRelations(relations...).
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(customers.WithQueryString())
}

func Show(r *web.Request) *web.Response {
	query := models.Customers()
	if accounts.CanRead(r, "tickets") {
		query = query.With("latest_ticket").WithCount("tickets")
	}
	customer, err := query.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Data(customer)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveCustomer]()
	if err != nil {
		return web.Fail(err)
	}

	customer := models.Customer{
		Name:          form.Name,
		Email:         form.Email,
		Phone:         form.Phone,
		Website:       form.Website,
		Plan:          form.Plan,
		CreditLimit:   form.CreditLimit,
		CustomerSince: form.CustomerSince,
		Address:       models.Address(form.Address),
		InternalNotes: form.Notes.Value,
	}
	if err := model.Create(r, &customer); err != nil {
		return web.Fail(responses.Taken(r, err, "email"))
	}

	link, err := urls.Route(r, "customers.show", &customer)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Data(customer).WithStatus(http.StatusCreated).WithHeader("Location", link)
}

func Update(r *web.Request) *web.Response {
	customer, err := models.Customers().FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaveCustomer]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &customer, db.Values{
		"name":           form.Name,
		"email":          form.Email,
		"phone":          form.Phone,
		"website":        form.Website,
		"plan":           form.Plan,
		"credit_limit":   form.CreditLimit,
		"customer_since": form.CustomerSince,
		"address":        models.Address(form.Address),
		"internal_notes": form.Notes,
	}); err != nil {
		return web.Fail(responses.Taken(r, err, "email"))
	}

	return responses.Data(customer)
}

// Destroy hides a customer whose questions are all answered.
func Destroy(r *web.Request) *web.Response {
	customer, err := models.Customers().FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	open := false
	if err := db.Transaction(r, func(ctx context.Context) error {
		if _, err := models.Customers().LockForUpdate().Find(ctx, customer.ID); err != nil {
			return err
		}
		if open, err = model.Related[models.Ticket](&customer, "tickets").WhereGroup(models.Unfinished).Exists(ctx); err != nil || open {
			return err
		}

		return model.Update(ctx, &customer, db.Values{"deleted_at": date.Now(ctx)})
	}); err != nil {
		return web.Fail(err)
	}
	if open {
		// Not how many: the token may be for customers only.
		return web.Abortf(http.StatusConflict, "The customer still has open tickets.")
	}

	return web.NoContent()
}
