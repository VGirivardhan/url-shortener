# Working Multi-URL Redirect Test
# Creates URLs and tests redirects properly

param(
    [int]$RequestsPerURL = 3
)

$baseURL = "http://localhost:8080"
$apiURL = "$baseURL/api/urls"

# Test destinations with alphanumeric codes only
$testDestinations = @(
    @{ Name = "Google"; URL = "https://www.google.com"; Code = "google1" },
    @{ Name = "LinkedIn"; URL = "https://www.linkedin.com"; Code = "linkedin1" },
    @{ Name = "GitHub"; URL = "https://github.com"; Code = "github1" },
    @{ Name = "YouTube"; URL = "https://www.youtube.com"; Code = "youtube1" },
    @{ Name = "Amazon"; URL = "https://www.amazon.com"; Code = "amazon1" },
    @{ Name = "Wikipedia"; URL = "https://www.wikipedia.org"; Code = "wiki1" },
    @{ Name = "StackOverflow"; URL = "https://stackoverflow.com"; Code = "stack1" },
    @{ Name = "Medium"; URL = "https://medium.com"; Code = "medium1" }
)

Write-Host "Multi-URL Redirect Performance Test" -ForegroundColor Green
Write-Host "===================================" -ForegroundColor Green
Write-Host ""

# Step 1: Create or verify URLs
Write-Host "STEP 1: Creating/Verifying URLs" -ForegroundColor Cyan
Write-Host "===============================" -ForegroundColor Cyan

$testURLs = @()

foreach ($dest in $testDestinations) {
    Write-Host "Processing: $($dest.Name) -> $($dest.URL)" -ForegroundColor Yellow
    
    $body = @{
        original_url = $dest.URL
        custom_code = $dest.Code
    } | ConvertTo-Json
    
    try {
        $response = Invoke-RestMethod -Uri $apiURL -Method POST -Body $body -ContentType "application/json"
        
        if ($response.url) {
            # Successful creation
            $testURLs += @{
                Name = $dest.Name
                OriginalURL = $dest.URL
                ShortCode = $response.url.short_code
                ShortURL = $response.url.short_url
                Status = "Created"
            }
            Write-Host "  SUCCESS: Created $($response.url.short_url)" -ForegroundColor Green
        } elseif ($response.error) {
            # Handle API error response
            if ($response.error -like "*already exists*") {
                # URL already exists, use it
                $shortURL = "$baseURL/$($dest.Code)"
                $testURLs += @{
                    Name = $dest.Name
                    OriginalURL = $dest.URL
                    ShortCode = $dest.Code
                    ShortURL = $shortURL
                    Status = "Existing"
                }
                Write-Host "  EXISTS: Using existing $shortURL" -ForegroundColor Yellow
            } else {
                Write-Host "  ERROR: $($response.error)" -ForegroundColor Red
            }
        } else {
            Write-Host "  ERROR: Unexpected response format" -ForegroundColor Red
        }
    }
    catch {
        $errorMessage = $_.Exception.Message
        Write-Host "  ERROR: $errorMessage" -ForegroundColor Red
    }
    
    Start-Sleep -Milliseconds 200
}

Write-Host ""
Write-Host "URLs to test:" -ForegroundColor Green
foreach ($url in $testURLs) {
    Write-Host "  $($url.Name): $($url.ShortURL) [$($url.Status)]" -ForegroundColor White
}

# Step 2: Test redirects
Write-Host ""
Write-Host "STEP 2: Testing Redirect Performance" -ForegroundColor Cyan
Write-Host "====================================" -ForegroundColor Cyan

$allResults = @()

foreach ($url in $testURLs) {
    Write-Host ""
    Write-Host "Testing $($url.Name)" -ForegroundColor Yellow
    Write-Host "URL: $($url.ShortURL)" -ForegroundColor Gray
    Write-Host "Expected: $($url.OriginalURL)" -ForegroundColor Gray
    
    $urlResults = @()
    
    for ($i = 1; $i -le $RequestsPerURL; $i++) {
        try {
            $stopwatch = [System.Diagnostics.Stopwatch]::StartNew()
            $response = Invoke-WebRequest -Uri $url.ShortURL -Method GET -MaximumRedirection 0 -ErrorAction SilentlyContinue
            $stopwatch.Stop()
            
            $success = ($response.StatusCode -eq 302) -and ($response.Headers.Location -eq $url.OriginalURL)
            
            $result = @{
                URLName = $url.Name
                RequestNum = $i
                StatusCode = $response.StatusCode
                ResponseTime = $stopwatch.ElapsedMilliseconds
                RedirectLocation = $response.Headers.Location
                ExpectedLocation = $url.OriginalURL
                Success = $success
            }
            
            $urlResults += $result
            $allResults += $result
            
            if ($success) {
                Write-Host "  Request $i : SUCCESS - $($stopwatch.ElapsedMilliseconds)ms" -ForegroundColor Green
            } else {
                Write-Host "  Request $i : MISMATCH - $($stopwatch.ElapsedMilliseconds)ms" -ForegroundColor Yellow
                Write-Host "    Got: $($response.Headers.Location)" -ForegroundColor Gray
            }
        }
        catch {
            $result = @{
                URLName = $url.Name
                RequestNum = $i
                StatusCode = 0
                ResponseTime = 0
                RedirectLocation = $null
                ExpectedLocation = $url.OriginalURL
                Success = $false
                Error = $_.Exception.Message
            }
            
            $urlResults += $result
            $allResults += $result
            
            Write-Host "  Request $i : ERROR - $($_.Exception.Message)" -ForegroundColor Red
        }
        
        Start-Sleep -Milliseconds 100
    }
    
    # URL summary
    $successful = $urlResults | Where-Object { $_.Success -eq $true }
    if ($successful.Count -gt 0) {
        $avgTime = ($successful | Measure-Object -Property ResponseTime -Average).Average
        $minTime = ($successful | Measure-Object -Property ResponseTime -Minimum).Minimum
        $maxTime = ($successful | Measure-Object -Property ResponseTime -Maximum).Maximum
        
        Write-Host "  Summary: $($successful.Count)/$($urlResults.Count) successful" -ForegroundColor Green
        Write-Host "  Timing: Avg $([math]::Round($avgTime, 1))ms (Range: $minTime-$maxTime ms)" -ForegroundColor White
    } else {
        Write-Host "  Summary: 0/$($urlResults.Count) successful" -ForegroundColor Red
    }
}

# Step 3: Overall analysis
Write-Host ""
Write-Host "OVERALL RESULTS" -ForegroundColor Green
Write-Host "===============" -ForegroundColor Green

$totalRequests = $allResults.Count
$successfulRequests = $allResults | Where-Object { $_.Success -eq $true }
$failedRequests = $allResults | Where-Object { $_.Success -eq $false }

Write-Host "Total Requests: $totalRequests" -ForegroundColor White
Write-Host "Successful: $($successfulRequests.Count)" -ForegroundColor Green
Write-Host "Failed: $($failedRequests.Count)" -ForegroundColor Red

if ($totalRequests -gt 0) {
    $successRate = ($successfulRequests.Count / $totalRequests) * 100
    Write-Host "Success Rate: $([math]::Round($successRate, 1))%" -ForegroundColor $(if ($successRate -gt 90) { "Green" } elseif ($successRate -gt 70) { "Yellow" } else { "Red" })
}

# Performance analysis
if ($successfulRequests.Count -gt 0) {
    Write-Host ""
    Write-Host "PERFORMANCE ANALYSIS" -ForegroundColor Cyan
    Write-Host "====================" -ForegroundColor Cyan
    
    $allTimes = $successfulRequests | ForEach-Object { $_.ResponseTime }
    $overallAvg = ($allTimes | Measure-Object -Average).Average
    $overallMin = ($allTimes | Measure-Object -Minimum).Minimum
    $overallMax = ($allTimes | Measure-Object -Maximum).Maximum
    
    # Calculate percentiles
    $sortedTimes = $allTimes | Sort-Object
    $count = $sortedTimes.Count
    $p50 = $sortedTimes[[math]::Floor($count * 0.5)]
    $p95 = $sortedTimes[[math]::Floor($count * 0.95)]
    
    Write-Host "Overall Performance:" -ForegroundColor White
    Write-Host "  Average: $([math]::Round($overallAvg, 1)) ms" -ForegroundColor White
    Write-Host "  Range: $overallMin - $overallMax ms" -ForegroundColor White
    Write-Host "  50th percentile: $p50 ms" -ForegroundColor White
    Write-Host "  95th percentile: $p95 ms" -ForegroundColor White
    
    # Per-URL performance
    Write-Host ""
    Write-Host "Per-URL Performance:" -ForegroundColor White
    $urlGroups = $successfulRequests | Group-Object URLName
    foreach ($group in $urlGroups | Sort-Object Name) {
        $times = $group.Group | ForEach-Object { $_.ResponseTime }
        $avg = ($times | Measure-Object -Average).Average
        $min = ($times | Measure-Object -Minimum).Minimum
        $max = ($times | Measure-Object -Maximum).Maximum
        
        Write-Host "  $($group.Name.PadRight(12)): Avg $([math]::Round($avg, 1).ToString().PadLeft(4))ms (Range: $min-$max ms)" -ForegroundColor Gray
    }
    
    # Performance assessment
    Write-Host ""
    Write-Host "PERFORMANCE ASSESSMENT:" -ForegroundColor Yellow
    if ($overallAvg -lt 20) {
        Write-Host "EXCELLENT: Average response time < 20ms" -ForegroundColor Green
    } elseif ($overallAvg -lt 50) {
        Write-Host "GOOD: Average response time < 50ms" -ForegroundColor Green
    } elseif ($overallAvg -lt 100) {
        Write-Host "ACCEPTABLE: Average response time < 100ms" -ForegroundColor Yellow
    } else {
        Write-Host "SLOW: Average response time > 100ms - needs optimization" -ForegroundColor Red
    }
}

Write-Host ""
Write-Host "Monitor your metrics:" -ForegroundColor Cyan
Write-Host "  Dashboard: http://localhost:3000/d/url-shortener-redirect-simple" -ForegroundColor White
Write-Host "  Prometheus: http://localhost:9090" -ForegroundColor White
Write-Host ""
Write-Host "Test completed! Generated $totalRequests redirect requests across $($testURLs.Count) URLs." -ForegroundColor Green
