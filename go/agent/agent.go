// Package agent is a support agent that drafts a reply with a model, waits for
// a person to approve it, then sends it.
package agent

import (
	"fmt"
	"sync/atomic"
	"time"

	orcher "github.com/orcher-io/sdk-go"
)

const TaskQueue = "quickstart-go-agent"

var (
	// How many times this process has called the model. Each worker counts its
	// own calls, so the counts in two workers' logs add up to the total.
	modelCalls atomic.Int32
	// For the demo, the first request each worker makes is rate-limited, so the
	// engine's retry shows in the log.
	rateLimitedOnce atomic.Bool
)

// callModel is a fake model, so the example runs with no network and no API key.
//
// This is where a real LLM call goes: send the prompt to your provider and
// return its answer. This one takes a moment, as a model does, and returns the
// same canned reply every time.
func callModel(prompt string) (string, error) {
	if !rateLimitedOnce.Swap(true) {
		fmt.Printf("model rate-limited: %s; the engine will retry\n", prompt)
		// A transient failure, such as an HTTP 429: worth retrying.
		return "", orcher.NewApplicationError("RateLimited", "rate limited, try again shortly")
	}
	fmt.Printf("model called (call #%d in this worker): %s\n", modelCalls.Add(1), prompt)
	time.Sleep(time.Second)
	return "Sorry about the damaged parcel. A replacement ships today, at no cost to you.", nil
}

// The engine retries the task when the model fails, up to five attempts in
// all, waiting a second before the first retry and twice as long each time.
var DraftReply = orcher.Task("draft_reply",
	func(ctx orcher.TaskContext, ticketID string) (string, error) {
		return callModel("draft a reply to " + ticketID)
	}).Retry(5)

type Email struct {
	TicketID string `json:"ticket_id"`
	Reply    string `json:"reply"`
}

// A tool with a side effect: send the email here.
var SendReply = orcher.Task("send_reply",
	func(ctx orcher.TaskContext, email Email) (string, error) {
		fmt.Printf("email sent for %s: %s\n", email.TicketID, email.Reply)
		return "sent the reply to " + email.TicketID, nil
	})

var Agent = orcher.Workflow("agent",
	func(ctx *orcher.WorkflowContext, ticketID string) (string, error) {
		draft, err := ctx.ExecuteTask(DraftReply, ticketID).Get()
		if err != nil {
			return "", err
		}
		// Wait for a person to approve the draft. The engine keeps the wait and its
		// 24-hour deadline (a durable timer), so no worker has to stay up for it.
		reviewer, approved, err := ctx.WaitForEventWithTimeout[string]("approve", 24*time.Hour)
		if err != nil {
			return "", err
		}
		if !approved {
			return "no approval for " + ticketID + " within 24 hours; the reply was not sent", nil
		}
		sent, err := ctx.ExecuteTask(SendReply, Email{TicketID: ticketID, Reply: draft}).Get()
		if err != nil {
			return "", err
		}
		return sent + ", approved by " + reviewer, nil
	})
