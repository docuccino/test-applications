package responses

import "strings"

// Cell makes text safe for a column of CSV. A spreadsheet runs text that
// begins like a formula, and customers write some of what we export.
func Cell(text string) string {
	if text != "" && strings.ContainsRune("=+-@\t\r", rune(text[0])) {
		return "'" + text
	}

	return text
}
