package quickstart;

import io.orcher.Client;
import io.orcher.StartWorkflowOptions;

import java.util.UUID;

/** The agent starter: start an agent workflow on a ticket and wait for its result. */
public class StartAgent {
    public static void main(String[] args) {
        String ticketId =
                args.length > 0
                        ? args[0]
                        : "ticket-" + UUID.randomUUID().toString().substring(0, 8);

        try (var client = Client.connect(Engine.URL)) {
            var handle =
                    client.startWorkflow(
                            Agent::agent,
                            ticketId,
                            StartWorkflowOptions.taskQueue(Agent.TASK_QUEUE).workflowId(ticketId));
            System.out.println("started workflow " + ticketId);
            System.out.println(
                    "approve its reply with: mvn -q compile exec:java@agent-approve -Dexec.args="
                            + ticketId);
            System.out.println("result: " + handle.result());
        }
    }
}
