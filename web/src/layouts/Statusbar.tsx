import { useState, useEffect } from 'react';
import { AlertTriangle, BatteryFull, Check, Clock as ClockIcon, GitBranch, Zap } from 'lucide-react';

export default function Statusbar() {
  return (
    <div className="flex items-center justify-between px-3 h-7 bg-surface-2 border-t border-border text-[11px] text-text-dim shrink-0 overflow-hidden">
      <div className="flex items-center gap-4 flex-1 min-w-0 overflow-hidden">
        <span className="bg-cyan text-surface px-2 h-full flex items-center font-bold leading-none shrink-0">NORMAL</span>
        <div className="flex items-center gap-4 truncate">
          <span className="text-purple truncate flex items-center gap-1"><GitBranch className="w-3 h-3" /> main</span>
          <span className="text-green truncate flex items-center gap-1"><Check className="w-3 h-3" /> synced</span>
          <span className="truncate flex items-center gap-1"><Zap className="w-3 h-3" /> 0 errors</span>
          <span className="text-yellow truncate flex items-center gap-1"><AlertTriangle className="w-3 h-3" /> 2 warnings</span>
        </div>
      </div>
      <div className="hidden sm:flex items-center gap-4 shrink-0">
        <span>UTF-8</span>
        <span>LF</span>
        <span>Markdown</span>
        <Clock />
        <span className="flex items-center gap-1"><BatteryFull className="w-3 h-3" /> 100%</span>
      </div>
    </div>
  );
}

function Clock() {
  const [time, setTime] = useState(new Date());

  useEffect(() => {
    const id = setInterval(() => setTime(new Date()), 1000);
    return () => clearInterval(id);
  }, []);

  const h = String(time.getHours()).padStart(2, '0');
  const m = String(time.getMinutes()).padStart(2, '0');
  const s = String(time.getSeconds()).padStart(2, '0');

  return <span className="flex items-center gap-1"><ClockIcon className="w-3 h-3" /> {h}:{m}:{s}</span>;
}
