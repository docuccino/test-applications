package evidence_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

func status(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	r.on("GET", "/api/version").ok("version", client, 200, "/api/version", nil)
	r.on("GET", "/api/ping").ok("ping", client, 200, "/api/ping", nil)
	r.on("GET", "/api/status").ok("status", client, 200, "/api/status", nil)
	component := r.on("GET", "/api/status/{component}")
	component.ok("database", client, 200, "/api/status/database", nil)
	component.ok("storage, as text", client, 200, "/api/status/storage", nil)
	component.ok("queue", client, 200, "/api/status/queue", nil)
	component.send("unknown component", client, 404, "/api/status/mail", nil)
}

func tokens(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	user := client.Create(factories.User, func(user *models.User) { user.Email = "sam@example.com" })
	client.Create(factories.User, func(user *models.User) {
		user.Email = "gone@example.com"
		user.SuspendedAt = new(client.Now())
	})
	in := client.ActingAs(&user)

	store := r.on("POST", "/api/tokens")
	least := object{"email": "sam@example.com", "password": "password", "device": "phone"}
	store.ok("least", client, 201, "/api/tokens", least)
	store.send("scopes and expiry", client, 201, "/api/tokens", object{
		"email": "SAM@example.com", "password": "password", "device": "laptop",
		"scopes": []string{"tickets:read", "tickets:write"}, "expires_in_days": 30,
	})
	store.send("wrong password", client, 422, "/api/tokens", object{"email": "sam@example.com", "password": "nope", "device": "phone"})
	store.send("suspended", client, 403, "/api/tokens", object{"email": "gone@example.com", "password": "password", "device": "phone"})
	store.send("bad scopes and expiry", client, 422, "/api/tokens", object{
		"email": "sam", "password": "password", "device": "phone", "scopes": []string{"everything", "everything"}, "expires_in_days": 0,
	})
	store.send("empty body", client, 422, "/api/tokens", object{})
	store.send("no body", client, 422, "/api/tokens", nil)
	store.send("wrong types", client, 422, "/api/tokens", object{"email": 5, "password": []int{1}, "device": object{}, "expires_in_days": "soon"})

	r.on("GET", "/api/tokens").ok("list", in, 200, "/api/tokens", nil)

	destroy := r.on("DELETE", "/api/tokens/{token}")
	destroy.send("missing", in, 404, "/api/tokens/99", nil)
	destroy.send("not a number", in, 404, "/api/tokens/abc", nil)
	destroy.ok("revoked", in, 204, "/api/tokens/1", nil)
}

func profile(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	team := client.Create(factories.Team)
	user := client.Create(factories.User.AttachTo("teams", team.ID))
	other := client.Create(factories.User)
	suspended := client.Create(factories.User, func(user *models.User) { user.SuspendedAt = new(client.Now()) })
	token, err := auth.CreateToken(client.Context(), &user, "phone")
	must(t, err)
	in, acting := client.WithToken(token.PlainText()), client.ActingAs(&user)

	show := r.on("GET", "/api/profile")
	show.guards(acting, "/api/profile", nil)
	show.ok("mine", in, 200, "/api/profile", nil)
	show.send("suspended", client.ActingAs(&suspended), 403, "/api/profile", nil)
	show.send("unknown token", client.WithToken("nonsense"), 401, "/api/profile", nil)

	patch := r.on("PATCH", "/api/profile")
	patch.guards(acting, "/api/profile", object{})
	patch.ok("nothing", in, 200, "/api/profile", object{})
	patch.send("name and preferences", in, 200, "/api/profile", object{
		"name": "Robin", "timezone": "Europe/Amsterdam",
		"preferences": object{"theme": "dark", "notifications": true, "shortcuts": []string{"g i"}},
	})
	patch.send("preferences without shortcuts", in, 200, "/api/profile", object{"preferences": object{"theme": "dark"}})
	patch.send("null preferences", in, 200, "/api/profile", object{"preferences": nil})
	patch.send("null name", in, 422, "/api/profile", object{"name": nil})
	patch.send("taken email, bad timezone", in, 422, "/api/profile", object{"email": other.Email, "timezone": "Mars/Base"})
	put := r.on("PUT", "/api/profile")
	put.guards(acting, "/api/profile", object{})
	put.ok("own email again", in, 200, "/api/profile", object{"email": user.Email})
	patch.send("another email without the password", in, 422, "/api/profile", object{"email": "robin@example.com"})
	patch.send("another email", in, 200, "/api/profile", object{"email": "robin@example.com", "current_password": "password"})

	client.TravelTo(opening.Add(time.Minute))
	password := r.on("PUT", "/api/profile/password")
	password.guards(acting, "/api/profile/password", object{})
	password.send("wrong and weak", in, 422, "/api/profile/password", object{"current_password": "nope", "password": "short", "password_confirmation": "other"})
	password.ok("changed", in, 204, "/api/profile/password", object{
		"current_password": "password", "password": "a-longer-secret-1", "password_confirmation": "a-longer-secret-1",
	})

	// The new password ended the token.
	in = acting
	avatar := r.on("POST", "/api/profile/avatar")
	avatar.upload("guest", client, 401, "/api/profile/avatar", nil, webtest.FakeImage("avatar", "me.png", 40, 40))
	avatar.upload("image", in, 201, "/api/profile/avatar", nil, webtest.FakeImage("avatar", "me.png", 40, 40))
	avatar.upload("not an image", in, 422, "/api/profile/avatar", nil, webtest.FakeFile("avatar", "me.txt", 3))
	avatar.upload("nothing", in, 422, "/api/profile/avatar", nil)
	avatar.upload("wrong scope", in.WithScopes("other"), 403, "/api/profile/avatar", nil, webtest.FakeImage("avatar", "me.png", 40, 40))
	avatar.send("sent as JSON", in, 422, "/api/profile/avatar", object{"avatar": "me.png"})
	changed := client.Find[models.User](user.ID)
	password.send("a zero byte", client.ActingAs(&changed), 422, "/api/profile/password", object{
		"current_password": "a-longer-secret-1", "password": "a-longer-\x00secret-2", "password_confirmation": "a-longer-\x00secret-2",
	})
}

func articles(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	author := client.Create(factories.User)
	other := client.Create(factories.User)
	category := client.Create(factories.Category)
	tag := client.Create(factories.Tag)
	in, stranger := client.ActingAs(&author), client.ActingAs(&other)

	written := factories.Article.For(category).For(author)
	client.Create(written.State(factories.Published).AttachTo("tags", tag.ID), func(a *models.Article) {
		a.Slug, a.Title, a.HelpfulVotes, a.OtherVotes = "reset-a-password", "Reset a password", 3, 1
	})
	client.Create(written.State(factories.Published))
	client.Create(written, func(a *models.Article) { a.Slug = "draft" })
	client.Create(written, func(a *models.Article) { a.Slug, a.Status = "old", models.ArticleArchived })

	index := r.on("GET", "/api/articles")
	index.ok("list", client, 200, "/api/articles", nil)
	index.send("filtered and sorted", client, 200, "/api/articles?filter[title]=pass&filter[votes]=2&sort=-votes,title", nil)
	index.send("by tag, one a page", client, 200, "/api/articles?filter[tag]="+tag.Name+"&page=1", nil)
	index.send("empty page", client, 200, "/api/articles?page=9", nil)
	index.send("page that is no number", client, 200, "/api/articles?page=abc", nil)
	index.send("unknown sort", client, 400, "/api/articles?sort=author", nil)
	index.send("unknown filter", client, 400, "/api/articles?filter[author]=1", nil)
	index.send("include that is not offered", client, 400, "/api/articles?include=user", nil)
	index.send("operator filter given text", client, 200, "/api/articles?filter[votes]=many", nil)

	show := r.on("GET", "/api/articles/{article}")
	show.ok("published", client, 200, "/api/articles/reset-a-password", nil)
	show.send("draft, guest", client, 404, "/api/articles/draft", nil)
	show.send("draft, signed in", in, 200, "/api/articles/draft", nil)
	show.send("missing", client, 404, "/api/articles/nothing", nil)

	vote := r.on("POST", "/api/articles/{article}/votes")
	vote.ok("helpful", client, 200, "/api/articles/reset-a-password/votes", object{"helpful": true})
	vote.send("empty body counts as no", client, 200, "/api/articles/reset-a-password/votes", object{})
	vote.send("not a boolean", client, 422, "/api/articles/reset-a-password/votes", object{"helpful": "perhaps"})
	vote.send("draft", client, 404, "/api/articles/draft/votes", object{"helpful": true})

	least := object{"title": "Change your address", "category_id": category.ID, "body": "Open your profile and pick another."}
	store := r.on("POST", "/api/articles")
	store.ok("least", in, 201, "/api/articles", least)
	store.send("everything", in, 201, "/api/articles", object{
		"title": "Cancel an order", "slug": "cancel", "category_id": category.ID, "excerpt": "Before it ships.",
		"body": "Open the order and choose Cancel.", "tag_ids": []int64{tag.ID},
	})
	store.send("taken slug", in, 422, "/api/articles", least)
	store.send("bad", in, 422, "/api/articles", object{
		"title": "Hey", "slug": "Not A Slug", "category_id": 99, "body": "short", "tag_ids": []int64{tag.ID, tag.ID, 99},
	})
	store.send("a title without a letter", in, 422, "/api/articles", object{"title": "?!?!?!", "category_id": category.ID, "body": "Open the order and choose Cancel."})

	update := r.on("PUT", "/api/articles/{article}")
	update.ok("changed", in, 200, "/api/articles/cancel", object{"title": "Cancel your order", "slug": "cancel", "category_id": category.ID, "body": "Open the order and choose Cancel."})
	update.send("somebody else's", stranger, 403, "/api/articles/cancel", least)
	update.send("bad", in, 422, "/api/articles/cancel", object{})
	update.send("missing", in, 404, "/api/articles/nothing", least)
	r.on("PATCH", "/api/articles/{article}").ok("the whole form again", in, 200, "/api/articles/cancel", object{
		"title": "Cancel your order", "slug": "cancel", "category_id": category.ID, "body": "Open the order and choose Cancel.", "tag_ids": []int64{tag.ID},
	})

	publish := r.on("POST", "/api/articles/{article}/publication")
	publish.ok("published", in, 200, "/api/articles/cancel/publication", nil)
	publish.send("already", in, 409, "/api/articles/cancel/publication", nil)
	publish.send("archived", in, 410, "/api/articles/old/publication", nil)
	publish.send("somebody else's", stranger, 403, "/api/articles/draft/publication", nil)
	withdraw := r.on("DELETE", "/api/articles/{article}/publication")
	withdraw.ok("withdrawn", in, 204, "/api/articles/cancel/publication", nil)
	withdraw.send("missing", in, 404, "/api/articles/nothing/publication", nil)

	cover := r.on("POST", "/api/articles/{article}/cover")
	image := webtest.FakeImage("image", "cover.png", 80, 40)
	cover.upload("guest", client, 401, "/api/articles/cancel/cover", url.Values{"alt": {"An order"}}, image)
	cover.upload("wrong scope", in.WithScopes("other"), 403, "/api/articles/cancel/cover", url.Values{"alt": {"An order"}}, image)
	uploaded := cover.upload("image", in, 201, "/api/articles/cancel/cover", url.Values{"alt": {"An order"}}, image)
	cover.upload("somebody else's", stranger, 403, "/api/articles/cancel/cover", url.Values{"alt": {"An order"}}, image)
	cover.upload("missing article", in, 404, "/api/articles/nothing/cover", url.Values{"alt": {"An order"}}, image)
	cover.upload("no image", in, 422, "/api/articles/cancel/cover", nil)
	cover.upload("customer", asBuyer(client), 403, "/api/articles/cancel/cover", nil, image)
	show.send("with its cover", in, 200, "/api/articles/cancel", nil)

	picture, err := model.Find[models.Attachment](client.Context(), uuid.MustParse(idOf[string](uploaded)))
	must(t, err)
	r.on("GET", "/api/attachments/{attachment}").given("file: "+aged(t, client, "local", picture.Path)).send("cover of an article", in, 200, "/api/attachments/"+idOf[string](uploaded), nil)

	see := r.on("GET", "/api/articles/{article}/cover")
	see.send("of a draft, guest", client, 404, "/api/articles/cancel/cover", nil)
	see.send("of a draft, signed in", in, 200, "/api/articles/cancel/cover", nil)
	see.send("no cover", client, 404, "/api/articles/reset-a-password/cover", nil)
	see.send("missing article", client, 404, "/api/articles/nothing/cover", nil)

	destroy := r.on("DELETE", "/api/articles/{article}")
	destroy.send("somebody else's", stranger, 403, "/api/articles/cancel", nil)
	destroy.ok("deleted", in, 204, "/api/articles/cancel", nil)
	destroy.send("missing", in, 404, "/api/articles/cancel", nil)

	cover.upload("of a published article", in, 201, "/api/articles/reset-a-password/cover", url.Values{"alt": {"A key"}}, image)
	key, err := model.Query[models.Attachment]().WhereEq("name", "A key").First(client.Context())
	must(t, err)
	see.given("file: "+aged(t, client, "local", key.Path)).ok("of a published article", client, 200, "/api/articles/reset-a-password/cover", nil)
	r.on("DELETE", "/api/attachments/{attachment}").send("cover of an article, only for tickets:write", in.WithScopes("tickets:write"), 403, "/api/attachments/"+key.ID.String(), nil)
	index.send("a query that is not UTF-8", client, 400, "/api/articles?sort=%ff", nil)

	index.send("fields of something else", client, 400, "/api/articles?fields[authors]=email", nil)
	index.send("a name that does not end", client, 400, "/api/articles?filter[title=pass", nil)
}

func categories(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	boss, agent := client.Create(factories.User, asAdmin), client.Create(factories.User)
	in := client.ActingAs(&boss)
	category := client.Create(factories.Category, func(c *models.Category) { c.Name = "Orders" })
	client.Create(factories.Category, func(c *models.Category) { c.ParentID = &category.ID })
	for range 3 {
		client.Create(factories.Article.For(category).State(factories.Published))
	}

	r.on("GET", "/api/categories").ok("tree", client, 200, "/api/categories", nil)

	inside := r.on("GET", "/api/categories/{category}/articles")
	inside.ok("list", client, 200, "/api/categories/1/articles", nil)
	inside.send("bad cursor", client, 200, "/api/categories/1/articles?cursor=nonsense", nil)
	inside.send("missing", client, 404, "/api/categories/99/articles", nil)
	inside.send("not a number", client, 404, "/api/categories/orders/articles", nil)

	store := r.on("POST", "/api/categories")
	store.ok("least", in, 201, "/api/categories", object{"name": "Delivery"})
	store.send("below another", in, 201, "/api/categories", object{"name": "Returns", "parent_id": category.ID, "position": 3})
	store.send("no administrator", client.ActingAs(&agent), 403, "/api/categories", object{"name": "Mine"})
	store.send("bad", in, 422, "/api/categories", object{"name": "Orders", "parent_id": 2, "position": 1000})

	update := r.on("PUT", "/api/categories/{category}")
	update.ok("renamed", in, 200, "/api/categories/1", object{"name": "Your orders", "position": 1})
	update.send("no administrator", client.ActingAs(&agent), 403, "/api/categories/1", object{"name": "Mine"})
	update.send("missing", in, 404, "/api/categories/99", object{"name": "Mine"})
	update.send("taken", in, 422, "/api/categories/1", object{"name": "Delivery"})
	r.on("PATCH", "/api/categories/{category}").ok("renamed", in, 200, "/api/categories/1", object{"name": "Orders"})

	destroy := r.on("DELETE", "/api/categories/{category}")
	destroy.send("still in use", in, 409, "/api/categories/1", nil)
	destroy.send("no administrator", client.ActingAs(&agent), 403, "/api/categories/1", nil)
	destroy.ok("deleted", in, 204, "/api/categories/3", nil)
	destroy.send("missing", in, 404, "/api/categories/3", nil)
	above := client.Create(factories.Category, func(c *models.Category) { c.Name = "Repairs" })
	client.Create(factories.Category, func(c *models.Category) { c.ParentID = &above.ID })
	destroy.send("others below it", in, 409, fmt.Sprintf("/api/categories/%d", above.ID), nil)
}

func tickets(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	agent, other := client.Create(factories.User), client.Create(factories.User)
	boss := client.Create(factories.User, asSupervisor)
	suspended := client.Create(factories.User, func(user *models.User) { user.SuspendedAt = new(client.Now()) })
	in, stranger, supervisor := client.ActingAs(&agent), client.ActingAs(&other), client.ActingAs(&boss)
	customer := client.Create(factories.Customer, func(c *models.Customer) { c.Email, c.Plan = "kim@example.com", models.PlanPremium })
	team := client.Create(factories.Team)
	full := client.Create(factories.Team, func(team *models.Team) { team.Settings = db.NewJSON(models.TeamSettings{MaxOpen: 1}) })
	tag := client.Create(factories.Tag)

	mine := func(ticket *models.Ticket) {
		ticket.CustomerID, ticket.TeamID, ticket.AssigneeID = customer.ID, &team.ID, &agent.ID
	}
	asked := client.Create(factories.Ticket.AttachTo("tags", tag.ID), mine, func(ticket *models.Ticket) {
		ticket.Reference, ticket.Subject, ticket.Priority = "HD-000001", "Where is my order?", models.PriorityUrgent
		ticket.DueOn = new(date.Of(client.Now()).AddDays(-1))
	})
	client.CreateMany(2, factories.Comment.For(asked).For(agent))
	client.Create(factories.Ticket, func(ticket *models.Ticket) { ticket.TeamID = &full.ID })
	client.Create(factories.Ticket, func(ticket *models.Ticket) { ticket.DeletedAt = new(client.Now()) })
	done := client.Create(factories.Ticket, mine, func(ticket *models.Ticket) { ticket.Status = models.TicketClosed })

	index := r.on("GET", "/api/tickets")
	index.ok("list", in, 200, "/api/tickets", nil)
	index.send("reading scope is enough", in.WithScopes("tickets:read"), 200, "/api/tickets", nil)
	index.send("exact filters", in, 200, "/api/tickets?filter[status]=open,pending&filter[channel]=any", nil)
	index.send("operator, relation and callback filters", in, 200, "/api/tickets?filter[priority]=>2&filter[plan]=premium&filter[overdue]=true", nil)
	index.send("search group", in, 200, "/api/tickets?filter[search]=HD-0", nil)
	index.send("with deleted", in, 200, "/api/tickets?filter[trashed]=with", nil)
	index.send("only deleted", in, 200, "/api/tickets?filter[trashed]=only", nil)
	index.send("includes", in, 200, "/api/tickets?include=customer,assignee,tags,commentsCount&sort=created", nil)
	index.send("all includes, by activity", in, 200, "/api/tickets?include=customer,assignee,tags,commentsCount,latestComments&sort=-activity", nil)
	index.send("status that doesn't exist", in, 200, "/api/tickets?filter[status]=lost", nil)
	index.send("number filter given text", in, 200, "/api/tickets?filter[assignee]=me", nil)
	index.send("unknown filter", in, 400, "/api/tickets?filter[customer]=1", nil)
	index.send("unknown include", in, 400, "/api/tickets?include=team", nil)
	index.send("plan of the customer, only for tickets:read", in.WithScopes("tickets:read"), 400, "/api/tickets?filter[plan]=premium", nil)

	show := r.on("GET", "/api/tickets/{ticket}")
	show.ok("whole", in, 200, "/api/tickets/1", nil)
	show.send("bare", in, 200, "/api/tickets/2", nil)
	show.send("deleted", in, 404, "/api/tickets/3", nil)
	show.send("missing", in, 404, "/api/tickets/99", nil)
	show.send("not a number", in, 404, "/api/tickets/abc", nil)

	reference := r.on("GET", "/api/references/{reference}")
	reference.ok("redirect", in, 303, "/api/references/HD-000001", nil)
	reference.send("missing", in, 404, "/api/references/HD-000000", nil)
	reference.send("not a reference", in, 404, "/api/references/1", nil)

	store := r.on("POST", "/api/tickets")
	least := object{"customer_id": customer.ID, "subject": "It broke", "body": "Again.", "priority": 2, "channel": "web"}
	store.ok("least", in, 201, "/api/tickets", least)
	store.send("everything", in, 201, "/api/tickets", object{
		"customer_id": customer.ID, "team_id": team.ID, "subject": "Call me back", "body": "Please.", "priority": 4, "channel": "phone",
		"due_on": "2026-12-24", "tag_ids": []int64{tag.ID}, "contact": object{"name": "Kim", "phone": "+44 20 7946 0123", "email": nil},
	})
	store.send("phone without contact", in, 422, "/api/tickets", object{"customer_id": customer.ID, "subject": "Call me", "body": "Now.", "priority": 2, "channel": "phone"})
	store.send("bad", in, 422, "/api/tickets", object{
		"customer_id": "00000000-0000-0000-0000-000000000001", "team_id": 99, "subject": "Hi", "body": "", "priority": 9, "channel": "fax",
		"due_on": "2020-01-01", "tag_ids": []int64{99}, "contact": object{"name": "", "phone": "x", "email": "y"},
	})
	store.send("unreadable values", in, 422, "/api/tickets", object{"customer_id": "abc", "due_on": "tomorrow", "priority": "high", "channel": 1})
	store.send("one tag twice", in, 422, "/api/tickets", with(least, object{"tag_ids": []int64{tag.ID, tag.ID}}))
	store.send("full queue", in, 429, "/api/tickets", object{"customer_id": customer.ID, "team_id": full.ID, "subject": "One more", "body": "Please.", "priority": 1, "channel": "web"})

	patch := r.on("PATCH", "/api/tickets/{ticket}")
	patch.ok("nothing", in, 200, "/api/tickets/1", object{})
	patch.send("subject and no team", in, 200, "/api/tickets/1", object{"subject": "Where is my parcel?", "team_id": nil, "due_on": "2026-12-05"})
	patch.send("bad", in, 422, "/api/tickets/1", object{"subject": nil, "priority": 0, "team_id": 99})
	patch.send("somebody else's", stranger, 403, "/api/tickets/1", object{})
	patch.send("finished", in, 423, fmt.Sprintf("/api/tickets/%d", done.ID), object{"subject": "One more thing"})
	patch.send("missing", in, 404, "/api/tickets/99", object{})

	assign := r.on("PUT", "/api/tickets/{ticket}/assignee")
	assign.ok("assigned", supervisor, 200, "/api/tickets/1/assignee", object{"user_id": agent.ID})
	assign.send("suspended agent", supervisor, 409, "/api/tickets/1/assignee", object{"user_id": suspended.ID})
	assign.send("somebody else's", stranger, 403, "/api/tickets/1/assignee", object{"user_id": other.ID})
	assign.send("missing ticket", in, 404, "/api/tickets/99/assignee", object{"user_id": agent.ID})
	assign.send("nobody", supervisor, 422, "/api/tickets/1/assignee", object{"user_id": 99})
	buyer := client.Create(factories.User, asCustomer)
	assign.send("a customer", supervisor, 422, "/api/tickets/1/assignee", object{"user_id": buyer.ID})

	tagged := r.on("PUT", "/api/tickets/{ticket}/tags")
	tagged.ok("none", in, 200, "/api/tickets/1/tags", object{"tag_ids": []int64{}})
	tagged.send("one", in, 200, "/api/tickets/1/tags", object{"tag_ids": []int64{tag.ID}})
	tagged.send("left out", in, 422, "/api/tickets/1/tags", object{})
	tagged.send("unknown", in, 422, "/api/tickets/1/tags", object{"tag_ids": []int64{99}})
	tagged.send("somebody else's", stranger, 403, "/api/tickets/1/tags", object{"tag_ids": []int64{}})

	move := r.on("POST", "/api/tickets/{ticket}/transitions")
	move.ok("pending", in, 200, "/api/tickets/1/transitions", object{"status": "pending"})
	move.send("pending to closed", in, 409, "/api/tickets/1/transitions", object{"status": "closed", "reason": "It was a duplicate."})
	move.send("resolved", in, 201, "/api/tickets/1/transitions", object{"status": "resolved"})
	move.send("closing without a reason", in, 422, "/api/tickets/1/transitions", object{"status": "closed"})
	move.send("closed", in, 202, "/api/tickets/1/transitions", object{"status": "closed", "reason": "It was a duplicate."})
	move.send("unknown status", in, 422, "/api/tickets/1/transitions", object{"status": "lost"})
	move.send("somebody else's", stranger, 403, "/api/tickets/1/transitions", object{"status": "open"})
	move.send("deleted", in, 404, "/api/tickets/3/transitions", object{"status": "open"})

	resolve := r.on("POST", "/api/tickets/resolutions")
	free := client.Create(factories.Ticket)
	taken := client.Create(factories.Ticket, func(ticket *models.Ticket) { ticket.AssigneeID = &boss.ID })
	resolve.ok("some of them", in, 207, "/api/tickets/resolutions", object{"ticket_ids": []int64{free.ID, 1, taken.ID, 99}})
	resolve.send("nothing right", in, 422, "/api/tickets/resolutions", object{"ticket_ids": []any{free.ID, free.ID, "x"}})
	resolve.send("one of them twice", in, 422, "/api/tickets/resolutions", object{"ticket_ids": []int64{free.ID, free.ID}})
	resolve.send("empty body", in, 422, "/api/tickets/resolutions", object{})

	release := r.on("DELETE", "/api/tickets/{ticket}/assignee")
	release.send("somebody else's", stranger, 403, "/api/tickets/1/assignee", nil)
	release.ok("back in the queue", in, 204, "/api/tickets/1/assignee", nil)
	release.send("missing", in, 404, "/api/tickets/99/assignee", nil)

	remove := r.on("DELETE", "/api/tickets/{ticket}")
	remove.send("not a supervisor", in, 403, "/api/tickets/1", nil)
	remove.ok("deleted", supervisor, 204, "/api/tickets/1", nil)
	remove.send("already deleted", supervisor, 404, "/api/tickets/1", nil)
	restore := r.on("POST", "/api/tickets/{ticket}/restore")
	restore.ok("restored", supervisor, 200, "/api/tickets/1/restore", nil)
	restore.send("not deleted", supervisor, 404, "/api/tickets/1/restore", nil)
	restore.send("not a supervisor", in, 403, "/api/tickets/3/restore", nil)

	load := r.on("POST", "/api/tickets/import")
	load.ok("two", in, 202, "/api/tickets/import", []object{
		{"customer_email": "kim@example.com", "subject": "Old one", "body": "Text", "priority": 3},
		{"customer_email": "kim@example.com", "subject": "=1+1", "body": "Text"},
	})
	load.send("unknown customer", in, 422, "/api/tickets/import", []object{{"customer_email": "who@example.com", "subject": "Old one", "body": "Text"}})
	load.send("nothing right", in, 422, "/api/tickets/import", []object{{"customer_email": "who@example.com", "subject": "", "priority": 9}})
	load.send("empty list", in, 422, "/api/tickets/import", []object{})
	load.send("an object", in, 400, "/api/tickets/import", object{"tickets": []int{}})
	load.send("an unknown key", in, 202, "/api/tickets/import", []object{{"customer_email": "kim@example.com", "subject": "x", "body": "y", "colour": "red"}})

	export := r.on("GET", "/api/tickets/export")
	export.ok("JSON", in, 200, "/api/tickets/export", nil)
	export.record("CSV", 200, "/api/tickets/export", nil, in.WithHeader("Accept", "text/csv").Get("/api/tickets/export"))
	r.on("GET", "/api/tickets/progress").ok("events", in, 200, "/api/tickets/progress", nil)

	search := r.on("GET", "/api/search")
	search.ok("everything", in, 200, "/api/search?q=an", nil)
	search.send("some types", in, 200, "/api/search?q=kim&types[]=customer&types[]=ticket&limit=5", nil)
	search.send("one plain type", in, 200, "/api/search?q=kim&types=customer", nil)
	search.send("limit out of range", in, 200, "/api/search?q=an&limit=500", nil)
	search.send("limit that is no number", in, 200, "/api/search?q=an&limit=lots", nil)
	search.send("unknown type", in, 200, "/api/search?q=an&types[]=invoice", nil)
	client.Create(factories.Customer, func(c *models.Customer) { c.Name = "Parcel Pals" })
	client.Create(factories.Article.State(factories.Published), func(article *models.Article) {
		article.Title, article.Slug = "Follow your parcel", "follow"
	})
	search.send("one of each", in, 200, "/api/search?q=parcel", nil)
	search.send("no text", in, 422, "/api/search", nil)
	search.send("text too short", in, 422, "/api/search?q=a", nil)

	// The team has room for one open ticket, and has it.
	waiting := client.Create(factories.Ticket, func(ticket *models.Ticket) { ticket.TeamID, ticket.Status = &full.ID, models.TicketPending })
	hidden := client.Create(factories.Ticket, func(ticket *models.Ticket) { ticket.TeamID, ticket.DeletedAt = &full.ID, new(client.Now()) })
	elsewhere := client.Create(factories.Ticket)
	patch.send("to a full queue", in, 429, fmt.Sprintf("/api/tickets/%d", elsewhere.ID), object{"team_id": full.ID})
	patch.send("one that waits in a full queue", in, 200, fmt.Sprintf("/api/tickets/%d", waiting.ID), object{"team_id": full.ID})
	move.send("open again, in a full queue", in, 429, fmt.Sprintf("/api/tickets/%d/transitions", waiting.ID), object{"status": "open"})
	restore.send("an open one, in a full queue", supervisor, 429, fmt.Sprintf("/api/tickets/%d/restore", hidden.ID), nil)
	index.send("a query that is not UTF-8", in, 400, "/api/tickets?sort=%ff", nil)
}

func conversation(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	agent, other := client.Create(factories.User), client.Create(factories.User)
	in, stranger := client.ActingAs(&agent), client.ActingAs(&other)
	ticket := client.Create(factories.Ticket)
	client.CreateMany(25, factories.Comment.For(ticket).For(agent))
	client.Create(factories.Comment.For(agent))

	index := r.on("GET", "/api/tickets/{ticket}/comments")
	index.ok("first page", in, 200, "/api/tickets/1/comments", nil)
	index.send("last page", in, 200, "/api/tickets/1/comments?page=2", nil)
	index.send("missing ticket", in, 404, "/api/tickets/99/comments", nil)

	show := r.on("GET", "/api/tickets/{ticket}/comments/{comment}")
	show.ok("one", in, 200, "/api/tickets/1/comments/1", nil)
	show.send("of another ticket", in, 404, "/api/tickets/1/comments/26", nil)
	show.send("not a number", in, 404, "/api/tickets/1/comments/abc", nil)

	store := r.on("POST", "/api/tickets/{ticket}/comments")
	store.ok("least", in, 201, "/api/tickets/1/comments", object{"body": "On it."})
	store.send("internal", in, 201, "/api/tickets/1/comments", object{"body": "Check the warehouse.", "internal": true})
	store.send("bad", in, 422, "/api/tickets/1/comments", object{"body": "", "internal": "maybe"})
	store.send("missing ticket", in, 404, "/api/tickets/99/comments", object{"body": "On it."})
	store.record("malformed JSON", 400, "/api/tickets/1/comments", `{"body":`,
		in.WithHeader("Accept", "application/json").PostBody("/api/tickets/1/comments", "application/json", []byte(`{"body":`)))
	store.record("as a form", 201, "/api/tickets/1/comments", "body=On+it&internal=1",
		in.WithHeader("Accept", "application/json").PostBody("/api/tickets/1/comments", "application/x-www-form-urlencoded", []byte("body=On+it&internal=1")))
	store.record("as plain text", 422, "/api/tickets/1/comments", "On it",
		in.WithHeader("Accept", "application/json").PostBody("/api/tickets/1/comments", "text/plain", []byte("On it")))

	patch := r.on("PATCH", "/api/comments/{comment}")
	patch.ok("body", in, 200, "/api/comments/1", object{"body": "Solved."})
	patch.send("nothing", in, 200, "/api/comments/1", object{})
	patch.send("null body", in, 422, "/api/comments/1", object{"body": nil})
	patch.send("somebody else's", stranger, 403, "/api/comments/1", object{"body": "Mine."})
	patch.send("missing", in, 404, "/api/comments/99", object{"body": "Solved."})

	destroy := r.on("DELETE", "/api/comments/{comment}")
	destroy.send("somebody else's", stranger, 403, "/api/comments/1", nil)
	destroy.ok("deleted", in, 204, "/api/comments/1", nil)
	destroy.send("missing", in, 404, "/api/comments/1", nil)
}

func ticketFiles(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	agent := client.Create(factories.User)
	in := client.ActingAs(&agent)
	client.Create(factories.Ticket)

	store := r.on("POST", "/api/tickets/{ticket}/attachments")
	image, text := webtest.FakeImage("files", "screen.png", 20, 20), webtest.File{Field: "files", Name: "log.txt", Content: []byte("It broke.\n")}
	store.upload("guest", client, 401, "/api/tickets/1/attachments", nil, image)
	store.upload("wrong scope", in.WithScopes("other"), 403, "/api/tickets/1/attachments", nil, image)
	store.upload("two files", in, 201, "/api/tickets/1/attachments", url.Values{"note": {"From the customer"}}, image, text)
	store.upload("too large", in, 422, "/api/tickets/1/attachments", nil, webtest.FakeFile("files", "huge.pdf", 6000))
	store.upload("none", in, 422, "/api/tickets/1/attachments", nil)
	store.upload("missing ticket", in, 404, "/api/tickets/99/attachments", nil, image)
	store.upload("customer", asBuyer(client), 403, "/api/tickets/1/attachments", nil, image)

	attachments, err := model.Query[models.Attachment]().OrderBy("size").Get(client.Context())
	must(t, err)
	file := attachments[0]
	dated(t, r, client, "local", file.Path)

	show := r.on("GET", "/api/attachments/{attachment}")
	show.ok("download", in, 200, "/api/attachments/"+file.ID.String(), nil)
	show.send("missing", in, 404, "/api/attachments/00000000-0000-0000-0000-000000000001", nil)
	show.send("not a UUID", in, 404, "/api/attachments/1", nil)
	destroy := r.on("DELETE", "/api/attachments/{attachment}")
	destroy.ok("deleted", in, 204, "/api/attachments/"+file.ID.String(), nil)
	destroy.send("missing", in, 404, "/api/attachments/"+file.ID.String(), nil)
}

func ticketRatings(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	agent := client.Create(factories.User)
	in := client.ActingAs(&agent)
	client.Create(factories.Ticket, func(ticket *models.Ticket) { ticket.Status = models.TicketResolved })
	client.Create(factories.Ticket)

	show, store := r.on("GET", "/api/tickets/{ticket}/rating"), r.on("POST", "/api/tickets/{ticket}/rating")
	show.send("none yet", in, 404, "/api/tickets/1/rating", nil)
	store.send("low without a remark", in, 422, "/api/tickets/1/rating", object{"score": 1})
	store.ok("good", in, 201, "/api/tickets/1/rating", object{"score": 5})
	store.send("twice", in, 409, "/api/tickets/1/rating", object{"score": 5})
	store.send("not finished", in, 409, "/api/tickets/2/rating", object{"score": 5})
	store.send("missing ticket", in, 404, "/api/tickets/99/rating", object{"score": 5})
	show.ok("one", in, 200, "/api/tickets/1/rating", nil)
	show.send("missing ticket", in, 404, "/api/tickets/99/rating", nil)
}

func customers(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	agent := client.Create(factories.User)
	clerk := client.Create(factories.User, asBilling)
	in := client.ActingAs(&clerk)
	busy := client.Create(factories.Customer, func(c *models.Customer) { c.Name, c.InternalNotes = "Busy Bakery", new("Pays late") })
	idle := client.Create(factories.Customer, func(c *models.Customer) { c.Name, c.Plan = "Idle Inn", models.PlanFree })
	client.Create(factories.Ticket.For(busy))
	client.Create(factories.Invoice.For(busy), func(i *models.Invoice) { i.Total = numeric.MustParse("99.95") })
	client.Create(factories.Invoice.For(busy), func(i *models.Invoice) { i.Status = models.InvoicePaid })

	index := r.on("GET", "/api/customers")
	index.ok("list", in, 200, "/api/customers", nil)
	index.send("filters", in, 200, "/api/customers?filter[name]=bak&filter[plan]=standard&filter[country]=NL", nil)
	index.send("relations and aggregates", in, 200, "/api/customers?include=tickets,invoices,latestTicket,ticketsCount,hasInvoices,largestInvoice", nil)
	index.send("count of a relation by its suffix", in, 200, "/api/customers?include=invoicesExists,ticketsCount&sort=-since", nil)
	index.send("how many invoices", in, 200, "/api/customers?include=invoicesCount", nil)
	index.send("invoices for an agent", client.ActingAs(&agent), 400, "/api/customers?include=invoices", nil)
	index.send("unknown include", in, 400, "/api/customers?include=rating", nil)

	at := "/api/customers/" + busy.ID.String()
	show := r.on("GET", "/api/customers/{customer}")
	show.ok("with a ticket", in, 200, at, nil)
	show.send("without tickets", in, 200, "/api/customers/"+idle.ID.String(), nil)
	show.send("missing", in, 404, "/api/customers/00000000-0000-0000-0000-000000000001", nil)
	show.send("not a UUID", in, 404, "/api/customers/1", nil)

	address := object{"line1": "2 High Street", "city": "Riverton", "postal_code": "9876 ZX", "country": "nl"}
	least := object{"name": "New Nursery", "email": "New@example.com", "plan": "free", "credit_limit": "0", "address": address}
	store := r.on("POST", "/api/customers")
	store.ok("least", in, 201, "/api/customers", least)
	store.send("everything", in, 201, "/api/customers", object{
		"name": "Garden Centre", "email": "garden@example.com", "phone": "+442079460123", "website": "https://garden.example.com",
		"plan": "premium", "credit_limit": 1250.5, "customer_since": "2020-02-29", "notes": "Nice people",
		"address": object{"line1": "3 Lane", "line2": "Floor 2", "city": "Riverton", "postal_code": "AB1 2CD", "country": "GB"},
	})
	store.send("without a credit limit", in, 201, "/api/customers", object{"name": "No Limit", "email": "nolimit@example.com", "plan": "free", "address": address})
	store.send("spaces, empty texts and capitals", in, 201, "/api/customers", object{
		"name": "  Corner Shop ", "email": " Corner@Example.COM ", "phone": "", "website": "  ", "plan": "free", "credit_limit": "0", "address": address,
	})
	store.send("taken email", in, 422, "/api/customers", least)
	store.send("bad", in, 422, "/api/customers", object{
		"name": "N", "email": "nope", "phone": "123", "website": "garden", "plan": "gold", "credit_limit": "1.234", "customer_since": "2030-01-01",
		"address": object{"line1": "", "city": "", "postal_code": "AB1 2CD", "country": "NL"},
	})
	store.send("no address", in, 422, "/api/customers", object{"name": "New Nursery", "email": "other@example.com", "plan": "free"})

	whole := object{"name": "Busy Bakers", "email": busy.Email, "plan": "premium", "credit_limit": "750.00", "address": address}
	update := r.on("PUT", "/api/customers/{customer}")
	update.ok("replaced", in, 200, at, whole)
	update.send("bad", in, 422, at, object{"name": "Busy Bakers"})
	update.send("missing", in, 404, "/api/customers/00000000-0000-0000-0000-000000000001", whole)
	r.on("PATCH", "/api/customers/{customer}").ok("the whole form again", in, 200, at, whole)

	statement := r.on("GET", "/api/customers/{customer}/statement")
	statement.ok("a year", in, 200, at+"/statement?from=2026-01-01&until=2026-12-31", nil)
	statement.send("an agent", client.ActingAs(&agent), 403, at+"/statement?from=2026-01-01&until=2026-12-31", nil)
	statement.send("paid only", in, 200, at+"/statement?from=2026-01-01&until=2026-12-31&status=paid", nil)
	statement.send("nothing billed", in, 200, at+"/statement?from=2025-01-01&until=2025-12-31", nil)
	statement.send("status that isn't offered", in, 200, at+"/statement?from=2026-01-01&until=2026-12-31&status=draft", nil)
	statement.send("no dates", in, 422, at+"/statement", nil)
	statement.send("a date that isn't one", in, 422, at+"/statement?from=soon&until=2026-12-31", nil)
	statement.send("until before from", in, 422, at+"/statement?from=2026-12-31&until=2026-01-01", nil)
	statement.send("free plan", in, 402, "/api/customers/"+idle.ID.String()+"/statement?from=2026-01-01&until=2026-12-31", nil)
	statement.record("free plan, a browser", 402, "/api/customers/"+idle.ID.String()+"/statement", nil,
		in.WithoutRedirects().WithHeader("Accept", "text/html").Get("/api/customers/"+idle.ID.String()+"/statement"))

	destroy := r.on("DELETE", "/api/customers/{customer}")
	destroy.send("open tickets", in, 409, at, nil)
	destroy.ok("deleted", in, 204, "/api/customers/"+idle.ID.String(), nil)
	destroy.send("missing", in, 404, "/api/customers/00000000-0000-0000-0000-000000000001", nil)
	show.send("only for customers:read", in.WithScopes("customers:read"), 200, at, nil)
	index.send("a query that is not UTF-8", in, 400, "/api/customers?sort=%ff", nil)
}

func invoices(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	clerk, agent := client.Create(factories.User, asBilling), client.Create(factories.User)
	in, stranger := client.ActingAs(&clerk), client.ActingAs(&agent)
	customer := client.Create(factories.Customer)
	paid := client.Create(factories.Invoice.For(customer), func(i *models.Invoice) { i.Status, i.PaidAt = models.InvoicePaid, new(client.Now()) })
	client.Create(factories.Invoice.For(customer), func(i *models.Invoice) { i.DueOn = i.IssuedOn.AddDays(-3) })
	void := client.Create(factories.Invoice.For(customer), func(i *models.Invoice) { i.Status = models.InvoiceVoid })

	index := r.on("GET", "/api/invoices")
	index.ok("list", in, 200, "/api/invoices", nil)
	index.send("overdue, two a page", in, 200, "/api/invoices?overdue=true&per_page=2", nil)
	index.send("two a page", in, 200, "/api/invoices?per_page=2&page=2", nil)
	index.send("bad values are dropped", in, 200, "/api/invoices?status=lost&per_page=1000&overdue=perhaps", nil)
	index.send("not billing", stranger, 403, "/api/invoices", nil)

	store := r.on("POST", "/api/invoices")
	line := object{"description": "Support", "quantity": 2, "unit_price": "49.95"}
	created := store.ok("two lines", in, 201, "/api/invoices", object{
		"customer_id": customer.ID, "number": "2027-0001", "currency": "eur", "issued_on": "2026-12-01", "due_on": "2026-12-31",
		"lines": []object{line, {"description": "Setup", "quantity": 1, "unit_price": "10.00"}},
	})
	store.send("not billing", stranger, 403, "/api/invoices", object{})
	store.send("bad lines", in, 422, "/api/invoices", object{
		"customer_id": customer.ID, "number": "2027-0001", "currency": "YEN", "issued_on": "2026-12-01", "due_on": "2026-12-01",
		"lines": []object{line, {"description": "", "quantity": 0, "unit_price": "1.5"}},
	})
	store.send("no lines", in, 422, "/api/invoices", object{"customer_id": customer.ID, "number": "2027-0002", "currency": "EUR", "issued_on": "2026-12-01", "due_on": "2026-12-31", "lines": []object{}})
	store.send("price as a number", in, 422, "/api/invoices", object{
		"customer_id": customer.ID, "number": "2027-0003", "currency": "EUR", "issued_on": "2026-12-01", "due_on": "2026-12-31",
		"lines": []object{{"description": "Support", "quantity": 1, "unit_price": 5}},
	})

	store.send("price beyond the maximum", in, 422, "/api/invoices", object{
		"customer_id": customer.ID, "number": "2027-0004", "currency": "EUR", "issued_on": "2026-12-01", "due_on": "2026-12-31",
		"lines": []object{{"description": "Support", "quantity": 1, "unit_price": "100000.01"}},
	})

	at := "/api/invoices/" + idOf[string](created)
	show := r.on("GET", "/api/invoices/{invoice}")
	show.ok("one", in, 200, at, nil)
	show.send("not billing", stranger, 403, at, nil)
	show.send("missing", in, 404, "/api/invoices/00000000-0000-0000-0000-000000000001", nil)
	show.send("not a UUID", in, 404, "/api/invoices/abc", nil)
	download := r.on("GET", "/api/invoices/{invoice}/download")
	download.ok("text file", in, 200, at+"/download", nil)
	download.send("not billing", stranger, 403, at+"/download", nil)
	download.send("missing", in, 404, "/api/invoices/00000000-0000-0000-0000-000000000001/download", nil)

	paying := in.WithHeader("Idempotency-Key", "attempt-1")
	pay := r.on("POST", "/api/invoices/{invoice}/payments")
	pay.send("no idempotency key", in, 400, at+"/payments", object{"token": "tok_visa"})
	declined := in.WithHeader("Idempotency-Key", "attempt-0")
	pay.send("declined", declined, 402, at+"/payments", object{"token": "tok_declined"})
	pay.send("another card with the key that was declined", declined, 402, at+"/payments", object{"token": "tok_visa"})
	pay.send("bad token", paying, 422, at+"/payments", object{"token": "4242"})
	pay.ok("paid", paying, 201, at+"/payments", object{"token": "tok_visa"})
	pay.send("the same payment again", paying, 201, at+"/payments", object{"token": "tok_visa"})
	paying = in.WithHeader("Idempotency-Key", "attempt-2")
	pay.send("already paid", paying, 409, at+"/payments", object{"token": "tok_visa"})
	pay.send("voided", paying, 410, "/api/invoices/"+void.ID.String()+"/payments", object{"token": "tok_visa"})
	pay.send("not billing", stranger, 403, at+"/payments", object{"token": "tok_visa"})
	pay.send("missing", paying, 404, "/api/invoices/00000000-0000-0000-0000-000000000001/payments", object{"token": "tok_visa"})

	destroy := r.on("DELETE", "/api/invoices/{invoice}")
	destroy.send("paid", in, 409, "/api/invoices/"+paid.ID.String(), nil)
	destroy.ok("voided", in, 200, "/api/invoices/"+void.ID.String(), nil)
	destroy.send("not billing", stranger, 403, at, nil)
	destroy.send("missing", in, 404, "/api/invoices/00000000-0000-0000-0000-000000000001", nil)

	slow := client.Create(factories.Invoice.For(customer))
	late := "/api/invoices/" + slow.ID.String()
	pay.send("the provider does not answer", paying, 503, late+"/payments", object{"token": "tok_timeout"})
	pay.send("another key before we know", in.WithHeader("Idempotency-Key", "attempt-3"), 409, late+"/payments", object{"token": "tok_visa"})
	destroy.send("maybe paid", in, 409, late, nil)
	pay.send("the same key asks again", paying, 201, late+"/payments", object{"token": "tok_timeout"})
}

func teams(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	boss, agent := client.Create(factories.User, asAdmin), client.Create(factories.User)
	in, stranger := client.ActingAs(&boss), client.ActingAs(&agent)
	team := client.Create(factories.Team, func(team *models.Team) { team.Name, team.Slug = "First line", "first-line" })
	client.Create(factories.Comment.For(client.Create(factories.Ticket, func(ticket *models.Ticket) { ticket.TeamID = &team.ID })))

	show := r.on("GET", "/api/teams/{team:slug}")
	show.ok("empty team", in, 200, "/api/teams/first-line", nil)
	show.send("by its ID", in, 404, "/api/teams/1", nil)

	members, add := r.on("GET", "/api/teams/{team:slug}/members"), r.on("POST", "/api/teams/{team:slug}/members")
	add.ok("added", in, 201, "/api/teams/first-line/members", object{"user_id": agent.ID, "role": "lead"})
	add.send("already there", in, 422, "/api/teams/first-line/members", object{"user_id": agent.ID, "role": "agent"})
	add.send("bad", in, 422, "/api/teams/first-line/members", object{"user_id": 99, "role": "boss"})
	add.send("no administrator", stranger, 403, "/api/teams/first-line/members", object{"user_id": agent.ID, "role": "lead"})
	add.send("missing team", in, 404, "/api/teams/nothing/members", object{"user_id": agent.ID, "role": "lead"})
	members.ok("list", in, 200, "/api/teams/first-line/members", nil)
	members.send("missing team", in, 404, "/api/teams/nothing/members", nil)

	level := r.on("GET", "/api/teams/{team:slug}/service-level")
	level.send("none yet", in, 404, "/api/teams/first-line/service-level", nil)
	set := r.on("PUT", "/api/teams/{team:slug}/service-level")
	set.ok("first time", in, 201, "/api/teams/first-line/service-level", object{"first_response_minutes": 90, "resolution_minutes": 1440, "business_hours": true})
	set.send("second time", in, 200, "/api/teams/first-line/service-level", object{"first_response_minutes": 60, "business_hours": nil})
	set.send("bad", in, 422, "/api/teams/first-line/service-level", object{"first_response_minutes": 50, "resolution_minutes": 20})
	set.send("no administrator", stranger, 403, "/api/teams/first-line/service-level", object{})
	set.send("missing team", in, 404, "/api/teams/nothing/service-level", object{"first_response_minutes": 60, "business_hours": true})
	r.on("PATCH", "/api/teams/{team:slug}/service-level").ok("with a resolution", in, 200, "/api/teams/first-line/service-level", object{"first_response_minutes": 60, "resolution_minutes": 480, "business_hours": false})
	level.ok("one", in, 200, "/api/teams/first-line/service-level", nil)

	show.send("with members and service level", in, 200, "/api/teams/first-line", nil)
	r.on("GET", "/api/teams").ok("list", in, 200, "/api/teams", nil)
	comments := r.on("GET", "/api/teams/{team:slug}/comments")
	comments.ok("list", in, 200, "/api/teams/first-line/comments", nil)
	comments.send("missing team", in, 404, "/api/teams/nothing/comments", nil)

	store := r.on("POST", "/api/teams")
	store.ok("least", in, 201, "/api/teams", object{"name": "Night shift"})
	store.send("everything", in, 201, "/api/teams", object{
		"name": "Returns", "email": "returns@example.com",
		"settings": object{"auto_assign": true, "max_open": 20, "signatures": object{"email": "Kind regards"}},
	})
	store.send("bad", in, 422, "/api/teams", object{
		"name": "FIRST LINE", "email": "x", "settings": object{"auto_assign": true, "max_open": 0, "signatures": object{"fax": "Hi", "web": ""}},
	})
	store.send("another name with the same address", in, 422, "/api/teams", object{"name": "First-line!"})
	store.send("a name without a letter", in, 422, "/api/teams", object{"name": "?!"})
	store.send("no administrator", stranger, 403, "/api/teams", object{"name": "Mine"})

	patch := r.on("PATCH", "/api/teams/{team:slug}")
	patch.ok("nothing", in, 200, "/api/teams/first-line", object{})
	patch.send("settings and null email", in, 200, "/api/teams/first-line", object{"email": nil, "settings": object{"max_open": 5}})
	patch.send("bad", in, 422, "/api/teams/first-line", object{"name": "", "settings": object{"max_open": 501}})
	patch.send("name of another team", in, 422, "/api/teams/first-line", object{"name": "returns"})
	patch.send("no administrator", stranger, 403, "/api/teams/first-line", object{})
	patch.send("missing", in, 404, "/api/teams/nothing", object{})

	remove := r.on("DELETE", "/api/teams/{team:slug}/members/{user}")
	at := fmt.Sprintf("/api/teams/first-line/members/%d", agent.ID)
	remove.send("no administrator", stranger, 403, at, nil)
	remove.ok("removed", in, 204, at, nil)
	remove.send("not in the team", in, 404, at, nil)
	remove.send("not a number", in, 404, "/api/teams/first-line/members/abc", nil)

	buyer := client.Create(factories.User, asCustomer)
	add.send("a customer", in, 422, "/api/teams/first-line/members", object{"user_id": buyer.ID, "role": "agent"})
	patch.send("another name, at the same address", in, 200, "/api/teams/first-line", object{"name": "Front desk"})
	r.on("GET", "/api/teams").send("only for teams:read", in.WithScopes("teams:read"), 200, "/api/teams", nil)
}

func tags(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	boss, agent := client.Create(factories.User, asAdmin), client.Create(factories.User)
	in := client.ActingAs(&boss)
	client.Create(factories.Tag, func(tag *models.Tag) { tag.Name = "refund" })

	index := r.on("GET", "/api/tags")
	index.ok("list", in, 200, "/api/tags", nil)
	index.send("only names", in, 200, "/api/tags?fields[tags]=name", nil)
	index.send("filter without a match", in, 200, "/api/tags?filter[name]=x", nil)
	index.send("unknown field", in, 400, "/api/tags?fields[tags]=created_at", nil)
	index.send("another table", in, 400, "/api/tags?fields[users]=name", nil)

	store := r.on("POST", "/api/tags")
	store.ok("stored", in, 201, "/api/tags", object{"name": "Late-Delivery", "color": "#ff8800"})
	store.send("bad", in, 422, "/api/tags", object{"name": "refund", "color": "orange"})
	store.send("reserved, no color", in, 422, "/api/tags", object{"name": "all"})
	store.send("black", in, 201, "/api/tags", object{"name": "black", "color": "#000000"})

	destroy := r.on("DELETE", "/api/tags/{tag}")
	destroy.send("no administrator", client.ActingAs(&agent), 403, "/api/tags/1", nil)
	destroy.ok("deleted", in, 204, "/api/tags/1", nil)
	destroy.send("missing", in, 404, "/api/tags/1", nil)
	index.send("a query that is not UTF-8", in, 400, "/api/tags?sort=%ff", nil)
}

func webhooks(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	agent := client.Create(factories.User)
	in := client.ActingAs(&agent)
	outside := httpclienttest.New(client).
		Respond("hooks.example.com/broken", httpclienttest.FailedConnection()).
		Respond("hooks.example.com/*", httpclienttest.Status(204))

	hook := object{"url": "https://hooks.example.com/a", "secret": "0123456789abcdef", "events": []string{"ticket.created"}}
	store := r.on("POST", "/api/webhooks")
	store.ok("least", in, 201, "/api/webhooks", hook)
	store.send("everything", in, 201, "/api/webhooks", object{
		"url": "https://hooks.example.com/broken", "secret": "0123456789abcdef", "events": []string{"ticket.created", "invoice.paid"},
		"headers": object{"X-Team": "a"}, "active": false,
	})
	store.send("bad", in, 422, "/api/webhooks", object{"url": "http://hooks.example.com", "secret": "short", "events": []string{"nothing", "nothing"}})
	store.send("no events", in, 422, "/api/webhooks", object{"url": "https://hooks.example.com/a", "secret": "0123456789abcdef", "events": []string{}})
	store.send("third", in, 201, "/api/webhooks", hook)
	store.send("one too many", in, 422, "/api/webhooks", hook)

	index := r.on("GET", "/api/webhooks")
	index.ok("list", in, 200, "/api/webhooks", nil)
	index.send("the other scope", in.WithScopes("admin"), 200, "/api/webhooks", nil)

	update := r.on("PUT", "/api/webhooks/{webhook}")
	update.ok("replaced", in, 200, "/api/webhooks/1", hook)
	update.send("bad", in, 422, "/api/webhooks/1", object{})
	update.send("missing", in, 404, "/api/webhooks/99", hook)
	r.on("PATCH", "/api/webhooks/{webhook}").ok("the whole form again", in, 200, "/api/webhooks/1", hook)

	deliver := r.on("POST", "/api/webhooks/{webhook}/deliveries")
	deliver.guards(in, "/api/webhooks/1/deliveries", nil)
	deliver.given("the other application answers: 204").ok("delivered", in, 200, "/api/webhooks/1/deliveries", nil)
	deliver.given("the other application cannot be reached").send("unreachable", in, 502, "/api/webhooks/2/deliveries", nil)
	deliver.send("missing", in, 404, "/api/webhooks/99/deliveries", nil)
	outside.AssertSentCount(2)

	destroy := r.on("DELETE", "/api/webhooks/{webhook}")
	destroy.ok("deleted", in, 204, "/api/webhooks/1", nil)
	destroy.send("missing", in, 404, "/api/webhooks/1", nil)
}

func admin(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	boss, agent := client.Create(factories.User, asAdmin), client.Create(factories.User)
	in, stranger := client.ActingAs(&boss), client.ActingAs(&agent)
	ticket := client.Create(factories.Ticket, func(ticket *models.Ticket) { ticket.AssigneeID, ticket.Status = &agent.ID, models.TicketClosed })

	index := r.on("GET", "/api/admin/users")
	index.ok("list", in, 200, "/api/admin/users", nil)
	index.send("search and teams", in, 200, "/api/admin/users?filter[search]=example&filter[admin]=true&include=teams,teamsCount", nil)
	index.send("no administrator", stranger, 404, "/api/admin/users", nil)

	role := r.on("PUT", "/api/admin/users/{user}/role")
	role.ok("supervisor", in, 200, "/api/admin/users/2/role", object{"role": "supervisor"})
	role.send("bad", in, 422, "/api/admin/users/2/role", object{"role": "king", "admin": "perhaps"})
	role.send("missing", in, 404, "/api/admin/users/99/role", object{"role": "agent"})
	role.send("no administrator", stranger, 404, "/api/admin/users/2/role", object{"role": "agent"})

	volume := r.on("GET", "/api/admin/reports/volume")
	volume.ok("by status", in, 200, "/api/admin/reports/volume?from=2026-01-01", nil)
	volume.send("by channel", in, 200, "/api/admin/reports/volume?from=2026-01-01&until=2026-12-31&by=channel", nil)
	volume.send("by something else", in, 200, "/api/admin/reports/volume?from=2026-01-01&by=body", nil)
	volume.send("nothing in that time", in, 200, "/api/admin/reports/volume?from=2020-01-01&until=2020-01-02", nil)
	volume.send("no from", in, 422, "/api/admin/reports/volume", nil)
	volume.send("no administrator", stranger, 404, "/api/admin/reports/volume?from=2026-01-01", nil)

	workload := r.on("GET", "/api/admin/reports/workload")
	workload.ok("list", in, 200, "/api/admin/reports/workload", nil)
	workload.send("no administrator", stranger, 404, "/api/admin/reports/workload", nil)

	satisfaction := r.on("GET", "/api/admin/reports/satisfaction")
	satisfaction.send("no administrator", stranger, 404, "/api/admin/reports/satisfaction", nil)
	satisfaction.ok("no ratings", in, 204, "/api/admin/reports/satisfaction", nil)
	must(t, model.CreateRelated(client.Context(), &ticket, &models.Rating{Score: 4}))
	satisfaction.send("one rating", in, 200, "/api/admin/reports/satisfaction", nil)

	suspend := r.on("POST", "/api/admin/users/{user}/suspension")
	suspend.send("no administrator", stranger, 404, "/api/admin/users/1/suspension", nil)
	suspend.ok("suspended", in, 204, "/api/admin/users/2/suspension", nil)
	suspend.send("yourself", in, 422, "/api/admin/users/1/suspension", nil)
	suspend.send("missing", in, 404, "/api/admin/users/99/suspension", nil)

	deputy, buyer := client.Create(factories.User), client.Create(factories.User, asCustomer)
	at := fmt.Sprintf("/api/admin/users/%d/role", deputy.ID)
	role.send("administrator", in, 200, at, object{"role": "agent", "admin": true})
	role.send("a role alone", in, 200, at, object{"role": "billing"})
	role.send("no administrator any more", in, 200, at, object{"role": "billing", "admin": false})
	index.send("a query that is not UTF-8", in, 400, "/api/admin/users?sort=%ff", nil)
	role.send("one's own right", in, 422, "/api/admin/users/1/role", object{"role": "agent", "admin": false})
	for _, status := range []models.TicketStatus{models.TicketOpen, models.TicketPending, models.TicketResolved} {
		client.Create(factories.Ticket, func(ticket *models.Ticket) { ticket.AssigneeID, ticket.Status = &deputy.ID, status })
	}
	client.Create(factories.Ticket, func(ticket *models.Ticket) { ticket.AssigneeID = &buyer.ID })
	workload.send("work to do, some done", in, 200, "/api/admin/reports/workload", nil)
}

func inbound(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	client.Create(factories.Customer, func(c *models.Customer) { c.Email = "kim@example.com" })
	mail := func(changes object) object {
		message := object{
			"message_id": "018f3c5e-8f5a-7c3e-9b1a-0242ac120002", "from": "Kim@example.com", "subject": "Help", "text": "It broke.",
			"received_at": "2026-12-01T09:00:00Z", "sender_ip": "192.0.2.1",
		}
		for key, value := range changes {
			message[key] = value
		}

		return message
	}
	in := client.WithHeader("X-Integration-Key", "integration-key")

	store := r.on("POST", "/api/inbound/emails")
	store.ok("accepted", in, 202, "/api/inbound/emails", mail(nil))
	store.send("the same mail again", in, 202, "/api/inbound/emails", mail(nil))
	store.send("spam", in, 204, "/api/inbound/emails", mail(object{"spam_score": 9.5}))
	store.send("no key", client, 401, "/api/inbound/emails", mail(nil))
	store.send("wrong key", client.WithHeader("X-Integration-Key", "guess"), 403, "/api/inbound/emails", mail(nil))
	store.send("stranger", in, 422, "/api/inbound/emails", mail(object{"from": "who@example.com"}))
	store.send("bad", in, 422, "/api/inbound/emails", mail(object{"message_id": "1", "from": "x", "received_at": "yesterday", "sender_ip": "here", "spam_score": 11}))
}
