// The agent starter: start an agent workflow on a ticket and wait for its result.
package main

import (
	"cmp"
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"os"
	"strings"

	orcher "github.com/orcher-io/sdk-go"

	"quickstart/agent"
)

func main() {
	serverURL := cmp.Or(os.Getenv("ORCHER_SERVER_URL"), os.Getenv("ORCHER_URL"), "http://localhost:50051")
	ticketID := "ticket-" + strings.ToLower(rand.Text()[:8])
	if len(os.Args) > 1 {
		ticketID = os.Args[1]
	}

	ctx := context.Background()
	client, err := orcher.NewClient(ctx, orcher.ClientConfig{ServerURL: serverURL})
	if err != nil {
		log.Fatal(err)
	}
	handle, err := client.StartWorkflow(ctx, agent.Agent, ticketID,
		orcher.StartWorkflowOptions{WorkflowID: ticketID, TaskQueue: agent.TaskQueue})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("started workflow", ticketID)
	fmt.Println("approve its reply with: go run ./agent-approve", ticketID)

	result, err := handle.Result(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("result:", result)
}
