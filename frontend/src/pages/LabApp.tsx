import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useParams, Link } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { AnimatePresence, motion } from 'framer-motion';
import { ArrowLeft, RotateCw, FlaskConical, Maximize2, Maximize, PanelRightClose, PanelRightOpen } from 'lucide-react';
import { fetchLabApps } from '../services/api';
import { apiOrigin } from '../config/api';
import { useAppearance } from '../appearance/AppearanceProvider';
import Breadcrumb from '../components/ui/Breadcrumb';
import LoadError from '../components/ui/LoadError';
import NotFound from './NotFound';
import { useI18n } from '../i18n/LocaleProvider';
import LabBubbles from '../components/ui/LabBubbles';
import CommentComposer from '../components/ui/CommentComposer';
import { computeFrameSize, NO_CANVAS, type CanvasSpec } from '../utils/frameSize';

const fadeUp = {
  initial: { opacity: 0, y: 10 },
  animate: { opacity: 1, y: 0, transition: { duration: 0.4 } },
};

/**
 * 推给应用的主题消息类型。
 *
 * 应用是独立 iframe 文档，无法继承站点的 html.dark 与 CSS 变量，因此主题只能
 * 由宿主显式推过去。方向是**父 → 子单向**：应用不需要、也不应该反向控制站点外观。
 */
const LAB_THEME_MESSAGE = 'borealis:lab-theme';

/**
 * 应用 → 宿主的就绪信号类型。
 *
 * 为什么需要这个协议：iframe 的 onLoad 只表示 HTML 文档加载完，此时 boot.wasm
 * （2~4MB）可能还在下载。只看 onLoad 会给出一个假完成信号——加载动画消失，
 * 用户看到的却还是空白的应用。因此由应用在 wasm 真正启动后主动上报。
 */
const LAB_READY_MESSAGE = 'borealis:lab-ready';

/**
 * 应用 → 宿主的元信息上报。
 *
 * 只承载「本应用有没有面板」这一条。面板的内容、样式、文案全部是应用自己的
 * 事——宿主既渲染不了也翻译不了，硬要代劳就会变成每加一个应用改一次前端。
 */
const LAB_META_MESSAGE = 'borealis:lab-meta';

/** 宿主 → 应用：请求应用重新上报 meta。 */
const LAB_META_REQUEST = 'borealis:lab-meta-request';

/**
 * 宿主 → 应用：当前视图模式。
 *
 * 宿主只传状态，不替应用排版。应用收到后自己切 CSS（模板用 body[data-view]）。
 */
const LAB_VIEW_MESSAGE = 'borealis:lab-view';

/**
 * 宿主 → 应用：面板显隐。
 *
 * 面板的**内容**永远是应用自己的 DOM；宿主只告诉它「现在该开还是该关」，
 * 连面板长什么样、放在哪，都由应用决定。
 */
const LAB_PANEL_MESSAGE = 'borealis:lab-panel';

/**
 * 应用 → 宿主的元信息。
 *
 * 两条：有没有面板（决定开关按钮），以及画布规格（决定 iframe 怎么缩放）。
 *
 * 画布规格必须在这里上报，而不是让宿主去量 iframe 或猜比例：
 *   - 量 iframe 量到的是宿主自己给的框，不是应用的**设计尺寸**；
 *   - 只有应用自己知道画面是 9:16 竖排还是 16:10 横排、像素画面能不能拉伸。
 *
 * 缺省（老应用不上报）按「无固定比例 + 可拉伸」处理，行为与改造前一致。
 */
interface LabMeta {
  /** 本应用是否有面板。缺省 false（不显示开关）。 */
  panel?: boolean;
  /**
   * 基准画布尺寸（设计尺寸，像素）。
   *
   * normal 模式按它 1:1 显示，也是 fill 时等比缩放的基准。
   * 两个值都为 0/缺省表示应用没有固定画面（流式布局，如聊天室）。
   */
  width?: number;
  height?: number;
  /**
   * fill 是否等比缩放。true = 等比（不拉伸），false/缺省 = 铺满可拉伸。
   *
   * 由应用决定而非宿主：只有应用知道拉伸会不会让画面失真
   * （像素棋盘会，文字流不会）。
   */
  contain?: boolean;
}

/** 当前生效的主题快照，供 iframe 初始化与后续变更使用。 */
interface LabTheme {
  /** 'dark' | 'light' */
  theme: string;
  /** 站点界面语言：'zh' | 'en' */
  locale: string;
}

/** 三种视图模式。 */
type ViewMode = 'normal' | 'fill' | 'fullscreen';

/**
 * 实验室应用宿主：把 /lab/:slug 映射成一个 iframe。
 *
 * 为什么用 iframe 而不是把 wasm 直接挂进 React 树：
 * Go 的 wasm 运行时没有 teardown——go.run() 启动后永不返回，React 卸载组件
 * 并不能停掉它。iframe 是浏览器原生的销毁能力，切走页面即真正结束，
 * 不留后台运行时与残留事件监听。详见设计说明。
 *
 * iframe 的 sandbox 必须同时给 allow-scripts 与 allow-same-origin，
 * 否则 origin 变成 null，应用连自己的 wasm 都 fetch 不到（实测确认）。
 * 代价是同源 iframe 能读到父页的 sessionStorage——这一点已经写在文档里，
 * 安全边界因此只能来自「只有 owner 能上传」，不能来自 sandbox。
 */
export default function LabApp() {
  const { t, locale } = useI18n();
  const { resolvedTheme } = useAppearance();
  const { slug } = useParams<{ slug: string }>();
  const iframeRef = useRef<HTMLIFrameElement>(null);
  // 用 key 强制 iframe 重建：改 src 同一个 URL 未必会重载，而浏览器刷新
  // iframe 的唯一可靠方式就是换一个 key 重新挂载。
  const [reloadKey, setReloadKey] = useState(0);
  const [view, setView] = useState<ViewMode>('normal');
  // 本应用有没有面板。由应用上报，只影响宿主是否显示那个开关按钮。
  const [hasPanel, setHasPanel] = useState(false);

  const [showPanel, setShowPanel] = useState(true);
  const [bubblesVisible, setBubblesVisible] = useState(true);
  /**
   * 应用是否已就绪。
   *
   * 三态而不是布尔：'loading' → 'ready' | 'error'。
   * 初值每次重载都重置，否则点「重载」后旧的 ready 会让加载动画直接不出现。
   */
  const [status, setStatus] = useState<'loading' | 'ready' | 'error'>('loading');
  // 应用上报的画布规格。重载时清空，避免用旧应用的尺寸去排新应用。
  const [canvas, setCanvas] = useState<CanvasSpec>(NO_CANVAS);

  // 重载时把状态拉回 loading，并清空应用上报的元信息。
  useEffect(() => {
    setStatus('loading');
    setHasPanel(false);
    setCanvas(NO_CANVAS);
    setBubblesVisible(true);
  }, [reloadKey, slug]);

  // 监听应用上报的就绪/失败信号。
  useEffect(() => {
    const onMessage = (e: MessageEvent) => {
      // 只接受同源消息。
      //
      // 不要拿 e.source 和 iframeRef.current?.contentWindow 严格比较：
      // iframe 在加载过程中 contentWindow 会换对象（导航/重载时尤其明显），
      // 而消息可能来自导航前后不同的 window 代理，比较会失败——
      // 实测中 ready 能过、meta 却全部丢失就是这个原因。
      // 同源检查 + 明确的 type 白名单已经足够，页面里没有其它 producer。
      if (e.origin !== window.location.origin) return;
      const data = (e.data || {}) as { type?: string; ok?: boolean } & Partial<LabMeta>;
      if (typeof data.type !== 'string') return;
      if (data.type === LAB_READY_MESSAGE) {
        // ok === false 表示应用启动失败：撤掉遮罩让用户看到应用自己画的错误，
        // 否则遮罩会一直转下去，把「启动失败」伪装成「还在加载」。
        setStatus(data.ok === false ? 'error' : 'ready');
      } else if (data.type === LAB_META_MESSAGE) {
        // 面板开关：宿主只需要知道有没有。面板内容是应用自己的 DOM。
        if (typeof data.panel === 'boolean') setHasPanel(data.panel);
        // 画布规格：宿主拿它算 iframe 尺寸。只接受正整数，脏值一律当「未上报」，
        // 否则会算出 NaN 宽度让整个播放器塌掉。
        const w = Number(data.width);
        const h = Number(data.height);
        const okDim = Number.isFinite(w) && Number.isFinite(h) && w > 0 && h > 0;
        setCanvas({
          width: okDim ? w : 0,
          height: okDim ? h : 0,
          contain: data.contain === true,
        });
      }
    };
    window.addEventListener('message', onMessage);
    return () => window.removeEventListener('message', onMessage);
  }, []);

  const {
    data: appPage, isLoading, isError, error, refetch,
  } = useQuery({
    queryKey: ['lab-app', slug],
    queryFn: () => fetchLabApps({ slug }),
  });

  // 按 slug 精确查询，列表里只有这一条；分页后不再依赖「目标恰好在第 1 页」。
  const app = useMemo(
    () => appPage?.list.find(a => a.slug === slug),
    [appPage, slug],
  );

  const src = useMemo(() => {
    if (!app) return '';
    // 入口页由后端给出，默认 index.html。拼绝对地址而不是相对路径：
    // 产物挂在 /labapp/ 下（与前端路由 /lab 分开，避免两套语义打架），
    // 用相对路径在开发期会落到 Vite 上而 404。
    //
    // 主题与语言同时用 query 传递：应用在**第一帧**就要用正确的配色渲染，
    // 只靠 postMessage 会先白一下再变色。query 是初始值，postMessage 是后续变更。
    const base = apiOrigin();
    const entry = (app.entry_file || 'index.html').replace(/^\/+/, '');
    const query = new URLSearchParams({
      theme: resolvedTheme,
      lang: locale,
    });
    return `${base}/labapp/${encodeURIComponent(app.slug)}/${entry}?${query}`;
  }, [app, resolvedTheme, locale]);

  /** 把当前主题推给 iframe。 */
  const postTheme = useCallback(() => {
    const win = iframeRef.current?.contentWindow;
    if (!win) return;
    const payload: LabTheme = { theme: resolvedTheme, locale };
    // 同源 iframe 用具体 origin 而不是 '*'：这不是安全边界（同源本来就能互访），
    // 但能避免消息被其它 window 无意接收。
    win.postMessage({ type: LAB_THEME_MESSAGE, ...payload }, apiOrigin());
    // 同时请求 meta：应用可能在宿主监听 message 之前就上报过一次，
    // 那条会丢失。这里主动再要一次，此时监听器早已挂载，必定收到。
    win.postMessage({ type: LAB_META_REQUEST }, apiOrigin());
  }, [resolvedTheme, locale]);

  // 主题或语言变化时推送。iframe 重载后也会走到这里（key 变化触发 effect 重跑）。
  useEffect(() => {
    postTheme();
  }, [postTheme, reloadKey]);

  /**
   * 把视图模式与面板显隐推给应用。
   *
   * 宿主只通知**状态**，不替应用排版：应用收到后自己换 CSS。
   * 这样面板内容（计分板/血量/提示）与画布布局都留在应用自己的文档里，
   * 宿主不需要知道任何一个应用长什么样。
   */
  useEffect(() => {
    const win = iframeRef.current?.contentWindow;
    if (!win) return;
    win.postMessage({ type: LAB_VIEW_MESSAGE, view }, apiOrigin());
  }, [view, reloadKey, status]);

  useEffect(() => {
    const win = iframeRef.current?.contentWindow;
    if (!win) return;
    win.postMessage({ type: LAB_PANEL_MESSAGE, open: showPanel }, apiOrigin());
  }, [showPanel, reloadKey, status]);

  if (isLoading) {
    return (
      <div className="flex items-center justify-center py-24 font-mono text-xs text-text-dim">
        <span className="text-purple">{'//'}</span>
        <span className="ml-2">{t('common.loading')}</span>
        <span className="ml-1 animate-blink">_</span>
      </div>
    );
  }

  if (isError) {
    return <LoadError error={error} onRetry={() => refetch()} what="lab app" />;
  }

  // 应用不存在或未启用：后端不区分这两种情况，前台同样统一按 404 处理。
  if (!app) {
    return <NotFound />;
  }

  // 气泡浮层挂在应用视口内：和右侧面板同一块显示区域，不压住面包屑与描述。
  const bubbleOverlay = (
    <AnimatePresence>
      {bubblesVisible && (
        <motion.div
          key="lab-bubbles"
          initial={{ opacity: 0, x: -32 }}
          animate={{ opacity: 1, x: 0 }}
          exit={{ opacity: 0, x: -32 }}
          transition={{ duration: 0.3 }}
          // 左下角、贴底：消息贴着输入条往上走，和直播评论同一套阅读方向。
          //
          // 用 inset-0 + 内部 mt-auto 而不是 bottom-3+h-[calc()]：百分比高度
          // 需要「有确定高度的父级」，而这层挂在 flex-1 h-0 的容器里，
          // calc(100% - 1.5rem) 会算成负值让子元素塌成 0（实测 host 变 0×0）。
          // 铺满父级再靠 padding 收边，尺寸就永远有参照。
          className="pointer-events-none absolute inset-0 z-20 flex flex-col items-start justify-end p-3"
        >
          {/* key 跟随 slug：切应用时组件不重挂，见过的评论 id 会残留。 */}
          <LabBubbles key={slug} slug={slug ?? ''} />
        </motion.div>
      )}
    </AnimatePresence>
  );

  return (
    <motion.div
      variants={fadeUp}
      initial="initial"
      animate="animate"
      // 高度链的锚点。PageTransition 给了本层 flex-1 min-h-0，这里必须原样
      // 往下传：内层视口的 flex-1 只有在父级是确定高度的 flex 列时才可解析。
      // 少了这一行，内层就只能靠 100vh 减魔法数字硬猜，改一个 padding 就错位。
      className="flex-1 min-h-0 flex flex-col"
    >
      {/* 面包屑与描述在**两种模式下都显示**。
          它们决定了第二层的起始位置与可用高度：一旦按模式隐藏，第二层就会
          跟着变高变矮，normal 与 fill 看到的就不是同一块区域了。
          第二层必须恒定——变的只能是应用画布在它内部怎么摆。 */}
      <Breadcrumb items={[
        { label: '~/blog', path: '/' },
        { label: 'lab', path: '/lab' },
        { label: app.slug },
      ]} />

      <div className="flex items-center gap-3 flex-wrap shrink-0 mb-3">
        <Link
          to="/lab"
          className="flex items-center gap-1 text-[11px] font-mono text-text-dim hover:text-cyan no-underline"
        >
          <ArrowLeft className="w-3 h-3" />
          {t('lab.back')}
        </Link>

        <div className="flex items-center gap-2 min-w-0">
          <FlaskConical className="w-4 h-4 text-purple shrink-0" />
          <h1 className="font-mono text-lg font-bold text-text truncate">{app.name}</h1>
        </div>

        <div className="ml-auto flex items-center gap-2">
          <button
            onClick={() => setReloadKey(k => k + 1)}
            className="flex items-center gap-1.5 px-2.5 py-1 text-[11px] font-mono border border-border rounded text-text-dim hover:text-cyan hover:border-cyan/40 cursor-pointer transition-colors"
            title={t('lab.reload')}
          >
            <RotateCw className="w-3 h-3" />
            {t('lab.reload')}
          </button>

          {/* 视图模式三选一。fill 是「占满内容区」——聊天室这类应用需要它；
              fullscreen 是铺满视口。两者语义不同，不该挤成一个按钮。 */}
          <div className="flex items-center border border-border rounded overflow-hidden">
            <button
              onClick={() => setView('normal')}
              className={`px-2 py-1 text-[11px] font-mono cursor-pointer transition-colors ${
                view === 'normal' ? 'bg-cyan/15 text-cyan' : 'text-text-dim hover:text-cyan'
              }`}
              title={t('lab.viewNormal')}
            >
              {t('lab.viewNormal')}
            </button>
            <button
              onClick={() => setView('fill')}
              className={`px-2 py-1 text-[11px] font-mono border-l border-border cursor-pointer transition-colors ${
                view === 'fill' ? 'bg-cyan/15 text-cyan' : 'text-text-dim hover:text-cyan'
              }`}
              title={t('lab.viewFill')}
            >
              <Maximize className="w-3 h-3 inline" /> {t('lab.viewFill')}
            </button>
            <button
              onClick={() => setView('fullscreen')}
              className={`px-2 py-1 text-[11px] font-mono border-l border-border cursor-pointer transition-colors ${
                view === 'fullscreen' ? 'bg-cyan/15 text-cyan' : 'text-text-dim hover:text-cyan'
              }`}
              title={t('lab.expand')}
            >
              <Maximize2 className="w-3 h-3 inline" /> {t('lab.expand')}
            </button>
          </div>

          {/* 面板开关：只在应用声明「有面板」时出现。
              宿主只知道有没有，不知道里面是什么——这是应用自己的 UI。 */}
          {hasPanel && (
            <button
              onClick={() => setShowPanel(v => !v)}
              className={`flex items-center gap-1.5 px-2.5 py-1 text-[11px] font-mono border rounded cursor-pointer transition-colors ${
                showPanel
                  ? 'border-cyan/40 text-cyan bg-cyan/10'
                  : 'border-border text-text-dim hover:text-cyan'
              }`}
              title={showPanel ? t('lab.hidePanel') : t('lab.showPanel')}
            >
              {showPanel
                ? <PanelRightClose className="w-3 h-3" />
                : <PanelRightOpen className="w-3 h-3" />}
              {t('lab.panel')}
            </button>
          )}

        </div>
      </div>

      {app.description && (
        <p className="text-[13px] text-text-dim mb-3 break-words shrink-0">{app.description}</p>
      )}

      {view === 'fullscreen' && (
        <div className="fixed inset-0 z-40 bg-surface/95 flex flex-col p-3">
          <div className="flex items-center gap-2 mb-2 text-xs text-text-dim">
            <FlaskConical className="w-3.5 h-3.5 text-purple" />
            <span className="text-cyan">{app.name}</span>
            <button
              onClick={() => setView('normal')}
              className="ml-auto px-2 py-1 border border-border rounded hover:text-cyan cursor-pointer"
            >
              {t('common.close')}
            </button>
          </div>
          <LabViewport
            frameRef={iframeRef}
            reloadKey={reloadKey}
            src={src}
            name={app.name}
            status={status}
            postTheme={postTheme}
            // 全屏模式下播放器本身就是整块空间，按 fill 处理。
            view="fill"
            canvas={canvas}
            className="flex-1 h-0 min-h-0"
            overlay={bubbleOverlay}
          />
          <div className="shrink-0 pb-1">
            <CommentComposer
              slug={slug ?? ''}
              bubblesVisible={bubblesVisible}
              onToggleBubbles={() => setBubblesVisible(v => !v)}
            />
          </div>
        </div>
      )}

      {view !== 'fullscreen' && (
        <LabViewport
          frameRef={iframeRef}
          reloadKey={reloadKey}
          src={src}
          name={app.name}
          status={status}
          postTheme={postTheme}
          view={view}
          canvas={canvas}
          className="flex-1 h-0 min-h-0"
          overlay={bubbleOverlay}
        />
      )}

      {/* 底部评论条：作为 flex 列的一员占高度，fill 模式下应用会相应变矮，
          不会像绝对定位那样盖住画布。fullscreen 模式见上面的 overlay。 */}
      {view !== 'fullscreen' && (
        <div className="shrink-0 pt-3">
          <CommentComposer
            slug={slug ?? ''}
            bubblesVisible={bubblesVisible}
            onToggleBubbles={() => setBubblesVisible(v => !v)}
          />
        </div>
      )}

    </motion.div>
  );
}

/**
 * 播放器 = 宿主的一块确定尺寸的区域。
 *
 * 三层结构，各管一件事：
 *
 *   1. `#lab-player`   宿主画的播放器外框。**两种模式下边框恒定**，
 *                      fill 时也不消失——它就是播放器的边界。
 *   2. iframe          永远铺满播放器，两种模式尺寸一致。
 *   3. 应用文档内部的 #stage 才是按设计尺寸缩放的那块「画面」。
 *
 * 为什么 iframe 不再跟着画面缩放：
 *   面板（计分板 / 血量）是应用画在**播放器区域右上角**的浮层，不是画面的一
 *   部分。如果 iframe 只有画面那么大，面板就只能挤在画面里面——normal 模式
 *   下它紧贴着 480×480 的画布，看起来像画面的一部分，和 fill 的浮层观感完全
 *   不同。把 iframe 拉满、只让里面的 #stage 缩放，面板就在两种模式下都浮在
 *   同一个位置。
 *
 * 缩放量通过 CSS 变量 `--fit-w/--fit-h` 下发给应用：宿主算好尺寸，应用只负责
 * 把它用在自己的画面上。应用仍然不需要认识 normal / fill。
 */
function LabViewport({
  frameRef,
  reloadKey,
  src,
  name,
  status,
  postTheme,
  view,
  canvas,
  className,
  overlay,
}: {
  frameRef: React.RefObject<HTMLIFrameElement | null>;
  reloadKey: number;
  src: string;
  name: string;
  status: 'loading' | 'ready' | 'error';
  postTheme: () => void;
  /** 当前视图模式，只用于决定画面尺寸（fullscreen 按 fill 处理）。 */
  view: ViewMode;
  /** 应用上报的画布规格。 */
  canvas: CanvasSpec;
  className?: string;
  /** 附着在应用视口内的浮层，不覆盖面包屑/描述等应用详情。 */
  overlay?: React.ReactNode;
}) {
  const boxRef = useRef<HTMLDivElement>(null);
  const [box, setBox] = useState({ w: 0, h: 0 });

  // 观察播放器可用尺寸。不用 100% + aspect-ratio 让 CSS 自己算：
  // 「装不下才缩小」这条规则 CSS 表达不了（min(1, ...) 对尺寸不成立）。
  useEffect(() => {
    const el = boxRef.current;
    if (!el) return;
    const ro = new ResizeObserver(entries => {
      const r = entries[0]?.contentRect;
      if (r) setBox({ w: Math.floor(r.width), h: Math.floor(r.height) });
    });
    ro.observe(el);
    return () => ro.disconnect();
  }, []);

  const frameSize = computeFrameSize(view === 'normal' ? 'normal' : 'fill', canvas, box);

  /**
   * 把画面尺寸推给应用。
   *
   * 写成 CSS 变量而不是 postMessage：样式必须跟着一起变，走消息会有一帧
   * 不同步（画面先按旧尺寸闪一下）。同源 iframe 直接操作它的 document
   * 是最短路径，也不必新增一条协议。
   *
   * 会先扣掉应用 `#stage` 自己的内边距：宿主是按播放器的完整内容盒算的，
   * 应用若留了 padding，`--fit-h` 就大于实际可用高度，画面被 `max-height`
   * 压回后宽度不跟着变，比例就失真了（chat 手机竖屏实测 0.5625 → 0.591）。
   * 扣掉之后，应用侧写不写 padding 都不影响最终比例。
   */
  useEffect(() => {
    const win = frameRef.current?.contentWindow;
    if (!win) return;
    const apply = () => {
      try {
        const doc = win.document;
        if (!doc?.documentElement) return;

        let slackW = 0;
        let slackH = 0;
        const stage = doc.getElementById('stage');
        if (stage) {
          const cs = win.getComputedStyle(stage);
          slackW = parseFloat(cs.paddingLeft) + parseFloat(cs.paddingRight);
          slackH = parseFloat(cs.paddingTop) + parseFloat(cs.paddingBottom);
        }

        const px = (v: number | string, slack: number) => {
          if (typeof v !== 'number') return String(v);
          // 扣完至少留 1px，避免算出 0 或负数让画面整个塌掉。
          return `${Math.max(1, Math.floor(v - slack))}px`;
        };
        doc.documentElement.style.setProperty('--fit-w', px(frameSize.width, slackW));
        doc.documentElement.style.setProperty('--fit-h', px(frameSize.height, slackH));
      } catch {
        // 跨源或文档尚未就绪：下一轮 ready 会再推一次。
      }
    };
    apply();
    // iframe 刚挂载时 document 可能还没建好，等一帧再试一次。
    const t = window.setTimeout(apply, 120);
    return () => window.clearTimeout(t);
  }, [frameSize.width, frameSize.height, frameRef, reloadKey, status]);

  return (
    <div className={`relative w-full min-h-0 ${className || ''}`}>
      {/* 播放器外框：边框恒定，切模式不移除。 */}
      <div
        ref={boxRef}
        id="lab-player"
        className="absolute inset-0 overflow-hidden rounded-lg border border-border bg-surface-2/20"
      >
        <iframe
          ref={frameRef}
          key={reloadKey}
          src={src}
          title={name}
          // 背景必须透明，否则宿主实色会盖住应用，透明效果看不见。
          // 尺寸恒为铺满：画面缩放在应用内部由 --fit-w/--fit-h 决定，
          // 面板因此始终浮在播放器右上角。
          className="block h-full w-full bg-transparent"
          // allow-same-origin 是必须的：没有它 origin 变 null，应用 fetch 不到自己的 wasm。
          sandbox="allow-scripts allow-same-origin allow-forms allow-popups"
          onLoad={postTheme}
        />
      </div>
      {/* 加载遮罩：盖住 iframe 直到应用上报 ready，避免露出空白。 */}
      {status === 'loading' && <LabLoadingOverlay appName={name} />}
      {overlay}
    </div>
  );
}

/**
 * 应用加载遮罩。
 *
 * 设计取舍：
 *   - **不做进度条**。wasm 由应用自己 fetch，宿主拿不到进度；伪造一个匀速增长的
 *     假进度条比没有更糟，用户会盯着一个不动或跳变的数字。
 *   - 用「终端 boot 序列」的观感替代：几条依次点亮的启动日志 + 一个循环光标，
 *     与站点整体风格一致，也诚实地表达「正在进行，但不知道还要多久」。
 *   - 半透明磨砂底：应用一旦开始渲染就能隐约透出来，不会出现「遮罩突然消失、
 *     内容猛地出现」的跳变。
 */
function LabLoadingOverlay({ appName }: { appName: string }) {
  const { t } = useI18n();
  const steps = [
    t('lab.loadWasm'),
    t('lab.loadInit'),
    t('lab.loadMount'),
  ];

  return (
    <div className="absolute inset-0 rounded-lg bg-surface/70 backdrop-blur-sm flex items-center justify-center z-10">
      <div className="font-mono text-xs min-w-[240px]">
        <div className="flex items-center gap-2 mb-3">
          <FlaskConical className="w-3.5 h-3.5 text-purple" />
          <span className="text-cyan">{appName}</span>
        </div>

        {steps.map((label, i) => (
          <div
            key={label}
            className="flex items-center gap-2 text-text-dim"
            // 依次淡入，制造"正在推进"的观感；延迟与 index 挂钩，
            // 不需要 JS 定时器，也就没有卸载后还在跑的 timer。
            style={{
              animation: 'labBootLine .4s ease-out both',
              animationDelay: `${i * 320}ms`,
            }}
          >
            <span className="text-purple">{'>'}</span>
            <span>{label}</span>
          </div>
        ))}

        <div className="flex items-center gap-2 mt-3 text-text-dim">
          <span className="text-green">#</span>
          <span>{t('lab.loading')}</span>
          <span className="animate-blink">_</span>
        </div>

        {/* 关键帧内联在组件里：这是该遮罩独有的动画，放进全局 index.css
            会让它变成所有页面共享的样式，反而更难追。 */}
        <style>{`
          @keyframes labBootLine {
            from { opacity: 0; transform: translateX(-4px); }
            to   { opacity: 1; transform: translateX(0); }
          }
        `}</style>
      </div>
    </div>
  );
}
