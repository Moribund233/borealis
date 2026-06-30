const BASE_URL = process.env.REACT_APP_API_BASE_URL || 'http://localhost:8080/api';

interface ApiResponse<T> {
  code: number;
  message: string;
  data: T;
}

function getToken(): string | null {
  return sessionStorage.getItem('borealis_admin_token');
}

function setToken(token: string, expiresIn: number): void {
  sessionStorage.setItem('borealis_admin_token', token);
  sessionStorage.setItem('borealis_admin_token_at', String(Date.now() + expiresIn * 1000));
}

function clearToken(): void {
  sessionStorage.removeItem('borealis_admin_token');
  sessionStorage.removeItem('borealis_admin_token_at');
}

/** 校验 URL 携带的 JWT 是否与 sessionStorage 中一致且未过期 */
function validateToken(urlToken: string | null): boolean {
  if (!urlToken) return false;
  const stored = sessionStorage.getItem('borealis_admin_token');
  const expiresAt = Number(sessionStorage.getItem('borealis_admin_token_at') || '0');
  return stored === urlToken && Date.now() <= expiresAt;
}

export async function apiGet<T>(path: string): Promise<T> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };
  const token = getToken();
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const res = await fetch(`${BASE_URL}${path}`, { headers });
  if (!res.ok) {
    if (res.status === 401) {
      clearToken();
      window.location.href = '/';
    }
    throw new Error(`API ${res.status}: ${res.statusText}`);
  }

  const body: ApiResponse<T> = await res.json();
  if (body.code !== 0) {
    throw new Error(body.message || `API error code ${body.code}`);
  }
  return body.data;
}

export async function apiPost<T>(path: string, payload?: unknown): Promise<T> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };
  const token = getToken();
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const res = await fetch(`${BASE_URL}${path}`, {
    method: 'POST',
    headers,
    body: payload ? JSON.stringify(payload) : undefined,
  });

  if (!res.ok) {
    if (res.status === 401) {
      clearToken();
      window.location.href = '/';
    }
    const body = await res.json().catch(() => null);
    throw new Error(body?.message || `API ${res.status}: ${res.statusText}`);
  }

  const body: ApiResponse<T> = await res.json();
  if (body.code !== 0) {
    throw new Error(body.message || `API error code ${body.code}`);
  }
  return body.data;
}

export async function apiPut<T>(path: string, payload: unknown): Promise<T> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };
  const token = getToken();
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const res = await fetch(`${BASE_URL}${path}`, {
    method: 'PUT',
    headers,
    body: JSON.stringify(payload),
  });

  if (!res.ok) {
    if (res.status === 401) {
      clearToken();
      window.location.href = '/';
    }
    const body = await res.json().catch(() => null);
    throw new Error(body?.message || `API ${res.status}: ${res.statusText}`);
  }

  const body: ApiResponse<T> = await res.json();
  if (body.code !== 0) {
    throw new Error(body.message || `API error code ${body.code}`);
  }
  return body.data;
}

export async function apiDelete<T>(path: string): Promise<T> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };
  const token = getToken();
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const res = await fetch(`${BASE_URL}${path}`, {
    method: 'DELETE',
    headers,
  });

  if (!res.ok) {
    if (res.status === 401) {
      clearToken();
      window.location.href = '/';
    }
    const body = await res.json().catch(() => null);
    throw new Error(body?.message || `API ${res.status}: ${res.statusText}`);
  }

  const body: ApiResponse<T> = await res.json();
  if (body.code !== 0) {
    throw new Error(body.message || `API error code ${body.code}`);
  }
  return body.data;
}

export { setToken, clearToken, getToken, validateToken };
