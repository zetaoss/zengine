# Runbox

This feature runs executable code blocks from wiki pages in containers run by bob and displays the results on the page.

## Flow

```text
MediaWiki code block
  -> Skin Svelte
  -> Go API (/api/runbox)
  -> runboxes table / Asynq runbox queue
  -> worker
  -> BOB_ENDPOINT/runbox/{lang|notebook} (bob runs the code in a throwaway container)
  -> result polling and display
```

The feature supports regular code blocks with the `run` attribute and notebook blocks with the `notebook` attribute. `javascript`, `html`, and `css` run directly in the browser; other languages are sent to bob.

## API

Routes are defined in `goapp/server/routes.go`.

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/api/runbox/{hash}` | Get execution status and results |
| `POST` | `/api/runbox` | Create an execution request |
| `POST` | `/api/runbox/{hash}/rerun` | Rerun as a sysop |

Execution status is one of `pending`, `running`, `succeeded`, or `failed`. On failure, `outs.error` holds a reason shown on the page: bob's message for a bad request (4xx), `runbox timed out` (bob or the worker took too long, or a running job went stale), or `runbox unavailable` (anything else, including a failed enqueue). The errors themselves may name internal hosts (bob, its Docker host, Redis), so they go only to the logs: the worker's `[runbox-job] failed` and the API's `failed to enqueue runbox task`.

A `failed` or `pending` result that has not been updated for 24 hours is reported as `none`, the same as no result, so the next page view runs the code again and replaces the old row. Old failures therefore clear themselves when someone opens the page, and code that keeps failing runs at most about once a day. The row and its failure reason stay in the table until then. `succeeded` results do not expire, and the pruner handles `running` ones. When several viewers submit the same code at once, only the request that creates or renews the row queues a job; the others get the same `202` and poll that job. A submission never replaces a current row. This relies on the database reporting 0 affected rows for an unchanged row, so the connection must not enable `clientFoundRows`.

Example payload for a regular execution:

```json
{
  "hash": "SHA-256 hex string",
  "page_id": 123,
  "type": "lang",
  "payload": {
    "lang": "python",
    "files": [{"name": "main.py", "body": "print('hello')"}],
    "main": 0
  }
}
```

A notebook payload uses `lang` and a `sources` array ordered by code cell.

## Worker and configuration

The worker processes tasks on the dedicated `runbox` queue and does not retry them. The external request timeout is 60 seconds, and the task timeout is 2 minutes. A `running` task that has not been updated for 3 minutes after starting is marked as failed by the pruner. A `pending` task waiting in the queue may be delayed normally, so the pruner does not fail it automatically.

The worker calls bob, so it only needs bob's address:

```dotenv
BOB_ENDPOINT=http://bob.example.internal
```

Do not add a trailing `/` to the endpoint. The worker sends JSON POST requests to these paths (API in the
bob README, "runbox API"):

```text
BOB_ENDPOINT/runbox/lang
BOB_ENDPOINT/runbox/notebook
```

bob returns a 2xx response and a JSON object on success. Regular execution results use `logs` and `images`; notebook results use `outputsList`.

## Related code

- API: `goapp/server/handlers/api/runbox/runbox.go`
- Tasks and stale-task pruning: `goapp/tasks/runbox/`
- Task registration: `goapp/worker/registry/registry.go`
- Configuration: `goapp/app/config/config.go`, `config.env.example`
- Frontend: `mwz/skins/ZetaSkin/svelte/src/components/runbox/`
