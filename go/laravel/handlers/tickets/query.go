package tickets

import (
	"context"

	"go.laravel.com/model"

	querybuilder "github.com/spatie/laravel-query-builder-go"

	"app/accounts"
	"app/models"
)

var sorts = []querybuilder.Sort[models.Ticket]{
	querybuilder.FieldSort[models.Ticket]("created", "created_at"),
	querybuilder.FieldSort[models.Ticket]("due", "due_on"),
	querybuilder.FieldSort[models.Ticket]("priority"),
	querybuilder.CustomSort("activity", byActivity),
}

var defaultSorts = []querybuilder.Sort[models.Ticket]{
	querybuilder.FieldSort[models.Ticket]("-priority"),
	querybuilder.FieldSort[models.Ticket]("id"),
}

func filters(ctx context.Context) []querybuilder.Filter[models.Ticket] {
	offered := []querybuilder.Filter[models.Ticket]{
		querybuilder.Exact[models.Ticket]("status"),
		querybuilder.Exact[models.Ticket]("channel").Ignore("any"),
		querybuilder.Exact[models.Ticket]("assignee", "assignee_id"),
		querybuilder.Partial[models.Ticket]("subject"),
		querybuilder.Operator[models.Ticket]("priority", "dynamic"),
		querybuilder.Trashed[models.Ticket]("trashed", "deleted_at"),
		querybuilder.CallbackFilter("overdue", overdue),
		querybuilder.GroupOr("search",
			querybuilder.Partial[models.Ticket]("subject"),
			querybuilder.BeginsWith[models.Ticket]("reference"),
		),
	}
	if accounts.CanRead(ctx, "customers") {
		offered = append(offered, querybuilder.RelationFilter[models.Ticket]("plan", "customer", customerPlan))
	}

	return offered
}

func includes(ctx context.Context) []querybuilder.Include[models.Ticket] {
	offered := []querybuilder.Include[models.Ticket]{
		querybuilder.Relationship[models.Ticket]("assignee"),
		querybuilder.Relationship[models.Ticket]("tags"),
		querybuilder.Count[models.Ticket]("commentsCount", "comments"),
		querybuilder.CustomInclude("latestComments", latestComments),
	}
	if accounts.CanRead(ctx, "customers") {
		offered = append(offered, querybuilder.Relationship[models.Ticket]("customer"))
	}

	return offered
}

func overdue(_ context.Context, q *model.Builder[models.Ticket], value any, _ string) (*model.Builder[models.Ticket], error) {
	if value == true {
		return q.Scope(models.Overdue), nil
	}

	return q, nil
}

func customerPlan(q *model.Builder[models.Customer], value any) *model.Builder[models.Customer] {
	return q.WhereEq("plan", value)
}

func byActivity(q *model.Builder[models.Ticket], descending bool) (*model.Builder[models.Ticket], error) {
	if descending {
		return q.OrderByCountDesc("comments"), nil
	}

	return q.OrderByCount("comments"), nil
}

func latestComments(q *model.Builder[models.Ticket]) (*model.Builder[models.Ticket], error) {
	return q.WithWhere("comments", func(q *model.Builder[models.Comment]) *model.Builder[models.Comment] {
		return q.Latest("id").Limit(3)
	}), nil
}
