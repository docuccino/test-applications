// Package features holds the flags of the helpdesk.
package features

import (
	"context"

	"go.laravel.com/feature"

	"app/models"
)

var VoiceGuides = feature.Define("voice-guides", func(context.Context, feature.Global) (bool, error) {
	return true, nil
})

var LoanDesk = feature.Define("loan-desk", func(_ context.Context, user *models.User) (bool, error) {
	return user.Role == models.RoleTechnician, nil
})

// PassLayout picks the layout of printed passes.
var PassLayout = feature.Define("pass-layout", func(context.Context, feature.Global) (string, error) {
	return "", nil
})

var All = []feature.Definition{VoiceGuides, LoanDesk, PassLayout}
