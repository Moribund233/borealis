import type { SysInfoItem } from '../components/terminal/ASCIIArtBlock';
import type { MessageKey } from '../i18n/locales';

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
