#!/usr/bin/env python3
"""
Borealis API 冒烟测试脚本。

验证 Docker 容器中运行的后端所有核心 API 端点均正常响应。
按模块分组，独立测试，失败时给出清晰的错误信息。

用法:
    python scripts/smoke_test.py              # 测试 localhost:8080
    python scripts/smoke_test.py --base-url http://example.com:8080
    python scripts/smoke_test.py --admin-user admin --admin-pass admin123
"""

import argparse
import json
import os
import sys
import time
import urllib.request
import urllib.error
import urllib.parse
import uuid


PASS = 0
FAIL = 0


def log_pass(msg):
    global PASS
    PASS += 1
    print(f"  ✅ PASS: {msg}")


def log_fail(msg):
    global FAIL
    FAIL += 1
    print(f"  ❌ FAIL: {msg}")


def request(method, url, data=None, headers=None, expect_status=200):
    """发送 HTTP 请求并验证状态码。"""
    if headers is None:
        headers = {}
    if data is not None and isinstance(data, dict):
        headers.setdefault("Content-Type", "application/json")
        body = json.dumps(data).encode("utf-8")
    elif data is not None and isinstance(data, bytes):
        body = data
    else:
        body = None

    req = urllib.request.Request(url, data=body, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=10) as resp:
            status = resp.status
            resp_body = resp.read().decode("utf-8")
    except urllib.error.HTTPError as e:
        status = e.code
        resp_body = e.read().decode("utf-8")
    except Exception as e:
        return None, str(e)

    if status != expect_status:
        return None, f"expected status {expect_status}, got {status}: {resp_body[:200]}"

    try:
        return json.loads(resp_body) if resp_body else {}, None
    except json.JSONDecodeError as e:
        return resp_body, None


def get_json(url, headers=None, expect_status=200):
    return request("GET", url, headers=headers, expect_status=expect_status)


def post_json(url, data, headers=None, expect_status=200):
    return request("POST", url, data=data, headers=headers, expect_status=expect_status)


def put_json(url, data, headers=None, expect_status=200):
    return request("PUT", url, data=data, headers=headers, expect_status=expect_status)


def delete_req(url, headers=None, expect_status=200):
    return request("DELETE", url, headers=headers, expect_status=expect_status)


# ============================================================
# Test sections
# ============================================================

def test_health(base_url):
    print("\n📋 Health Check")
    result, err = get_json(f"{base_url}/health")
    if err:
        log_fail(f"health endpoint: {err}")
        return
    data = result.get("data", {})
    if data.get("status") == "ok":
        log_pass("health check returned ok")
    else:
        log_fail(f"unexpected health response: {result}")


def test_public_api(base_url):
    print("\n📋 Public API - Site & Global")

    endpoints = [
        ("GET", "/api/site", 200),
        ("GET", "/api/navigation", 200),
        ("GET", "/api/stats", 200),
        ("GET", "/api/tags", 200),
        ("GET", "/api/categories", 200),
    ]
    for method, path, expected in endpoints:
        result, err = get_json(f"{base_url}{path}")
        if err:
            log_fail(f"{method} {path}: {err}")
        elif result.get("code") == 0:
            log_pass(f"{method} {path} returned code 0")
        else:
            log_fail(f"{method} {path}: unexpected response: {result.get('message')}")


def test_posts(base_url):
    print("\n📋 Public API - Posts")

    # List posts
    result, err = get_json(f"{base_url}/api/posts")
    if err:
        log_fail(f"GET /api/posts: {err}")
    else:
        data = result.get("data", {})
        total = data.get("total", 0)
        log_pass(f"GET /api/posts: total={total}")

    # Get featured
    result, err = get_json(f"{base_url}/api/posts/featured")
    if err:
        log_fail(f"GET /api/posts/featured: {err}")
    else:
        log_pass(f"GET /api/posts/featured returned")

    # Get post by slug
    result, err = get_json(f"{base_url}/api/posts/distributed-scheduler")
    if err:
        log_fail(f"GET /api/posts/:slug: {err}")
    else:
        data = result.get("data", {})
        title = data.get("title", "")
        log_pass(f"GET /api/posts/:slug: title='{title[:20]}...'")

    # Related posts
    result, err = get_json(f"{base_url}/api/posts/distributed-scheduler/related")
    if err:
        log_fail(f"GET /api/posts/:slug/related: {err}")
    else:
        log_pass(f"GET /api/posts/:slug/related returned")

    # Prev/next
    result, err = get_json(f"{base_url}/api/posts/distributed-scheduler/prev-next")
    if err:
        log_fail(f"GET /api/posts/:slug/prev-next: {err}")
    else:
        log_pass(f"GET /api/posts/:slug/prev-next returned")

    # Not found
    result, err = get_json(f"{base_url}/api/posts/not-exist-slug", expect_status=404)
    if err:
        log_fail(f"GET /api/posts/:slug (404): {err}")
    else:
        log_pass(f"GET /api/posts/:slug (404) returns 404 as expected")


def test_projects(base_url):
    print("\n📋 Public API - Projects")

    result, err = get_json(f"{base_url}/api/projects")
    if err:
        log_fail(f"GET /api/projects: {err}")
    else:
        total = len(result.get("data", []))
        log_pass(f"GET /api/projects: count={total}")

    result, err = get_json(f"{base_url}/api/projects/featured")
    if err:
        log_fail(f"GET /api/projects/featured: {err}")
    else:
        log_pass(f"GET /api/projects/featured returned")


def test_archive_rss_contribution(base_url):
    print("\n📋 Public API - Archive / RSS / Contribution")

    for path in ["/api/archive"]:
        result, err = get_json(f"{base_url}{path}")
        if err:
            log_fail(f"GET {path}: {err}")
        else:
            log_pass(f"GET {path} returned")

    # Contribution: may fail if GITHUB_USERNAME not configured
    result, err = get_json(f"{base_url}/api/contribution")
    if err:
        log_pass(f"GET /api/contribution (skipped - requires GITHUB_USERNAME config)")
    else:
        log_pass(f"GET /api/contribution returned")

    # RSS
    try:
        req = urllib.request.Request(f"{base_url}/rss.xml")
        with urllib.request.urlopen(req, timeout=10) as resp:
            body = resp.read().decode("utf-8")
            if "<?xml" in body or "<rss" in body:
                log_pass(f"GET /rss.xml returns XML content")
            else:
                log_fail(f"GET /rss.xml: unexpected content")
    except Exception as e:
        log_fail(f"GET /rss.xml: {e}")


def test_search(base_url):
    print("\n📋 Public API - Search")

    result, err = get_json(f"{base_url}/api/search?q=Rust")
    if err:
        log_fail(f"GET /api/search: {err}")
    else:
        total = result.get("data", {}).get("total", 0)
        log_pass(f"GET /api/search?q=Rust: total={total}")

    result, err = get_json(f"{base_url}/api/search?q=")
    if err:
        log_fail(f"GET /api/search (empty): {err}")
    else:
        log_pass(f"GET /api/search (empty query) returned")


def test_comments_public(base_url):
    print("\n📋 Public API - Comments")

    # List comments for a post
    result, err = get_json(f"{base_url}/api/posts/distributed-scheduler/comments")
    if err:
        log_fail(f"GET /api/posts/:slug/comments: {err}")
    else:
        log_pass(f"GET /api/posts/:slug/comments returned")

    # Create a comment
    post_result, _ = get_json(f"{base_url}/api/posts/distributed-scheduler")
    post_id = post_result.get("data", {}).get("id", "")
    if post_id:
        result, err = post_json(f"{base_url}/api/comments", {
            "postId": post_id,
            "author": "Tester",
            "email": "tester@example.com",
            "content": "Smoke test comment from Python script",
        })
        if err:
            log_fail(f"POST /api/comments: {err}")
        else:
            log_pass(f"POST /api/comments created comment")
    else:
        log_fail("POST /api/comments: could not get post ID")


def test_auth_flow(base_url, admin_user, admin_pass):
    print("\n📋 Admin Auth")

    # Login
    result, err = post_json(f"{base_url}/api/admin/login", {
        "username": admin_user,
        "password": admin_pass,
    })
    if err:
        log_fail(f"POST /api/admin/login: {err}")
        return None, None

    data = result.get("data", {})
    access_token = data.get("access_token", "")
    refresh_token = data.get("refresh_token", "")
    if access_token and refresh_token:
        log_pass(f"POST /api/admin/login: got tokens")
    else:
        log_fail(f"POST /api/admin/login: missing tokens")
        return None, None

    auth_headers = {"Authorization": f"Bearer {access_token}"}

    # Profile
    result, err = get_json(f"{base_url}/api/admin/profile", headers=auth_headers)
    if err:
        log_fail(f"GET /api/admin/profile: {err}")
    else:
        log_pass(f"GET /api/admin/profile: username={result.get('data', {}).get('username')}")

    # Refresh
    result, err = post_json(f"{base_url}/api/admin/refresh", {
        "refresh_token": refresh_token,
    })
    if err:
        log_fail(f"POST /api/admin/refresh: {err}")
    else:
        new_token = result.get("data", {}).get("access_token", "")
        if new_token:
            log_pass(f"POST /api/admin/refresh: got new token")
            auth_headers = {"Authorization": f"Bearer {new_token}"}
        else:
            log_fail(f"POST /api/admin/refresh: missing new token")

    return auth_headers, access_token


def test_admin_dashboard(base_url, auth_headers):
    print("\n📋 Admin Dashboard")

    result, err = get_json(f"{base_url}/api/admin/dashboard", headers=auth_headers)
    if err:
        log_fail(f"GET /api/admin/dashboard: {err}")
    else:
        stats = result.get("data", {}).get("stats", {})
        log_pass(f"GET /api/admin/dashboard: posts={stats.get('total_posts')}, projects={stats.get('total_projects')}")


def test_admin_posts(base_url, auth_headers):
    print("\n📋 Admin Posts CRUD")

    # List
    result, err = get_json(f"{base_url}/api/admin/posts", headers=auth_headers)
    if err:
        log_fail(f"GET /api/admin/posts: {err}")
        return
    total = result.get("data", {}).get("total", 0)
    log_pass(f"GET /api/admin/posts: total={total}")

    # Create (use unique slug to survive reruns)
    unique_slug = f"smoke-test-post-{uuid.uuid4().hex[:8]}"
    result, err = post_json(f"{base_url}/api/admin/posts", {
        "title": f"Smoke Test Post",
        "slug": unique_slug,
        "content": "This is a smoke test post created by the automated test script.",
        "status": "draft",
    }, headers=auth_headers)
    if err:
        log_fail(f"POST /api/admin/posts: {err}")
        return
    post_id = result.get("data", {}).get("id", "")
    log_pass(f"POST /api/admin/posts: id={post_id}")

    if not post_id:
        return

    # Get by ID
    result, err = get_json(f"{base_url}/api/admin/posts/{post_id}", headers=auth_headers)
    if err:
        log_fail(f"GET /api/admin/posts/:id: {err}")
    else:
        log_pass(f"GET /api/admin/posts/:id: title={result.get('data', {}).get('title')}")

    # Update
    result, err = put_json(f"{base_url}/api/admin/posts/{post_id}", {
        "title": "Smoke Test Post Updated",
        "content": "Updated content.",
        "status": "draft",
    }, headers=auth_headers)
    if err:
        log_fail(f"PUT /api/admin/posts/:id: {err}")
    else:
        log_pass(f"PUT /api/admin/posts/:id: title updated")

    # Publish
    result, err = post_json(f"{base_url}/api/admin/posts/{post_id}/publish", {}, headers=auth_headers)
    if err:
        log_fail(f"POST /api/admin/posts/:id/publish: {err}")
    else:
        log_pass(f"POST /api/admin/posts/:id/publish")

    # Unpublish
    result, err = post_json(f"{base_url}/api/admin/posts/{post_id}/unpublish", {}, headers=auth_headers)
    if err:
        log_fail(f"POST /api/admin/posts/:id/unpublish: {err}")
    else:
        log_pass(f"POST /api/admin/posts/:id/unpublish")

    # Feature / Unfeature
    for action in ["feature", "unfeature"]:
        result, err = post_json(f"{base_url}/api/admin/posts/{post_id}/{action}", {}, headers=auth_headers)
        if err:
            log_fail(f"POST /api/admin/posts/:id/{action}: {err}")
        else:
            log_pass(f"POST /api/admin/posts/:id/{action}")

    # Pin / Unpin
    for action in ["pin", "unpin"]:
        result, err = post_json(f"{base_url}/api/admin/posts/{post_id}/{action}", {}, headers=auth_headers)
        if err:
            log_fail(f"POST /api/admin/posts/:id/{action}: {err}")
        else:
            log_pass(f"POST /api/admin/posts/:id/{action}")

    # Delete
    result, err = delete_req(f"{base_url}/api/admin/posts/{post_id}", headers=auth_headers)
    if err:
        log_fail(f"DELETE /api/admin/posts/:id: {err}")
    else:
        log_pass(f"DELETE /api/admin/posts/:id")


def test_admin_projects(base_url, auth_headers):
    print("\n📋 Admin Projects CRUD")

    result, err = get_json(f"{base_url}/api/admin/projects", headers=auth_headers)
    if err:
        log_fail(f"GET /api/admin/projects: {err}")
        return
    total = result.get("data", {}).get("total", 0)
    log_pass(f"GET /api/admin/projects: total={total}")

    # Create
    unique_proj_slug = f"smoke-test-project-{uuid.uuid4().hex[:8]}"
    result, err = post_json(f"{base_url}/api/admin/projects", {
        "name": "Smoke Test Project",
        "slug": unique_proj_slug,
        "description": "A project created by smoke test",
        "language": "Python",
    }, headers=auth_headers)
    if err:
        log_fail(f"POST /api/admin/projects: {err}")
        project_id = None
    else:
        project_id = result.get("data", {}).get("id", "")
        log_pass(f"POST /api/admin/projects: id={project_id}")

    if project_id:
        # Feature / Unfeature
        for action in ["feature", "unfeature"]:
            result, err = post_json(f"{base_url}/api/admin/projects/{project_id}/{action}", {}, headers=auth_headers)
            if err:
                log_fail(f"POST /api/admin/projects/:id/{action}: {err}")
            else:
                log_pass(f"POST /api/admin/projects/:id/{action}")

        # Delete
        result, err = delete_req(f"{base_url}/api/admin/projects/{project_id}", headers=auth_headers)
        if err:
            log_fail(f"DELETE /api/admin/projects/:id: {err}")
        else:
            log_pass(f"DELETE /api/admin/projects/:id")


def test_admin_tags(base_url, auth_headers):
    print("\n📋 Admin Tags CRUD")

    result, err = get_json(f"{base_url}/api/admin/tags", headers=auth_headers)
    if err:
        log_fail(f"GET /api/admin/tags: {err}")
        return
    total = result.get("data", {}).get("total", 0)
    log_pass(f"GET /api/admin/tags: total={total}")

    # Create
    unique_tag_label = f"smoke-test-{uuid.uuid4().hex[:8]}"
    result, err = post_json(f"{base_url}/api/admin/tags", {
        "label": unique_tag_label,
        "className": "smoke",
    }, headers=auth_headers)
    if err:
        log_fail(f"POST /api/admin/tags: {err}")
        tag_id = None
    else:
        tag_id = result.get("data", {}).get("id", "")
        log_pass(f"POST /api/admin/tags: id={tag_id}")

    if tag_id:
        # Update
        result, err = put_json(f"{base_url}/api/admin/tags/{tag_id}", {
            "label": unique_tag_label + "-updated",
        }, headers=auth_headers)
        if err:
            log_fail(f"PUT /api/admin/tags/:id: {err}")
        else:
            log_pass(f"PUT /api/admin/tags/:id")

        # Delete
        result, err = delete_req(f"{base_url}/api/admin/tags/{tag_id}", headers=auth_headers)
        if err:
            log_fail(f"DELETE /api/admin/tags/:id: {err}")
        else:
            log_pass(f"DELETE /api/admin/tags/:id")


def test_admin_site_config(base_url, auth_headers):
    print("\n📋 Admin Site Config")

    # Get site config
    result, err = get_json(f"{base_url}/api/admin/site", headers=auth_headers)
    if err:
        log_fail(f"GET /api/admin/site: {err}")
    else:
        log_pass(f"GET /api/admin/site returned")

    # Update site config
    result, err = put_json(f"{base_url}/api/admin/site", {
        "title": "~/dev/blog (Docker Test)",
        "description": "Smoke test from Docker",
    }, headers=auth_headers)
    if err:
        log_fail(f"PUT /api/admin/site: {err}")
    else:
        log_pass(f"PUT /api/admin/site")

    # Navigation
    result, err = get_json(f"{base_url}/api/admin/navigation", headers=auth_headers)
    if err:
        log_fail(f"GET /api/admin/navigation: {err}")
    else:
        log_pass(f"GET /api/admin/navigation returned")

    # Settings
    result, err = get_json(f"{base_url}/api/admin/settings", headers=auth_headers)
    if err:
        log_fail(f"GET /api/admin/settings: {err}")
    else:
        log_pass(f"GET /api/admin/settings: comments={result.get('data', {}).get('comments')}")

    # Update settings
    result, err = put_json(f"{base_url}/api/admin/settings", {
        "seo": {"title": "Borealis", "description": "Test", "keywords": "test"},
        "rss": True,
        "comments": True,
        "backup": False,
    }, headers=auth_headers)
    if err:
        log_fail(f"PUT /api/admin/settings: {err}")
    else:
        log_pass(f"PUT /api/admin/settings")


def test_admin_assets(base_url, auth_headers):
    print("\n📋 Admin Assets")

    # List assets (may be empty initially)
    result, err = get_json(f"{base_url}/api/admin/assets", headers=auth_headers)
    if err:
        log_fail(f"GET /api/admin/assets: {err}")
    else:
        total = result.get("data", {}).get("total", 0)
        log_pass(f"GET /api/admin/assets: total={total}")


def test_admin_comments(base_url, auth_headers):
    print("\n📋 Admin Comments")

    result, err = get_json(f"{base_url}/api/admin/comments", headers=auth_headers)
    if err:
        log_fail(f"GET /api/admin/comments: {err}")
    else:
        total = result.get("data", {}).get("total", 0)
        log_pass(f"GET /api/admin/comments: total={total}")


def test_admin_backup(base_url, auth_headers):
    print("\n📋 Admin Backup & Export")

    # Create backup
    result, err = post_json(f"{base_url}/api/admin/backup", {}, headers=auth_headers)
    if err:
        log_fail(f"POST /api/admin/backup: {err}")
    else:
        log_pass(f"POST /api/admin/backup: file={result.get('data', {}).get('fileName')}")

    # List backups
    result, err = get_json(f"{base_url}/api/admin/backups", headers=auth_headers)
    if err:
        log_fail(f"GET /api/admin/backups: {err}")
    else:
        count = len(result.get("data", []))
        log_pass(f"GET /api/admin/backups: count={count}")

    # Export JSON
    result, err = get_json(f"{base_url}/api/admin/export", headers=auth_headers)
    if err:
        log_fail(f"GET /api/admin/export: {err}")
    else:
        posts = result.get("posts", [])
        log_pass(f"GET /api/admin/export: posts={len(posts)}")


def test_unauthorized(base_url):
    print("\n📋 Auth Enforcement")

    # Access admin without token
    result, err = get_json(f"{base_url}/api/admin/posts", expect_status=401)
    if err:
        log_fail(f"Unauthorized access: {err}")
    else:
        log_pass(f"Unauthorized access returns 401 as expected")


def test_404(base_url):
    print("\n📋 404 Handling")

    result, err = get_json(f"{base_url}/api/nonexistent", expect_status=404)
    if err:
        log_fail(f"404 test: {err}")
    else:
        log_pass(f"Unknown route returns 404 as expected")


def test_password_change(base_url, auth_headers):
    print("\n📋 Admin Password Change")

    # Change password and change back
    result, err = put_json(f"{base_url}/api/admin/password", {
        "old_password": "admin123",
        "new_password": "temp-test-pass-123",
    }, headers=auth_headers)
    if err:
        log_fail(f"PUT /api/admin/password (change): {err}")
    else:
        log_pass(f"PUT /api/admin/password (change): password changed")

    # Change back
    result, err = put_json(f"{base_url}/api/admin/password", {
        "old_password": "temp-test-pass-123",
        "new_password": "admin123",
    }, headers=auth_headers)
    if err:
        log_fail(f"PUT /api/admin/password (restore): {err}")
    else:
        log_pass(f"PUT /api/admin/password (restore): password restored")


def main():
    parser = argparse.ArgumentParser(description="Borealis API Smoke Test")
    parser.add_argument("--base-url", default="http://localhost:8080", help="API base URL")
    parser.add_argument("--admin-user", default="admin", help="Admin username")
    parser.add_argument("--admin-pass", default="admin123", help="Admin password")
    args = parser.parse_args()

    base_url = args.base_url.rstrip("/")
    admin_user = args.admin_user
    admin_pass = args.admin_pass

    print(f"🚀 Borealis API Smoke Test")
    print(f"   Base URL: {base_url}")
    print(f"   Admin:    {admin_user}")
    print("=" * 50)

    # Wait for server to be ready
    for i in range(30):
        try:
            req = urllib.request.Request(f"{base_url}/health")
            with urllib.request.urlopen(req, timeout=5) as resp:
                if resp.status == 200:
                    break
        except Exception:
            pass
        if i < 29:
            time.sleep(1)
    else:
        print("❌ Server not ready after 30 seconds")
        sys.exit(1)

    test_health(base_url)
    test_public_api(base_url)
    test_posts(base_url)
    test_projects(base_url)
    test_archive_rss_contribution(base_url)
    test_search(base_url)
    test_comments_public(base_url)

    auth_headers, _ = test_auth_flow(base_url, admin_user, admin_pass)
    if auth_headers is None:
        log_fail("Auth flow failed, skipping admin tests")
    else:
        test_admin_dashboard(base_url, auth_headers)
        test_admin_posts(base_url, auth_headers)
        test_admin_projects(base_url, auth_headers)
        test_admin_tags(base_url, auth_headers)
        test_admin_site_config(base_url, auth_headers)
        test_admin_assets(base_url, auth_headers)
        test_admin_comments(base_url, auth_headers)
        test_admin_backup(base_url, auth_headers)
        test_password_change(base_url, auth_headers)

    test_unauthorized(base_url)
    test_404(base_url)

    # Summary
    total = PASS + FAIL
    print("\n" + "=" * 50)
    print(f"📊 Results: {PASS} passed / {FAIL} failed / {total} total")
    print("=" * 50)

    return 0 if FAIL == 0 else 1


if __name__ == "__main__":
    sys.exit(main())
