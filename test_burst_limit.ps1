# Test Burst Limit - Send enough requests to trigger rate limiting
param(
    [string]$BaseUrl = "http://localhost:8080",
    [int]$RequestCount = 120  # More than burst limit of 100
)

Write-Host "Burst Limit Test" -ForegroundColor Green
Write-Host "================" -ForegroundColor Green
Write-Host "Sending $RequestCount rapid requests to trigger burst protection..." -ForegroundColor Yellow
Write-Host ""

$testPayload = @{
    original_url = "https://www.example.com/burst-test-$(Get-Random)"
} | ConvertTo-Json

$successCount = 0
$blockedCount = 0

for ($i = 1; $i -le $RequestCount; $i++) {
    try {
        $response = Invoke-WebRequest -Uri "$BaseUrl/api/urls" -Method POST -Body $testPayload -ContentType "application/json" -TimeoutSec 3
        $successCount++
        
        if ($i % 10 -eq 0) {
            $remaining = $response.Headers['X-RateLimit-Remaining']
            Write-Host "Request $i - SUCCESS (Remaining: $remaining)" -ForegroundColor Green
        } else {
            Write-Host "." -NoNewline -ForegroundColor Green
        }
    } catch {
        $statusCode = 0
        if ($_.Exception.Response) {
            $statusCode = $_.Exception.Response.StatusCode.value__
        }
        
        if ($statusCode -eq 429) {
            $blockedCount++
            if ($blockedCount -eq 1) {
                Write-Host ""
                Write-Host "RATE LIMITING TRIGGERED!" -ForegroundColor Yellow
            }
            Write-Host "Request $i - RATE LIMITED (429)" -ForegroundColor Yellow
        } else {
            Write-Host "Request $i - ERROR ($statusCode)" -ForegroundColor Red
        }
    }
    
    Start-Sleep -Milliseconds 50  # Very rapid requests
}

Write-Host ""
Write-Host ""
Write-Host "BURST TEST RESULTS" -ForegroundColor Green
Write-Host "==================" -ForegroundColor Green
Write-Host "Total Requests Sent: $RequestCount" -ForegroundColor White
Write-Host "Successful Requests: $successCount" -ForegroundColor Green
Write-Host "Rate Limited Requests: $blockedCount" -ForegroundColor Yellow
Write-Host ""

if ($blockedCount -gt 0) {
    Write-Host "SUCCESS: Rate limiting is working!" -ForegroundColor Green
    Write-Host "- Burst protection activated after ~$successCount requests" -ForegroundColor White
} else {
    Write-Host "INFO: No rate limiting triggered" -ForegroundColor Yellow
    Write-Host "- Your burst limit might be higher than $RequestCount" -ForegroundColor White
}
