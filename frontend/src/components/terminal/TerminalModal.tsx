import { useEffect, useRef, useState, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import ASCIIArtBlock from './ASCIIArtBlock';
import { LOGO_URL, buildSysInfo, TERMINAL_COMMANDS } from '../../config/terminal';
import { fetchRealStats } from '../../services/api';
import { apiPost, setToken } from '../../utils/apiClient';
import { issueEntryTicket } from '../../utils/entryTicket';
import { useI18n } from '../../i18n/LocaleProvider';

interface TerminalModalProps {
  isOpen: boolean;
  onClose: () => void;
}

type Step = 'boot' | 'command' | 'password' | 'confirm' | 'done';

const COLOR_CLASSES = {
  green: 'text-green',
  red: 'text-red',
  dim: 'text-text-dim',
  text: 'text-text',
  cyan: 'text-cyan',
  purple: 'text-purple',
  yellow: 'text-yellow',
} as const;

/** 本页面会话已持续的时长（真实值，替代原先写死的 "42 days"）。 */
function realUptime(): string {
  const ms = Date.now() - sessionStart;
  const totalMin = Math.floor(ms / 60000);
  const h = Math.floor(totalMin / 60);
  const m = totalMin % 60;
  return `up ${h}h ${m}m (current session)`;
}

const sessionStart = Date.now();

export default function TerminalModal({ isOpen, onClose }: TerminalModalProps) {
  const { t } = useI18n();
  const navigate = useNavigate();
  const bodyRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);

  const [step, setStep] = useState<Step>('boot');
  const [command, setCommand] = useState('');
  const [password, setPassword] = useState('');
  // 登录用户名：默认 admin，可通过 `sudo auth <user>` 指定。
  const [loginUser, setLoginUser] = useState('admin');
  const [history, setHistory] = useState<React.ReactNode[]>([]);
  const [bootReady, setBootReady] = useState(false);
  const [progress, setProgress] = useState(0);
  const [loginResult, setLoginResult] = useState<{ token: string; refreshToken: string; expiresIn: number } | null>(null);

  const handleArtReady = useCallback(() => {
    setBootReady(true);
  }, []);

  const scrollToBottom = useCallback(() => {
    if (bodyRef.current) {
      bodyRef.current.scrollTop = bodyRef.current.scrollHeight;
    }
  }, []);

  const push = useCallback((node: React.ReactNode) => {
    setHistory(prev => [...prev, node]);
  }, []);

  const pushLines = useCallback((nodes: React.ReactNode[]) => {
    setHistory(prev => [...prev, ...nodes]);
  }, []);

  /** neofetch：取真实统计后再渲染，避免展示编造的数字。 */
  const printNeofetch = useCallback(async () => {
    try {
      const stats = await fetchRealStats();
      push(<ASCIIArtBlock key={`neofetch-${Date.now()}`} svgUrl={LOGO_URL} artWidth={28} info={buildSysInfo(stats)} />);
    } catch {
      push(<ASCIIArtBlock key={`neofetch-${Date.now()}`} svgUrl={LOGO_URL} artWidth={28} info={buildSysInfo()} />);
    }
  }, [push]);

  const clearHistory = useCallback(() => {
    setHistory([]);
  }, []);

  const resetState = useCallback(() => {
    setStep('boot');
    setCommand('');
    setPassword('');
    setHistory([]);
    setBootReady(false);
    setProgress(0);
    setLoginResult(null);
  }, []);

  const handleEnterAdmin = useCallback((accessToken: string, refreshToken: string, expiresIn: number) => {
    // refresh_token 一并保存，access_token 过期时才能静默续期而不是把用户踢下线。
    setToken(accessToken, expiresIn, refreshToken);
    onClose();
    // access_token 已存进 sessionStorage，绝不再拼进 URL；
    // URL 里只带一次性入口票据，校验后即作废。
    navigate(`/admin?token=${issueEntryTicket()}`);
  }, [navigate, onClose]);

  useEffect(() => {
    if (!isOpen) {
      resetState();
      return;
    }
    resetState();
  }, [isOpen, resetState]);

  useEffect(() => {
    if (bootReady && step === 'boot') {
      setStep('command');
    }
  }, [bootReady, step]);

  useEffect(() => {
    scrollToBottom();
  }, [history, step, progress, scrollToBottom]);

  useEffect(() => {
    if (step === 'command' || step === 'password' || step === 'confirm') {
      const id = setTimeout(() => inputRef.current?.focus(), 50);
      return () => clearTimeout(id);
    }
  }, [step, history]);

  useEffect(() => {
    if (step !== 'done') return;
    setProgress(0);
    const interval = setInterval(() => {
      setProgress(p => {
        if (p >= 100) {
          clearInterval(interval);
          return 100;
        }
        return p + 4;
      });
    }, 80);
    return () => clearInterval(interval);
  }, [step]);

  useEffect(() => {
    if (progress === 100 && loginResult) {
      handleEnterAdmin(loginResult.token, loginResult.refreshToken, loginResult.expiresIn);
    }
  }, [progress, loginResult, handleEnterAdmin]);

  const printCommand = (cmd: string) => {
    push(
      <div className="flex">
        <span className={`${COLOR_CLASSES.green} shrink-0`}>nexus@borealis:~$ </span>
        <span className={`${COLOR_CLASSES.text} ml-1`}>{cmd}</span>
      </div>
    );
  };

  const printPasswordPrompt = (masked: string) => {
    push(
      <div className="flex">
        <span className={`${COLOR_CLASSES.green} shrink-0`}>[sudo] password for nexus: </span>
        <span className={`${COLOR_CLASSES.text} ml-1`}>{'•'.repeat(masked.length)}</span>
      </div>
    );
  };

  const printHelp = () => {
    pushLines([
      <div key="help-h" className={COLOR_CLASSES.cyan}>{t('terminal.helpHeader')}</div>,
      ...TERMINAL_COMMANDS.map((c, i) => (
        <div key={`help-${i}`} className="flex gap-4">
          <span className={`w-[140px] shrink-0 ${COLOR_CLASSES.yellow}`}>{c.name}</span>
          <span className={COLOR_CLASSES.dim}>{t(c.descKey)}</span>
        </div>
      )),
    ]);
  };

  const runCommand = (raw: string) => {
    const cmd = raw.trim();
    const lower = cmd.toLowerCase();

    switch (lower) {
      case '':
        break;
      case 'help':
        printHelp();
        break;
      case 'clear':
        clearHistory();
        break;
      case 'neofetch':
        void printNeofetch();
        break;
      case 'whoami':
        push(<span className={COLOR_CLASSES.text}>nexus (guest)</span>);
        break;
      case 'date':
        push(<span className={COLOR_CLASSES.text}>{new Date().toLocaleString('zh-CN')}</span>);
        break;
      case 'uptime':
        push(<span className={COLOR_CLASSES.text}>{realUptime()}</span>);
        break;
      case 'sudo auth admin':
        setLoginUser('admin');
        setStep('password');
        break;
      case 'exit':
      case 'quit':
        onClose();
        return;
      default:
        // sudo auth <user>：允许指定非 admin 账号，否则只能登录写死的 admin。
        if (lower.startsWith('sudo auth ') && cmd.slice(10).trim()) {
          setLoginUser(cmd.slice(10).trim());
          setStep('password');
          break;
        }
        push(<span className={COLOR_CLASSES.red}>bash: {cmd}: command not found</span>);
        push(<span className={COLOR_CLASSES.dim}>{t('terminal.helpHint')}</span>);
    }
  };

  const handleCommandSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const cmd = command;
    printCommand(cmd);
    setCommand('');
    runCommand(cmd);
  };

  const handlePasswordSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const pwd = password;
    printPasswordPrompt(pwd);
    setPassword('');

    push(<span className={COLOR_CLASSES.dim}>{t('terminal.verifying')}</span>);

    try {
      const res = await apiPost<{
        admin_id: string;
        username: string;
        role: string;
        access_token: string;
        refresh_token: string;
        expires_in: number;
      }>('/admin/login', { username: loginUser, password: pwd });

      setLoginResult({ token: res.access_token, refreshToken: res.refresh_token, expiresIn: res.expires_in });
      push(<span className={COLOR_CLASSES.green}>{t('terminal.authSuccessPlain')}</span>);
      setStep('confirm');
    } catch (err) {
      const msg = err instanceof Error ? err.message : t('terminal.authUnknown');
      push(<span className={COLOR_CLASSES.red}>{t('terminal.authFailed')} {msg}</span>);
      setTimeout(() => {
        push(<span className={COLOR_CLASSES.dim}>&nbsp;</span>);
        setStep('command');
      }, 1000);
    }
  };

  const handleConfirmSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const answer = ((e.currentTarget as HTMLFormElement).elements.namedItem('confirm') as HTMLInputElement).value;
    push(
      <div className="flex">
        <span className={`${COLOR_CLASSES.green} shrink-0`}>{t('terminal.authPrompt')}</span>
        <span className={`${COLOR_CLASSES.text} ml-1`}>{answer}</span>
      </div>
    );

    if (answer.toLowerCase() === 'y') {
      push(<span className={COLOR_CLASSES.green}>{t('terminal.authSuccess')}</span>);
      setStep('done');
    } else {
      push(<span className={COLOR_CLASSES.dim}>{t('terminal.authCancelled')}</span>);
      setTimeout(onClose, 1000);
    }
  };

  if (!isOpen) return null;

  return (
    <div
      className="fixed inset-0 z-[9998] flex items-center justify-center bg-black/70 backdrop-blur-sm"
      onClick={e => { if (e.target === e.currentTarget) onClose(); }}
    >
      <div className="w-[640px] max-w-[92vw] max-h-[84vh] bg-surface border border-border rounded-lg shadow-[0_20px_60px_rgba(0,0,0,0.6)] overflow-hidden flex flex-col">
        {/* Titlebar */}
        <div className="flex items-center gap-2.5 px-4 py-2.5 bg-surface-2 border-b border-border">
          <div className="flex gap-2 shrink-0">
            <button
              onClick={onClose}
              className="w-3 h-3 rounded-full bg-[#ff5f56] hover:brightness-110"
              aria-label="close"
            />
            <div className="w-3 h-3 rounded-full bg-[#ffbd2e]" />
            <div className="w-3 h-3 rounded-full bg-[#27c93f]" />
          </div>
          <div className="flex-1 text-center text-xs font-mono text-text-dim">
            nexus@borealis: ~ — auth_admin.py
          </div>
        </div>

        {/* Body */}
        <div
          ref={bodyRef}
          className="flex-1 min-h-[300px] max-h-[60vh] overflow-y-auto p-5 font-mono text-sm leading-relaxed text-[#00ff41]"
        >
          <ASCIIArtBlock
            svgUrl={LOGO_URL}
            artWidth={28}
            info={buildSysInfo()}
            onReady={handleArtReady}
          />

          {history.map((line, i) => (
            <div key={`hist-${i}`} className="whitespace-pre-wrap break-all min-h-[1.7em]">
              {line}
            </div>
          ))}

          {step === 'command' && (
            <form onSubmit={handleCommandSubmit} className="flex items-center min-h-[1.7em]">
              <span className={`${COLOR_CLASSES.green} shrink-0`}>nexus@borealis:~$ </span>
              <input
                ref={inputRef}
                type="text"
                value={command}
                onChange={e => setCommand(e.target.value)}
                className="flex-1 bg-transparent border-none outline-none text-[#00ff41] font-mono text-sm p-0 ml-1"
                autoFocus
              />
            </form>
          )}

          {step === 'password' && (
            <form onSubmit={handlePasswordSubmit} className="flex items-center min-h-[1.7em]">
              <span className={`${COLOR_CLASSES.green} shrink-0`}>[sudo] password for nexus: </span>
              <input
                ref={inputRef}
                type="password"
                value={password}
                onChange={e => setPassword(e.target.value)}
                className="flex-1 bg-transparent border-none outline-none text-[#00ff41] font-mono text-sm p-0 ml-1"
                autoFocus
              />
            </form>
          )}

          {step === 'confirm' && (
            <form onSubmit={handleConfirmSubmit} className="flex items-center min-h-[1.7em]">
              <span className={`${COLOR_CLASSES.green} shrink-0`}>{t('terminal.authPrompt')}</span>
              <input
                ref={inputRef}
                name="confirm"
                type="text"
                className="flex-1 bg-transparent border-none outline-none text-[#00ff41] font-mono text-sm p-0 ml-1"
                autoFocus
              />
            </form>
          )}

          {step === 'done' && (
            <div className="min-h-[1.7em] whitespace-pre text-green">
              {`[${'#'.repeat(Math.round(progress / 5)).padEnd(20, '.')}] ${progress.toString().padStart(3, ' ')}%`}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
