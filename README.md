<p>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/orcher-io/quickstart/main/assets/banner.svg">
    <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/orcher-io/quickstart/main/assets/banner-light.svg">
    <img alt="ORCHER Quickstart" src="https://raw.githubusercontent.com/orcher-io/quickstart/main/assets/banner.svg" width="100%">
  </picture>
</p>

<p align="center"><sub>Your first crash-proof workflow in five minutes, in Python, TypeScript, Rust, Go or Java.</sub></p>

<br />

<div>
  <a href="https://github.com/orcher-io/quickstart/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/orcher-io/quickstart/ci.yml?branch=main&style=flat-square&labelColor=0a0a0a&color=04B385&logo=github&logoColor=white&label=CI" alt="CI"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/license-Apache_2.0-38BDF0?style=flat-square&labelColor=0a0a0a" alt="Apache 2.0"></a>
  <a href="https://docs.orcher.io"><img src="https://img.shields.io/badge/docs-docs.orcher.io-04B385?style=flat-square&labelColor=0a0a0a" alt="docs"></a>
  <a href="https://discord.gg/38gKYBUqjZ"><img src="https://img.shields.io/badge/chat-Discord-38BDF0?style=flat-square&labelColor=0a0a0a&logo=discord&logoColor=white" alt="Discord"></a>
</div>

<br />

Start an ORCHER engine on your machine, run a workflow, then crash its worker halfway through and watch the workflow finish anyway.

<br />

### <img height="16" src="https://octicons-col.vercel.app/workflow/38BDF0"> What you'll build

An `order` workflow with two tasks and a durable timer between them:

```
charge ──▶ sleep 10s ──▶ ship
```

The engine records every step as it finishes, and keeps the timer itself, so
no process has to stay up while it runs. A worker that dies mid-order is
replaced by a new one, which picks the order up where it stopped: it ships
the order without charging it again.

Then, in step 6, an AI agent that calls a model, waits for a person to
approve its work, and survives a crash without calling the model again.

| Directory | What's in it |
|-----------|--------------|
| [`docker-compose.yml`](docker-compose.yml) | The engine and its Postgres |
| [`python/`](python) | The workflows in Python, their workers and starters |
| [`typescript/`](typescript) | The same in TypeScript |
| [`rust/`](rust) | The same in Rust |
| [`go/`](go) | The same in Go |
| [`java/`](java) | The same in Java |
| [`scripts/`](scripts) | The steps below as scripts, run by CI every week |

<br />

### <img height="16" src="https://octicons-col.vercel.app/checklist/38BDF0"> Prerequisites

- [Docker](https://docs.docker.com/get-docker/) with Compose v2
- For the language you pick: Python 3.11 or later, Node.js 22 or later, stable Rust, Go 1.27 or later, or Java 21 or later with [Maven](https://maven.apache.org/install.html)

<br />

### <img height="16" src="https://octicons-col.vercel.app/server/38BDF0"> 1. Start the engine

```bash
git clone https://github.com/orcher-io/quickstart.git
cd quickstart
docker compose up -d --wait
```

This starts Postgres and the engine, which applies its database schema as it
starts, with gRPC on `localhost:50051` and health checks on
[`localhost:8080/health/ready`](http://localhost:8080/health/ready).
Authentication is off: this engine is for your machine only.

> [!TIP]
> Port taken? Pick others, and point the examples at the new gRPC port:
>
> ```bash
> ORCHER_GRPC_PORT=50061 ORCHER_HTTP_PORT=8081 docker compose up -d --wait
> export ORCHER_SERVER_URL=http://localhost:50061
> ```
>
> The programs in this repository and the CLI read `ORCHER_SERVER_URL`. The examples still read the old `ORCHER_URL` when it is the only one set, but that name is deprecated.

<br />

### <img height="16" src="https://octicons-col.vercel.app/cpu/38BDF0"> 2. Run a worker

A worker connects to the engine, registers the workflow and its tasks, and
runs them. Pick a language and leave the worker running in its own terminal.

<details>
<summary><b>Python</b></summary>

<br />

```bash
cd python
python3 -m venv .venv && source .venv/bin/activate
pip install -r requirements.txt
python worker.py
```

The workflow and its tasks, from [`worker.py`](python/worker.py):

```python
@task(name="charge")
async def charge(ctx: TaskContext, order_id: str) -> str:
    # Tasks are where side effects go: call the payment API here.
    print(f"charged {order_id}", flush=True)
    return f"charged {order_id}"


@task(name="ship")
async def ship(ctx: TaskContext, order_id: str) -> str:
    print(f"shipped {order_id}", flush=True)
    return f"shipped {order_id}"


@workflow(name="order")
async def order(ctx: WorkflowContext, order_id: str) -> str:
    charged = await ctx.execute_task(charge, order_id=order_id)
    # A durable timer: the engine keeps it, so a worker restart doesn't reset it.
    await ctx.sleep(timedelta(seconds=10))
    shipped = await ctx.execute_task(ship, order_id=order_id)
    return f"{charged}, then {shipped}"
```

</details>

<details>
<summary><b>TypeScript</b></summary>

<br />

```bash
cd typescript
npm install
npm run build
npm run worker
```

The workflow and its tasks, from [`src/worker.ts`](typescript/src/worker.ts):

```typescript
@Tasks()
export class OrderTasks {
  // Tasks are where side effects go: call the payment API here.
  @Task()
  async charge(_ctx: TaskContext, orderId: string): Promise<string> {
    console.log(`charged ${orderId}`);
    return `charged ${orderId}`;
  }

  @Task()
  async ship(_ctx: TaskContext, orderId: string): Promise<string> {
    console.log(`shipped ${orderId}`);
    return `shipped ${orderId}`;
  }
}

export const orderTasks = createTaskRefs(OrderTasks);

@Workflow({ name: 'order' })
export class Order {
  async run(ctx: WorkflowContext, orderId: string): Promise<string> {
    const charged = await ctx.executeTask(orderTasks.charge, orderId);
    // A durable timer: the engine keeps it, so a worker restart doesn't reset it.
    await ctx.sleep(Duration.fromSeconds(10));
    const shipped = await ctx.executeTask(orderTasks.ship, orderId);
    return `${charged}, then ${shipped}`;
  }
}
```

</details>

<details>
<summary><b>Rust</b></summary>

<br />

```bash
cd rust
cargo run --bin worker
```

The workflow and its tasks, from [`src/bin/worker.rs`](rust/src/bin/worker.rs):

```rust
// Tasks are where side effects go: call the payment API here.
#[task]
async fn charge(_ctx: TaskContext, order_id: String) -> Result<String> {
    println!("charged {order_id}");
    Ok(format!("charged {order_id}"))
}

#[task]
async fn ship(_ctx: TaskContext, order_id: String) -> Result<String> {
    println!("shipped {order_id}");
    Ok(format!("shipped {order_id}"))
}

#[workflow(name = "order")]
async fn order(ctx: WorkflowContext, order_id: String) -> Result<String> {
    let charged: String = ctx.execute_task(charge, order_id.clone()).await?;
    // A durable timer: the engine keeps it, so a worker restart doesn't reset it.
    ctx.sleep(Duration::from_secs(10)).await?;
    let shipped: String = ctx.execute_task(ship, order_id).await?;
    Ok(format!("{charged}, then {shipped}"))
}
```

</details>

<details>
<summary><b>Go</b></summary>

<br />

```bash
cd go
go run ./worker
```

The workflow and its tasks, from [`order/order.go`](go/order/order.go):

```go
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
```

</details>

<details>
<summary><b>Java</b></summary>

<br />

```bash
cd java
mvn -q compile exec:java@worker
```

The workflow and its tasks, from [`Orders.java`](java/src/main/java/quickstart/Orders.java):

```java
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
```

</details>

<br />

### <img height="16" src="https://octicons-col.vercel.app/play/38BDF0"> 3. Start a workflow

In a second terminal, in the same directory, start an order and wait for it:

```bash
python start.py                 # Python
npm run start-workflow          # TypeScript
cargo run --bin start           # Rust
go run ./start                  # Go
mvn -q compile exec:java@start  # Java
```

The worker prints `charged order-…`, then `shipped order-…` ten seconds later,
and the starter prints the workflow's result:

```
started workflow order-3f9c1a7e
result: charged order-3f9c1a7e, then shipped order-3f9c1a7e
```

<br />

### <img height="16" src="https://octicons-col.vercel.app/sync/38BDF0"> 4. Kill the worker mid-run and watch it resume

1. Start another order, as in step 3.
2. When the worker prints `charged order-…`, the workflow is sleeping. Stop the
   worker with <kbd>Ctrl</kbd>+<kbd>C</kbd>, or kill it outright.
3. The starter keeps waiting: the order is safe in the engine, not in the
   worker. Start the worker again, as in step 2.
4. The new worker prints `shipped order-…` once the ten seconds are up, and the
   starter prints the result. It never prints `charged` again: the charge
   already happened, so the workflow resumes after it.

[`scripts/kill-and-resume.sh`](scripts/kill-and-resume.sh) does the same with
`kill -9`, and fails unless the order was charged exactly once and shipped by
the second worker:

```bash
scripts/kill-and-resume.sh python    # or typescript, rust, go, or java
```

It runs the examples from their directories, so install them first, as in
step 2 (for Rust, `cargo build --bins`; for Go,
`mkdir -p bin && go build -o bin/ ./...`; for Java, `mvn package`; for Python,
set `PYTHON` to your virtualenv's interpreter if it isn't active).

<br />

### <img height="16" src="https://octicons-col.vercel.app/alert/38BDF0"> 5. Make a task fail and watch it retry

Networks break, and other companies' services are sometimes down. So a task that
fails runs again. Make `ship` fail twice, and watch it. Stop the worker, and
change the task to this:

<details>
<summary><b>Python</b></summary>

<br />

In [`worker.py`](python/worker.py):

```python
@task(name="ship")
async def ship(ctx: TaskContext, order_id: str) -> str:
    if ctx.attempt < 3:
        print(f"attempt {ctx.attempt} to ship {order_id} failed", flush=True)
        raise RuntimeError("the carrier doesn't answer")
    print(f"shipped {order_id}", flush=True)
    return f"shipped {order_id}"
```

</details>

<details>
<summary><b>TypeScript</b></summary>

<br />

In [`src/worker.ts`](typescript/src/worker.ts):

```typescript
@Task()
async ship(ctx: TaskContext, orderId: string): Promise<string> {
  if (ctx.attempt() < 3) {
    console.log(`attempt ${ctx.attempt()} to ship ${orderId} failed`);
    throw new Error("the carrier doesn't answer");
  }
  console.log(`shipped ${orderId}`);
  return `shipped ${orderId}`;
}
```

</details>

<details>
<summary><b>Rust</b></summary>

<br />

In [`src/bin/worker.rs`](rust/src/bin/worker.rs):

```rust
#[task]
async fn ship(ctx: TaskContext, order_id: String) -> Result<String> {
    if ctx.attempt() < 3 {
        println!("attempt {} to ship {order_id} failed", ctx.attempt());
        let error = orcher_sdk::error::TaskError::application("CarrierDown", "the carrier doesn't answer");
        return Err(error.into());
    }
    println!("shipped {order_id}");
    Ok(format!("shipped {order_id}"))
}
```

</details>

<details>
<summary><b>Go</b></summary>

<br />

In [`order/order.go`](go/order/order.go):

```go
var Ship = orcher.Task("ship",
	func(ctx orcher.TaskContext, orderID string) (string, error) {
		if ctx.Attempt() < 3 {
			fmt.Println("attempt", ctx.Attempt(), "to ship", orderID, "failed")
			return "", errors.New("the carrier doesn't answer") // import "errors" at the top
		}
		fmt.Println("shipped", orderID)
		return "shipped " + orderID, nil
	})
```

</details>

<details>
<summary><b>Java</b></summary>

<br />

In [`src/main/java/quickstart/Orders.java`](java/src/main/java/quickstart/Orders.java):

```java
@Task
static String ship(TaskContext ctx, String orderId) {
    if (ctx.attempt() < 3) {
        System.out.println("attempt " + ctx.attempt() + " to ship " + orderId + " failed");
        throw new IllegalStateException("the carrier doesn't answer");
    }
    System.out.println("shipped " + orderId);
    return "shipped " + orderId;
}
```

</details>

Start the worker again, as in step 2 (for TypeScript, run `npm run build`
first), and start an order, as in step 3. The worker prints:

```
charged order-3f9c1a7e
attempt 1 to ship order-3f9c1a7e failed
attempt 2 to ship order-3f9c1a7e failed
shipped order-3f9c1a7e
```

The second attempt comes about a second after the first, and the third about two
seconds after that. The customer is charged once, because only `ship` runs
again. The starter notices nothing, and prints the same result as before.

**What if it never works?** Change the `3` to `10`, and try once more. A task gets
three attempts, unless you set another number. After the third, the task fails,
and with it the workflow. The starter ends with an error that says why:

```
task "ship" failed after 3 attempts: the carrier doesn't answer
```

The exact words differ a little from language to language. In your own workflow,
you can catch this error and do something else, such as give the money back.
Undo your change when you are done.

<br />

### <img height="16" src="https://octicons-col.vercel.app/sparkle-fill/38BDF0"> 6. An AI agent that waits for approval

An agent calls a model, which is slow and costs money, and often has to wait
before it acts: for a person to approve what it is about to do. A script that
holds all that in memory loses it when its process dies, and starting over
means calling the model again. The `agent` workflow drafts a reply to a support
ticket, waits for approval, then sends the reply:

```
draft_reply (model) ──▶ wait for "approve", up to 24h ──▶ send_reply (email)
```

- **The model is a fake**, so the example runs with no network and no API key:
  `call_model` sleeps for a second and returns a canned reply. It is where a
  real LLM call goes. It prints `model called` every time it is called.
- **The model task has a retry policy**: up to five attempts, with exponential
  backoff. For the demo, the first request each worker makes is rate-limited,
  so you see the engine retry it.
- **The wait is durable**: the engine keeps it, and its 24-hour deadline is a
  durable timer. If nobody approves in time, the agent finishes without
  sending anything.

| Language | Worker | Starter | Approver |
|----------|--------|---------|----------|
| Python | [`agent_worker.py`](python/agent_worker.py) | [`agent_start.py`](python/agent_start.py) | [`agent_approve.py`](python/agent_approve.py) |
| TypeScript | [`agent-worker.ts`](typescript/src/agent-worker.ts) | [`agent-start.ts`](typescript/src/agent-start.ts) | [`agent-approve.ts`](typescript/src/agent-approve.ts) |
| Rust | [`agent-worker.rs`](rust/src/bin/agent-worker.rs) | [`agent-start.rs`](rust/src/bin/agent-start.rs) | [`agent-approve.rs`](rust/src/bin/agent-approve.rs) |
| Go | [`agent-worker`](go/agent-worker/main.go), [`agent.go`](go/agent/agent.go) | [`agent-start`](go/agent-start/main.go) | [`agent-approve`](go/agent-approve/main.go) |
| Java | [`AgentWorker.java`](java/src/main/java/quickstart/AgentWorker.java), [`Agent.java`](java/src/main/java/quickstart/Agent.java) | [`StartAgent.java`](java/src/main/java/quickstart/StartAgent.java) | [`ApproveAgent.java`](java/src/main/java/quickstart/ApproveAgent.java) |

The workflow, from [`agent_worker.py`](python/agent_worker.py):

```python
@workflow(name="agent")
async def agent(ctx: WorkflowContext, ticket_id: str) -> str:
    draft = await ctx.execute_task(draft_reply, ticket_id=ticket_id)
    # Wait for a person to approve the draft. The engine keeps the wait and its
    # 24-hour deadline (a durable timer), so no worker has to stay up for it.
    try:
        reviewer = await ctx.wait_for_event_with_timeout("approve", timedelta(hours=24))
    except TimeoutError:
        return f"no approval for {ticket_id} within 24 hours; the reply was not sent"
    sent = await ctx.execute_task(send_reply, ticket_id=ticket_id, reply=draft)
    return f"{sent}, approved by {reviewer}"
```

Run it from your language's directory, installed as in step 2 (for
TypeScript, `npm run build` again if you built before this example existed):

1. Start the agent's worker, and leave it running:

   ```bash
   python agent_worker.py                 # Python
   npm run agent-worker                   # TypeScript
   cargo run --bin agent-worker           # Rust
   go run ./agent-worker                  # Go
   mvn -q compile exec:java@agent-worker  # Java
   ```

2. In a second terminal, start an agent:

   ```bash
   python agent_start.py                 # Python
   npm run agent-start                   # TypeScript
   cargo run --bin agent-start           # Rust
   go run ./agent-start                  # Go
   mvn -q compile exec:java@agent-start  # Java
   ```

   The worker prints `model rate-limited: …`, then, after the retry,
   `model called (call #1 in this worker): draft a reply to ticket-…`. The
   agent now waits for approval, and the starter prints the command that
   gives it.
3. Stop the worker with <kbd>Ctrl</kbd>+<kbd>C</kbd>, or kill it outright, and
   start it again, as in 1.
4. In a third terminal, approve, with the ticket id the starter printed:

   ```bash
   python agent_approve.py ticket-…                             # Python
   npm run agent-approve -- ticket-…                            # TypeScript
   cargo run --bin agent-approve -- ticket-…                    # Rust
   go run ./agent-approve ticket-…                              # Go
   mvn -q compile exec:java@agent-approve -Dexec.args=ticket-…  # Java
   ```

5. The new worker prints `email sent for ticket-…`, and the starter prints the
   result:

   ```
   result: sent the reply to ticket-3f9c1a7e, approved by reviewer
   ```

What to watch for: the new worker never prints `model called`. The engine
recorded the draft when the model task finished, so the agent resumes after
it, and sends the reply the first worker drafted: one model call and one email
across two worker processes. The draft is recorded once the task has
returned it; a worker killed in the middle of the model call has no draft to
keep, and the engine runs the task again.

[`scripts/agent-kill-and-resume.sh`](scripts/agent-kill-and-resume.sh) does
the same with `kill -9`, and fails unless the model was called exactly once,
by the first worker, and the email sent exactly once, by the second:

```bash
scripts/agent-kill-and-resume.sh python    # or typescript, rust, go, or java
```

When you're done, `docker compose down -v` stops the engine and deletes its
data.

<br />

### <img height="16" src="https://octicons-col.vercel.app/arrow-right/38BDF0"> Next steps

The guide for your language covers retries, events, child workflows, actors and testing:

| Guide | SDK | Package |
|-------|-----|---------|
| [Python](https://docs.orcher.io/guides/sdk/python) | [orcher-io/sdk-py](https://github.com/orcher-io/sdk-py) | [`orcher-sdk` on PyPI](https://pypi.org/project/orcher-sdk/) |
| [TypeScript](https://docs.orcher.io/guides/sdk/typescript) | [orcher-io/sdk-ts](https://github.com/orcher-io/sdk-ts) | [`@orcher/sdk` on npm](https://www.npmjs.com/package/@orcher/sdk) |
| [Rust](https://docs.orcher.io/guides/sdk/rust) | [orcher-io/sdk-rust](https://github.com/orcher-io/sdk-rust) | [`orcher-sdk` on crates.io](https://crates.io/crates/orcher-sdk) |
| [Go](https://docs.orcher.io/guides/sdk/go) | [orcher-io/sdk-go](https://github.com/orcher-io/sdk-go) | [`sdk-go` on pkg.go.dev](https://pkg.go.dev/github.com/orcher-io/sdk-go) |
| [Java](https://docs.orcher.io/guides/sdk/java) | [orcher-io/sdk-java](https://github.com/orcher-io/sdk-java) | [`io.orcher:orcher-sdk` on Maven Central](https://central.sonatype.com/artifact/io.orcher/orcher-sdk) |

<br />

### <img height="16" src="https://octicons-col.vercel.app/container/38BDF0"> The engine image

[`ghcr.io/orcher-io/orcher`](https://github.com/orgs/orcher-io/packages/container/package/orcher)
is the engine, open source under the Apache License 2.0
([orcher-io/orcher](https://github.com/orcher-io/orcher)). Its license ships
in the image as `/LICENSE`, beside
`/THIRD_PARTY_NOTICES`, which lists the open-source components built into
the engine with their own licenses:

```bash
docker compose exec orcher cat /LICENSE
docker compose exec orcher cat /THIRD_PARTY_NOTICES
```

To try another engine version, set `ORCHER_IMAGE`, for example
`ORCHER_IMAGE=ghcr.io/orcher-io/orcher:<version> docker compose up -d --wait`.
The versions are listed on the
[package page](https://github.com/orgs/orcher-io/packages/container/package/orcher).

### <img height="16" src="https://octicons-col.vercel.app/law/38BDF0"> License

The code in this repository is licensed under the
[Apache License, Version 2.0](LICENSE), as is the engine, from its 0.7.0 image on.
