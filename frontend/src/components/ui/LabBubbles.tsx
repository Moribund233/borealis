import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { fetchLabComments } from '../../services/api';
import type { LabCommentItem } from '../../types';
import { useI18n } from '../../i18n/LocaleProvider';

/** 两条气泡之间的间隔：再快看不清，再慢显停顿。 */
const GAP_MS = 2000;
/** 随机抖动：真聊天不会精准每两秒一条。 */
const JITTER_MS = 600;
/** DOM 里最多保留多少行；再多也只是不可见的负担。 */
const KEEP = 24;
/**
 * 评论数**大于**这个值才循环回放。
 *
 * 为什么要有门槛：评论太少（比如 2 条）时循环就是同一句话来回撞，
 * 一眼就能看穿是假的，比停住更糟。少量评论就让画面停在实际内容上。
 */
const LOOP_MIN = 5;

interface Row {
  item: LabCommentItem;
  key: number;
  /** 首屏历史直接落位，不做横向入场。 */
  fresh: boolean;
}

/**
 * 实验室气泡评论：底部锚定的聊天流。
 *
 * 位移全部交给「把滚动条钉到底」这一件事：加一行 → 滚到底 → 整列平滑上移。
 * 这样行高不固定也成立，不需要测量，也不需要逐条编排 layout 动画。
 *
 * **不做实时流**：气泡层是展示件，不是消息队列。**评论数大于 LOOP_MIN（5）时**
 * 队列空了就从完整列表里循环取，画面永不停；不足这个数就只播实际内容然后停住。
 * 有人发新评论时总是插队先播，与循环无关。
 *
 * **全程没有淡入淡出**。旧版靠 opacity 做进出场，动画结束前那段时间什么都没动，
 * 看起来就是卡了一下；现在越界的行只是滑出顶部裁剪区，没有需要「等它淡完」的阶段。
 *
 * 水平入场用 CSS keyframes 而不是 framer-motion：CSS 动画跑在合成器上，
 * React 重渲染打断不了它。早先实测 JS 弹簧会卡在 -20px 达 235ms 再一帧跳回 0，
 * 「弹出 → 顿一下 → 贴上」的顿感就是这么来的。
 */
export default function LabBubbles({ slug }: { slug: string }) {
  const { t } = useI18n();
  const { data } = useQuery({
    queryKey: ['lab-comments', slug],
    queryFn: () => fetchLabComments(slug),
    refetchInterval: 3000,
  });

  const scrollerRef = useRef<HTMLDivElement>(null);
  const [rows, setRows] = useState<Row[]>([]);

  // 已经排进队列的评论 id。轮询每次都会返回整张列表，靠它只挑出真正新到的。
  const seen = useRef(new Set<string>());
  /** 新到评论的优先队列：比循环回放优先，刚发的先播。 */
  const queue = useRef<LabCommentItem[]>([]);
  /** 完整列表 + 循环游标，队列空了就靠它们把画面续上。 */
  const listRef = useRef<LabCommentItem[]>([]);
  const cursor = useRef(0);
  const seeded = useRef(false);
  const seq = useRef(0);
  /** 上一次推上去的评论 id，用于打断循环里的紧邻重复。 */
  const lastId = useRef('');

  // 首屏直接把历史铺开——历史不是在「发」的，不该一条条补播。
  useEffect(() => {
    // 列表每次都要落下来（哪怕是空的）：后台把评论删光后，还拿旧列表循环
    // 就是在回放已经不存在的内容。空列表由节拍的 list.length 检查兜住。
    const list = data?.list ?? [];
    listRef.current = list;
    if (list.length === 0) {
      // 后台清空了评论：连屏幕上的旧行一起收掉，否则会一直停在最后一屏。
      if (seeded.current) {
        queue.current = [];
        seen.current.clear();
        lastId.current = '';
        setRows([]);
        seeded.current = false;
      }
      return;
    }

    const fresh = list.filter(c => !seen.current.has(c.id));
    if (fresh.length === 0) return;
    fresh.forEach(c => seen.current.add(c.id));

    if (!seeded.current) {
      seeded.current = true;
      setRows(fresh.map(item => ({ item, key: seq.current++, fresh: false })));
      return;
    }
    queue.current.push(...fresh);
  }, [data]);

  // 节拍：新评论优先，够多才循环回放。
  //
  // 循环的判据是「评论数 > LOOP_MIN」而不是「队列空没空」：评论少的时候
  // 循环等于把同一两句话反复推上来，比安静更假。不足门槛时队列走完就停下，
  // 之后再有新评论仍然会照常插队。
  useEffect(() => {
    let timer = 0;
    const step = () => {
      const list = listRef.current;
      let next = queue.current.shift();
      if (!next && list.length > LOOP_MIN) {
        // 插队的那条刚播完，循环游标很可能正好也指向它——紧挨着重复一遍
        // 看起来就像卡住了，跳过一格。
        next = list[cursor.current++ % list.length];
        if (next.id === lastId.current) {
          next = list[cursor.current++ % list.length];
        }
      }
      // 只留最近 KEEP 行：更早的早就滑到裁剪区外面了，留着只是负担。
      // 钉到底时删头行会让 scrollHeight 与 scrollTop 同步减少，视觉零位移。
      if (next) {
        lastId.current = next.id;
        setRows(prev => [...prev, { item: next, key: seq.current++, fresh: true }].slice(-KEEP));
      }
      timer = window.setTimeout(step, GAP_MS + Math.random() * JITTER_MS);
    };
    timer = window.setTimeout(step, GAP_MS);
    return () => window.clearTimeout(timer);
  }, []);

  // 钉底 = 上滚。用原生平滑滚动，不手算行高、不逐帧读布局。
  // 放在 layout 阶段：首屏那一次不能是「从顶部慢慢滚下来」。
  useLayoutEffect(() => {
    const el = scrollerRef.current;
    if (!el) return;
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    el.scrollTo({
      top: el.scrollHeight,
      behavior: rows.length > 1 && !reduce ? 'smooth' : 'auto',
    });
    // 内容没有超出裁剪区时不要加顶部渐隐，否则第一行会被自己糊掉。
    // 直接写 style 而不是 setState：这只是样式，没必要为它再触发一次渲染。
    el.style.maskImage = el.scrollHeight > el.clientHeight + 1
      ? 'linear-gradient(to bottom, transparent, black 28px)'
      : '';
  }, [rows]);

  return (
    <div
      ref={scrollerRef}
      // overflow-hidden 而不是 auto：这是纯展示层，鼠标事件都穿透给应用了，
      // 出现可滚动的观感（滚动条、拖拽）才是错的；程序化 scrollTo 一样有效。
      className="pointer-events-none flex max-h-[280px] w-[min(20rem,45vw)] flex-col gap-1 overflow-hidden [overflow-anchor:none]"
    >
      {rows.length === 0 ? (
        <div className="text-[11px] text-text-dim/70">{t('lab.commentEmpty')}</div>
      ) : (
        rows.map(r => (
          <div
            key={r.key}
            className={
              'w-fit max-w-full shrink-0 rounded bg-surface-2/75 px-2.5 py-1 text-[13px] leading-snug text-text'
              + (r.fresh ? ' lab-bubble-in' : '')
            }
          >
            <span className="mr-1.5 font-mono text-[11px] text-cyan/80">{r.item.author}</span>
            <span className="whitespace-pre-wrap break-words">{r.item.content}</span>
          </div>
        ))
      )}

      {/* 关键帧内联在组件里（与 LabLoadingOverlay 同一种做法）：只在气泡入场时
          用一次，放进 index.css 会变成全站共享样式，反而更难追。 */}
      <style>{`
        @keyframes labBubbleIn {
          from { transform: translateX(-56px); }
          to   { transform: translateX(0); }
        }
        .lab-bubble-in { animation: labBubbleIn .42s cubic-bezier(.22,.9,.25,1) both; }
        @media (prefers-reduced-motion: reduce) { .lab-bubble-in { animation: none; } }
      `}</style>
    </div>
  );
}
