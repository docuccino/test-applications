package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// checkAgreement compares each application with the reference: for every shared
// route, the same requests have to be recorded with the same answers.
func (r repository) checkAgreement(add func(string, ...any)) {
	var references []string
	for _, folder := range slices.Sorted(maps.Keys(r.applications)) {
		if r.list.Applications[folder].Reference {
			references = append(references, folder)
		}
		for _, answers := range r.applications[folder].recorded {
			for _, answer := range answers {
				for _, given := range answer.Given {
					if name, isData := strings.CutPrefix(given, "data: "); isData && !hasKey(r.data, name) {
						add("%s: %s %s, %q needs the data %q, which helpdesk.json does not have.", folder, answer.Method, answer.Path, answer.Case, name)
					}
				}
			}
		}
	}
	if len(references) != 1 {
		add("%d applications in features.json have \"reference\": true. Give it to one, which the others are compared with.", len(references))

		return
	}

	reference := r.applications[references[0]]
	for _, folder := range slices.Sorted(maps.Keys(r.applications)) {
		if folder == reference.folder {
			if len(r.list.Applications[folder].Differs) > 0 {
				add("%s is the reference, so it cannot differ. Take out its \"differs\".", folder)
			}

			continue
		}
		r.compare(reference, r.applications[folder], add)
	}
}

// compare reports every disagreement that has no reason, and every reason without one.
func (r repository) compare(reference, other application, add func(string, ...any)) {
	allowed, unfinished := r.list.Applications[other.folder].Differs, r.list.Applications[other.folder].Unfinished
	used := make([]bool, len(allowed))
	for _, d := range r.disagreements(reference, other) {
		if i := slices.IndexFunc(allowed, d.isAllowed); i >= 0 {
			used[i] = true
		} else if !unfinished || !d.isAbsent {
			add("%s does not agree with %s on %s, %q, %s: %s Mend it, or give the reason in \"differs\".", other.folder, reference.folder, d.route, d.name, d.what, d.detail)
		}
	}

	for i, d := range allowed {
		if !used[i] {
			add("%s says that %s, %q differs in %q, but it does not, or it gives no reason. Take it out of \"differs\", or mend it.", other.folder, d.Route, d.Case, d.What)
		}
	}
}

// A disagreement is one thing that another application does not do as the reference does.
type disagreement struct {
	route, name, what, detail string
	// isAbsent is true when the application does not have it at all.
	isAbsent bool
}

// isAllowed wants the whole sentence for every route at once, so that it hides
// nothing else.
func (d disagreement) isAllowed(by difference) bool {
	whole := by.What == d.what+": "+d.detail
	route := by.Route == d.route && (whole || by.What == d.what) || by.Route == "*" && whole

	return route && (by.Case == d.name || by.Case == "*") && by.Reason != ""
}

func (r repository) disagreements(reference, other application) []disagreement {
	var all []disagreement
	for _, route := range r.compared() {
		report := func(name, what, detail string, isAbsent bool) {
			all = append(all, disagreement{route, name, what, detail, isAbsent})
		}
		if x, y := refusals(reference.refuses[route]), refusals(other.refuses[route]); x != y {
			report("*", "refuses", between(x, y), !slices.Contains(other.routes, route))
		}
		want, got := byCase(reference.recorded[route]), byCase(other.recorded[route])
		for _, name := range slices.Sorted(maps.Keys(want)) {
			if !hasKey(got, name) {
				report(name, "missing", "it is not recorded.", true)

				continue
			}
			for _, d := range differences(want[name], got[name]) {
				report(name, d.what, d.detail, false)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(got)) {
			if !hasKey(want, name) {
				report(name, "extra", "only this application has it. Add it to the reference too.", false)
			}
		}
	}

	return all
}

// compared are the shared routes, and what shared features show without a route,
// such as an answer to OPTIONS.
func (r repository) compared() []string {
	routes := slices.Clone(r.list.SharedRoutes)
	for _, feature := range r.list.Features {
		for folder, shown := range feature.Applications {
			for _, route := range shown.Routes {
				if feature.Shared && !slices.Contains(routes, route) && !slices.Contains(r.applications[folder].routes, route) {
					routes = append(routes, route)
				}
			}
		}
	}

	return slices.Compact(slices.Sorted(slices.Values(routes)))
}

func refusals(all []refusal) string {
	var said []string
	for _, refusal := range all {
		said = append(said, fmt.Sprintf("%s %d", refusal.Who, refusal.Status))
	}
	slices.Sort(said)

	return strings.Join(said, ", ")
}

// name is the name of a case within its route. Only a route for every method
// can have one name twice, for different methods.
func (a answer) name() string { return a.Method + " " + a.Case }

func byCase(answers []answer) map[string]answer {
	methods := map[string]bool{}
	for _, answer := range answers {
		methods[answer.Method] = true
	}
	named := map[string]answer{}
	for _, answer := range answers {
		name := answer.Case
		if len(methods) > 1 {
			name = answer.name()
		}
		named[name] = answer
	}

	return named
}

type found struct{ what, detail string }

// differences says everything that differs between the same request in two applications.
func differences(a, b answer) []found {
	var all []found
	text := func(what, x, y string) {
		if x, y = masked(x), masked(y); x != y {
			all = append(all, found{what, between(x, y)})
		}
	}
	value := func(what string, x, y any) {
		if detail := different(x, y, ""); detail != "" {
			all = append(all, found{what, detail})
		}
	}

	text("As", a.As, b.As)
	text("Given", before(a.Given), before(b.Given))
	value("Parameters", generic(a.Parameters), generic(b.Parameters))
	value("Query", generic(a.Query), generic(b.Query))
	text("RawQuery", a.RawQuery, b.RawQuery)
	value("RequestHeaders", generic(a.RequestHeaders), generic(b.RequestHeaders))
	value("RequestBody", withoutCodes(a.Path, a.RequestBody), withoutCodes(b.Path, b.RequestBody))
	if a.Status != b.Status {
		// Another status has another body, which would only repeat it.
		return append(all, found{"Status", between(fmt.Sprint(a.Status), fmt.Sprint(b.Status))})
	}
	redirect := a.Status >= 300 && a.Status < 400
	if !redirect {
		text("Type", media(a.Type), media(b.Type))
	}

	x, y := contract(a.Headers), contract(b.Headers)
	for _, name := range slices.Sorted(maps.Keys(x)) {
		if !hasKey(y, name) {
			all = append(all, found{name, "the header is missing."})
		} else {
			text(name, x[name], y[name])
		}
	}
	for _, name := range slices.Sorted(maps.Keys(y)) {
		if !hasKey(x, name) {
			all = append(all, found{name, fmt.Sprintf("only this application sends %q.", y[name])})
		}
	}

	if redirect || media(a.Type) != media(b.Type) {
		return all
	}
	switch kind := media(a.Type); {
	case kind == "text/event-stream":
		value("Body", events(a.Body), events(b.Body))
	case kind == "text/csv":
		value("Body", columns(a.Body), columns(b.Body))
	case strings.HasSuffix(kind, "json") || kind == "text/plain":
		value("Body", withoutCodes(a.Path, a.Body), withoutCodes(b.Path, b.Body))
	default:
		// A page or a file is made by the framework. Only whether there is one counts.
		if (a.Body == nil || a.Body == "") != (b.Body == nil || b.Body == "") {
			all = append(all, found{"Body", "one of them is empty."})
		}
	}

	return all
}

func between(x, y string) string { return fmt.Sprintf("%q is %q here.", x, y) }

func media(contentType string) string {
	name, _, _ := strings.Cut(contentType, ";")

	return strings.ToLower(strings.TrimSpace(name))
}

// contract keeps of each header what a client can count on. Some have a value
// that is another each time, or that a server makes its own way.
func contract(headers map[string]string) map[string]string {
	kept := map[string]string{}
	for name, value := range headers {
		name = strings.ToLower(name)
		switch name {
		case "x-accel-buffering", "connection":
			continue
		case "etag", "last-modified", "x-ratelimit-reset":
			value = "any"
		case "retry-after":
			value = "seconds"
		case "www-authenticate":
			value, _, _ = strings.Cut(value, " ")
		case "set-cookie":
			value = strings.Join(cookie.FindAllString(value, -1), " ")
		case "allow", "vary", "cache-control":
			parts := strings.Split(strings.ReplaceAll(value, " ", ""), ",")
			slices.Sort(parts)
			value = strings.Join(parts, ", ")
		}
		kept[name] = value
	}

	return kept
}

var (
	// cookie finds the names of cookies. A comma in a date is not followed by a name.
	cookie = regexp.MustCompile(`(?:^|, )[\w-]+=`)
	made   = []struct {
		pattern *regexp.Regexp
		class   string
	}{
		{regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`), "<uuid>"},
		{regexp.MustCompile(`(?i)\b[0-7][0-9a-hjkmnp-tv-z]{25}\b`), "<ulid>"},
		{regexp.MustCompile(`\b\d{4}-\d\d-\d\d[T ]\d\d:\d\d(:\d\d(\.\d+)?)?(Z|[+-]\d\d:?\d\d)?`), "<time>"},
		{regexp.MustCompile(`\bexpires=\d+`), "expires=<time>"},
	}
	long = regexp.MustCompile(`[\w+=|-]{24,}`)
	path = regexp.MustCompile(`/\d+\b`)

	// takesCodes are the routes for a second factor. Its codes come from a secret
	// that each application makes. Elsewhere a "code" is a word that has to agree.
	takesCodes = regexp.MustCompile(`^(?:/auth/two-factor\S*|/api/v2/tokens)$`)
	sentTo     = regexp.MustCompile(`^(?:sent|\d+ times): [A-Z]+ (\S+) `)
	sentCode   = regexp.MustCompile(`"code":"([^"]*)"`)
	six        = regexp.MustCompile(`^\d{6}$`)
	recovery   = regexp.MustCompile(`^([0-9A-Za-z]{5,})-([0-9A-Za-z]{5,})$`)

	// asked is the query of an address. The order of its parameters means nothing.
	asked = regexp.MustCompile(`^(https?://[^\s?]+\?)([^\s#]+)$`)
)

// codeKind replaces a code by its kind. A recovery code has two halves of one
// length, which each framework chooses.
func codeKind(text string) string {
	halves := recovery.FindStringSubmatch(text)
	switch {
	case six.MatchString(text):
		return "<code>"
	case halves != nil && len(halves[1]) == len(halves[2]):
		return "<recovery code>"
	default:
		return text
	}
}

// withoutCodes is a body of a route that takes codes, with their kinds instead.
func withoutCodes(route string, body any) any {
	object, isObject := body.(map[string]any)
	if !isObject || !takesCodes.MatchString(route) {
		return body
	}
	object = maps.Clone(object)
	if code, isText := object["code"].(string); isText {
		object["code"] = codeKind(code)
	}
	if codes, isList := object["recovery_codes"].([]any); isList {
		codes = slices.Clone(codes)
		for i := range codes {
			if code, isText := codes[i].(string); isText {
				codes[i] = codeKind(code)
			}
		}
		object["recovery_codes"] = codes
	}

	return object
}

// before is Given in one line, without the codes that were sent.
func before(given []string) string {
	said := slices.Clone(given)
	for i, line := range said {
		if to := sentTo.FindStringSubmatch(line); to != nil && takesCodes.MatchString(to[1]) {
			said[i] = sentCode.ReplaceAllStringFunc(line, func(member string) string {
				return `"code":"` + codeKind(sentCode.FindStringSubmatch(member)[1]) + `"`
			})
		}
	}

	return strings.Join(said, "; ")
}

// masked replaces ids, tokens and times by their kind.
func masked(text string) string {
	if parts := asked.FindStringSubmatch(text); parts != nil {
		parameters := strings.Split(parts[2], "&")
		slices.Sort(parameters)
		text = parts[1] + strings.Join(parameters, "&")
	}
	for _, m := range made {
		text = m.pattern.ReplaceAllString(text, m.class)
	}
	text = long.ReplaceAllStringFunc(text, func(word string) string {
		if strings.ContainsAny(word, "0123456789") && strings.ContainsAny(strings.ToLower(word), "abcdefghijklmnopqrstuvwxyz") {
			return "<token>"
		}

		return word
	})

	return path.ReplaceAllString(text, "/<id>")
}

// prose are the members whose words the framework writes.
var prose = []string{"message", "detail", "title", "reason", "reasons"}

func isID(key string) bool {
	return key == "id" || strings.HasSuffix(key, "_id") || strings.HasSuffix(key, "_ids")
}

// different says where two JSON values stop being the same, or nothing.
func different(a, b any, key string) string {
	where := key
	if where == "" {
		where = "it"
	}
	if x, y := kind(a), kind(b); x != y {
		return fmt.Sprintf("%s is %s, and %s here.", where, x, y)
	}
	switch a := a.(type) {
	case map[string]any:
		b := b.(map[string]any)
		if key == "errors" || strings.HasSuffix(key, ".errors") {
			// Which fields are wrong counts, but not how that is said.
			a, b = keysOf(a), keysOf(b)
		}
		for _, name := range slices.Sorted(maps.Keys(a)) {
			if !hasKey(b, name) {
				return fmt.Sprintf("%s has no %s here.", where, name)
			}
			if detail := different(a[name], b[name], strings.TrimPrefix(key+"."+name, ".")); detail != "" {
				return detail
			}
		}
		for _, name := range slices.Sorted(maps.Keys(b)) {
			if !hasKey(a, name) {
				return fmt.Sprintf("%s has %s only here.", where, name)
			}
		}
	case []any:
		b := b.([]any)
		if len(a) != len(b) {
			return fmt.Sprintf("%s has %d items, and %d here.", where, len(a), len(b))
		}
		for i := range a {
			if detail := different(a[i], b[i], key); detail != "" {
				return detail
			}
		}
	case string:
		last := key[strings.LastIndex(key, ".")+1:]
		if x, y := masked(a), masked(b.(string)); x != y && !slices.Contains(prose, last) {
			return where + ": " + between(x, y)
		}
	default:
		if last := key[strings.LastIndex(key, ".")+1:]; a != b && !isID(last) {
			return fmt.Sprintf("%s is %v, and %v here.", where, a, b)
		}
	}

	return ""
}

func keysOf(object map[string]any) map[string]any {
	keys := map[string]any{}
	for key := range object {
		keys[key] = nil
	}

	return keys
}

func kind(value any) string {
	switch value.(type) {
	case nil:
		return "null"
	case map[string]any:
		return "an object"
	case []any:
		return "a list"
	case string:
		return "text"
	case bool:
		return "true or false"
	default:
		return "a number"
	}
}

// generic turns a map of Go into what JSON decodes to. An empty one is null.
func generic[V any](values map[string]V) any {
	if len(values) == 0 {
		return nil
	}
	var decoded any
	content, _ := json.Marshal(values)
	_ = json.Unmarshal(content, &decoded)

	return decoded
}

// events are the fields of each event, with its data decoded.
func events(body any) any {
	text, _ := body.(string)
	var all []any
	for block := range strings.SplitSeq(strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n")), "\n\n") {
		event := map[string]any{}
		for line := range strings.SplitSeq(block, "\n") {
			name, value, _ := strings.Cut(line, ":")
			event[name] = strings.TrimSpace(value)
			var decoded any
			if json.Unmarshal([]byte(value), &decoded) == nil {
				event[name] = decoded
			}
		}
		all = append(all, event)
	}

	return all
}

// columns are the first line of a CSV file, and how many cells each other line has.
func columns(body any) any {
	text, _ := body.(string)
	reader := csv.NewReader(strings.NewReader(text))
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		return "it cannot be read: " + err.Error()
	}
	var shape []any
	for i, row := range rows {
		if i == 0 {
			shape = append(shape, strings.Join(row, ","))
		} else {
			shape = append(shape, float64(len(row)))
		}
	}

	return shape
}
