// The approver: send the approve event to a waiting agent workflow.
package main

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"os"

	orcher "github.com/orcher-io/sdk-go"

	"quickstart/agent"
)

func main() {
	serverURL := cmp.Or(os.Getenv("ORCHER_SERVER_URL"), os.Getenv("ORCHER_URL"), "http://localhost:50051")
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./agent-approve <ticket-id> [reviewer]")
		os.Exit(2)
	}
	ticketID, reviewer := os.Args[1], "reviewer"
	if len(os.Args) > 2 {
		reviewer = os.Args[2]
	}

	ctx := context.Background()
	client, err := orcher.NewClient(ctx, orcher.ClientConfig{ServerURL: serverURL})
	if err != nil {
		log.Fatal(err)
	}
	// The event's data is who approved; the workflow puts it in its result.
	handle := client.GetWorkflowHandle(agent.Agent, ticketID)
	if err := handle.SendEvent(ctx, "approve", reviewer); err != nil {
		log.Fatal(err)
	}
	fmt.Println("approved", ticketID, "as", reviewer)
}
