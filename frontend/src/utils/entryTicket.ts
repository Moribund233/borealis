/**
 * 后台入口票据（临时令牌）。
 *
 * 设计意图：URL 里的 ?token= 只是一次性的"进入后台"入口凭证，用于确认
 * "本次进入是由刚登录的这个人发起的"，它**不是**访问 API 的凭据。
 *
 * 真正的 API 鉴权凭据是 access_token，只存在 sessionStorage、只经
 * Authorization 头发出，永远不出现在 URL / 历史记录 / Referer / 访问日志里。
 *
 * 旧实现把后端签发的 access_token 直接拼进 URL，等于把真实凭据写进了
 * 浏览器历史与代理日志——这是一个真实的安全缺陷，本文件是它的替代方案。
 */

const TICKET_TTL_MS = 60_000;
const STORAGE_KEY = 'borealis_admin_entry_ticket';

interface EntryTicket {
  value: string;
  expiresAt: number;
}

/** 生成一次性入口票据（32 字节随机，base64url）。 */
function randomTicket(): string {
  const bytes = new Uint8Array(32);
  crypto.getRandomValues(bytes);
  return btoa(String.fromCharCode(...bytes))
    .replace(/\+/g, '-')
    .replace(/\//g, '_')
    .replace(/=+$/, '');
}

/**
 * 下发入口票据：写入 sessionStorage（供本标签页校验）并返回其值，
 * 调用方只把它拼进 navigate 的 URL。
 */
export function issueEntryTicket(): string {
  const ticket: EntryTicket = { value: randomTicket(), expiresAt: Date.now() + TICKET_TTL_MS };
  sessionStorage.setItem(STORAGE_KEY, JSON.stringify(ticket));
  return ticket.value;
}

/**
 * 校验并消费 URL 携带的入口票据。
 *
 * 校验成功立即从 sessionStorage 删除，因此同一票据只能用一次；
 * 过期、未签发、不匹配都视为无效。
 */
export function consumeEntryTicket(urlTicket: string | null): boolean {
  if (!urlTicket) return false;

  const raw = sessionStorage.getItem(STORAGE_KEY);
  if (!raw) return false;

  // 无论成功与否都清掉，避免票据残留可被重放。
  sessionStorage.removeItem(STORAGE_KEY);

  try {
    const ticket: EntryTicket = JSON.parse(raw);
    return ticket.value === urlTicket && Date.now() <= ticket.expiresAt;
  } catch {
    return false;
  }
}
