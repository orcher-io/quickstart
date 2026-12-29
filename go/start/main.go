// The starter: start an order workflow and wait for its result.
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

	"quickstart/order"
)

func main() {
	serverURL := cmp.Or(os.Getenv("ORCHER_SERVER_URL"), os.Getenv("ORCHER_URL"), "http://localhost:50051")
	orderID := "order-" + strings.ToLower(rand.Text()[:8])
	if len(os.Args) > 1 {
		orderID = os.Args[1]
	}

	ctx := context.Background()
	client, err := orcher.NewClient(ctx, orcher.ClientConfig{ServerURL: serverURL})
	if err != nil {
		log.Fatal(err)
	}
	handle, err := client.StartWorkflow(ctx, order.Order, orderID,
		orcher.StartWorkflowOptions{WorkflowID: orderID, TaskQueue: order.TaskQueue})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("started workflow", orderID)

	result, err := handle.Result(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("result:", result)
}
