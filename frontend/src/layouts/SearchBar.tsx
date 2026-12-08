import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Search } from 'lucide-react';

/**
 * 侧边栏搜索框。
 *
 * 原先是个纯摆设：没有 value、没有 onChange、没有提交处理，敲什么都没反应。
 * 这里接上全文搜索：回车提交后跳到搜索结果页（/search?q=...）。
 */
export default function SearchBar() {
  const [value, setValue] = useState('');
  const navigate = useNavigate();

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    const q = value.trim();
    if (!q) return;
    navigate(`/search?q=${encodeURIComponent(q)}`);
    setValue('');
  };

  return (
    <form
      onSubmit={submit}
      className="flex items-center gap-2 mx-3 mb-3 px-3 py-2 bg-surface-3 border border-border rounded text-xs text-text-dim focus-within:border-cyan transition-colors"
    >
      <Search className="w-4 h-4 shrink-0" />
      <input
        type="text"
        value={value}
        onChange={e => setValue(e.target.value)}
        placeholder="grep -r '...'"
        aria-label="search posts"
        className="flex-1 bg-transparent border-none outline-none text-text font-mono text-xs min-w-0"
      />
    </form>
  );
}
