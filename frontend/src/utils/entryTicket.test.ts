import { describe, it, expect, beforeEach, vi } from 'vitest';
import { issueEntryTicket, consumeEntryTicket } from './entryTicket';

/**
 * 入口票据是一次性、短时有效的：这些性质靠手工点页面很难覆盖，
 * 一旦改坏就是"后台进不去"或"票据可重放"，所以用测试钉住。
 */
describe('entryTicket', () => {
  beforeEach(() => {
    sessionStorage.clear();
    vi.restoreAllMocks();
  });

  it('签发的票据可以被消费一次', () => {
    const ticket = issueEntryTicket();
    expect(ticket).toBeTruthy();
    expect(consumeEntryTicket(ticket)).toBe(true);
  });

  it('同一票据不能重放', () => {
    const ticket = issueEntryTicket();
    expect(consumeEntryTicket(ticket)).toBe(true);
    expect(consumeEntryTicket(ticket)).toBe(false);
  });

  it('拒绝与已签发值不匹配的票据', () => {
    issueEntryTicket();
    expect(consumeEntryTicket('not-the-ticket')).toBe(false);
  });

  it('没有签发过票据时拒绝任何值', () => {
    expect(consumeEntryTicket('anything')).toBe(false);
    expect(consumeEntryTicket(null)).toBe(false);
  });

  it('过期票据被拒绝', () => {
    vi.useFakeTimers();
    const ticket = issueEntryTicket();
    // 票据 TTL 为 60s，推进到 61s 后应失效
    vi.advanceTimersByTime(61_000);
    expect(consumeEntryTicket(ticket)).toBe(false);
    vi.useRealTimers();
  });

  it('校验失败也会清除票据，避免残留可被重放', () => {
    issueEntryTicket();
    consumeEntryTicket('wrong');
    // 再次用正确值也拿不到（因为已经被删掉了）
    expect(sessionStorage.getItem('borealis_admin_entry_ticket')).toBeNull();
  });

  it('每次签发的票据都不同', () => {
    const a = issueEntryTicket();
    const b = issueEntryTicket();
    expect(a).not.toBe(b);
    // 32 字节 base64url 编码后为 43 个字符
    expect(a).toHaveLength(43);
  });
});
