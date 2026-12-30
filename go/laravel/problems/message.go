package problems

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/lang"
	"go.laravel.com/web"
)

// serverError is all that Laravel says of an error of ours.
const serverError = "Server Error"

// message is what an error says to the caller. When something that we need does
// not answer, it says what they can do. The cause is only in our log.
func message(r *web.Request, status int, err error) string {
	said := web.PublicMessage(r, err)
	if said != serverError {
		return said
	}
	if failure, ok := errors.AsType[*web.Error](err); ok && failure.Message != "" {
		return failure.Message
	}

	switch status {
	case http.StatusBadGateway:
		return "Something that we need did not answer. Try again in a few minutes."
	case http.StatusServiceUnavailable:
		return "We cannot do this right now. Try again in a few minutes."
	case http.StatusGatewayTimeout:
		return "This took too long. Try again in a few minutes."
	default:
		return said
	}
}

// reworded gives an answer in JSON the message above, in the language of the
// caller. Laravel translates what a rule says, and not what an error says.
func reworded(r *web.Request, res *web.Response, err error) *web.Response {
	var body map[string]any
	if !strings.HasPrefix(res.Header.Get("Content-Type"), "application/json") || json.Unmarshal(res.Body, &body) != nil {
		return res
	}

	changed := false
	translated := func(text any) any {
		before, ok := text.(string)
		if !ok {
			return text
		}
		after := before
		if before == serverError {
			after = message(r, res.Status, err)
		}
		after = lang.Get(r, after)
		changed = changed || after != before

		return after
	}
	if said, ok := body["message"]; ok {
		body["message"] = translated(said)
	}
	if fields, ok := body["errors"].(map[string]any); ok {
		for _, messages := range fields {
			if messages, ok := messages.([]any); ok {
				for i := range messages {
					messages[i] = translated(messages[i])
				}
			}
		}
	}
	if !changed {
		return res
	}

	return res.WithBody(web.JSON(body))
}
