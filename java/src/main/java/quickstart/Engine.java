package quickstart;

/** Where the engine is. */
final class Engine {
    static final String URL = System.getenv().getOrDefault(
            "ORCHER_SERVER_URL", System.getenv().getOrDefault("ORCHER_URL", "http://localhost:50051"));

    private Engine() {}
}
