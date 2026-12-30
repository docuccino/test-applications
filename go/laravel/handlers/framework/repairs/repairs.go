// Package repairs lets an agent propose what a technician then approves.
package repairs

import (
	"go.laravel.com/ai"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/agents"
)

// Store asks the agent. When it wants to order a part, it stops and answers
// with what it is waiting for.
func Store(r *web.Request) *web.Response {
	var in struct {
		Problem string `json:"problem"`
	}
	if err := r.ValidateInto(&in, rule.Field(&in.Problem, rule.Required, rule.Max(500))); err != nil {
		return web.Fail(err)
	}

	res, err := agents.Repairer.Prompt(in.Problem).Run(r)
	if err != nil {
		return agents.Fail(err)
	}

	return res.Response()
}

// Decide goes on with what the technician approved. The token holds the whole
// conversation, sealed by Laravel, so nothing is stored here.
func Decide(r *web.Request) *web.Response {
	var in struct {
		Token     ai.ApprovalToken `json:"approval_token"`
		Decisions map[string]bool  `json:"decisions"`
	}
	if err := r.ValidateInto(&in,
		rule.Field(&in.Token, rule.Required),
		rule.Field(&in.Decisions, rule.Required, rule.Max(10)),
	); err != nil {
		return web.Fail(err)
	}

	decisions := ai.NewDecisions()
	for call, approved := range in.Decisions {
		if approved {
			decisions = decisions.Approve(call)
		} else {
			decisions = decisions.Deny(call, "The technician said no.")
		}
	}

	res, err := agents.Repairer.ContinueWith(in.Token, decisions).Run(r)
	if err != nil {
		return agents.Fail(err)
	}

	return res.Response()
}
