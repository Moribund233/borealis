import { useEffect, useMemo, useState } from 'react';

interface CharCell {
  ch: string;
  color: string;
}

interface InfoPart {
  text: string;
  color?: string;
}

export interface SysInfoItem {
  label: string;
  value: string;
}

const CHAR_RAMP = '  .·⋆✧✦✶✹★';

// 调色板走 CSS 变量，跟随明暗主题切换；键名是 neofetch 风格的标签色。
const COLOR_MAP: Record<string, string> = {
  c: 'rgb(var(--cyan))',
  g: 'rgb(var(--green))',
  p: 'rgb(var(--purple))',
  d: 'rgb(var(--text-dim))',
  y: 'rgb(var(--yellow))',
  r: 'rgb(var(--red))',
  w: 'rgb(var(--text))',
};

/** 空格/空块用透明色，避免在浅色主题下透出深色小块。 */
const BLANK_COLOR = 'transparent';

function parseColorTags(text: string): InfoPart[] {
  const parts: InfoPart[] = [];
  const re = /<([a-z])>(.*?)<\/\1>/g;
  let last = 0;
  let match: RegExpExecArray | null;
  while ((match = re.exec(text)) !== null) {
    if (match.index > last) {
      parts.push({ text: text.slice(last, match.index) });
    }
    parts.push({ text: match[2], color: COLOR_MAP[match[1]] });
    last = match.index + match[0].length;
  }
  if (last < text.length) {
    parts.push({ text: text.slice(last) });
  }
  return parts;
}

const FALLBACK_LOGO = [
  '██████╗  ██████╗ ██████╗ ███████╗ █████╗ ██╗     ███████╗',
  '██╔══██╗██╔═══██╗██╔══██╗██╔════╝██╔══██╗██║     ██╔════╝',
  '██████╔╝██║   ██║██████╔╝█████╗  ███████║██║     ███████╗',
  '██╔══██╗██║   ██║██╔══██╗██╔══╝  ██╔══██║██║     ╚════██║',
  '██████╔╝╚██████╔╝██║  ██║███████╗██║  ██║███████╗███████║',
  '╚═════╝  ╚═════╝ ╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝╚══════╝╚══════╝',
];

function svgTextToASCII(
  svgText: string,
  artWidth: number,
  callback: (err: string | null, lines?: CharCell[][]) => void
) {
  const blob = new Blob([svgText], { type: 'image/svg+xml' });
  const objUrl = URL.createObjectURL(blob);
  const img = new Image();

  img.onload = () => {
    URL.revokeObjectURL(objUrl);
    const canvas = document.createElement('canvas');
    const ctx = canvas.getContext('2d', { willReadFrequently: true });
    if (!ctx) {
      callback('canvas not supported');
      return;
    }

    const scale = 2;
    const sx = Math.max(1, Math.floor(img.width * scale));
    const sy = Math.max(1, Math.floor(img.height * scale));
    canvas.width = sx;
    canvas.height = sy;

    ctx.clearRect(0, 0, sx, sy);
    ctx.drawImage(img, 0, 0, sx, sy);

    const artHeight = Math.max(1, Math.round(artWidth * (sy / sx) * 0.58));
    const blockW = Math.max(1, Math.floor(sx / artWidth));
    const blockH = Math.max(1, Math.floor(sy / artHeight));

    const lines: CharCell[][] = [];
    for (let row = 0; row < artHeight; row++) {
      const lineChars: CharCell[] = [];
      for (let col = 0; col < artWidth; col++) {
        const x = col * blockW;
        const y = row * blockH;
        const w = Math.min(blockW, sx - x);
        const h = Math.min(blockH, sy - y);

        if (w <= 0 || h <= 0) {
          lineChars.push({ ch: ' ', color: BLANK_COLOR });
          continue;
        }

        const data = ctx.getImageData(x, y, w, h).data;
        let alphaSum = 0;
        let count = 0;
        for (let i = 0; i < data.length; i += 4) {
          alphaSum += data[i + 3] / 255;
          count++;
        }

        const avgAlpha = count ? alphaSum / count : 0;
        let idx = Math.floor(avgAlpha * (CHAR_RAMP.length - 1));
        idx = Math.max(0, Math.min(CHAR_RAMP.length - 1, idx));
        const ch = CHAR_RAMP[idx];

        // 密度直接映射成主题青色的不透明度：既保留了明暗层次，
        // 又不用写死 RGB，浅色主题下自动跟着变深。
        const density = Math.max(0.12, avgAlpha);
        lineChars.push({ ch, color: `rgb(var(--cyan) / ${density.toFixed(3)})` });
      }
      lines.push(lineChars);
    }
    callback(null, lines);
  };

  img.onerror = () => {
    URL.revokeObjectURL(objUrl);
    callback('img load failed');
  };
  img.src = objUrl;
}

interface ASCIIArtBlockBaseProps {
  /** ASCII 图宽度（字符列数） */
  artWidth?: number;
  /** 右侧系统信息列表 */
  info: SysInfoItem[];
  /** 外层样式 */
  className?: string;
  /** 渲染完成回调 */
  onReady?: () => void;
}

interface SVGTextProps extends ASCIIArtBlockBaseProps {
  svgText: string;
  svgUrl?: never;
}

interface SVGUrlProps extends ASCIIArtBlockBaseProps {
  svgUrl: string;
  svgText?: never;
}

type ASCIIArtBlockProps = SVGTextProps | SVGUrlProps;

export default function ASCIIArtBlock({
  artWidth = 28,
  info,
  className = '',
  onReady,
  ...rest
}: ASCIIArtBlockProps) {
  const [artLines, setArtLines] = useState<CharCell[][] | null>(null);
  const [error, setError] = useState<string | null>(null);

  const source = (rest as SVGUrlProps).svgUrl ?? (rest as SVGTextProps).svgText;
  const isUrl = 'svgUrl' in rest && typeof rest.svgUrl === 'string';

  useEffect(() => {
    let cancelled = false;

    const render = (svgText: string) => {
      svgTextToASCII(svgText, artWidth, (err, lines) => {
        if (cancelled) return;
        if (err || !lines || lines.length === 0) {
          setError(err || 'empty art');
          setArtLines(FALLBACK_LOGO.map(line => line.split('').map(ch => ({ ch, color: 'rgb(var(--cyan))' }))));
        } else {
          setArtLines(lines);
        }
        onReady?.();
      });
    };

    if (isUrl) {
      fetch(source)
        .then(r => {
          if (!r.ok) throw new Error(`HTTP ${r.status}`);
          return r.text();
        })
        .then(render)
        .catch((e: Error) => {
          if (cancelled) return;
          setError(e.message);
          setArtLines(FALLBACK_LOGO.map(line => line.split('').map(ch => ({ ch, color: 'rgb(var(--cyan))' }))));
          onReady?.();
        });
    } else {
      render(source);
    }

    return () => {
      cancelled = true;
    };
  }, [source, isUrl, artWidth, onReady]);

  const rows = useMemo(() => {
    if (!artLines) return null;
    const maxRows = Math.max(artLines.length, info.length);
    const result: { art: CharCell[]; info: InfoPart[] }[] = [];
    for (let i = 0; i < maxRows; i++) {
      const art = i < artLines.length ? [...artLines[i]] : [];
      while (art.length < artWidth) {
        art.push({ ch: ' ', color: BLANK_COLOR });
      }
      const infoItem = info[i];
      const infoParts: InfoPart[] = infoItem
        ? parseColorTags(`<g>${infoItem.label}</g><d>${infoItem.value}</d>`)
        : [];
      result.push({ art, info: infoParts });
    }
    return result;
  }, [artLines, info, artWidth]);

  if (!rows) {
    return (
      <div className={`font-mono text-[13px] text-text-dim ${className}`}>
        <span className="animate-pulse">initializing neofetch...</span>
      </div>
    );
  }

  return (
    <div className={`flex gap-6 items-start ${className}`}>
      <div className="shrink-0">
        {rows.map((row, i) => (
          <div
            key={`art-${i}`}
            className="leading-[1.05] whitespace-pre m-0 min-h-0 text-[13px] font-mono"
          >
            {row.art.map((c, j) => (
              <span key={j} style={{ color: c.color }}>
                {c.ch}
              </span>
            ))}
          </div>
        ))}
      </div>
      <div className="flex-1 min-w-0 flex flex-col gap-0.5 pt-0.5">
        {rows.map((row, i) => (
          <div
            key={`info-${i}`}
            className="grid grid-cols-[72px_1fr] gap-3 leading-[1.3] text-[13px] whitespace-nowrap"
          >
            {row.info.length > 0 ? (
              row.info.map((p, j) => (
                <span key={j} style={{ color: p.color }}>
                  {p.text}
                </span>
              ))
            ) : (
              <span>&nbsp;</span>
            )}
          </div>
        ))}
      </div>
      {error && (
        <span className="sr-only">ascii art fallback used: {error}</span>
      )}
    </div>
  );
}
