# Workflow Go Examples

Each directory is a small command that uses the client in this repository.

| Example | What it shows |
| --- | --- |
| [`trigger`](./trigger) | Start a workflow run with a payload, retries and flow control |
| [`logs`](./logs) | List workflow runs with filters and pagination, and print the steps of a run |
| [`notify`](./notify) | List the runs that wait for an event, and notify them |
| [`cancel`](./cancel) | Cancel runs by ID, by workflow URL, or all of them |

This SDK manages workflow runs. It does not serve workflows, so you need a workflow endpoint written with the [TypeScript](https://upstash.com/docs/workflow/quickstarts/platforms) or [Python](https://upstash.com/docs/workflow/quickstarts/fastapi) SDK. The [`test_workflow`](../test_workflow) Next.js app in this repository has a few that you can run locally.

## Setup

Copy `.env.example`, set `QSTASH_TOKEN` from the [Upstash Console](https://console.upstash.com/qstash), and load it:

```sh
cp examples/.env.example examples/.env
source examples/.env
```

To run everything locally instead, start the [development server](https://upstash.com/docs/workflow/howto/local-development) and use the `QSTASH_URL` and `QSTASH_TOKEN` that it prints:

```sh
npx @upstash/qstash-cli dev
```

Then start the test workflows in a second terminal, with the same two variables set:

```sh
cd test_workflow
npm install
npm run dev
```

## Run

Run the commands from the root of the repository:

```sh
# Prints the run ID. A new run shows up in the logs after a few seconds.
go run ./examples/trigger http://localhost:3000/workflows/simpleWorkflow
go run ./examples/logs -run <run-id>

# Start a run that waits for an event. After a few seconds it reaches the wait, then notify it
go run ./examples/trigger http://localhost:3000/workflows/waitForEvent \
  '{"eventId":"my-event","expectedEventData":{"userId":"testUser"}}'
go run ./examples/notify my-event

# Start a run that sleeps for a day, then cancel it
go run ./examples/trigger http://localhost:3000/workflows/sleepOneDayWorkflow
go run ./examples/cancel <run-id>
```

`logs` and `cancel` have flags for the other options, see `go run ./examples/logs -h` and `go run ./examples/cancel -h`.
