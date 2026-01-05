📦 Order Services – OpenTelemetry Observability Stack

A production-grade demo showing how to instrument a Go microservice with OpenTelemetry, export traces to Jaeger, and forward telemetry to Sumo Logic using the OpenTelemetry Collector.

This project demonstrates the same architecture used by modern SRE teams at companies like Stripe, GitLab, and Atlassian.# Uber Order

🧱 Architecture
```
+-------------------+
|   order-api       |
|  (Go + OTEL SDK)  |
+---------+---------+
          |
          |  OTLP (gRPC 4317)
          v
+-------------------+
|  otel-collector   |
|                   |
|  - OTLP Receiver  |
|  - Batch / Retry  |
|  - Exporters      |
+---------+---------+
          |
          |  OTLP
          v
+-------------------+        +----------------------+
|      Jaeger       |        |     Sumo Logic       |
|  (Local tracing)  |        |  (SaaS observability)|
|  localhost:16686  |        |  Traces + Logs       |
+-------------------+        +----------------------+
```
🚀 What this stack gives you

| Capability          | How                                          |
| ------------------- | -------------------------------------------- |
| Distributed tracing | Go → OTEL → Collector → Jaeger               |
| SaaS observability  | Go → Collector → Sumo                        |
| Trace correlation   | `trace_id` propagated across spans           |
| Future-proof        | Uses OTLP, not legacy exporters              |
| Production-grade    | Same architecture used in Kubernetes & cloud |

📂 Project Structure
```
.
├── cmd/api/
│   └── main.go          # Go HTTP server + OTEL setup
├── createOrder.go      # Business logic + spans
├── otel-config.yaml    # OpenTelemetry Collector
├── docker-compose.yaml
├── Dockerfile
└── README.md
```

🧠 How it works
1️⃣ The Go service

The order-api service is instrumented with:

OpenTelemetry SDK

HTTP middleware (otelhttp)

Manual business spans

Every request produces a trace like:

```
GET /orders
  └── CreateOrder
        └── OrderCreated (event)
```

2️⃣ The OpenTelemetry Collector

The Collector is the telemetry router.

It:

Receives OTLP from the Go app

Buffers, retries, batches

Exports to:

- Jaeger (local)

- Sumo Logic (SaaS)

This decouples your app from vendors.

3️⃣ Jaeger

Jaeger gives you:

- Local UI
- Service maps
- Span timelines

Debugging

Access at:
```
http://localhost:16686
```

4️⃣ Sumo Logic

Sumo gives you:

- Traces
- Logs
- Dashboards
- Alerts
- Long-term retention

The Collector sends:

```
Traces → Sumo OTLP endpoint
Logs → Sumo HTTP endpoint
```

🐳 Running the stack

```
docker compose down
docker compose up --build
```

Or execute `./script.sh` which contains:

```
docker compose down
docker compose up --build
docker compose up
```


Generate traffic:

```
curl http://localhost:8080/orders
```


Open Jaeger:

```
http://localhost:16686
```

Select:

Service: order-api

🔍 What to look for in Jaeger

You should see:

```
GET /orders
  └── CreateOrder
        └── OrderCreated
```

With ~100ms latency.
