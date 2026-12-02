package mcp

import (
	"context"
	"fmt"
	"strings"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// The prompts are the workflow the tools assume, written down where a client
// can hand them to a model. They never tell a model to skip the gate or to
// sleep: those are the two ways an agent gets this wrong.
func (a *App) addPrompts(srv *mcpsdk.Server) {
	srv.AddPrompt(&mcpsdk.Prompt{
		Name:        "commission-point-table",
		Title:       "Commission a point table",
		Description: "Interrogate a station and prove every configured point, without writing anything.",
		Arguments: []*mcpsdk.PromptArgument{
			{Name: "addr", Description: "host:port of the station", Required: true},
			{Name: "ca", Description: "common address; 1 when omitted"},
			{Name: "ioas", Description: "comma-separated addresses to prove; every point when omitted"},
		},
	}, a.commissionPrompt)

	srv.AddPrompt(&mcpsdk.Prompt{
		Name:        "diagnose-negative-cot",
		Title:       "Diagnose a negative confirmation",
		Description: "Read the cause of a refused request and say which layer refused it.",
		Arguments: []*mcpsdk.PromptArgument{
			{Name: "seq", Description: "ledger sequence of the confirmation", Required: true},
		},
	}, a.diagnosePrompt)

	srv.AddPrompt(&mcpsdk.Prompt{
		Name:        "plan-from-checklist",
		Title:       "Write a regression plan",
		Description: "Turn a described interaction into a YAML plan, validate it, then run it.",
		Arguments: []*mcpsdk.PromptArgument{
			{Name: "scenario", Description: "what the test has to prove", Required: true},
		},
	}, a.planPrompt)
}

func (a *App) commissionPrompt(_ context.Context, req *mcpsdk.GetPromptRequest) (*mcpsdk.GetPromptResult, error) {
	addr := promptArg(req, "addr")
	ca := promptArg(req, "ca")
	if ca == "" {
		ca = "1"
	}
	ioas := promptArg(req, "ioas")
	if ioas == "" {
		ioas = "every address the interrogation returns"
	}
	text := fmt.Sprintf(`Commission the station at %s with common address %s.

1. Call session_status. If it is not closed, disconnect first.
2. Call connect with {"addr": %q, "ca": %s, "timeout": "5s"}.
3. Call interrogate with {"qoi": 20}. Report how many objects arrived.
4. Call objects and check %s. Each row's value and quality bits must be
   reported as they are; do not round a float or ignore a quality flag.
5. If a point is missing or wrong, call frame on the newest ledger rows to show
   the bytes that carried it, and report the mismatch as expected against actual.
6. Call disconnect when done.

This workflow is read-only. Do not send a command unless the operator asked for
one in this conversation; if they did, say which IOA and value you are about to
send before sending it.`, addr, ca, addr, ca, ioas)

	return textPrompt("commission-point-table", "Commission a point table", text), nil
}

func (a *App) diagnosePrompt(_ context.Context, req *mcpsdk.GetPromptRequest) (*mcpsdk.GetPromptResult, error) {
	seq := promptArg(req, "seq")
	text := fmt.Sprintf(`Diagnose the confirmation at ledger sequence %s.

1. Call frame with {"seq": %s}.
2. Read the cause of transmission and whether the negative bit is set, then name
   the layer that refused: the link, the common address, the object address or
   the type.
3. Report the cause exactly as the field spells it, and the two bytes that carry
   it, so the answer can be checked against the wire.
4. If the cause is unknown, say so and show the whole field list; do not invent
   a cause from the summary line.

Do not retry the request. A retry before the cause is known hides the evidence.`, seq, seq)

	return textPrompt("diagnose-negative-cot", "Diagnose a negative confirmation", text), nil
}

func (a *App) planPrompt(_ context.Context, req *mcpsdk.GetPromptRequest) (*mcpsdk.GetPromptResult, error) {
	scenario := promptArg(req, "scenario")
	text := fmt.Sprintf(`Write a regression plan for: %s

Rules:
- One YAML plan, steps of connect / send / wait / assert / delay / disconnect.
- Prefer wait over delay: a wait is bounded and ends on the frame that matters.
- Put the expectation in the plan, not in prose. A failing assert has to print
  expected against actual.
- Call plan_validate first and fix every positional error it reports before
  running anything.
- Then call plan_run and report the exit code and the failing step, if any.
- Never write a plan that sends a command the scenario did not ask for.

Report the plan you validated, the per-step result and the exit code.`, scenario)

	return textPrompt("plan-from-checklist", "Write a regression plan", text), nil
}

func textPrompt(name, description, text string) *mcpsdk.GetPromptResult {
	return &mcpsdk.GetPromptResult{
		Description: description,
		Messages: []*mcpsdk.PromptMessage{{
			Role:    mcpsdk.Role("user"),
			Content: &mcpsdk.TextContent{Text: text},
		}},
	}
}

func promptArg(req *mcpsdk.GetPromptRequest, name string) string {
	if req.Params == nil {
		return ""
	}
	return strings.TrimSpace(req.Params.Arguments[name])
}
