package models

import "go.laravel.com/model"

type Category struct {
	model.Model

	ID       int64  `json:"id"`
	ParentID *int64 `json:"parent_id"`
	Name     string `json:"name"`
	Position int    `json:"position"`
	Timestamps

	Parent                 *Category  `json:"parent,omitzero" model:"belongs_to"`
	Children               []Category `json:"children,omitzero" model:"has_many,foreign_key=parent_id"`
	Articles               []Article  `json:"articles,omitzero" model:"has_many"`
	PublishedArticles      []Article  `json:"published_articles,omitzero" model:"has_many,scope=Published"`
	ArticlesCount          *int       `json:"-" model:"count"`
	ChildrenCount          *int       `json:"-" model:"count"`
	PublishedArticlesCount *int       `json:"articles_count,omitzero" model:"count"`
}
