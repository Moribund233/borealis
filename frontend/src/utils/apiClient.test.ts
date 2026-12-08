import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest';

/**
 * apiClient 的令牌续期是整块逻辑里最容易出事的部分：
 * 后端刷新是一次性的（旧 refresh_token 用一次就作废），若并发请求各自去刷新，
 * 第一个成功、其余全部失败并把用户踢下线。这里钉住"只刷新一次 + 请求被重放"。
 */

function mockSession() {
  const store = new Map<string, string>();
  globalThis.sessionStorage = {
    getItem: (k: string) => (store.has(k) ? store.get(k)! : null),
    setItem: (k: string, v: string) => void store.set(k, String(v)),
    removeItem: (k: string) => void store.delete(k),
    clear: () => store.clear(),
    key: () => null,
    length: 0,
  } as Storage;
  return store;
}

describe('apiClient 令牌续期', () => {
  let store: Map<string, string>;
  let refreshCalls = 0;
  let fetchMock: ReturnType<typeof vi.fn>;

  beforeEach(async () => {
    store = mockSession();
    refreshCalls = 0;
    vi.resetModules();

    fetchMock = vi.fn(async (url: string, init?: RequestInit) => {
      if (String(url).includes('/admin/refresh')) {
        refreshCalls += 1;
        // 拉长窗口，制造并发撞车
        await new Promise(r => setTimeout(r, 30));
        const sent = JSON.parse(String(init?.body ?? '{}')).refresh_token;
        const valid = sent === 'refresh-1' || sent === 'refresh-2';
        if (!valid) {
          return { ok: false, status: 401, json: async () => ({ code: 401, message: 'bad refresh' }) } as Response;
        }
        return {
          ok: true,
          status: 200,
          json: async () => ({
            code: 0,
            message: 'ok',
            data: { access_token: 'new-access', refresh_token: 'refresh-2', expires_in: 3600 },
          }),
        } as Response;
      }

      const auth = new Headers(init?.headers as HeadersInit).get('Authorization');
      if (auth === 'Bearer new-access') {
        return { ok: true, status: 200, json: async () => ({ code: 0, message: 'ok', data: { hit: true } }) } as Response;
      }
      return { ok: false, status: 401, json: async () => ({ code: 401, message: 'expired' }) } as Response;
    });

    vi.stubGlobal('fetch', fetchMock);
    vi.stubGlobal('window', { location: { href: '/' } });
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('并发 401 只触发一次刷新，且所有请求最终成功', async () => {
    store.set('borealis_admin_token', 'old-access');
    store.set('borealis_admin_refresh_token', 'refresh-1');

    const { apiGet } = await import('./apiClient');
    const results = await Promise.all([
      apiGet('/a'), apiGet('/b'), apiGet('/c'), apiGet('/d'), apiGet('/e'),
    ]);

    expect(results).toHaveLength(5);
    expect(refreshCalls).toBe(1);
    expect(store.get('borealis_admin_token')).toBe('new-access');
    // 一次性刷新：新 refresh_token 必须回写，否则下次续不上
    expect(store.get('borealis_admin_refresh_token')).toBe('refresh-2');
  });

  it('没有 refresh_token 时保持 401，交给调用方登出', async () => {
    store.set('borealis_admin_token', 'dead');

    const { apiGet, ApiError } = await import('./apiClient');
    await expect(apiGet('/x')).rejects.toBeInstanceOf(ApiError);
  });

  it('刷新失败后不无限重试', async () => {
    store.set('borealis_admin_token', 'dead');
    store.set('borealis_admin_refresh_token', 'revoked');

    const { apiGet } = await import('./apiClient');
    await expect(apiGet('/y')).rejects.toThrow();
    // 只尝试了一次刷新，没有循环
    expect(refreshCalls).toBe(1);
  });
});
