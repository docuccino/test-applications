package evidence_test

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

// notOurs are texts that another application wrote, which we only pass on.
var notOurs = []string{"unknown region"}

// untranslated looks for answers that say they are in Dutch, and are not.
func untranslated(t *testing.T, english, dutch []sent) {
	t.Helper()
	content, err := os.ReadFile("../../lang/nl.json")
	must(t, err)
	var known map[string]any
	must(t, json.Unmarshal(content, &known))

	inEnglish := map[string][]string{}
	for _, answer := range english {
		if answer.Headers["Content-Language"] == "en" {
			inEnglish[answer.Method+answer.Path+answer.Case] = said(answer.Body)
		}
	}
	missing, looked := map[string]string{}, 0
	for _, answer := range dutch {
		if answer.Headers["Content-Language"] != "nl" {
			continue
		}
		same := inEnglish[answer.Method+answer.Path+answer.Case]
		for _, text := range said(answer.Body) {
			looked++
			if slices.Contains(same, text) && !slices.Contains(notOurs, text) {
				missing[text] = answer.Method + " " + answer.Path
			}
		}
		for field, message := range invalidFields(answer.Body) {
			label := strings.ReplaceAll(field, "_", " ")
			// A name such as findings.0.area stays as it was sent.
			if _, found := known[label]; !found && !strings.Contains(field, ".") && strings.Contains(message, " "+label+" ") {
				missing[label] = "a field of " + answer.Method + " " + answer.Path
			}
		}
	}
	if looked < 200 {
		t.Errorf("only %d texts of answers in Dutch were looked at", looked)
	}
	for text, where := range missing {
		t.Errorf("%q has no Dutch in lang/nl.json, or its handler does not use lang: %s", text, where)
	}
}

// said finds what a JSON answer says to people: its message, and those of its fields.
func said(body any) []string {
	answer, ok := body.(map[string]any)
	if !ok {
		return nil
	}
	var texts []string
	if message, ok := answer["message"].(string); ok {
		texts = append(texts, message)
	}
	if fields, ok := answer["errors"].(map[string]any); ok {
		for _, messages := range fields {
			list, _ := messages.([]any)
			for _, message := range list {
				if message, ok := message.(string); ok {
					texts = append(texts, message)
				}
			}
		}
	}

	return texts
}

// invalidFields finds the first message about each field.
func invalidFields(body any) map[string]string {
	answer, _ := body.(map[string]any)
	fields, _ := answer["errors"].(map[string]any)
	first := map[string]string{}
	for name, messages := range fields {
		if list, _ := messages.([]any); len(list) > 0 {
			first[name], _ = list[0].(string)
		}
	}

	return first
}
