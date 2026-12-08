import {
  API_BASE_URL,
  TOKEN_STORAGE_KEY,
  TOKEN_EXPIRY_STORAGE_KEY,
  REFRESH_TOKEN_STORAGE_KEY,
} from '../config/api';

/** 后端统一响应信封：code 为 0 表示成功，data 承载业务数据。 */
interface ApiResponse<T> {
  code: number;
  message: string;
  data: T;
}

/** 会话过期事件名：首页监听它来弹出登录终端。 */
export const SESSION_EXPIRED_EVENT = 'borealis:session-expired';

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

function getRefreshToken(): string | null {
  return sessionStorage.getItem(REFRESH_TOKEN_STORAGE_KEY);
}

/**
 * 保存登录/刷新返回的令牌对。
 *
 * refresh_token 必须一并保存：后端的刷新是一次性的，换发成功后旧的那一对立即
 * 作废，不保存新值下次就续不上了。
 */
function setToken(accessToken: string, expiresIn: number, refreshToken?: string): void {
  sessionStorage.setItem(TOKEN_STORAGE_KEY, accessToken);
  sessionStorage.setItem(TOKEN_EXPIRY_STORAGE_KEY, String(Date.now() + expiresIn * 1000));
  if (refreshToken) sessionStorage.setItem(REFRESH_TOKEN_STORAGE_KEY, refreshToken);
}

function clearToken(): void {
  sessionStorage.removeItem(TOKEN_STORAGE_KEY);
  sessionStorage.removeItem(TOKEN_EXPIRY_STORAGE_KEY);
  sessionStorage.removeItem(REFRESH_TOKEN_STORAGE_KEY);
}

/** 校验 sessionStorage 中是否持有未过期的 access_token。 */
function hasValidToken(): boolean {
  const stored = sessionStorage.getItem(TOKEN_STORAGE_KEY);
  const expiresAt = Number(sessionStorage.getItem(TOKEN_EXPIRY_STORAGE_KEY) || '0');
  return Boolean(stored) && Date.now() <= expiresAt;
}

/**
 * 是否存在可用的登录会话。
 *
 * 访问令牌过期但还留着 refresh_token 时也算有会话：此时首个 API 请求会拿到 401
 * 并自动续期，不该在入口就判定为未登录（否则刷新页面即被踢回 404）。
 */
function hasSession(): boolean {
  return hasValidToken() || Boolean(getRefreshToken());
}

function authHeaders(): Record<string, string> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };
  const token = getToken();
  if (token) headers['Authorization'] = `Bearer ${token}`;
  return headers;
}

/**
 * 401 且无法续期时的统一处理。
 *
 * 管理端会话过期不应该静默跳首页——用户只会看到"页面被清空了"。这里带上
 * ?expired=1 回到首页，由 ShellLayout 据此自动打开终端登录并提示已过期，
 * 让"需要重新登录"这件事对用户可见。
 */
function handleUnauthorized(): void {
  clearToken();
  // 已经在首页时不重复跳转，避免刷新循环。
  if (window.location.pathname === '/') {
    window.dispatchEvent(new CustomEvent(SESSION_EXPIRED_EVENT));
    return;
  }
  window.location.href = '/?expired=1';
}

/**
 * 正在进行的刷新请求。
 *
 * 后端刷新是一次性的，多个请求同时收到 401 时若各自去刷新，第一个会成功、
 * 其余会因为旧 refresh_token 已作废而全部失败并把用户踢下线。因此共享同一个
 * 进行中的 Promise，只真正刷新一次。
 */
let refreshInFlight: Promise<boolean> | null = null;

/** 用 refresh_token 换一对新令牌；成功返回 true 并已写回 sessionStorage。 */
async function refreshAccessToken(): Promise<boolean> {
  const refreshToken = getRefreshToken();
  if (!refreshToken) return false;

  try {
    const res = await fetch(`${API_BASE_URL}/admin/refresh`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ refresh_token: refreshToken }),
    });
    if (!res.ok) return false;

    const body: ApiResponse<{
      access_token?: string;
      refresh_token?: string;
      expires_in?: number;
    }> = await res.json().catch(() => null);

    if (!body || body.code !== 0 || !body.data?.access_token) return false;

    setToken(body.data.access_token, body.data.expires_in ?? 3600, body.data.refresh_token);
    return true;
  } catch {
    return false;
  }
}

/** 触发（或复用）一次刷新，返回是否已拿到新令牌。 */
function ensureRefreshed(): Promise<boolean> {
  if (!refreshInFlight) {
    refreshInFlight = refreshAccessToken().finally(() => {
      refreshInFlight = null;
    });
  }
  return refreshInFlight;
}

async function readEnvelope<T>(res: Response): Promise<T> {
  const body: ApiResponse<T> = await res.json().catch(() => null);
  if (!body) throw new ApiError(`API ${res.status}: ${res.statusText}`, res.status);
  if (body.code !== 0) throw new ApiError(body.message || `API error code ${body.code}`, res.status);
  return body.data;
}

/**
 * 发一次请求；401 时尝试续期并重放一次。
 *
 * 续期失败才真正登出——这样令牌过期不会直接把正在编辑的内容丢掉。
 * 只重放一次，避免刷新成功后仍失败时的无限循环。
 */
async function send(path: string, init: () => RequestInit): Promise<Response> {
  const first = await fetch(`${API_BASE_URL}${path}`, init());
  if (first.status !== 401) return first;

  const refreshed = await ensureRefreshed();
  if (!refreshed) return first;

  return fetch(`${API_BASE_URL}${path}`, init());
}

async function request<T>(method: string, path: string, payload?: unknown): Promise<T> {
  const res = await send(path, () => ({
    method,
    headers: authHeaders(),
    body: payload === undefined ? undefined : JSON.stringify(payload),
  }));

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
 * 返回 Response 本身，调用方自行决定解析方式。与 request 一样在 401 时尝试续期。
 */
export function apiRaw(path: string, init: RequestInit = {}): Promise<Response> {
  return send(path, () => {
    const token = getToken();
    const headers = new Headers(init.headers);
    if (token) headers.set('Authorization', `Bearer ${token}`);
    return { ...init, headers };
  });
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

export { setToken, clearToken, getToken, hasValidToken, hasSession };
