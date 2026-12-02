$parentDir = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)

$repos = @(
    @{ Dir = "campushub-web-gateway"; Url = "https://github.com/sarpyuksel/campushub-web-gateway.git" },
    @{ Dir = "campushub-auth-service"; Url = "https://github.com/campushub-Authentication-Service/campushub-auth-service.git" },
    @{ Dir = "campushub-club-event-service"; Url = "https://github.com/zeynep-baskurt/campushub-club-event-service.git" },
    @{ Dir = "campushub-ai-service"; Url = "https://github.com/kaderterik/campushub-ai-service.git" },
    @{ Dir = "campushub-live-data-service"; Url = "https://github.com/Ikbalbegumer/campushub-live-data-service.git" }
)

Push-Location $parentDir
try {
    foreach ($repo in $repos) {
        if (Test-Path $repo.Dir) {
            Write-Host "[SKIP] $($repo.Dir) zaten mevcut." -ForegroundColor Cyan
        } else {
            Write-Host "[CLONE] $($repo.Url) -> $($repo.Dir)" -ForegroundColor Green
            git clone $repo.Url $repo.Dir
        }
    }
} finally {
    Pop-Location
}
