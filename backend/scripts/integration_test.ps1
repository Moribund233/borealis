# Borealis Backend Integration Test
# 启动服务端并验证公开 API 接口

param(
    [string]$BaseUrl = "http://localhost:8080",
    [int]$WaitSeconds = 3
)

$ErrorActionPreference = "Stop"
$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$backendDir = Resolve-Path (Join-Path $scriptDir "..")
$serverExe = Join-Path $backendDir "bin\server.exe"

function Build-Server {
    Write-Host "[INFO] Building server..." -ForegroundColor Cyan
    Set-Location $backendDir
    go build -o $serverExe .\cmd\server\main.go
    if ($LASTEXITCODE -ne 0) {
        throw "Server build failed"
    }
}

function Start-Server {
    Write-Host "[INFO] Starting server..." -ForegroundColor Cyan
    $proc = Start-Process -FilePath $serverExe -WorkingDirectory $backendDir -PassThru -WindowStyle Hidden
    Start-Sleep -Seconds $WaitSeconds
    return $proc
}

function Stop-Server($proc) {
    if ($proc -and !$proc.HasExited) {
        Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue
        Write-Host "[INFO] Server stopped" -ForegroundColor Cyan
    }
}

function Test-Endpoint($path, $expectedContains) {
    $url = "$BaseUrl$path"
    try {
        $resp = Invoke-WebRequest -Uri $url -UseBasicParsing -ErrorAction Stop
        $body = $resp.Content
        Write-Host "[OK] $url ($($resp.StatusCode))" -ForegroundColor Green
        foreach ($expected in $expectedContains) {
            if ($body -notlike "*$expected*") {
                throw "Response does not contain: $expected"
            }
        }
    }
    catch {
        Write-Host "[FAIL] $url : $_" -ForegroundColor Red
        throw
    }
}

$serverProc = $null
try {
    Build-Server
    $serverProc = Start-Server

    Write-Host "[INFO] Running API tests..." -ForegroundColor Cyan

    Test-Endpoint "/health" @('"status":"ok"')
    Test-Endpoint "/api/site" @('"title":"~/dev/blog"')
    Test-Endpoint "/api/posts" @('"total":5', '"slug":"distributed-scheduler"')
    Test-Endpoint "/api/posts/distributed-scheduler" @('"title":"我如何用 Rust 重写 Node.js 服务，性能提升 40 倍"')
    Test-Endpoint "/api/posts/distributed-scheduler/related" @('"slug"')
    Test-Endpoint "/api/posts/distributed-scheduler/prev-next" @('"prev"', '"next"')
    Test-Endpoint "/api/projects" @('"scheduler"', '"stars":1200')
    Test-Endpoint "/api/archive" @('"year":2025')
    Test-Endpoint "/api/tags" @('"label":"Go"')
    Test-Endpoint "/api/categories" @('"label":"Backend"')

    Write-Host "`n[SUCCESS] All integration tests passed" -ForegroundColor Green
}
catch {
    Write-Host "`n[ERROR] Integration test failed: $_" -ForegroundColor Red
    exit 1
}
finally {
    Stop-Server $serverProc
}
