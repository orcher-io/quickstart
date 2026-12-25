package quickstart;

import io.orcher.Worker;

/** The worker: it runs the order workflow and its tasks. */
public class OrderWorker {
    public static void main(String[] args) {
        // The build found the workflows and tasks, so there is nothing to register here.
        var worker =
                Worker.builder()
                        .serverUrl(Engine.URL)
                        .namespace("default")
                        .taskQueue(Orders.TASK_QUEUE)
                        .build();
        System.out.println("worker polling " + Orders.TASK_QUEUE + " on " + Engine.URL);
        // Runs until the program is stopped, with Ctrl+C or SIGTERM.
        worker.run();
    }
}
