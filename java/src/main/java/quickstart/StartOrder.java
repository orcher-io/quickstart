package quickstart;

import io.orcher.Client;
import io.orcher.StartWorkflowOptions;

import java.util.UUID;

/** The starter: start an order workflow and wait for its result. */
public class StartOrder {
    public static void main(String[] args) {
        String orderId =
                args.length > 0
                        ? args[0]
                        : "order-" + UUID.randomUUID().toString().substring(0, 8);

        try (var client = Client.connect(Engine.URL)) {
            var handle =
                    client.startWorkflow(
                            Orders::order,
                            orderId,
                            StartWorkflowOptions.taskQueue(Orders.TASK_QUEUE).workflowId(orderId));
            System.out.println("started workflow " + orderId);
            System.out.println("result: " + handle.result());
        }
    }
}
