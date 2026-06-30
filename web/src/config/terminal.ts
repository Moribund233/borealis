import type { SysInfoItem } from '../components/terminal/ASCIIArtBlock';

/**
 * 模拟终端配置
 * 注意：ADMIN_PASSWORD 仅为前端演示用途，不具备真正的安全校验能力。
 * 正式环境应通过后端接口完成管理员身份验证。
 */
export const ADMIN_PASSWORD = 'admin123';

/** 默认登录会话有效期（毫秒） */
export const ADMIN_SESSION_TTL = 1000 * 60 * 30;

/** Galaxy logo 资源路径（部署于 public/logo.svg） */
export const LOGO_URL = '/logo.svg';

export const SYS_INFO: SysInfoItem[] = [
  { label: 'OS', value: 'Borealis Blog Engine 2.4.1' },
  { label: 'Kernel', value: 'Gin 1.10 · GORM · SQLite' },
  { label: 'Uptime', value: '42 days 12:34:56' },
  { label: 'Posts', value: '128 published · 32 drafts' },
  { label: 'Projects', value: '12 active · 20 archived' },
  { label: 'Stars', value: '2,400 ✦ across all repos' },
  { label: 'Memory', value: '42% used — 256 MiB / 512 MiB' },
  { label: 'Status', value: '🟢 Online · Serving since 2024' },
  { label: 'Location', value: 'Beijing, China · UTC+8' },
];

export const TERMINAL_COMMANDS = [
  { name: 'help', desc: '显示可用命令' },
  { name: 'neofetch', desc: '重新渲染系统信息与 ASCII 艺术' },
  { name: 'whoami', desc: '显示当前用户' },
  { name: 'date', desc: '显示当前时间' },
  { name: 'uptime', desc: '显示运行时长' },
  { name: 'clear', desc: '清空终端' },
  { name: 'sudo auth admin', desc: '进入管理员认证流程' },
  { name: 'exit / quit', desc: '关闭终端' },
] as const;
