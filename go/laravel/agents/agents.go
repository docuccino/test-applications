// Package agents holds the language models that help the desk.
package agents

import (
	"context"

	"go.laravel.com/ai"
	"go.laravel.com/auth"

	"app/policies"
)

const sonnet = "anthropic/claude-sonnet-5-6"

var Assistant = ai.Agent("assistant").
	Model(ai.ModelID(sonnet)).
	Instructions("You answer questions about the devices of the helpdesk in two sentences.")

// A Suggestion is what to do with a question.
type Suggestion struct {
	Team     string   `json:"team"`
	Minutes  int      `json:"minutes"`
	Articles []string `json:"articles"`
}

var Dispatcher = ai.Agent("dispatcher").
	Model(ai.ModelID(sonnet)).
	Instructions("You suggest the team that should answer, and articles to read first.").
	Output[Suggestion]()

type PartOrder struct {
	Serial string `json:"serial"`
	Part   string `json:"part"`
}

// OrderPart costs money, so a person has to approve each order.
var OrderPart = ai.Function("order_part", "Order a spare part for a device.",
	func(ctx context.Context, in PartOrder) (string, error) {
		if err := auth.Authorize(ctx, policies.OrderParts()); err != nil {
			return "", err
		}

		return "Ordered " + in.Part + " for " + in.Serial + ".", nil
	},
).NeedsApproval()

var Repairer = ai.Agent("repairer").
	Model(ai.ModelID(sonnet)).
	Instructions("You help a technician to repair a device. Order parts when they are needed.").
	Tools(OrderPart)
