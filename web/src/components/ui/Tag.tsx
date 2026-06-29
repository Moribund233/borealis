const CLASS_MAP: Record<string, string> = {
  ts: 'text-cyan border-cyan/30',
  react: 'text-cyan border-cyan/30',
  node: 'text-green border-green/30',
  py: 'text-yellow border-yellow/30',
  go: 'text-cyan border-cyan/30',
  rust: 'text-orange border-orange/30',
  devops: 'text-purple border-purple/30',
  ai: 'text-pink border-pink/30',
};

export default function Tag({ label, className }: { label: string; className?: string }) {
  const cls = className ? CLASS_MAP[className] || '' : '';
  return (
    <span className={`text-[10px] px-2 py-0.5 rounded bg-surface-3 text-text-dim border border-border ${cls}`}>
      {label}
    </span>
  );
}
