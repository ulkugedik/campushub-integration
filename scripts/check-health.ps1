$services = @(
    @{ Name = "Gateway"; Url = "http://localhost:8000/health" },
    @{ Name = "Auth Service"; Url = "http://localhost:8002/health" },
    @{ Name = "Club/Event Service"; Url = "http://localhost:8003/health" },
    @{ Name = "Registration Service"; Url = "http://localhost:8004/health" },
    @{ Name = "AI Service"; Url = "http://localhost:8005/health" },
    @{ Name = "Live Data Service"; Url = "http://localhost:8080/health" }
)

foreach ($svc in $services) {
    try {
        $resp = Invoke-WebRequest -Uri $svc.Url -TimeoutSec 3 -UseBasicParsing
        Write-Host "[OK] $($svc.Name) ($($svc.Url)) -> HTTP $($resp.StatusCode): $($resp.Content)" -ForegroundColor Green
    } catch {
        Write-Host "[DOWN] $($svc.Name) ($($svc.Url)) -> $($_.Exception.Message)" -ForegroundColor Yellow
    }
}
