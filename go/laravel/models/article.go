package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type ArticleStatus string

const (
	ArticleDraft     ArticleStatus = "draft"
	ArticlePublished ArticleStatus = "published"
	ArticleArchived  ArticleStatus = "archived"
)

// An Article answers a question before it becomes a ticket.
type Article struct {
	model.Model

	ID           int64         `json:"id"`
	CategoryID   int64         `json:"category_id"`
	UserID       int64         `json:"author_id"`
	Title        string        `json:"title"`
	Slug         string        `json:"slug"`
	Excerpt      *string       `json:"excerpt"`
	Body         string        `json:"body"`
	Status       ArticleStatus `json:"status" db:",default"`
	HelpfulVotes int           `json:"helpful_votes"`
	OtherVotes   int           `json:"-" db:"unhelpful_votes"`
	PublishedAt  *time.Time    `json:"published_at"`
	Timestamps

	Category *Category   `json:"category,omitzero" model:"belongs_to"`
	User     *User       `json:"-" model:"belongs_to"`
	Tags     []Tag       `json:"tags,omitzero" model:"morph_to_many,name=taggable"`
	Cover    *Attachment `json:"cover,omitzero" model:"morph_one,name=attachable"`
}

func (*Article) attachable() {}

func (Article) RouteKeyName() string {
	return "slug"
}

func (Article) Published(q *model.Builder[Article]) *model.Builder[Article] {
	return q.WhereEq("status", ArticlePublished)
}

// ViewArticle lets anybody read a published article, and only the staff who
// write articles read the others.
func ViewArticle(article *Article) auth.GuestAbility[User] {
	return func(ctx context.Context, user *User) error {
		if article.Status == ArticlePublished || user != nil && user.IsStaff() && auth.TokenCan(ctx, "articles:write") {
			return nil
		}

		return auth.DenyAsNotFound()
	}
}

func UpdateArticle(article *Article) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.Admin || user.ID == article.UserID {
			return nil
		}

		return auth.Deny("Only the author can change this article.")
	}
}

func DeleteArticle(article *Article) auth.Ability[User] {
	return UpdateArticle(article)
}
