# Borealis Backend Admin API Integration Test
# 验证管理员认证、文章/项目/标签/资源等受保护接口

param(
    [string]$BaseUrl = "http://localhost:8080",
    [int]$WaitSeconds = 3,
    [string]$AdminUsername = "admin",
    [string]$AdminPassword = "integration-test-password"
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
    Write-Host "[INFO] Starting server with force seed..." -ForegroundColor Cyan
    # 为集成测试提供临时管理员密码，避免依赖 .env 中的默认值。
    [Environment]::SetEnvironmentVariable("DEFAULT_ADMIN_PASSWORD", $AdminPassword, "Process")
    $proc = Start-Process -FilePath $serverExe -ArgumentList "-seed" -WorkingDirectory $backendDir -PassThru -WindowStyle Hidden
    Start-Sleep -Seconds $WaitSeconds
    return $proc
}

function Stop-Server($proc) {
    if ($proc -and !$proc.HasExited) {
        Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue
        Write-Host "[INFO] Server stopped" -ForegroundColor Cyan
    }
}

function Invoke-AdminLogin($username, $password) {
    $url = "$BaseUrl/api/admin/login"
    $body = @{ username = $username; password = $password } | ConvertTo-Json -Compress
    $resp = Invoke-WebRequest -Uri $url -Method POST -Body $body -ContentType "application/json" -UseBasicParsing
    $data = $resp.Content | ConvertFrom-Json
    if ($data.code -ne 0) {
        throw "Login failed: $($data.message)"
    }
    return $data.data
}

function Invoke-RefreshToken($refreshToken) {
    $url = "$BaseUrl/api/admin/refresh"
    $body = @{ refresh_token = $refreshToken } | ConvertTo-Json -Compress
    $resp = Invoke-WebRequest -Uri $url -Method POST -Body $body -ContentType "application/json" -UseBasicParsing
    $data = $resp.Content | ConvertFrom-Json
    if ($data.code -ne 0) {
        throw "Refresh failed: $($data.message)"
    }
    return $data.data
}

function Invoke-Protected($token, $path, $method = "GET", $expectedContains, $body = $null) {
    $url = "$BaseUrl$path"
    $headers = @{ Authorization = "Bearer $token" }
    $resp = Invoke-WebRequest -Uri $url -Method $method -Headers $headers -Body $body -ContentType "application/json" -UseBasicParsing
    $respBody = $resp.Content
    Write-Host "[OK] $method $url ($($resp.StatusCode))" -ForegroundColor Green
    foreach ($expected in $expectedContains) {
        if ($respBody -notlike "*$expected*") {
            throw "Response does not contain: $expected"
        }
    }
    return $respBody | ConvertFrom-Json
}

function Invoke-ProtectedJson($token, $path, $method, $body, $expectedContains) {
    $url = "$BaseUrl$path"
    $headers = @{ Authorization = "Bearer $token" }
    $resp = Invoke-WebRequest -Uri $url -Method $method -Headers $headers -Body $body -ContentType "application/json" -UseBasicParsing
    $respBody = $resp.Content
    Write-Host "[OK] $method $url ($($resp.StatusCode))" -ForegroundColor Green
    foreach ($expected in $expectedContains) {
        if ($respBody -notlike "*$expected*") {
            throw "Response does not contain: $expected"
        }
    }
    return $respBody | ConvertFrom-Json
}

function Invoke-Upload($token, $path, $fileName, $fileContent, $expectedContains) {
    $url = "$BaseUrl$path"
    $tmpDir = Join-Path $env:TEMP "borealis-upload-$([Guid]::NewGuid().ToString())"
    New-Item -ItemType Directory -Path $tmpDir -Force | Out-Null
    $tmpFile = Join-Path $tmpDir $fileName
    [System.IO.File]::WriteAllText($tmpFile, $fileContent, [System.Text.Encoding]::UTF8)

    try {
        $client = New-Object System.Net.WebClient
        $client.Headers.Add("Authorization", "Bearer $token")
        $respBytes = $client.UploadFile($url, $tmpFile)
        $respBody = [System.Text.Encoding]::UTF8.GetString($respBytes)

        Write-Host "[OK] POST $url (200)" -ForegroundColor Green
        foreach ($expected in $expectedContains) {
            if ($respBody -notlike "*$expected*") {
                throw "Response does not contain: $expected"
            }
        }
        return $respBody | ConvertFrom-Json
    }
    catch {
        throw "Upload failed: $_"
    }
    finally {
        Remove-Item -Path $tmpDir -Recurse -Force -ErrorAction SilentlyContinue
    }
}

function Test-Unauthorized($path, $method = "GET") {
    $url = "$BaseUrl$path"
    try {
        Invoke-WebRequest -Uri $url -Method $method -UseBasicParsing -ErrorAction Stop | Out-Null
        throw "Expected 401 but request succeeded"
    }
    catch {
        if ($_.Exception.Response.StatusCode -ne 401) {
            throw "Expected 401, got: $($_.Exception.Response.StatusCode)"
        }
        Write-Host "[OK] $method $url (401)" -ForegroundColor Green
    }
}

$serverProc = $null
try {
    Build-Server
    $serverProc = Start-Server

    Write-Host "[INFO] Running admin auth tests..." -ForegroundColor Cyan

    # 1. 未认证访问受保护接口应返回 401
    Test-Unauthorized "/api/admin/profile"
    Test-Unauthorized "/api/admin/logout" "POST"

    # 2. 错误密码登录应失败
    $url = "$BaseUrl/api/admin/login"
    $body = @{ username = "admin"; password = "wrong" } | ConvertTo-Json -Compress
    try {
        Invoke-WebRequest -Uri $url -Method POST -Body $body -ContentType "application/json" -UseBasicParsing -ErrorAction Stop | Out-Null
        throw "Expected 401 but request succeeded"
    }
    catch {
        if ($_.Exception.Response.StatusCode -ne 401) {
            throw "Expected 401, got: $($_.Exception.Response.StatusCode)"
        }
        $respBody = $_.ErrorDetails.Message
        if ($respBody -notlike '*"code":401*') {
            throw "Expected login failure body with code 401, got: $respBody"
        }
        Write-Host "[OK] POST /api/admin/login (401 for wrong password)" -ForegroundColor Green
    }

    # 3. 正常登录
    $login = Invoke-AdminLogin $AdminUsername $AdminPassword
    if (-not $login.access_token -or -not $login.refresh_token) {
        throw "Missing tokens in login response"
    }
    Write-Host "[OK] POST /api/admin/login (success)" -ForegroundColor Green

    # 4. 访问受保护接口
    Invoke-Protected $login.access_token "/api/admin/profile" "GET" @('"username":"admin"', '"role":"owner"')

    # 5. 使用错误 token 访问受保护接口
    Test-Unauthorized "/api/admin/profile"

    # 6. 刷新令牌
    $refreshed = Invoke-RefreshToken $login.refresh_token
    if (-not $refreshed.access_token) {
        throw "Missing access token after refresh"
    }
    Write-Host "[OK] POST /api/admin/refresh (success)" -ForegroundColor Green

    # 7. 使用新 access token 访问受保护接口
    Invoke-Protected $refreshed.access_token "/api/admin/profile" "GET" @('"username":"admin"')

    # 8. 访问仪表盘
    Invoke-Protected $refreshed.access_token "/api/admin/dashboard" "GET" @('"total_posts"', '"total_projects"', '"recent_posts"', '"recent_projects"')

    # 使用 Unix 时间戳避免多次运行集成测试时 slug/label 冲突
    $timestamp = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
    $postTitle = "Integration Test Post $timestamp"
    $projectName = "Integration Test Project $timestamp"
    $tagLabel = "Integration Test Tag $timestamp"
    $updatedPostTitle = "Updated Integration Post $timestamp"
    $updatedProjectName = "Updated Integration Project $timestamp"
    $updatedTagLabel = "Updated Integration Tag $timestamp"

    # 9. 文章管理：创建
    $postBody = @{
        title = $postTitle
        content = "Created by integration test"
        status = "draft"
    } | ConvertTo-Json -Compress
    $expectedPostTitle = '"title":"' + $postTitle + '"'
    $postResp = Invoke-ProtectedJson $refreshed.access_token "/api/admin/posts" "POST" $postBody @($expectedPostTitle)
    $postId = $postResp.data.id
    if (-not $postId) {
        throw "Created post missing id"
    }
    Write-Host "[OK] POST /api/admin/posts (create)" -ForegroundColor Green

    # 10. 文章管理：列表
    Invoke-Protected $refreshed.access_token "/api/admin/posts" "GET" @('"total"', '"list"')

    # 11. 文章管理：按 ID 查询
    Invoke-Protected $refreshed.access_token "/api/admin/posts/$postId" "GET" @('"' + $postTitle + '"')

    # 12. 文章管理：更新
    $updateBody = @{
        title = $updatedPostTitle
        content = "Updated content"
    } | ConvertTo-Json -Compress
    Invoke-ProtectedJson $refreshed.access_token "/api/admin/posts/$postId" "PUT" $updateBody @('"' + $updatedPostTitle + '"')

    # 13. 文章管理：发布
    Invoke-Protected $refreshed.access_token "/api/admin/posts/$postId/publish" "POST" @('"ok"')

    # 14. 文章管理：Feature
    Invoke-Protected $refreshed.access_token "/api/admin/posts/$postId/feature" "POST" @('"ok"')

    # 15. 文章管理：删除
    Invoke-Protected $refreshed.access_token "/api/admin/posts/$postId" "DELETE" @('"post deleted"')

    # 16. 项目管理：创建
    $projectBody = @{
        name = $projectName
        description = "Created by integration test"
        stars = 42
        language = "Go"
        lang_color = "#00ADD8"
        icon = "Zap"
        icon_gradient = "linear-gradient(135deg,#00d4ff,#b967ff)"
    } | ConvertTo-Json -Compress
    $expectedProjectName = '"name":"' + $projectName + '"'
    $projectResp = Invoke-ProtectedJson $refreshed.access_token "/api/admin/projects" "POST" $projectBody @($expectedProjectName)
    $projectId = $projectResp.data.id
    if (-not $projectId) {
        throw "Created project missing id"
    }
    Write-Host "[OK] POST /api/admin/projects (create)" -ForegroundColor Green

    # 17. 项目管理：列表
    Invoke-Protected $refreshed.access_token "/api/admin/projects" "GET" @('"total"', '"list"')

    # 18. 项目管理：按 ID 查询
    Invoke-Protected $refreshed.access_token "/api/admin/projects/$projectId" "GET" @('"' + $projectName + '"')

    # 19. 项目管理：更新
    $projectUpdateBody = @{
        name = $updatedProjectName
        description = "Updated by integration test"
    } | ConvertTo-Json -Compress
    Invoke-ProtectedJson $refreshed.access_token "/api/admin/projects/$projectId" "PUT" $projectUpdateBody @('"' + $updatedProjectName + '"')

    # 20. 项目管理：Feature
    Invoke-Protected $refreshed.access_token "/api/admin/projects/$projectId/feature" "POST" @('"ok"')

    # 21. 项目管理：删除
    Invoke-Protected $refreshed.access_token "/api/admin/projects/$projectId" "DELETE" @('"project deleted"')

    # 22. 标签管理：创建
    $tagBody = @{
        label = $tagLabel
        class_name = "integration"
        color = "#ff6b9d"
    } | ConvertTo-Json -Compress
    $expectedTagLabel = '"label":"' + $tagLabel + '"'
    $expectedTagClassName = '"class_name":"integration"'
    $tagResp = Invoke-ProtectedJson $refreshed.access_token "/api/admin/tags" "POST" $tagBody @($expectedTagLabel, $expectedTagClassName)
    $tagId = $tagResp.data.id
    if (-not $tagId) {
        throw "Created tag missing id"
    }
    Write-Host "[OK] POST /api/admin/tags (create)" -ForegroundColor Green

    # 23. 标签管理：列表
    Invoke-Protected $refreshed.access_token "/api/admin/tags" "GET" @('"total"', '"list"')

    # 24. 标签管理：按 ID 查询
    Invoke-Protected $refreshed.access_token "/api/admin/tags/$tagId" "GET" @('"' + $tagLabel + '"')

    # 25. 标签管理：更新
    $tagUpdateBody = @{
        label = $updatedTagLabel
        class_name = "updated"
        color = "#00d4ff"
    } | ConvertTo-Json -Compress
    Invoke-ProtectedJson $refreshed.access_token "/api/admin/tags/$tagId" "PUT" $tagUpdateBody @('"' + $updatedTagLabel + '"')

    # 26. 标签管理：删除被引用的标签应失败（400）
    $tagListResp = Invoke-Protected $refreshed.access_token "/api/admin/tags" "GET" @('"total"', '"list"')
    $firstTagId = $tagListResp.data.list[0].id
    $tagDeleteUrl = "$BaseUrl/api/admin/tags/$firstTagId"
    $tagDeleteHeaders = @{ Authorization = "Bearer $($refreshed.access_token)" }
    try {
        Invoke-WebRequest -Uri $tagDeleteUrl -Method DELETE -Headers $tagDeleteHeaders -UseBasicParsing -ErrorAction Stop | Out-Null
        throw "Expected 400 for deleting referenced tag but request succeeded"
    }
    catch {
        if ($_.Exception.Response.StatusCode -ne 400) {
            throw "Expected 400, got: $($_.Exception.Response.StatusCode)"
        }
        Write-Host "[OK] DELETE /api/admin/tags/$firstTagId (400 for referenced tag)" -ForegroundColor Green
    }

    # 27. 标签管理：删除新建标签
    Invoke-Protected $refreshed.access_token "/api/admin/tags/$tagId" "DELETE" @('"tag deleted"')

    # 29. 资源管理：上传文件
    $assetFileName = "integration-test-$timestamp.md"
    $uploadResp = Invoke-Upload $refreshed.access_token "/api/admin/upload" $assetFileName "# Integration Test Asset" @('"file_name":"' + $assetFileName + '"')
    $assetId = $uploadResp.data[0].id
    $assetFileKey = $uploadResp.data[0].file_key
    $assetUrl = $uploadResp.data[0].url
    if (-not $assetId -or -not $assetFileKey) {
        throw "Uploaded asset missing id or file_key"
    }
    Write-Host "[OK] POST /api/admin/upload (create)" -ForegroundColor Green

    # 30. 资源管理：列表
    Invoke-Protected $refreshed.access_token "/api/admin/assets" "GET" @('"total"', '"list"')

    # 31. 资源管理：公开访问 /api/assets/:file_key
    $publicAssetUrl = "$BaseUrl/api/assets/$assetFileKey"
    $publicResp = Invoke-WebRequest -Uri $publicAssetUrl -Method GET -UseBasicParsing
    if ($publicResp.Content -ne "# Integration Test Asset") {
        throw "Public asset content mismatch"
    }
    Write-Host "[OK] GET /api/assets/$assetFileKey (public access)" -ForegroundColor Green

    # 32. 资源管理：公开访问 /uploads/:path
    $uploadsPath = $assetUrl -replace '^/uploads', ''
    $staticUrl = "$BaseUrl/uploads$uploadsPath"
    $staticResp = Invoke-WebRequest -Uri $staticUrl -Method GET -UseBasicParsing
    if ($staticResp.Content -ne "# Integration Test Asset") {
        throw "Static asset content mismatch"
    }
    Write-Host "[OK] GET $staticUrl (static access)" -ForegroundColor Green

    # 33. 资源管理：删除
    Invoke-Protected $refreshed.access_token "/api/admin/assets/$assetId" "DELETE" @('"asset deleted"')

    # 34. 站点配置：查询
    $siteResp = Invoke-ProtectedJson $refreshed.access_token "/api/admin/site" "GET" $null @('"title"', '"author"', '"stats"')
    if (-not $siteResp.data.title) {
        throw "Site config missing title"
    }
    Write-Host "[OK] GET /api/admin/site (query)" -ForegroundColor Green

    # 35. 站点配置：更新
    $siteUpdateBody = @"
{
  "title": "Integration Test Site",
  "description": "integration",
  "version": "v0.0.1",
  "author": {
    "name": "Integration",
    "handle": "@integration",
    "role": "Tester",
    "bio": "bio",
    "location": "Remote",
    "email": "integration@example.com"
  },
  "stats": {
    "posts": "1",
    "reads": "2",
    "projects": "3",
    "stars": "4"
  },
  "social": [
    { "label": "GitHub", "url": "https://github.com/integration" }
  ]
}
"@
    Invoke-Protected $refreshed.access_token "/api/admin/site" "PUT" @('"site config updated"') $siteUpdateBody

    # 36. 站点配置：验证更新
    Invoke-Protected $refreshed.access_token "/api/admin/site" "GET" @('"title":"Integration Test Site"', '"name":"Integration"')

    # 37. 导航配置：查询
    $navResp = Invoke-ProtectedJson $refreshed.access_token "/api/admin/navigation" "GET" $null @('"explorer"', '"links"')
    if (-not $navResp.data.explorer) {
        throw "Navigation config missing explorer"
    }
    Write-Host "[OK] GET /api/admin/navigation (query)" -ForegroundColor Green

    # 38. 导航配置：更新
    $navUpdateBody = @"
{
  "explorer": [
    { "label": "home/", "path": "/", "badge": "NEW" }
  ],
  "links": [
    { "label": "rss.xml", "path": "/rss.xml" }
  ]
}
"@
    Invoke-Protected $refreshed.access_token "/api/admin/navigation" "PUT" @('"navigation updated"') $navUpdateBody

    # 39. 导航配置：验证更新
    Invoke-Protected $refreshed.access_token "/api/admin/navigation" "GET" @('"home/"', '"rss.xml"')

    # 40. 公开导航接口应读取到更新后的配置（验证缓存刷新）
    $publicNavUrl = "$BaseUrl/api/navigation"
    $publicNavResp = Invoke-WebRequest -Uri $publicNavUrl -Method GET -UseBasicParsing
    if ($publicNavResp.Content -notlike '*"home/"*') {
        throw "Public navigation not updated"
    }
    Write-Host "[OK] GET /api/navigation (public reflects admin update)" -ForegroundColor Green

    # 41. 登出
    Invoke-Protected $refreshed.access_token "/api/admin/logout" "POST" @('"message":"logout success"')

    Write-Host "`n[SUCCESS] All admin integration tests passed" -ForegroundColor Green
}
catch {
    Write-Host "`n[ERROR] Admin integration test failed: $_" -ForegroundColor Red
    exit 1
}
finally {
    Stop-Server $serverProc
}
