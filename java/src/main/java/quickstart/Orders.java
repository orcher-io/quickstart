package quickstart;

import io.orcher.Task;
import io.orcher.TaskContext;
import io.orcher.Workflow;
import io.orcher.WorkflowContext;

import java.time.Duration;

/** One workflow, two tasks and a durable timer between them. */
public class Orders {
    static final String TASK_QUEUE = "quickstart-java";

    // Tasks are where side effects go: call the payment API here.
    @Task
    static String charge(TaskContext ctx, String orderId) {
        System.out.println("charged " + orderId);
        return "charged " + orderId;
    }

    @Task
    static String ship(TaskContext ctx, String orderId) {
        System.out.println("shipped " + orderId);
        return "shipped " + orderId;
    }

    @Workflow
    static String order(WorkflowContext ctx, String orderId) {
        String charged = ctx.executeTask(Orders::charge, orderId).await();
        // A durable timer: the engine keeps it, so a worker restart doesn't reset it.
        ctx.sleep(Duration.ofSeconds(10));
        String shipped = ctx.executeTask(Orders::ship, orderId).await();
        return charged + ", then " + shipped;
    }
}
