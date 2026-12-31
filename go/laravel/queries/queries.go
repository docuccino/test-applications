// Package queries reads what a caller asks of a list.
package queries

import (
	"maps"
	"net/http"
	"slices"

	querybuilder "github.com/spatie/laravel-query-builder-go"

	"go.laravel.com/web"
)

// Read reads the filters, sorts, includes and fields. The query builder has no
// status for a name such as `x[`, so on its own that is a 500.
func Read(r *web.Request) (querybuilder.Request, error) {
	input, err := querybuilder.FromRequest(r.Request)
	if err != nil {
		return input, web.Errorf(http.StatusBadRequest, "The query string is malformed.")
	}

	return input, nil
}

// From is Read for a list with only the fields of these tables to choose from.
// The query builder has no status for the fields of another table either. The
// configuration is that of the list, or the two would split names differently.
func From(r *web.Request, config querybuilder.Config, tables ...string) (querybuilder.Request, error) {
	input, err := Read(r)
	if err != nil {
		return input, err
	}

	var unknown []string
	fields := input.Fields(config)
	for _, table := range slices.Sorted(maps.Keys(fields)) {
		// Fields without a table are those of the list, which the builder checks.
		if table == "_" || slices.Contains(tables, table) {
			continue
		}
		for _, field := range fields[table] {
			unknown = append(unknown, table+"."+field)
		}
	}
	if unknown != nil {
		return input, &querybuilder.QueryError{Kind: "fields", Unknown: unknown}
	}

	return input, nil
}
