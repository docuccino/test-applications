// Package repairs lets an agent propose what a technician then approves.
package repairs

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/ai"
	"go.laravel.com/cache"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/agents"
	"app/models"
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

	return answer(r, res)
}

const (
	waiting = "waiting"
	spent   = "spent"
)

// approval is where we keep whether a token was used. The key has the user in
// it, so a token of somebody else is unknown here.
func approval(r *web.Request, token ai.ApprovalToken) string {
	return fmt.Sprintf("approvals:%d:%x", models.CurrentUser(r).ID, sha256.Sum256([]byte(token.Data)))
}

// answer notes the approval that the agent waits for, if it does.
func answer(r *web.Request, res *ai.Response[string]) *web.Response {
	if !res.ApprovalToken.IsZero() {
		if err := cache.Put(r, approval(r, res.ApprovalToken), waiting, time.Hour); err != nil {
			return web.Fail(err)
		}
	}

	return res.Response()
}

// Decide goes on with what the technician approved. The token holds the whole
// conversation, sealed by Laravel. It works once, for the technician who got it,
// because each time could order a part.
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

	first, err := cache.CompareAndSwap(r, approval(r, in.Token), waiting, spent, time.Hour)
	if err != nil {
		return web.Fail(err)
	}
	if !first {
		return web.Abortf(http.StatusConflict, "This approval was used before, or is not yours. Describe the problem again.")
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

	return answer(r, res)
}
