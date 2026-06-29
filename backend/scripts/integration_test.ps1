# Borealis 后端集成测试脚本
# 用法：在 backend 目录下执行 .\scripts\integration_test.ps1
# 要求：服务已启动在 http://localhost:8080

param(
    [string]$BaseUrl = "http://localhost:8080",
    [string]$Username = "admin",
    [string]$Password = "admin123"
)

[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
[Console]::InputEncoding = [System.Text.Encoding]::UTF8

$ErrorActionPreference = "Stop"
$passed = 0
$failed = 0

function Test-Step {
    param(
        [string]$Name,
        [scriptblock]$Action
    )
    try {
        & $Action
        Write-Host "[PASS] $Name" -ForegroundColor Green
        $script:passed++
    }
    catch {
        Write-Host "[FAIL] $Name" -ForegroundColor Red
        Write-Host "       $_" -ForegroundColor Red
        $script:failed++
    }
}

function Write-Section {
    param([string]$Title)
    Write-Host "`n=== $Title ===" -ForegroundColor Cyan
}

# 1. 健康检查
Write-Section "1. 健康检查"
Test-Step "GET /health 返回 200" {
    $resp = Invoke-WebRequest -Uri "$BaseUrl/health" -Method GET -UseBasicParsing
    if ($resp.StatusCode -ne 200) { throw "status=$($resp.StatusCode)" }
}

# 2. 管理员登录
Write-Section "2. 管理员登录"
$token = $null
Test-Step "POST /api/admin/login 返回 access_token" {
    $body = @{ username = $Username; password = $Password } | ConvertTo-Json -Compress
    $resp = Invoke-WebRequest -Uri "$BaseUrl/api/admin/login" -Method POST `
        -ContentType "application/json" -Body $body -UseBasicParsing
    if ($resp.StatusCode -ne 200) { throw "status=$($resp.StatusCode)" }
    $json = $resp.Content | ConvertFrom-Json
    $script:token = $json.data.access_token
    if (-not $script:token) { throw "missing access_token" }
}

# 3. CORS 简单请求
Write-Section "3. CORS 简单请求"
Test-Step "GET /api/archive 跨域返回 Access-Control-Allow-Origin: *" {
    $resp = Invoke-WebRequest -Uri "$BaseUrl/api/archive" -Method GET `
        -Headers @{ Origin = "http://example.com" } -UseBasicParsing
    if ($resp.StatusCode -ne 200) { throw "status=$($resp.StatusCode)" }
    $aco = $resp.Headers["Access-Control-Allow-Origin"]
    if ($aco -ne "*") { throw "Access-Control-Allow-Origin=$aco" }
}

# 4. CORS 预检请求
Write-Section "4. CORS 预检请求"
try {
    $preflightHeaders = @{}
    $preflightHeaders.Add("Origin", "http://example.com")
    $preflightHeaders.Add("Access-Control-Request-Method", "GET")
    $preflightHeaders.Add("Access-Control-Request-Headers", "Authorization,Content-Type")
    $resp = Invoke-WebRequest -Uri "$BaseUrl/api/admin/posts" -Method OPTIONS -Headers $preflightHeaders -UseBasicParsing
    if ($resp.StatusCode -ne 204) { throw "status=$($resp.StatusCode)" }
    if ($resp.Headers["Access-Control-Allow-Origin"] -ne "*") { throw "missing allow-origin" }
    if (-not $resp.Headers["Access-Control-Allow-Methods"]) { throw "missing allow-methods" }
    if (-not $resp.Headers["Access-Control-Allow-Headers"]) { throw "missing allow-headers" }
    Write-Host "[PASS] OPTIONS /api/admin/posts 返回 204 与 CORS 头" -ForegroundColor Green
    $passed++
}
catch {
    Write-Host "[FAIL] OPTIONS /api/admin/posts 返回 204 与 CORS 头" -ForegroundColor Red
    Write-Host "       $_" -ForegroundColor Red
    $failed++
}

# 5. 归档查询
Write-Section "5. 归档查询"
Test-Step "GET /api/archive 返回归档数据" {
    $resp = Invoke-RestMethod -Uri "$BaseUrl/api/archive" -Method GET -UseBasicParsing
    if (-not $resp.data) { throw "empty data" }
    if ($resp.data.Count -lt 1) { throw "no archive years" }
}

# 6. 请求体大小限制
Write-Section "6. 请求体大小限制"
Test-Step "POST /api/admin/login 超大请求体返回 413" {
    $bigBody = "x" * (11 * 1024 * 1024)
    try {
        Invoke-WebRequest -Uri "$BaseUrl/api/admin/login" -Method POST -Body $bigBody -UseBasicParsing | Out-Null
        throw "expected 413 but got success"
    }
    catch [System.Net.WebException] {
        $status = [int]$_.Exception.Response.StatusCode
        if ($status -ne 413) { throw "status=$status" }
    }
}

# 7. 资源上传与 Windows 路径
Write-Section "7. 资源上传与 Windows 路径兼容性"
$uploadUrl = $null
Test-Step "POST /api/admin/upload 成功并返回正斜杠 URL" {
    $boundary = [System.Guid]::NewGuid().ToString()
    $body = @"
--$boundary
Content-Disposition: form-data; name="file"; filename="win-test.png"
Content-Type: image/png

fake image content
--$boundary--
"@
    $resp = Invoke-RestMethod -Uri "$BaseUrl/api/admin/upload" -Method POST `
        -Headers @{
            Authorization = "Bearer $script:token"
            "Content-Type" = "multipart/form-data; boundary=$boundary"
        } -Body $body -UseBasicParsing
    if ($resp.data.Count -lt 1) { throw "upload failed" }
    $url = $resp.data[0].url
    if ($url -match "\\") { throw "url contains backslash: $url" }
    if ($url -notmatch "^/uploads/") { throw "url does not start with /uploads/: $url" }
    $script:uploadUrl = $url
}

Test-Step "GET 上传资源 URL 可访问" {
    if (-not $script:uploadUrl) { throw "no upload url" }
    $resp = Invoke-WebRequest -Uri "$BaseUrl$($script:uploadUrl)" -Method GET -UseBasicParsing
    if ($resp.StatusCode -ne 200) { throw "status=$($resp.StatusCode)" }
}

# 8. 受保护路由与 admin_id 日志
Write-Section "8. 受保护路由与 admin_id 日志"
Test-Step "GET /api/admin/profile 返回当前管理员信息" {
    $resp = Invoke-RestMethod -Uri "$BaseUrl/api/admin/profile" -Method GET `
        -Headers @{ Authorization = "Bearer $script:token" } -UseBasicParsing
    if (-not $resp.data.username) { throw "missing username" }
}

# 9. 未授权访问
Write-Section "9. 未授权访问"
Test-Step "GET /api/admin/profile 无 Token 返回 401" {
    try {
        Invoke-WebRequest -Uri "$BaseUrl/api/admin/profile" -Method GET -UseBasicParsing | Out-Null
        throw "expected 401 but got success"
    }
    catch [System.Net.WebException] {
        $status = [int]$_.Exception.Response.StatusCode
        if ($status -ne 401) { throw "status=$status" }
    }
}

# 10. 速率限制（放最后，避免影响其他测试）
Write-Section "10. 速率限制"
Test-Step "高频访问触发 429" {
    $burst = 60
    $rateLimited = $false
    for ($i = 0; $i -lt $burst; $i++) {
        try {
            Invoke-WebRequest -Uri "$BaseUrl/api/archive" -Method GET -UseBasicParsing | Out-Null
        }
        catch [System.Net.WebException] {
            $status = [int]$_.Exception.Response.StatusCode
            if ($status -eq 429) {
                $rateLimited = $true
                break
            }
        }
    }
    if (-not $rateLimited) { throw "rate limit not triggered" }
}

# 汇总
Write-Host "`n================================" -ForegroundColor Cyan
Write-Host "通过: $passed" -ForegroundColor Green
Write-Host "失败: $failed" -ForegroundColor Red
if ($failed -gt 0) { exit 1 }
