# 13. Tracing

<ClientOnly><TraceWaterfall/></ClientOnly>

The proxy sets `X-Laneshift-Request-Id` and a W3C `traceparent` (`00-<32 hex trace>-<16 hex span>-<flags>`). Each lane continues the trace as a child span (new span id, caller's span as parent, flags kept), echoes the request id and its own `traceparent` on the response, and passes both headers to anything it calls. Logs are one JSON object per line carrying `request_id`, `trace_id` and `span_id`. Set `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` to export sampled spans over OTLP/HTTP JSON.
