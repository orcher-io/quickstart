// Package order is one workflow, two tasks and a durable timer between them.
package order

import (
	"fmt"
	"time"

	orcher "github.com/orcher-io/sdk-go"
)

const TaskQueue = "quickstart-go"

// Tasks are where side effects go: call the payment API here.
var Charge = orcher.Task("charge",
	func(ctx orcher.TaskContext, orderID string) (string, error) {
		fmt.Println("charged", orderID)
		return "charged " + orderID, nil
	})

var Ship = orcher.Task("ship",
	func(ctx orcher.TaskContext, orderID string) (string, error) {
		fmt.Println("shipped", orderID)
		return "shipped " + orderID, nil
	})

var Order = orcher.Workflow("order",
	func(ctx *orcher.WorkflowContext, orderID string) (string, error) {
		charged, err := ctx.ExecuteTask(Charge, orderID).Get()
		if err != nil {
			return "", err
		}
		// A durable timer: the engine keeps it, so a worker restart doesn't reset it.
		if err := ctx.Sleep(10 * time.Second); err != nil {
			return "", err
		}
		shipped, err := ctx.ExecuteTask(Ship, orderID).Get()
		if err != nil {
			return "", err
		}
		return charged + ", then " + shipped, nil
	})
