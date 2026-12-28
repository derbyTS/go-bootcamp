## Testing for grpc and rest with gateway with no TLS use server-for-testing.go

```sh
*************************************
ghz --insecure --proto proto/main.proto --call mainapi.Greeter/Greet -d '{"name":"Gracie"}' -c 10 -n 1000 localhost:50051
ghz --insecure --proto proto/main.proto --call mainapi.Greeter/Greet -d '{"name":"Gracie"}' -c 10 -z 20s localhost:50051
wrk -t10 -c20 -d20s --latency -s wrk_benchmarking.lua http://localhost:8080/v1/greet
*************************************
```

## Testing for rest only use server-rest-only.go

```sh
*************************************
wrk -t10 -c20 -d20s --latency -s wrk_benchmarking.lua http://localhost:8000/v1/greet
*************************************
```

## Testing for rest only use server.go

## Required to create cert locally

```bash
openssl req -x509 -newkey rsa:2048 -nodes \
  -keyout key.pem -out cert.pem -days 365 \
  -config openssl.cnf -extensions req_ext
```

```bash
ghz --config benchmark_ghz.json
```

```sh
*************************************
wrk -t10 -c20 -d20s --latency -s wrk_benchmarking.lua https://localhost:8080/v1/greet
*************************************
```

# gRPC vs. `grpc-gateway` vs. REST Benchmark Report

This report consolidates the standardized local load-testing benchmarks conducted on macOS against the same minimal `Greeter/Greet` API (`proto/main.proto`) using **`ghz`** (for gRPC) and **`wrk`** (for HTTP/REST and `grpc-gateway`).

## 1. Test Environment & Tools

- **OS:** macOS (local loopback)
- **Tools:** `ghz` (gRPC load generator), `wrk` (HTTP/REST load generator with `wrk_benchmarking.lua`), `lsof` (port/connection verification)
- **TLS Setup:** Self-signed X.509 certificate with Subject Alternative Names (`DNS.1 = localhost`, `IP.1 = 127.0.0.1`) configured via `openssl.cnf` with `x509_extensions = req_ext`.
- **Scope:** All runs below target the same `Greet` endpoint with minimal overhead so the comparison focuses purely on protocol and gateway behavior.

## 2. Standardized 20-Second Benchmarks (`Greeter/Greet`)

| Setup                              | Tool / Load                     | Protocol / TLS       | Throughput (`req/s`) | Total Requests | Median (`p50`)         | `p90`                  | `p99`        | Max / Slowest | Errors                     |
| :--------------------------------- | :------------------------------ | :------------------- | :------------------- | :------------- | :--------------------- | :--------------------- | :----------- | :------------ | :------------------------- |
| **Pure gRPC** (`:50051`)           | `ghz -c 10 -z 20s`              | gRPC / Plaintext     | **52,752.48**        | 1,054,975      | **0.11 ms**            | **0.18 ms**            | **0.33 ms**  | **7.78 ms**   | 2 (`Canceled` at teardown) |
| **gRPC + TLS** (`:50051`)          | `ghz --config` (`c=100`, `20s`) | gRPC / HTTP/2 + TLS  | **97,023.33**        | 1,940,405      | **0.63 ms**            | **1.14 ms**            | **1.86 ms**  | **8.87 ms**   | 24 (teardown disconnects)  |
| **`grpc-gateway`** (`:8080`)       | `wrk -t10 -c20 -d20s`           | HTTP/1.1 / Plaintext | **49,456.78**        | 994,067        | **0.36 ms** (`364 us`) | **0.60 ms** (`602 us`) | **1.08 ms**  | **156.75 ms** | 0                          |
| **`grpc-gateway` + TLS** (`:8080`) | `wrk -t10 -c20 -d20s`           | HTTPS / TLS          | **50,117.41**        | 1,007,346      | **0.35 ms** (`352 us`) | **0.58 ms** (`582 us`) | **0.92 ms**  | **158.31 ms** | 0                          |
| **Pure REST** (`:8000`)            | `wrk -t10 -c20 -d20s`           | HTTP/1.1 / Plaintext | **42,112.16**        | 842,855        | **0.36 ms** (`364 us`) | **4.61 ms**            | **10.61 ms** | **14.93 ms**  | 0                          |

### Sanity Check Run (Short Baseline)

| Setup                    | Tool / Load                    | Throughput (`req/s`) | Total Requests | Median (`p50`) | `p95`   | `p99`   | Max / Slowest | Status       |
| :----------------------- | :----------------------------- | :------------------- | :------------- | :------------- | :------ | :------ | :------------ | :----------- |
| **Pure gRPC** (`:50051`) | `ghz --insecure -c 10 -n 1000` | 26,342.28            | 1,000          | 0.14 ms        | 0.30 ms | 0.57 ms | 11.07 ms      | 1,000 `[OK]` |

## 3. Key Takeaways

1. **Pure gRPC leads on throughput and tail latency:**
   - At `c=10`, plaintext gRPC (**52.7k req/s**) had a `p99` of **0.33 ms**—faster than the **median** (`0.36 ms`) of both `grpc-gateway` and pure REST.
   - At `c=100` with TLS enabled, gRPC scaled up to **97k req/s** with a tight **8.87 ms** max latency and only ~0.001% teardown disconnect errors at the 20s boundary.
2. **`grpc-gateway` adds minimal overhead:**
   - Despite translating HTTP/JSON to gRPC/Protobuf, `grpc-gateway` hit **49.5k req/s** (plaintext) and **50.1k req/s** (TLS), outperforming pure REST on `p90`/`p99` latency.
   - Both `grpc-gateway` runs showed a single ~157–158 ms max spike, likely from GC pauses or scheduling stalls rather than TLS overhead.
3. **Pure REST degraded at the tail:**
   - Pure REST matched `grpc-gateway` at `p50` (`364 us`), but jumped to **4.61 ms** (`p90`) and **10.61 ms** (`p99`) with ~20% lower throughput than pure gRPC.
4. **Concurrency caveat:**
   - `ghz` ran at `c=10` (plaintext) and `c=100` (TLS), while `wrk` ran at `-t10 -c20`.

## 4. Commands Used

```bash
# gRPC Plaintext (1,000 requests sanity check)
ghz --insecure --proto proto/main.proto --call mainapi.Greeter/Greet -d '{"name":"Gracie"}' -c 10 -n 1000 localhost:50051

# gRPC Plaintext (20s benchmark)
ghz --insecure --proto proto/main.proto --call mainapi.Greeter/Greet -d '{"name":"Gracie"}' -c 10 -z 20s localhost:50051

# gRPC + TLS (20s benchmark, concurrency 100)
ghz --config benchmark_ghz.json

# grpc-gateway Plaintext & TLS (20s benchmark)
wrk -t10 -c20 -d20s --latency -s wrk_benchmarking.lua http://localhost:8080/v1/greet
wrk -t10 -c20 -d20s --latency -s wrk_benchmarking.lua https://localhost:8080/v1/greet

# Pure REST Plaintext (20s benchmark)
wrk -t10 -c20 -d20s --latency -s wrk_benchmarking.lua http://localhost:8000/v1/greet
```

## 5. Next Steps for Fairer Comparisons

- Re-run `ghz` at `concurrency: 20` (both plaintext and TLS) to match `wrk -c20` directly.
- Add a Pure REST + TLS (`https://localhost:8000/v1/greet`) 20s run to complete the TLS matrix.
