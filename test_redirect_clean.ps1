# Simple Redirect Performance Test
# Quick test for URL: http://localhost:8080/K20fSh

$url = "http://localhost:8080/K20fSh"

Write-Host "Testing URL Redirect Performance" -ForegroundColor Green
Write-Host "Target: $url" -ForegroundColor Yellow
Write-Host ""

# Test 1: Single request
Write-Host "1. Single Request Test" -ForegroundColor Cyan
$stopwatch = [System.Diagnostics.Stopwatch]::StartNew()

try {
    $response = Invoke-WebRequest -Uri $url -Method GET -MaximumRedirection 0 -ErrorAction SilentlyContinue
    $stopwatch.Stop()
    
    Write-Host "Status Code: $($response.StatusCode)" -ForegroundColor Green
    Write-Host "Response Time: $($stopwatch.ElapsedMilliseconds) ms" -ForegroundColor White
    Write-Host "Redirect Location: $($response.Headers.Location)" -ForegroundColor Cyan
    
    if ($response.StatusCode -eq 302) {
        Write-Host "SUCCESS: Redirect working properly!" -ForegroundColor Green
    } else {
        Write-Host "WARNING: Expected 302, got $($response.StatusCode)" -ForegroundColor Yellow
    }
}
catch {
    $stopwatch.Stop()
    Write-Host "ERROR: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "Time to error: $($stopwatch.ElapsedMilliseconds) ms" -ForegroundColor White
}

Write-Host ""

# Test 2: Multiple requests
Write-Host "2. Multiple Requests Test (10 requests)" -ForegroundColor Cyan
$times = @()
$successes = 0
$failures = 0

for ($i = 1; $i -le 10; $i++) {
    $sw = [System.Diagnostics.Stopwatch]::StartNew()
    
    try {
        $resp = Invoke-WebRequest -Uri $url -Method GET -MaximumRedirection 0 -ErrorAction SilentlyContinue
        $sw.Stop()
        
        if ($resp.StatusCode -eq 302) {
            $successes++
            $times += $sw.ElapsedMilliseconds
            Write-Host "  Request $i : SUCCESS - $($sw.ElapsedMilliseconds) ms" -ForegroundColor Green
        } else {
            $failures++
            Write-Host "  Request $i : FAILED Status $($resp.StatusCode) - $($sw.ElapsedMilliseconds) ms" -ForegroundColor Red
        }
    }
    catch {
        $sw.Stop()
        $failures++
        Write-Host "  Request $i : ERROR - $($sw.ElapsedMilliseconds) ms" -ForegroundColor Red
    }
    
    Start-Sleep -Milliseconds 100
}

Write-Host ""
Write-Host "SUMMARY" -ForegroundColor Magenta
Write-Host "==============================" -ForegroundColor Magenta
Write-Host "Successful: $successes/10" -ForegroundColor Green
Write-Host "Failed: $failures/10" -ForegroundColor Red

if ($times.Count -gt 0) {
    $avg = ($times | Measure-Object -Average).Average
    $min = ($times | Measure-Object -Minimum).Minimum
    $max = ($times | Measure-Object -Maximum).Maximum
    
    Write-Host "Average Time: $([math]::Round($avg, 2)) ms" -ForegroundColor White
    Write-Host "Min Time: $min ms" -ForegroundColor Green
    Write-Host "Max Time: $max ms" -ForegroundColor Yellow
    
    # Performance assessment
    if ($avg -lt 5) {
        Write-Host "EXCELLENT: Very fast (likely cache hit)" -ForegroundColor Green
    } elseif ($avg -lt 20) {
        Write-Host "GOOD: Fast response" -ForegroundColor Green
    } elseif ($avg -lt 50) {
        Write-Host "ACCEPTABLE: Moderate response" -ForegroundColor Yellow
    } else {
        Write-Host "SLOW: Needs optimization" -ForegroundColor Red
    }
}

Write-Host ""
Write-Host "Check your dashboards:" -ForegroundColor Cyan
Write-Host "  Simple Dashboard: http://localhost:3000/d/url-shortener-redirect-simple" -ForegroundColor White
Write-Host "  Prometheus: http://localhost:9090" -ForegroundColor White
