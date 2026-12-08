import { API_BASE_URL, TOKEN_STORAGE_KEY, TOKEN_EXPIRY_STORAGE_KEY } from '../config/api';

/** 后端统一响应信封：code 为 0 表示成功，data 承载业务数据。 */
interface ApiResponse<T> {
  code: number;
  message: string;
  data: T;
}

export class ApiError extends Error {
  status: number;
  constructor(message: string, status: number) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
  }
}

function getToken(): string | null {
  return sessionStorage.getItem(TOKEN_STORAGE_KEY);
}

function setToken(token: string, expiresIn: number): void {
  sessionStorage.setItem(TOKEN_STORAGE_KEY, token);
  sessionStorage.setItem(TOKEN_EXPIRY_STORAGE_KEY, String(Date.now() + expiresIn * 1000));
}

function clearToken(): void {
  sessionStorage.removeItem(TOKEN_STORAGE_KEY);
  sessionStorage.removeItem(TOKEN_EXPIRY_STORAGE_KEY);
}

/** 校验 sessionStorage 中是否持有未过期的 access_token（不再与 URL 比对）。 */
function hasValidToken(): boolean {
  const stored = sessionStorage.getItem(TOKEN_STORAGE_KEY);
  const expiresAt = Number(sessionStorage.getItem(TOKEN_EXPIRY_STORAGE_KEY) || '0');
  return Boolean(stored) && Date.now() <= expiresAt;
}

function authHeaders(): Record<string, string> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };
  const token = getToken();
  if (token) headers['Authorization'] = `Bearer ${token}`;
  return headers;
}

/** 401 统一登出：清令牌后回到首页。 */
function handleUnauthorized(): void {
  clearToken();
  window.location.href = '/';
}

async function readEnvelope<T>(res: Response): Promise<T> {
  const body: ApiResponse<T> = await res.json().catch(() => null);
  if (!body) throw new ApiError(`API ${res.status}: ${res.statusText}`, res.status);
  if (body.code !== 0) throw new ApiError(body.message || `API error code ${body.code}`, res.status);
  return body.data;
}

async function request<T>(method: string, path: string, payload?: unknown): Promise<T> {
  const res = await fetch(`${API_BASE_URL}${path}`, {
    method,
    headers: authHeaders(),
    body: payload === undefined ? undefined : JSON.stringify(payload),
  });

  if (!res.ok) {
    if (res.status === 401) handleUnauthorized();
    const body = await res.json().catch(() => null);
    throw new ApiError(body?.message || `API ${res.status}: ${res.statusText}`, res.status);
  }

  return readEnvelope<T>(res);
}

export function apiGet<T>(path: string): Promise<T> {
  return request<T>('GET', path);
}

export function apiPost<T>(path: string, payload?: unknown): Promise<T> {
  return request<T>('POST', path, payload);
}

export function apiPut<T>(path: string, payload: unknown): Promise<T> {
  return request<T>('PUT', path, payload);
}

export function apiDelete<T>(path: string): Promise<T> {
  return request<T>('DELETE', path);
}

/**
 * 带鉴权的原始请求：用于上传（FormData）与下载等不能走 JSON 信封的场景。
 * 返回 Response 本身，调用方自行决定解析方式。
 */
export function apiRaw(path: string, init: RequestInit = {}): Promise<Response> {
  const token = getToken();
  const headers = new Headers(init.headers);
  if (token) headers.set('Authorization', `Bearer ${token}`);
  return fetch(`${API_BASE_URL}${path}`, { ...init, headers });
}

/**
 * 带鉴权地下载文件并触发浏览器保存。
 *
 * 不能用 window.open(url) 直接开下载链接：那样无法附加 Authorization 头，
 * 而 access_token 绝不能出现在 URL 里（会进历史记录与访问日志）。
 * 因此这里用 fetch 带 Bearer 取回 blob，再走本地 object URL 保存。
 *
 * @param path API 相对路径，如 /admin/export
 * @param fallbackName 后端未给 Content-Disposition 时使用的文件名
 */
export async function downloadFile(path: string, fallbackName: string): Promise<void> {
  const res = await apiRaw(path, { method: 'GET' });
  if (!res.ok) {
    if (res.status === 401) handleUnauthorized();
    const body = await res.json().catch(() => null);
    throw new ApiError(body?.message || `下载失败 (${res.status})`, res.status);
  }

  const disposition = res.headers.get('Content-Disposition') || '';
  const encoded = /filename\*=UTF-8''([^;]+)/i.exec(disposition);
  const plain = /filename="?([^";]+)"?/i.exec(disposition);
  const fileName = encoded ? decodeURIComponent(encoded[1]) : (plain ? plain[1] : fallbackName);

  const blob = await res.blob();
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = fileName;
  document.body.appendChild(a);
  a.click();
  a.remove();
  // 交给浏览器接管后再释放，避免部分浏览器下载中断。
  setTimeout(() => URL.revokeObjectURL(url), 10_000);
}

export { setToken, clearToken, getToken, hasValidToken };
