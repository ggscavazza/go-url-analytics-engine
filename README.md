<div align="center">

# `go-url-analytics-engine` — High-Throughput URL Shortener & Click Telemetry (Go)

**Base62 Short Codes · Async Buffered Channels · Batch Flusher · Graceful Shutdown · Unsafe Scheme Validation**

[![CI](https://img.shields.io/badge/CI-GitHub%20Actions-2088FF?style=flat-square&logo=githubactions&logoColor=white)](./.github/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)

</div>

---

## 🇺🇸 English
Senior Go URL shortener decoupling redirect latency from click analytics via buffered channels and periodic batch flushing, with URL scheme validation (`http`/`https` only) and graceful shutdown draining pending events.

```bash
go test -race ./...
go run ./cmd/shortener   # http://localhost:8092
```

## 🇵🇹/🇧🇷 Português
Encurtador de URLs de alta vazão em Go que desacopla o redirect HTTP da telemetria de cliques usando *buffered channels* e *batch flusher*, com validação de esquema (`http`/`https`) e *graceful shutdown*.

```bash
go test -race ./...
go run ./cmd/shortener   # http://localhost:8092
```
