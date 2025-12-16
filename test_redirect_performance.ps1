# URL Shortener Redirect Performance Test Script
# This script tests the redirect performance and generates metrics

param(
    [string]$Url = "http://localhost:8080/K20fSh",
    [int]$Requests = 100,
    [int]$Concurrent = 10,
    [int]$Duration = 60
)

Write-Host "🚀 URL Shortener Redirect Performance Test" -ForegroundColor Green
Write-Host "Target URL: $Url" -ForegroundColor Yellow
Write-Host "Requests: $Requests" -ForegroundColor Yellow
Write-Host "Concurrent: $Concurrent" -ForegroundColor Yellow
Write-Host "Duration: $Duration seconds" -ForegroundColor Yellow
Write-Host ""

# Function to test single redirect
function Test-SingleRedirect {
    param([string]$TestUrl)
    
    try {
        $stopwatch = [System.Diagnostics.Stopwatch]::StartNew()
        
        # Make request with redirect handling disabled to measure redirect time
        $response = Invoke-WebRequest -Uri $TestUrl -Method GET -MaximumRedirection 0 -ErrorAction SilentlyContinue
        
        $stopwatch.Stop()
        
        return @{
            StatusCode = $response.StatusCode
            ResponseTime = $stopwatch.ElapsedMilliseconds
            Location = $response.Headers.Location
            Success = ($response.StatusCode -eq 302)
        }
    }
    catch {
        $stopwatch.Stop()
        return @{
            StatusCode = 0
            ResponseTime = $stopwatch.ElapsedMilliseconds
            Location = $null
            Success = $false
            Error = $_.Exception.Message
        }
    }
}

# Function to run performance test
function Start-PerformanceTest {
    param(
        [string]$TestUrl,
        [int]$RequestCount,
        [int]$ConcurrentUsers
    )
    
    Write-Host "🔄 Running performance test..." -ForegroundColor Cyan
    
    $results = @()
    $jobs = @()
    
    # Create concurrent jobs
    for ($i = 0; $i -lt $ConcurrentUsers; $i++) {
        $job = Start-Job -ScriptBlock {
            param($Url, $RequestsPerJob)
            
            $jobResults = @()
            for ($j = 0; $j -lt $RequestsPerJob; $j++) {
                try {
                    $stopwatch = [System.Diagnostics.Stopwatch]::StartNew()
                    $response = Invoke-WebRequest -Uri $Url -Method GET -MaximumRedirection 0 -ErrorAction SilentlyContinue
                    $stopwatch.Stop()
                    
                    $jobResults += @{
                        StatusCode = $response.StatusCode
                        ResponseTime = $stopwatch.ElapsedMilliseconds
                        Success = ($response.StatusCode -eq 302)
                        Timestamp = Get-Date
                    }
                }
                catch {
                    $stopwatch.Stop()
                    $jobResults += @{
                        StatusCode = 0
                        ResponseTime = $stopwatch.ElapsedMilliseconds
                        Success = $false
                        Error = $_.Exception.Message
                        Timestamp = Get-Date
                    }
                }
                
                # Small delay to avoid overwhelming the server
                Start-Sleep -Milliseconds 10
            }
            return $jobResults
        } -ArgumentList $TestUrl, [math]::Ceiling($RequestCount / $ConcurrentUsers)
        
        $jobs += $job
    }
    
    # Wait for all jobs to complete
    Write-Host "⏳ Waiting for test completion..." -ForegroundColor Yellow
    $jobs | Wait-Job | Out-Null
    
    # Collect results
    foreach ($job in $jobs) {
        $jobResults = Receive-Job -Job $job
        $results += $jobResults
        Remove-Job -Job $job
    }
    
    return $results
}

# Function to analyze results
function Show-Results {
    param($TestResults)
    
    $successfulRequests = $TestResults | Where-Object { $_.Success -eq $true }
    $failedRequests = $TestResults | Where-Object { $_.Success -eq $false }
    
    $totalRequests = $TestResults.Count
    $successCount = $successfulRequests.Count
    $failureCount = $failedRequests.Count
    $successRate = if ($totalRequests -gt 0) { ($successCount / $totalRequests) * 100 } else { 0 }
    
    if ($successfulRequests.Count -gt 0) {
        $avgResponseTime = ($successfulRequests | Measure-Object -Property ResponseTime -Average).Average
        $minResponseTime = ($successfulRequests | Measure-Object -Property ResponseTime -Minimum).Minimum
        $maxResponseTime = ($successfulRequests | Measure-Object -Property ResponseTime -Maximum).Maximum
        
        # Calculate percentiles
        $sortedTimes = $successfulRequests | Sort-Object ResponseTime | Select-Object -ExpandProperty ResponseTime
        $p50 = $sortedTimes[[math]::Floor($sortedTimes.Count * 0.5)]
        $p95 = $sortedTimes[[math]::Floor($sortedTimes.Count * 0.95)]
        $p99 = $sortedTimes[[math]::Floor($sortedTimes.Count * 0.99)]
    }
    
    Write-Host ""
    Write-Host "📊 PERFORMANCE TEST RESULTS" -ForegroundColor Green
    Write-Host "=" * 50 -ForegroundColor Green
    Write-Host "Total Requests: $totalRequests" -ForegroundColor White
    Write-Host "Successful: $successCount" -ForegroundColor Green
    Write-Host "Failed: $failureCount" -ForegroundColor Red
    Write-Host "Success Rate: $([math]::Round($successRate, 2))%" -ForegroundColor $(if ($successRate -gt 95) { "Green" } else { "Yellow" })
    Write-Host ""
    
    if ($successfulRequests.Count -gt 0) {
        Write-Host "⏱️  RESPONSE TIMES (milliseconds)" -ForegroundColor Cyan
        Write-Host "-" * 30 -ForegroundColor Cyan
        Write-Host "Average: $([math]::Round($avgResponseTime, 2)) ms" -ForegroundColor White
        Write-Host "Minimum: $minResponseTime ms" -ForegroundColor Green
        Write-Host "Maximum: $maxResponseTime ms" -ForegroundColor Red
        Write-Host "50th Percentile: $p50 ms" -ForegroundColor White
        Write-Host "95th Percentile: $p95 ms" -ForegroundColor Yellow
        Write-Host "99th Percentile: $p99 ms" -ForegroundColor Red
        Write-Host ""
        
        # Performance assessment
        if ($avgResponseTime -lt 10) {
            Write-Host "🚀 EXCELLENT: Average response time < 10ms (likely cache hits)" -ForegroundColor Green
        } elseif ($avgResponseTime -lt 50) {
            Write-Host "✅ GOOD: Average response time < 50ms" -ForegroundColor Green
        } elseif ($avgResponseTime -lt 100) {
            Write-Host "⚠️  ACCEPTABLE: Average response time < 100ms" -ForegroundColor Yellow
        } else {
            Write-Host "❌ SLOW: Average response time > 100ms - needs optimization" -ForegroundColor Red
        }
    }
    
    if ($failedRequests.Count -gt 0) {
        Write-Host "❌ FAILED REQUESTS:" -ForegroundColor Red
        $failedRequests | ForEach-Object {
            Write-Host "  Status: $($_.StatusCode), Error: $($_.Error)" -ForegroundColor Red
        }
    }
}

# Function to test continuously
function Start-ContinuousTest {
    param(
        [string]$TestUrl,
        [int]$DurationSeconds
    )
    
    Write-Host "🔄 Starting continuous test for $DurationSeconds seconds..." -ForegroundColor Cyan
    
    $startTime = Get-Date
    $endTime = $startTime.AddSeconds($DurationSeconds)
    $results = @()
    $requestCount = 0
    
    while ((Get-Date) -lt $endTime) {
        $result = Test-SingleRedirect -TestUrl $TestUrl
        $results += $result
        $requestCount++
        
        if ($requestCount % 10 -eq 0) {
            $elapsed = ((Get-Date) - $startTime).TotalSeconds
            $remaining = $DurationSeconds - $elapsed
            Write-Host "Requests sent: $requestCount, Time remaining: $([math]::Round($remaining, 1))s" -ForegroundColor Yellow
        }
        
        Start-Sleep -Milliseconds 100
    }
    
    return $results
}

# Main execution
Write-Host "🧪 Choose test type:" -ForegroundColor Magenta
Write-Host "1. Quick test (10 requests)" -ForegroundColor White
Write-Host "2. Load test ($Requests requests, $Concurrent concurrent)" -ForegroundColor White
Write-Host "3. Continuous test ($Duration seconds)" -ForegroundColor White
Write-Host "4. Single request test" -ForegroundColor White

$choice = Read-Host "Enter choice (1-4)"

switch ($choice) {
    "1" {
        Write-Host "🚀 Running quick test..." -ForegroundColor Green
        $results = Start-PerformanceTest -TestUrl $Url -RequestCount 10 -ConcurrentUsers 2
        Show-Results -TestResults $results
    }
    "2" {
        Write-Host "🚀 Running load test..." -ForegroundColor Green
        $results = Start-PerformanceTest -TestUrl $Url -RequestCount $Requests -ConcurrentUsers $Concurrent
        Show-Results -TestResults $results
    }
    "3" {
        Write-Host "🚀 Running continuous test..." -ForegroundColor Green
        $results = Start-ContinuousTest -TestUrl $Url -DurationSeconds $Duration
        Show-Results -TestResults $results
    }
    "4" {
        Write-Host "🚀 Running single request test..." -ForegroundColor Green
        $result = Test-SingleRedirect -TestUrl $Url
        
        Write-Host ""
        Write-Host "📊 SINGLE REQUEST RESULT" -ForegroundColor Green
        Write-Host "=" * 30 -ForegroundColor Green
        Write-Host "Status Code: $($result.StatusCode)" -ForegroundColor $(if ($result.Success) { "Green" } else { "Red" })
        Write-Host "Response Time: $($result.ResponseTime) ms" -ForegroundColor White
        Write-Host "Success: $($result.Success)" -ForegroundColor $(if ($result.Success) { "Green" } else { "Red" })
        if ($result.Location) {
            Write-Host "Redirect Location: $($result.Location)" -ForegroundColor Cyan
        }
        if ($result.Error) {
            Write-Host "Error: $($result.Error)" -ForegroundColor Red
        }
    }
    default {
        Write-Host "❌ Invalid choice. Running single request test..." -ForegroundColor Red
        $result = Test-SingleRedirect -TestUrl $Url
        Write-Host "Status: $($result.StatusCode), Time: $($result.ResponseTime)ms, Success: $($result.Success)"
    }
}

Write-Host ""
Write-Host "📈 View your metrics at:" -ForegroundColor Magenta
Write-Host "  • Simple Dashboard: http://localhost:3000/d/url-shortener-redirect-simple" -ForegroundColor Cyan
Write-Host "  • Business Dashboard: http://localhost:3000/d/url-shortener-business" -ForegroundColor Cyan
Write-Host "  • Prometheus Metrics: http://localhost:9090" -ForegroundColor Cyan
Write-Host ""
Write-Host "✅ Test completed!" -ForegroundColor Green
