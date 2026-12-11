// 匿名身份：后端把 author 当作客户端提交的自由字符串，不生成 ID。
// 两个评论入口（文章气泡、实验室气泡）共用同一个会话 ID 展示成「游客 a3f2」。
const KEY = 'borealis:guest-id';

function browserTag(): string {
  const ua = navigator.userAgent;
  const patterns: Array<[RegExp, string]> = [
    [/Edg\/([\d.]+)/, 'Edge'],
    [/OPR\/([\d.]+)/, 'Opera'],
    [/Firefox\/([\d.]+)/, 'Firefox'],
    [/Chrome\/([\d.]+)/, 'Chrome'],
    [/Version\/([\d.]+).*Safari/, 'Safari'],
  ];
  for (const [re, name] of patterns) {
    const m = ua.match(re);
    if (m) return `${name} ${m[1].split('.')[0]}`;
  }
  return 'Browser';
}

export function guestAuthor(): string {
  let id = sessionStorage.getItem(KEY);
  if (!id) {
    const bytes = new Uint8Array(2);
    crypto.getRandomValues(bytes);
    id = Array.from(bytes, b => b.toString(16).padStart(2, '0')).join('');
    sessionStorage.setItem(KEY, id);
  }
  return `游客 ${id} · ${browserTag()}`;
}
