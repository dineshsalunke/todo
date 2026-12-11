# Observability: metrics and tracing

Research spike for "Research spike: lightweight metrics and tracing" (#11).
Scope: go-kit microservices on Kubernetes (edge/gateway, identity, todo, notification, media + thumbnail worker), SQLite per service, Valkey, MinIO, gRPC between services.

How sure each claim is: **[doc]** from official docs, **[vendor]** from a vendor's own benchmark, **[unmeasured]** nobody has measured it on this project. No numbers here were measured by us. Step 1 below measures them.

## Recommendation

| Concern | Pick |
|---|---|
| Instrumentation | **OpenTelemetry Go SDK**, wrapped in one shared `obs` package that every service imports |
| Export | **OTLP/HTTP straight from each service to the backends**. No OpenTelemetry Collector pod at the start |
| Metrics backend | **VictoriaMetrics single binary** (one pod, accepts OTLP and Prometheus format) |
| Trace backend, local dev (k3d) | **Jaeger all-in-one** (one pod, OTLP, UI included, in-memory) |
| Trace backend, deployed | Start with the same; evaluate **VictoriaTraces** once we have real load numbers (see "Open choice") |
| go-kit's `metrics` package | **Not used.** Instrument with OTel instead |

Extra pods: **2** (VictoriaMetrics, Jaeger). Add a Collector later only if we need sampling, batching across services or fan-out to two backends.

Why this shape: the application code depends only on OTel, so the backends are config. Swapping Jaeger for VictoriaTraces or Tempo is an endpoint change, not a code change.

## Comparison

### Metrics

| Option | Memory / CPU | Extra pods | go-kit fit | k3d setup |
|---|---|---|---|---|
| **OTel metrics SDK → VictoriaMetrics (OTLP push)** | VM claims 1.7x to 5x less RAM than Prometheus [vendor]; our numbers [unmeasured] | 1 | Same SDK as traces; one instrumentation story | One manifest, one image |
| go-kit `metrics` + Prometheus adapter, scraped by VM | Same backend cost, plus a scrape config per service | 1 (VM scrapes itself) | Native `Counter/Histogram` interfaces; the module's latest release is v0.13.0 from May 2023 [doc], and no OTel bridge turned up | Needs scrape discovery (pod annotations or a `VMServiceScrape`) |
| `expvar` | Near zero | 0 | Weak: no labels, no histograms | Nothing to run, nothing useful to look at |
| Full Prometheus | Heaviest of the group | 1 or more | Fine | Overkill for this project |

VictoriaMetrics takes OTLP metrics natively [doc], so push from the services works with no scraper. Metric names follow OTel semantic conventions (`http.server.request.duration`, `rpc.server.duration`), which Grafana-style dashboards already expect.

### Tracing

| Option | Memory / CPU | Extra pods | Notes |
|---|---|---|---|
| **Jaeger v2 all-in-one** | In-memory store with a `max_traces` cap; the 512Mi limit seen in examples is a guess, not a measurement [unmeasured] | 1 | Built on the OTel Collector, speaks OTLP natively, UI included. Data is lost on restart, which is fine for dev [doc] |
| **VictoriaTraces** | Claims 3.7x less RAM and 2.6x less CPU than Tempo [vendor, secondhand, original not found] | 1 | OTLP/HTTP ingest, Jaeger Query API, so Jaeger UI or Grafana can read it. Newer, fewer public benchmarks |
| Grafana Tempo (monolithic) | No minimum figure found [unmeasured] | 1, plus Grafana for a UI | Docs say local storage is for dev and low-to-moderate volume [doc]. The UI is the extra cost |
| OTel Collector writing to a file | Small | 1 | No UI. Only useful for CI assertions on spans |

### Collector or not

A Collector (`memory_limiter` set to roughly 80% of its limit, per upstream docs [doc]) costs one more pod and one more config to keep in sync. With 5 services and two OTLP backends, direct export is simpler. Revisit when we want tail sampling, or when a backend outage must not slow a service (the SDK's batch exporter already drops rather than blocks).

## Fit with go-kit

go-kit has no tracing package that matches OTel today (the old OpenTracing and Zipkin adapters are the only ones). Three layers carry the spans:

1. **Transport.** HTTP: `otelhttp` handler around the go-kit HTTP server. gRPC: `otelgrpc` stats handler on the gRPC server and client. Both extract the W3C `traceparent` header from the incoming request into `context.Context`, and go-kit already passes that context down.
2. **Endpoint.** One `endpoint.Middleware` in `obs` that starts a span named after the endpoint, records the error, and records a duration histogram. This is the single go-kit-specific piece, about 40 lines.
3. **Service and store.** The service layer starts child spans only where the work is meaningful. Storage: `otelsql` wraps `database/sql` (the SQLite driver sits under it). Valkey: `redisotel` for go-redis, which speaks RESP so it works with Valkey. The exact module paths and versions are not confirmed; check when slice S01 picks libraries.

Logs: put `trace_id` and `span_id` from the context on every JSON log line, so a log line links to its trace.

## Trace context through events and jobs

Queues and streams do not carry HTTP headers, so the context must be carried by hand. The pattern works the same for any broker.

- **Write side.** In the same transaction as the business write, the outbox row stores a `traceparent` column (from `otel.GetTextMapPropagator().Inject` into a `propagation.MapCarrier`). The relay that does `XADD` to the Valkey Stream copies it into a stream field named `traceparent`.
- **Read side.** The consumer builds a `MapCarrier` from the entry's fields, calls `Extract`, and starts its span from that context.
- **Parent or link.** One event with many consumers (todo → notification, todo → media) should start a **new trace per consumer and add a span link** back to the producer, so a slow or retried consumer does not stretch the original request's trace. A 1:1 job (thumbnail for one upload) can be a plain child.
- **Retries and the outbox.** Keep the original `traceparent` on retry so every attempt lands on one trace.
- **Coordination.** The event envelope belongs to the events spike (R01). It should reserve a `traceparent` field (and optional `tracestate`) in the envelope. Message sent to the supervisor with this report.

MinIO: uploads and downloads use pre-signed links, so the client talks to MinIO directly and the server never sees that traffic. We trace the call that signs the link and the confirm-upload call. The thumbnail worker joins the trace through the event, not through MinIO.

## Local dev on k3d

- Two manifests in the Kustomize base: `victoria-metrics` (Deployment, a small PVC or `emptyDir`) and `jaeger` (Deployment, in-memory).
- Services get `OTEL_EXPORTER_OTLP_ENDPOINT` and `OTEL_SERVICE_NAME` from env; no code path to switch backends.
- UIs by `kubectl port-forward` (or the gateway): Jaeger UI for traces, VictoriaMetrics' built-in query page for metrics. Grafana is optional and left out of the baseline.
- Docker compose (non-k8s dev): the same two images.
- For e2e tests: run with the SDK pointed at an in-memory span exporter and assert on span names, so tests need no backend.

## Open choice for the user

**Jaeger or VictoriaTraces for the deployed environment.** The recommendation above starts with Jaeger because it is the well-known path and includes a UI. VictoriaTraces would put metrics and traces under one vendor and is claimed lighter, but it is younger and its numbers are vendor-only. Because export is plain OTLP, we can start with Jaeger and switch with no code change if step 1 shows Jaeger is too heavy.

## Next steps

1. **Measure** (small task, k3d): run the two pods plus a load generator, record RSS and CPU at idle and under k6 load, for Jaeger and for VictoriaTraces. Replaces every `[unmeasured]` and `[vendor]` above.
2. In **S01 (walking skeleton)**: add the `obs` package (SDK setup, endpoint middleware, log correlation) so every later slice inherits it.
3. **S20 and S21** (tracing, metrics) then only add dashboards, span attributes and job/queue metrics.
4. R01 events: reserve `traceparent` in the envelope; confirm outbox stores it.

## Sources

- [VictoriaMetrics vs Prometheus benchmarks (vendor)](https://victoriametrics.com/blog/categories/benchmark/)
- [VictoriaTraces docs](https://docs.victoriametrics.com/victoriatraces/data-ingestion/opentelemetry/)
- [VictoriaTraces vs Jaeger and Tempo, secondhand decision record](https://v-sekai-fire.github.io/manuals/decisions/20260506-observability-stack-victoriatraces.html)
- [Jaeger v2 architecture](https://www.jaegertracing.io/docs/2.8/architecture/)
- [Tempo monolithic deployment](https://grafana.com/docs/tempo/latest/setup/operator/monolithic/)
- [OTel Collector memory limiter](https://pkg.go.dev/go.opentelemetry.io/collector/processor/memorylimiterprocessor)
- [go-kit metrics package](https://pkg.go.dev/github.com/go-kit/kit/metrics)
- [Trace context through message brokers in Go](https://dev.to/kubeshop/implementing-otel-trace-context-propagation-through-message-brokers-with-go-196f)
