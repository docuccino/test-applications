package languages

import (
	"slices"

	"go.laravel.com/lang"
	"go.laravel.com/pagination"
	"go.laravel.com/web"
)

type language struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

var spoken = []language{{"en", "English"}, {"nl", "Dutch"}, {"fr", "French"}, {"ja", "Japanese"}, {"es", "Spanish"}}

func translated(r *web.Request) []language {
	names := slices.Clone(spoken)
	for i := range names {
		names[i].Name = lang.Get(r, names[i].Name)
	}

	return names
}

// Index pages through the languages of the voice guides by number.
func Index(r *web.Request) *web.Response {
	page := r.Page(2)
	all := translated(r)
	from := min(page.Offset(), len(all))

	return web.JSON(pagination.New(all[from:min(from+page.Size, len(all))], len(all), page))
}

// Feed pages through the same list without counting it.
func Feed(r *web.Request) *web.Response {
	page := r.Page(2)
	all := translated(r)
	from := min(page.Offset(), len(all))

	return web.JSON(pagination.NewSimple(all[from:min(from+page.Size+1, len(all))], page))
}
