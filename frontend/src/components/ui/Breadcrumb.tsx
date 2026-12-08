import { Link } from 'react-router-dom';

interface Crumb {
  label: string;
  path?: string;
}

export default function Breadcrumb({ items }: { items: Crumb[] }) {
  return (
    <div className="text-xs text-text-dim mb-4 font-mono break-words">
      {items.map((item, i) => (
        <span key={i}>
          {i > 0 && <span className="text-cyan mx-1">›</span>}
          {item.path ? (
            <Link to={item.path} className="text-text-dim hover:text-cyan no-underline">
              {item.label}
            </Link>
          ) : (
            <span className="text-cyan">{item.label}</span>
          )}
        </span>
      ))}
    </div>
  );
}
