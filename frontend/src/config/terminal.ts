import type { SysInfoItem } from '../components/terminal/ASCIIArtBlock';
import type { MessageKey } from '../i18n/locales';

/** Galaxy logo 资源路径（部署于 public/logo.svg） */
export const LOGO_URL = '/logo.svg';

/**
 * 构建 neofetch 的系统信息。
 *
 * 早期这里是写死的假数据（"42 days"、"2400 stars"），与站点实际状态无关，
 * 用户看到的 uptime 和文章数都是编的。现在改为从 GET /stats/realtime 取真实
 * 数字；取不到时明确显示 n/a，不再编造。
 */
export function buildSysInfo(stats?: { posts?: number; projects?: number; tags?: number; categories?: number; views?: number }): SysInfoItem[] {
  const n = (v?: number) => (typeof v === 'number' ? String(v) : 'n/a');
  return [
    { label: 'OS', value: 'Borealis Blog Engine' },
    { label: 'Kernel', value: 'Gin · GORM · SQLite' },
    { label: 'Posts', value: `${n(stats?.posts)} published` },
    { label: 'Projects', value: n(stats?.projects) },
    { label: 'Tags', value: n(stats?.tags) },
    { label: 'Categories', value: n(stats?.categories) },
    { label: 'Views', value: n(stats?.views) },
    { label: 'Status', value: stats ? '🟢 Online' : '⚪ stats unavailable' },
  ];
}

export const TERMINAL_COMMANDS: { name: string; descKey: MessageKey }[] = [
  { name: 'help', descKey: 'terminal.cmd.help' },
  { name: 'neofetch', descKey: 'terminal.cmd.neofetch' },
  { name: 'whoami', descKey: 'terminal.cmd.whoami' },
  { name: 'date', descKey: 'terminal.cmd.date' },
  { name: 'uptime', descKey: 'terminal.cmd.uptime' },
  { name: 'clear', descKey: 'terminal.cmd.clear' },
  { name: 'sudo auth admin', descKey: 'terminal.cmd.auth' },
  { name: 'exit / quit', descKey: 'terminal.cmd.exit' },
];
