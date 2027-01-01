// The agent worker: it runs the agent workflow and its tasks.
package main

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	orcher "github.com/orcher-io/sdk-go"

	"quickstart/agent"
)

func main() {
	serverURL := cmp.Or(os.Getenv("ORCHER_SERVER_URL"), os.Getenv("ORCHER_URL"), "http://localhost:50051")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// The workflows and tasks of every imported package are registered already.
	worker, err := orcher.NewWorkerBuilder().
		ServerURL(serverURL).
		Namespace("default").
		TaskQueue(agent.TaskQueue).
		Build(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("worker polling", agent.TaskQueue, "on", serverURL)
	if err := worker.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
