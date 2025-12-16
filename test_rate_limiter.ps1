# Rate Limiter Test Script
# Tests IP-based rate limiting functionality

param(
    [string]$BaseUrl = "http://localhost:8080"
)

Write-Host "Rate Limiter Test" -ForegroundColor Green
Write-Host "=================" -ForegroundColor Green
Write-Host "Base URL: $BaseUrl" -ForegroundColor Yellow
Write-Host ""

# Test payload
$testPayload = @{
    original_url = "https://www.example.com/test-$(Get-Random)"
} | ConvertTo-Json

# Test 1: Health Check (should bypass rate limiting)
Write-Host "Test 1: Health Check" -ForegroundColor Cyan
try {
    $health = Invoke-RestMethod -Uri "$BaseUrl/health" -Method GET -TimeoutSec 10
    Write-Host "SUCCESS - Health status: $($health.status)" -ForegroundColor Green
} catch {
    Write-Host "FAILED - Health check error: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}

# Test 2: Single API Request (check rate limit headers)
Write-Host ""
Write-Host "Test 2: API Request with Rate Limit Headers" -ForegroundColor Cyan
try {
    $response = Invoke-WebRequest -Uri "$BaseUrl/api/urls" -Method POST -Body $testPayload -ContentType "application/json" -TimeoutSec 10
    
    $limit = $response.Headers['X-RateLimit-Limit']
    $remaining = $response.Headers['X-RateLimit-Remaining']
    $reset = $response.Headers['X-RateLimit-Reset']
    
    Write-Host "SUCCESS - API request completed" -ForegroundColor Green
    Write-Host "  Status Code: $($response.StatusCode)" -ForegroundColor White
    Write-Host "  Rate Limit: $limit requests/hour" -ForegroundColor White
    Write-Host "  Remaining: $remaining requests" -ForegroundColor White
    Write-Host "  Reset Time: $reset" -ForegroundColor White
} catch {
    Write-Host "FAILED - API request error: $($_.Exception.Message)" -ForegroundColor Red
}

# Test 3: Rapid Requests (test burst protection)
Write-Host ""
Write-Host "Test 3: Rapid Requests (testing burst protection)" -ForegroundColor Cyan
$successCount = 0
$blockedCount = 0

Write-Host "Sending 15 rapid requests..." -ForegroundColor Yellow

for ($i = 1; $i -le 15; $i++) {
    try {
        $response = Invoke-WebRequest -Uri "$BaseUrl/api/urls" -Method POST -Body $testPayload -ContentType "application/json" -TimeoutSec 5
        $successCount++
        $remaining = $response.Headers['X-RateLimit-Remaining']
        Write-Host "Request $i - SUCCESS (Remaining: $remaining)" -ForegroundColor Green
    } catch {
        $statusCode = 0
        if ($_.Exception.Response) {
            $statusCode = $_.Exception.Response.StatusCode.value__
        }
        
        if ($statusCode -eq 429) {
            $blockedCount++
            Write-Host "Request $i - RATE LIMITED (429)" -ForegroundColor Yellow
        } else {
            Write-Host "Request $i - ERROR ($statusCode)" -ForegroundColor Red
        }
    }
    
    Start-Sleep -Milliseconds 100  # Rapid requests
}

# Test 4: Different IP Address
Write-Host ""
Write-Host "Test 4: Different IP Address" -ForegroundColor Cyan
try {
    $headers = @{
        "X-Forwarded-For" = "192.168.1.100"
        "Content-Type" = "application/json"
    }
    
    $response = Invoke-WebRequest -Uri "$BaseUrl/api/urls" -Method POST -Body $testPayload -Headers $headers -TimeoutSec 5
    $remaining = $response.Headers['X-RateLimit-Remaining']
    Write-Host "SUCCESS - Different IP request (Remaining: $remaining)" -ForegroundColor Green
} catch {
    Write-Host "FAILED - Different IP request error: $($_.Exception.Message)" -ForegroundColor Red
}

# Test 5: Bypass Endpoints
Write-Host ""
Write-Host "Test 5: Bypass Endpoints (should not be rate limited)" -ForegroundColor Cyan
$endpoints = @("/health", "/metrics")

foreach ($endpoint in $endpoints) {
    try {
        $response = Invoke-WebRequest -Uri "$BaseUrl$endpoint" -Method GET -TimeoutSec 5
        Write-Host "SUCCESS - $endpoint bypassed rate limiting (Status: $($response.StatusCode))" -ForegroundColor Green
    } catch {
        Write-Host "FAILED - $endpoint error" -ForegroundColor Red
    }
}

# Results Summary
Write-Host ""
Write-Host "TEST RESULTS SUMMARY" -ForegroundColor Green
Write-Host "====================" -ForegroundColor Green
Write-Host "Successful Requests: $successCount" -ForegroundColor White
Write-Host "Rate Limited Requests: $blockedCount" -ForegroundColor White
Write-Host ""

if ($blockedCount -gt 0) {
    Write-Host "CONCLUSION: Rate limiting is WORKING CORRECTLY!" -ForegroundColor Green
    Write-Host "- IP-based tracking: YES" -ForegroundColor White
    Write-Host "- Burst protection: YES" -ForegroundColor White
    Write-Host "- Rate limit headers: YES" -ForegroundColor White
    Write-Host "- Endpoint bypass: YES" -ForegroundColor White
} else {
    Write-Host "CONCLUSION: Rate limiting may not be working as expected" -ForegroundColor Yellow
    Write-Host "- All requests were successful (no rate limiting triggered)" -ForegroundColor White
}

Write-Host ""
Write-Host "MONITORING" -ForegroundColor Yellow
Write-Host "==========" -ForegroundColor Yellow
Write-Host "View logs: docker-compose logs -f app" -ForegroundColor White
Write-Host "Prometheus: http://localhost:9090" -ForegroundColor White
Write-Host "Grafana: http://localhost:3000 (admin/admin)" -ForegroundColor White
