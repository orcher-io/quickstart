# Contributing

Issues and pull requests are welcome. For anything larger than a fix, open an
issue first so the approach can be agreed before you write it.

## What this repository is

The first thing a new user runs. The same two examples, an order workflow and
an AI agent that waits for approval, are written in Python, TypeScript,
Rust, Go and Java, and the README walks through them.

So a change has to keep three things true:

- **The five languages do the same thing.** A change to an example is made in
  all five, and the README's snippets match the code.
- **The examples stay small.** They show a workflow surviving a crash. Other
  features belong in each SDK's own documentation.
- **The README's commands work as written.** CI runs them.

## Check a change

You need Docker with Compose v2, and the toolchain for the language you are
changing: Python 3.11 or later, Node.js 22 or later, stable Rust, Go 1.27 or
later, or Java 21 or later with Maven.

Start the engine, then install or build the example:

```bash
docker compose up -d --wait

# Python
(cd python && python3 -m venv .venv && .venv/bin/pip install -r requirements.txt)
export PYTHON=$PWD/python/.venv/bin/python

# TypeScript
(cd typescript && npm install && npm run build)

# Rust
(cd rust && cargo build --bins)

# Go
(cd go && mkdir -p bin && go build -o bin/ ./...)

# Java
(cd java && mvn package)
```

Then run the three checks CI runs, naming the language:

```bash
scripts/run-example.sh python            # the order workflow runs and returns its result
scripts/kill-and-resume.sh python        # the worker is killed during the timer; no step repeats
scripts/agent-kill-and-resume.sh python  # the agent's worker is killed while it waits for approval
```

A check that fails prints a line starting `FAIL:` and the worker's and the
starter's logs, and exits non-zero. Stop the engine with
`docker compose down -v`.

If port 50051 or 8080 is taken, choose others. The scripts follow
`ORCHER_GRPC_PORT`:

```bash
export ORCHER_GRPC_PORT=50061 ORCHER_HTTP_PORT=8081
docker compose up -d --wait
```

## Versions

- The engine version is named once, in `docker-compose.yml` (`ORCHER_IMAGE`).
- Each example names its SDK version range in its own manifest:
  `python/requirements.txt`, `typescript/package.json`, `rust/Cargo.toml`,
  `go/go.mod`, `java/pom.xml`.
- Lockfiles are not committed. Every CI run, and the weekly scheduled one,
  installs the newest SDK release in the range, which is what a new user gets.
- `install-check.yml` looks past these versions. Every day it checks that each
  ORCHER release is on its registries, and after a release it installs the
  newest engine and SDKs on Linux, macOS and Windows and runs them.

## Pull requests

Keep a pull request to one change. CI runs all five languages on every pull
request, including those from forks, and needs no secrets.

Pull requests are squash-merged, so the title becomes the commit message on
`main`. Write it as a [Conventional
Commit](https://www.conventionalcommits.org), `type: description` or
`type(scope): description`, with one of `feat`, `fix`, `perf`, `docs`,
`refactor`, `test`, `build`, `ci`, `style`, `chore` or `revert`, and `!` before
the colon for a breaking change. For example, `docs: correct the Python install
command`. The `pr-title` check fails any other title; edit the title and it
runs again.

Agent attribution is not accepted: a commit or pull request description that
credits a coding agent, through a co-author trailer, an agent's bot account as
author or committer, or a "Generated with" footer, fails the
`agent-attribution` check.
