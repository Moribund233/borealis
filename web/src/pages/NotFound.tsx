import { useEffect, useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { TriangleAlert } from 'lucide-react';

interface TerminalWindowProps {
  className?: string;
  title?: string;
  children: React.ReactNode;
}

const ERROR_ASCII = [
  ' _____ ____  ____   ___  ____  ',
  '| ____|  _ \\|  _ \\ / _ \\|  _ \\ ',
  '|  _| | |_) | |_) | | | | |_) |',
  '| |___|  _ <|  _ <| |_| |  _ < ',
  '|_____|_| \\_\\_| \\_\\\\___/|_| \\_\\',
].join('\n');

function TerminalWindow({ className = '', title = 'nexus@borealis: ~', children }: TerminalWindowProps) {
  return (
    <div
      className={[
        'absolute bg-surface-2 border border-border rounded-lg',
        'shadow-[0_20px_60px_rgba(0,0,0,0.5),0_0_40px_rgba(0,255,65,0.04)]',
        'overflow-hidden font-mono text-sm leading-relaxed text-[#00ff41]',
        className,
      ].join(' ')}
    >
      <div className="flex items-center gap-2 px-3 py-2 bg-surface-3 border-b border-border">
        <div className="w-2.5 h-2.5 rounded-full bg-red" />
        <div className="w-2.5 h-2.5 rounded-full bg-yellow" />
        <div className="w-2.5 h-2.5 rounded-full bg-green" />
        <span className="ml-2 text-[11px] text-text-dim truncate">{title}</span>
      </div>
      <div className="p-4">{children}</div>
    </div>
  );
}

interface BackgroundTerminal {
  key: string;
  title: string;
  position: string;
  content: React.ReactNode;
}

const BACKGROUND_TERMINALS: BackgroundTerminal[] = [
  {
    key: 'err',
    title: 'nexus@borealis: ~ — err.log',
    position: 'top-[2%] left-[1%]',
    content: (
      <div className="text-text-dim">
        <div><span className="text-green">$</span> cat /sys/404.log</div>
        <div className="text-red mt-2">ERROR 404</div>
        <div>Resource not found</div>
      </div>
    ),
  },
  {
    key: 'ls',
    title: 'nexus@borealis: ~ — ls',
    position: 'top-[2%] right-[1%]',
    content: (
      <div className="text-text-dim">
        <div><span className="text-green">$</span> ls /lost+found</div>
        <div className="text-yellow mt-2">total 0</div>
        <div>no entries</div>
      </div>
    ),
  },
  {
    key: 'netstat',
    title: 'nexus@borealis: ~ — netstat',
    position: 'top-[0%] left-[34%]',
    content: (
      <div className="text-text-dim">
        <div><span className="text-green">$</span> netstat -an</div>
        <div className="text-red mt-2">tcp 0 0 :::404 :::* REFUSED</div>
        <div>tcp 0 0 :::200 :::* LISTEN</div>
      </div>
    ),
  },
  {
    key: 'traceroute',
    title: 'nexus@borealis: ~ — traceroute',
    position: 'top-[36%] left-[0%]',
    content: (
      <div className="text-text-dim">
        <div>hop 1  *** timeout</div>
        <div>hop 2  *** timeout</div>
        <div>hop 3  destination unreachable</div>
      </div>
    ),
  },
  {
    key: 'top',
    title: 'nexus@borealis: ~ — top',
    position: 'top-[36%] right-[0%]',
    content: (
      <div className="text-text-dim">
        <div>PID  NAME       STATUS</div>
        <div>404  request    D (dead)</div>
        <div>200  homepage   R (running)</div>
      </div>
    ),
  },
  {
    key: 'dmesg',
    title: 'nexus@borealis: ~ — dmesg',
    position: 'bottom-[4%] left-[4%]',
    content: (
      <div className="text-text-dim">
        <div>[404.000000] request fault</div>
        <div>[404.000001] segfault at 0x0</div>
        <div className="text-red">[404.000002] rip 404:not_found</div>
      </div>
    ),
  },
  {
    key: 'access',
    title: 'nexus@borealis: ~ — access.log',
    position: 'bottom-[0%] left-[34%]',
    content: (
      <div className="text-text-dim">
        <div>GET /unknown 404</div>
        <div>GET /secret 404</div>
        <div className="text-green">GET / 200</div>
      </div>
    ),
  },
  {
    key: 'auth',
    title: 'nexus@borealis: ~ — auth.log',
    position: 'bottom-[4%] right-[4%]',
    content: (
      <div className="text-text-dim">
        <div>auth: checking token...</div>
        <div className="text-red">auth: invalid token</div>
        <div>auth: session closed</div>
      </div>
    ),
  },
  {
    key: 'panic',
    title: 'nexus@borealis: ~ — panic',
    position: 'top-[16%] left-[1%]',
    content: (
      <div className="text-red">
        <div className="text-yellow">Kernel panic — not syncing</div>
        <div>--- 404 ---</div>
        <div className="text-yellow mt-1">---[ end panic ]---</div>
      </div>
    ),
  },
  {
    key: 'crash',
    title: 'nexus@borealis: ~ — crash',
    position: 'top-[16%] right-[1%]',
    content: (
      <div className="text-text-dim">
        <div className="text-red">[crash] core dumped</div>
        <div>PID: 404  SIG: SEGV</div>
        <div className="text-yellow">backtrace:</div>
        <div>0x40404040</div>
        <div>0xdeadbeef</div>
      </div>
    ),
  },
  {
    key: 'memory',
    title: 'nexus@borealis: ~ — memtest',
    position: 'bottom-[16%] left-[1%]',
    content: (
      <div className="text-text-dim">
        <div className="text-red">MEMORY CORRUPTION</div>
        <div>at 0x4040</div>
        <div>read 0xdeadbeef</div>
        <div className="text-yellow">ECC: uncorrectable</div>
      </div>
    ),
  },
  {
    key: 'watchdog',
    title: 'nexus@borealis: ~ — watchdog',
    position: 'bottom-[16%] right-[1%]',
    content: (
      <div className="text-text-dim">
        <div className="text-red">WATCHDOG: timeout</div>
        <div>device: /dev/404</div>
        <div>last ping: never</div>
        <div className="text-yellow">reboot required</div>
      </div>
    ),
  },
  {
    key: 'backtrace',
    title: 'nexus@borealis: ~ — bt',
    position: 'top-[1%] left-[17%]',
    content: (
      <div className="text-text-dim text-xs">
        <div className="text-red">Call trace:</div>
        <div>[&lt;404&gt;] not_found+0x0</div>
        <div>[&lt;dead&gt;] page_fault+0x40</div>
        <div>[&lt;beef&gt;] panic+0x404</div>
      </div>
    ),
  },
  {
    key: 'firmware',
    title: 'nexus@borealis: ~ — firmware',
    position: 'top-[1%] right-[17%]',
    content: (
      <div className="text-text-dim text-xs">
        <div className="text-red">firmware: error</div>
        <div>404.efi: not found</div>
        <div>fallback: failed</div>
      </div>
    ),
  },
  {
    key: 'irq',
    title: 'nexus@borealis: ~ — irq',
    position: 'bottom-[1%] left-[17%]',
    content: (
      <div className="text-text-dim text-xs">
        <div className="text-red">IRQ conflict</div>
        <div>irq 404: device missing</div>
        <div>masking irq</div>
      </div>
    ),
  },
  {
    key: 'segfault',
    title: 'nexus@borealis: ~ — segfault',
    position: 'bottom-[1%] right-[17%]',
    content: (
      <div className="text-text-dim text-xs">
        <div className="text-red">SEGFAULT</div>
        <div>pid 404, comm &quot;request&quot;</div>
        <div>si_addr: 0x40404040</div>
      </div>
    ),
  },
];

export default function NotFound() {
  const navigate = useNavigate();
  const inputRef = useRef<HTMLInputElement>(null);
  const [command, setCommand] = useState('cd ~');

  useEffect(() => {
    inputRef.current?.focus();
  }, []);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (command.trim().toLowerCase() === 'cd ~') {
      navigate('/');
    }
  };

  return (
    <div className="min-h-screen bg-surface text-text font-mono flex items-center justify-center p-6 relative overflow-hidden">
      <div
        className="pointer-events-none absolute inset-0 scanline-flicker"
        style={{
          backgroundImage:
            'repeating-linear-gradient(0deg, transparent, transparent 2px, rgba(0,255,65,0.08) 2px, rgba(0,255,65,0.08) 4px)',
        }}
      />

      <style>{`
        @keyframes glitch {
          0%, 90%, 100% { opacity: 1; transform: translate(0); }
          92% { opacity: 0.8; transform: translate(-2px, 1px); }
          94% { opacity: 0.6; transform: translate(2px, -1px); }
          96% { opacity: 0.9; transform: translate(-1px, 0); }
          98% { opacity: 0.7; transform: translate(1px, 2px); }
        }
        @keyframes flicker {
          0%, 100% { opacity: 0.04; }
          50% { opacity: 0.1; }
        }
        .glitch-text {
          animation: glitch 3s infinite;
        }
        .scanline-flicker {
          animation: flicker 0.08s infinite;
        }
      `}</style>

      <div className="relative w-full max-w-6xl h-[700px] flex items-center justify-center">
        {BACKGROUND_TERMINALS.map(({ key, title, position, content }) => (
          <TerminalWindow
            key={key}
            className={[
              'w-[380px] opacity-40 blur-[0.3px]',
              position,
            ].join(' ')}
            title={title}
          >
            {content}
          </TerminalWindow>
        ))}

        <TerminalWindow
          className="w-[680px] z-10"
          title="nexus@borealis: ~ — 404.sh"
        >
          <pre className="text-text-dim whitespace-pre mb-4 select-none text-xs leading-tight">{ERROR_ASCII}</pre>

          <div className="text-red text-base mb-2 font-bold glitch-text"><TriangleAlert className="w-4 h-4 inline mr-1" /> SYSTEM CRASH — KERNEL PANIC</div>
          <div className="text-red mb-1">404: Resource not found.</div>
          <div className="text-yellow text-xs mb-3">The requested resource could not be located on this server.</div>

          <div className="border border-red/20 bg-red/5 rounded p-3 mb-4 text-xs font-mono">
            <div className="text-text-dim"><span className="text-green">[ok]</span> /home mounted</div>
            <div className="text-text-dim"><span className="text-green">[ok]</span> /var/log initialized</div>
            <div className="text-red"><span className="text-red">[!!]</span> route not found — 404</div>
            <div className="text-red"><span className="text-red">[!!]</span> kernel panic: no working route to resource</div>
          </div>

          <div className="text-text-dim text-xs mb-3">
            <span className="text-yellow">Hint:</span> Type <code className="text-green">cd ~</code> and press Enter to return home.
          </div>

          <form onSubmit={handleSubmit} className="flex items-center">
            <span className="text-green shrink-0">nexus@borealis:~$ </span>
            <input
              ref={inputRef}
              type="text"
              value={command}
              onChange={e => setCommand(e.target.value)}
              className="flex-1 bg-transparent border-none outline-none text-[#00ff41] font-mono text-sm p-0 ml-1"
              autoFocus
            />
          </form>
        </TerminalWindow>
      </div>
    </div>
  );
}
