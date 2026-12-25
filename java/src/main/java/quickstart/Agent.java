package quickstart;

import io.orcher.ApplicationException;
import io.orcher.Task;
import io.orcher.TaskContext;
import io.orcher.Workflow;
import io.orcher.WorkflowContext;

import java.time.Duration;
import java.util.concurrent.atomic.AtomicBoolean;
import java.util.concurrent.atomic.AtomicInteger;

/**
 * A support agent that drafts a reply with a model, waits for a person to approve it, then sends
 * it.
 */
public class Agent {
    static final String TASK_QUEUE = "quickstart-java-agent";

    // How many times this process has called the model. Each worker counts its
    // own calls, so the counts in two workers' logs add up to the total.
    private static final AtomicInteger modelCalls = new AtomicInteger();
    // For the demo, the first request each worker makes is rate-limited, so the
    // engine's retry shows in the log.
    private static final AtomicBoolean rateLimitedOnce = new AtomicBoolean();

    /**
     * A fake model, so the example runs with no network and no API key.
     *
     * <p>This is where a real LLM call goes: send the prompt to your provider and return its
     * answer. This one takes a moment, as a model does, and returns the same canned reply every
     * time.
     */
    private static String callModel(String prompt) throws InterruptedException {
        if (!rateLimitedOnce.getAndSet(true)) {
            System.out.println("model rate-limited: " + prompt + "; the engine will retry");
            // A transient failure, such as an HTTP 429: worth retrying.
            throw new ApplicationException("RateLimited", "rate limited, try again shortly");
        }
        int call = modelCalls.incrementAndGet();
        System.out.println("model called (call #" + call + " in this worker): " + prompt);
        Thread.sleep(Duration.ofSeconds(1));
        return "Sorry about the damaged parcel. A replacement ships today, at no cost to you.";
    }

    // The engine retries the task when the model fails, up to five attempts in
    // all, waiting a second before the first retry and twice as long each time.
    @Task(name = "draft_reply", retry = 5)
    static String draftReply(TaskContext ctx, String ticketId) throws InterruptedException {
        return callModel("draft a reply to " + ticketId);
    }

    record Email(String ticketId, String reply) {}

    // A tool with a side effect: send the email here.
    @Task(name = "send_reply")
    static String sendReply(TaskContext ctx, Email email) {
        System.out.println("email sent for " + email.ticketId() + ": " + email.reply());
        return "sent the reply to " + email.ticketId();
    }

    @Workflow
    static String agent(WorkflowContext ctx, String ticketId) {
        String draft = ctx.executeTask(Agent::draftReply, ticketId).await();
        // Wait for a person to approve the draft. The engine keeps the wait and its
        // 24-hour deadline (a durable timer), so no worker has to stay up for it.
        var reviewer = ctx.waitForEventWithTimeout("approve", String.class, Duration.ofHours(24));
        if (reviewer.isEmpty()) {
            return "no approval for " + ticketId + " within 24 hours; the reply was not sent";
        }
        String sent = ctx.executeTask(Agent::sendReply, new Email(ticketId, draft)).await();
        return sent + ", approved by " + reviewer.get();
    }
}
