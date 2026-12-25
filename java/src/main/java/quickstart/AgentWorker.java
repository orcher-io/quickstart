package quickstart;

import io.orcher.Worker;

/** The agent worker: it runs the agent workflow and its tasks. */
public class AgentWorker {
    public static void main(String[] args) {
        // The build found the workflows and tasks, so there is nothing to register here.
        var worker =
                Worker.builder()
                        .serverUrl(Engine.URL)
                        .namespace("default")
                        .taskQueue(Agent.TASK_QUEUE)
                        .build();
        System.out.println("worker polling " + Agent.TASK_QUEUE + " on " + Engine.URL);
        // Runs until the program is stopped, with Ctrl+C or SIGTERM.
        worker.run();
    }
}
