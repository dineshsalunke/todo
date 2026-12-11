# Notes R02 — obs

- 6 web searches (standard mode). Found only vendor or secondhand numbers for VM/VictoriaTraces; no Tempo minimum spec; no go-kit OTel bridge; otelsql location conflicting. All marked [vendor]/[unmeasured] in the doc.
- Chose OTel SDK + direct OTLP, VictoriaMetrics + Jaeger all-in-one. Reason: fewest pods (2), no code change to swap backends.
- Dropped go-kit metrics: last release May 2023, no OTel bridge.
- Cross-spike: R01 events must reserve a `traceparent` field in the event envelope.
