package quickstart;

import io.orcher.Client;

/** The approver: send the approve event to a waiting agent workflow. */
public class ApproveAgent {
    public static void main(String[] args) {
        if (args.length == 0) {
            System.err.println(
                    "usage: mvn -q compile exec:java@agent-approve"
                            + " -Dexec.args=\"<ticket-id> [reviewer]\"");
            System.exit(2);
        }
        String ticketId = args[0];
        String reviewer = args.length > 1 ? args[1] : "reviewer";

        try (var client = Client.connect(Engine.URL)) {
            // The event's data is who approved; the workflow puts it in its result.
            client.getWorkflowHandle(String.class, ticketId).sendEvent("approve", reviewer);
            System.out.println("approved " + ticketId + " as " + reviewer);
        }
    }
}
