# WRK Installation and Usage Guide

## Option 1: Install Real WRK (Recommended)

### Windows Installation

#### Method 1: Download Pre-built Binary

1. Download wrk for Windows from: https://github.com/wg/wrk/releases
2. Or use this direct link: https://github.com/wg/wrk/archive/refs/heads/master.zip
3. Extract to a folder (e.g., `C:\tools\wrk\`)
4. Add to PATH or use full path

#### Method 2: Using WSL (Windows Subsystem for Linux)

```bash
# Install WSL if not already installed
wsl --install

# In WSL terminal:
sudo apt update
sudo apt install wrk

# Test installation
wrk --version
```

#### Method 3: Using Docker

```bash
docker run --rm -it --network host williamyeh/wrk --version
```

## Option 2: Use Our PowerShell Alternative (Available Now)

Run our wrk-style test script:

```powershell
# Basic test (30 seconds, 4 threads, 10 connections)
.\wrk-style-test.ps1

# Custom parameters
.\wrk-style-test.ps1 -Url "http://localhost:8080/K20fSh" -Threads 8 -Connections 20 -Duration 60
```

## WRK Usage Examples

### Basic Redirect Performance Test

```bash
# Test for 30 seconds with 4 threads and 10 connections
wrk -t4 -c10 -d30s http://localhost:8080/K20fSh

# More aggressive test
wrk -t8 -c50 -d60s http://localhost:8080/K20fSh

# Light test
wrk -t2 -c5 -d10s http://localhost:8080/K20fSh
```

### Advanced WRK with Lua Scripting

Create `redirect-test.lua`:

```lua
-- Lua script for testing redirects
wrk.method = "GET"
wrk.headers["User-Agent"] = "wrk-redirect-test"

-- Track redirect responses
local redirect_count = 0
local error_count = 0

function response(status, headers, body)
    if status == 302 then
        redirect_count = redirect_count + 1
    else
        error_count = error_count + 1
    end
end

function done(summary, latency, requests)
    print("Redirect responses: " .. redirect_count)
    print("Error responses: " .. error_count)
    print("Success rate: " .. string.format("%.2f%%", (redirect_count / (redirect_count + error_count)) * 100))
end
```

Run with Lua script:

```bash
wrk -t4 -c10 -d30s -s redirect-test.lua http://localhost:8080/K20fSh
```

## Expected WRK Output

```
Running 30s test @ http://localhost:8080/K20fSh
  4 threads and 10 connections
  Thread Stats   Avg      Stdev     Max   +/- Stdev
    Latency    15.20ms    8.45ms  89.33ms   68.25%
    Req/Sec   165.42     45.23   250.00     71.25%
  19834 requests in 30.10s, 4.23MB read
  Non-2xx or 3xx responses: 0
Requests/sec: 659.14
Transfer/sec: 144.12KB
```

## Performance Benchmarks

### Excellent Performance

- **Latency Average**: < 10ms
- **Requests/sec**: > 1000 RPS
- **Success Rate**: > 99%

### Good Performance

- **Latency Average**: 10-50ms
- **Requests/sec**: 200-1000 RPS
- **Success Rate**: > 95%

### Needs Optimization

- **Latency Average**: > 100ms
- **Requests/sec**: < 100 RPS
- **Success Rate**: < 90%

## Monitoring During Tests

While running wrk tests, monitor:

1. **Grafana Dashboard**: http://localhost:3000/d/url-shortener-redirect-simple
2. **Prometheus Metrics**: http://localhost:9090
3. **Application Logs**: Check for errors
4. **System Resources**: CPU, Memory, Network

## Key Metrics to Watch

### In Prometheus:

```promql
# Request rate
rate(url_shortener_http_requests_total{route="/{shortCode}"}[1m])

# Response time percentiles
histogram_quantile(0.95, rate(url_shortener_http_request_duration_seconds_bucket{route="/{shortCode}"}[5m]))

# Error rate
rate(url_shortener_http_requests_total{route="/{shortCode}",status_code!="302"}[1m])

# Cache hit ratio
rate(url_shortener_business_redirects_total{source="cache"}[1m]) / rate(url_shortener_business_redirects_total[1m])
```

## Test Scenarios

### 1. Baseline Test (Light Load)

```bash
wrk -t2 -c5 -d30s http://localhost:8080/K20fSh
```

### 2. Normal Load Test

```bash
wrk -t4 -c20 -d60s http://localhost:8080/K20fSh
```

### 3. Stress Test

```bash
wrk -t8 -c100 -d120s http://localhost:8080/K20fSh
```

### 4. Spike Test

```bash
wrk -t12 -c200 -d30s http://localhost:8080/K20fSh
```

## Troubleshooting

### High Latency Issues

- Check database connection pool
- Monitor Redis performance
- Check network latency
- Review application logs

### Low RPS Issues

- Increase connection pool size
- Check for database locks
- Monitor CPU/Memory usage
- Optimize database queries

### High Error Rate

- Check URL exists in database
- Verify Redis connectivity
- Check application logs for errors
- Monitor database health
