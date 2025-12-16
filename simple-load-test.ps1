# Simple but effective load test for URL shortener
param(
    [string]$Url = "http://localhost:8080/K20fSh",
    [int]$Requests = 100,
    [int]$Concurrent = 5
)

Write-Host "Simple Load Test for URL Shortener" -ForegroundColor Green
Write-Host "URL: $Url" -ForegroundColor Yellow
Write-Host "Total Requests: $Requests" -ForegroundColor Yellow
Write-Host "Concurrent: $Concurrent" -ForegroundColor Yellow
Write-Host ""

$results = @()
$startTime = Get-Date

# Function to make requests
$scriptBlock = {
    param($TestUrl, $RequestCount)
    
    $localResults = @()
    for ($i = 0; $i -lt $RequestCount; $i++) {
        try {
            $sw = [System.Diagnostics.Stopwatch]::StartNew()
            $response = Invoke-WebRequest -Uri $TestUrl -Method GET -MaximumRedirection 0 -ErrorAction SilentlyContinue
            $sw.Stop()
            
            $localResults += @{
                StatusCode = $response.StatusCode
                ResponseTime = $sw.ElapsedMilliseconds
                Success = ($response.StatusCode -eq 302)
                Timestamp = Get-Date
            }
        }
        catch {
            $sw.Stop()
            $localResults += @{
                StatusCode = 0
                ResponseTime = $sw.ElapsedMilliseconds
                Success = $false
                Error = $_.Exception.Message
                Timestamp = Get-Date
            }
        }
        
        # Progress indicator
        if ($i % 10 -eq 0) {
            Write-Host "." -NoNewline -ForegroundColor Gray
        }
    }
    return $localResults
}

# Start concurrent jobs
Write-Host "Starting $Concurrent concurrent workers..." -ForegroundColor Cyan
$jobs = @()
$requestsPerJob = [math]::Ceiling($Requests / $Concurrent)

for ($i = 0; $i -lt $Concurrent; $i++) {
    $job = Start-Job -ScriptBlock $scriptBlock -ArgumentList $Url, $requestsPerJob
    $jobs += $job
}

Write-Host "Running test" -NoNewline -ForegroundColor Yellow

# Wait for completion
$jobs | Wait-Job | Out-Null

Write-Host ""
Write-Host "Collecting results..." -ForegroundColor Cyan

# Collect all results
foreach ($job in $jobs) {
    $jobResults = Receive-Job -Job $job
    $results += $jobResults
    Remove-Job -Job $job
}

$endTime = Get-Date
$totalDuration = ($endTime - $startTime).TotalSeconds

# Analyze results
$successful = $results | Where-Object { $_.Success -eq $true }
$failed = $results | Where-Object { $_.Success -eq $false }

Write-Host ""
Write-Host "LOAD TEST RESULTS" -ForegroundColor Green
Write-Host "=================" -ForegroundColor Green
Write-Host "Total Duration: $([math]::Round($totalDuration, 2)) seconds" -ForegroundColor White
Write-Host "Total Requests: $($results.Count)" -ForegroundColor White
Write-Host "Successful: $($successful.Count)" -ForegroundColor Green
Write-Host "Failed: $($failed.Count)" -ForegroundColor Red
Write-Host "Requests/sec: $([math]::Round($results.Count / $totalDuration, 2))" -ForegroundColor Cyan

if ($successful.Count -gt 0) {
    $successRate = ($successful.Count / $results.Count) * 100
    Write-Host "Success Rate: $([math]::Round($successRate, 2))%" -ForegroundColor Green
    
    # Response time analysis
    $times = $successful | Select-Object -ExpandProperty ResponseTime | Sort-Object
    $avg = ($times | Measure-Object -Average).Average
    $min = ($times | Measure-Object -Minimum).Minimum
    $max = ($times | Measure-Object -Maximum).Maximum
    
    # Percentiles
    $count = $times.Count
    $p50 = $times[[math]::Floor($count * 0.5)]
    $p90 = $times[[math]::Floor($count * 0.9)]
    $p95 = $times[[math]::Floor($count * 0.95)]
    $p99 = if ($count -gt 10) { $times[[math]::Floor($count * 0.99)] } else { $max }
    
    Write-Host ""
    Write-Host "RESPONSE TIMES (ms)" -ForegroundColor Cyan
    Write-Host "==================" -ForegroundColor Cyan
    Write-Host "Average: $([math]::Round($avg, 2))" -ForegroundColor White
    Write-Host "Minimum: $min" -ForegroundColor Green
    Write-Host "Maximum: $max" -ForegroundColor Red
    Write-Host "50th percentile: $p50" -ForegroundColor White
    Write-Host "90th percentile: $p90" -ForegroundColor Yellow
    Write-Host "95th percentile: $p95" -ForegroundColor Yellow
    Write-Host "99th percentile: $p99" -ForegroundColor Red
    
    # Performance assessment
    Write-Host ""
    Write-Host "PERFORMANCE ASSESSMENT:" -ForegroundColor Magenta
    if ($avg -lt 10) {
        Write-Host "EXCELLENT: Average < 10ms (likely cache hits)" -ForegroundColor Green
    } elseif ($avg -lt 50) {
        Write-Host "GOOD: Average < 50ms" -ForegroundColor Green
    } elseif ($avg -lt 100) {
        Write-Host "ACCEPTABLE: Average < 100ms" -ForegroundColor Yellow
    } else {
        Write-Host "SLOW: Average > 100ms - needs optimization" -ForegroundColor Red
    }
    
    if ($p95 -lt 50) {
        Write-Host "95th percentile is excellent (< 50ms)" -ForegroundColor Green
    } elseif ($p95 -lt 100) {
        Write-Host "95th percentile is good (< 100ms)" -ForegroundColor Yellow
    } else {
        Write-Host "95th percentile needs attention (> 100ms)" -ForegroundColor Red
    }
}

if ($failed.Count -gt 0) {
    Write-Host ""
    Write-Host "ERRORS:" -ForegroundColor Red
    $errorGroups = $failed | Group-Object -Property Error | Sort-Object Count -Descending
    foreach ($group in $errorGroups) {
        Write-Host "  $($group.Name): $($group.Count) occurrences" -ForegroundColor Red
    }
}

Write-Host ""
Write-Host "Monitor your metrics at:" -ForegroundColor Cyan
Write-Host "  Dashboard: http://localhost:3000/d/url-shortener-redirect-simple" -ForegroundColor White
Write-Host "  Prometheus: http://localhost:9090" -ForegroundColor White
