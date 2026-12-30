package questions

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/agents"
)

type question struct {
	Question string `json:"question"`
}

func (f *question) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Question, rule.Required, rule.Max(500)))
}

func Store(r *web.Request) *web.Response {
	in, err := r.Validate[question]()
	if err != nil {
		return web.Fail(err)
	}

	res, err := agents.Assistant.Prompt(in.Question).Run(r)
	if err != nil {
		return agents.Fail(err)
	}

	return res.Response()
}

// Stream answers while the agent is still thinking.
func Stream(r *web.Request) *web.Response {
	in, err := r.Validate[question]()
	if err != nil {
		return web.Fail(err)
	}

	return agents.Assistant.Prompt(in.Question).Stream(r).Response()
}

// Suggest answers with what the agent put in the structure.
func Suggest(r *web.Request) *web.Response {
	in, err := r.Validate[question]()
	if err != nil {
		return web.Fail(err)
	}

	res, err := agents.Dispatcher.Prompt(in.Question).Run(r)
	if err != nil {
		return agents.Fail(err)
	}

	return web.JSON(res.Output)
}

// Vercel streams in the format of the Vercel AI SDK.
func Vercel(r *web.Request) *web.Response {
	in, err := r.Validate[question]()
	if err != nil {
		return web.Fail(err)
	}

	return agents.Assistant.Prompt(in.Question).Stream(r).Vercel()
}

// AGUI streams in the format of the Agent User Interaction protocol, whose
// clients choose the ids themselves.
func AGUI(r *web.Request) *web.Response {
	var in struct {
		Question string `json:"question"`
		ThreadID string `json:"threadId"`
		RunID    string `json:"runId"`
	}
	if err := r.ValidateInto(&in,
		rule.Field(&in.Question, rule.Required, rule.Max(500)),
		rule.Field(&in.ThreadID, rule.Required, rule.Max(80)),
		rule.Field(&in.RunID, rule.Required, rule.Max(80)),
	); err != nil {
		return web.Fail(err)
	}

	return agents.Assistant.Prompt(in.Question).Stream(r).ThreadID(in.ThreadID).RunID(in.RunID).AGUI()
}
