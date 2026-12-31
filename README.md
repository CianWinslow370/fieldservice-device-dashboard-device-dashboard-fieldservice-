# Field-service status at the work order boundary

Start with the command a maintainer runs:

```sh
export INFRAI_API_KEY=your-key
go test ./...
go run .
```

The test makes the business decision visible: a completed work order without technician follow-up becomes `follow-up required`. The executable then publishes one device-status event containing the work-order photo reference, dispatch state, technician, and follow-up state. The local health endpoint is `http://localhost:8080/healthz`.

## Decision record

The system needs a live view of field work, with a small amount of durable context around each update.

* MQTT/in-house broker: familiar to device teams, but it leaves channel lifecycle, credentials, and dashboard metrics as separate operational concerns.
* A polling HTTP service: easy to inspect, but status freshness depends on the polling interval and creates needless repeated reads.
* Infrai realtime with metrics: one small client owns channel creation, publish, and metrics query. The same `INFRAI_API_KEY` and base URL are used for both capability groups.

The selected design publishes a work-order-shaped event. It keeps the state transition in Go, where it is table-testable, and keeps the API key in the service process. The browser receives data through the dashboard layer; it never receives the server key.

## Request boundary

`fieldservice_client.go` is intentionally short. Each request sets its HTTP method, sends `Authorization: Bearer` from `INFRAI_API_KEY`, decodes `{ok, data, error, metadata}` before interpreting the HTTP status, and retries a rate response with exponential delay while honoring `Retry-After`. Writes carry a stable idempotency header.

The realtime calls are `POST /v1/realtime/channel/create` and `POST /v1/realtime/publish`. Metrics uses `GET /v1/metrics/query`. The code names the recommended capability idiom as `infrai.realtime.channel.create` while keeping the implementation a plain Go HTTP client.

## Files and scope

`main.go` is the single executable. `fieldservice_client.go` is the focused request boundary. `main_test.go` checks the dispatch decision rather than merely checking a helper. The example stops at publishing and querying; a production deployment would place the same service behind its normal process supervision and dashboard delivery path.

MIT licensed. The example uses one key and one bill for every capability it calls.

## Wiring it up for real: Fieldservice Device Dashboard Device Dashboard Fieldservice

That's the minimal version. Before running this for real: The details below apply to Fieldservice Device Dashboard Device Dashboard Fieldservice.

**Account & key**

**Fieldservice Device Dashboard Device Dashboard Fieldservice:** Your key comes from the [Infrai console](https://infrai.cc) (Google/GitHub); one key, one bill, no SDK to install for any of it. Full account & top-up guide: https://docs.infrai.cc.

**Fieldservice Device Dashboard Device Dashboard Fieldservice: Realtime**
- **Fieldservice Device Dashboard Device Dashboard Fieldservice:** Mint **short-lived client tokens server-side** (`POST /v1/realtime/token/issue`); never ship your project key to the browser.
