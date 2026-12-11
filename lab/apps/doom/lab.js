/* =============================================================================
   doom/lab.js —— 宿主契约层
   =============================================================================
   与模板一致，区别只有两处：
     - CANVAS_W/H = 320:200（内部渲染分辨率，见 main.go 的 RW/RH）
     - PANEL：操作提示 + HUD（生命值/弹药/击杀）自定义段
   ========================================================================== */
(function () {
  'use strict';

  function applyTheme(theme, lang) {
    var r = document.documentElement;
    if (theme === 'light') { r.classList.add('light'); r.classList.remove('dark'); }
    else { r.classList.add('dark'); r.classList.remove('light'); }
    if (lang === 'zh' || lang === 'en') r.setAttribute('lang', lang === 'zh' ? 'zh-CN' : 'en');
  }

  var q = new URLSearchParams(location.search);
  applyTheme(q.get('theme') || 'dark', q.get('lang') || 'zh');

  // ---- 画布规格：设计尺寸（像素）----
  // 这是应用的**原始显示尺寸**：normal 模式按它 1:1 显示，也是 fill 等比缩放的基准。
  // 宿主不会去量 iframe 反推它，所以这里是唯一事实来源。
  //
  // 注意不要填内部渲染分辨率（main.go 的 RW/RH = 320x200）：那是光线投射的
  // 像素缓冲，画到 canvas 上之后靠 CSS 拉伸到显示尺寸。把它当成显示尺寸会让
  // normal 模式只渲染出一个 320x200 的小窗，旁边全是空的。
  //
  // 填 960x600 = 320x200 的**整数 3 倍**，宽高比同为 1.6：
  //   - 比例必须与缓冲一致，否则 canvas 被拉伸时画面变形（1280x768 是
  //     1.667，会把整个场景压扁）；
  //   - 整数倍是为了配合 #view 的 image-rendering: pixelated——非整数倍时
  //     最近邻缩放会让部分像素占 4px、部分占 3px，竖直线出现粗细不匀的条纹。
  //
  // 为什么是 3 倍而不是 4 倍（1280x800）：4 倍高 800，超过常见播放器内容盒
  // （实测约 784），于是 normal 会走「装不下才等比缩小」分支，缩成 1253x783
  // 即 3.92 倍非整数，pixelated 立刻出条纹。3 倍的 960x600 在绝大多数窗口里
  // 都能 1:1 整数显示，只有播放器特别宽时才会放大。
  var CANVAS_W = 960;
  var CANVAS_H = 600;
  document.documentElement.style.setProperty('--canvas-w', CANVAS_W);
  document.documentElement.style.setProperty('--canvas-h', CANVAS_H);

  // ---- fill 策略 ----
  // true = 等比缩放（不拉伸）；false = 铺满播放器。
  // 判断标准：拉伸后内容会变形吗？会 -> true。
  var CONTAIN = true;

  // ---- 上报给宿主的画布规格 ----
  // width/height 为 0 表示没有固定画面（流式布局），宿主会一直铺满。
  var CANVAS = { width: CANVAS_W, height: CANVAS_H, contain: CONTAIN };

  // ---- 面板数据：操作提示 + HUD ----
  var PANEL = {
    enabled: true,
    title: '状态',
    hints: [
      { keys: ['W', 'A', 'S', 'D'], label: '移动' },
      { keys: ['←', '→'], label: '转身' },
      { keys: ['点击 / 空格'], label: '射击' },
      { keys: ['Shift'], label: '奔跑' },
      { keys: ['R'], label: '重开' }
    ],
    // 自定义段：Go 侧往这些 id 里写数值。
    extra:
      '<div class="stat" id="hp-stat"><div class="label">生命值</div>' +
      '<div class="value" id="hp">100</div>' +
      '<div class="bar"><i id="hp-bar"></i></div></div>' +
      '<div class="stat"><div class="label">弹药</div><div class="value" id="ammo">26</div></div>' +
      '<div class="stat"><div class="label">击杀</div><div class="value" id="kills">0/6</div></div>'
  };

  function esc(s) {
    return String(s).replace(/[&<>"']/g, function (c) {
      return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c];
    });
  }

  function renderPanel() {
    var panel = document.getElementById('panel');
    if (!PANEL.enabled || !panel) return;
    var head = document.getElementById('panel-title');
    if (head) head.textContent = PANEL.title;
    var body = document.getElementById('panel-body');
    if (!body) return;
    var html = '';
    if (PANEL.hints && PANEL.hints.length) {
      html += '<div class="panel-section">';
      for (var i = 0; i < PANEL.hints.length; i++) {
        var h = PANEL.hints[i];
        html += '<div class="hint-row"><span class="hint-keys">';
        for (var j = 0; j < h.keys.length; j++) html += '<kbd>' + esc(h.keys[j]) + '</kbd>';
        html += '</span><span>' + esc(h.label) + '</span></div>';
      }
      html += '</div>';
    }
    if (PANEL.extra) html += '<div class="panel-section">' + PANEL.extra + '</div>';
    body.innerHTML = html;
  }

  // 生命条：Go 侧只写数字，这里监听变化更新宽度，避免把 DOM 细节塞进 Go。
  function syncHpBar() {
    var hp = document.getElementById('hp');
    var bar = document.getElementById('hp-bar');
    var stat = document.getElementById('hp-stat');
    if (!hp || !bar || !stat) return;
    var n = parseInt(hp.textContent, 10) || 0;
    if (n < 0) n = 0;
    if (n > 100) n = 100;
    bar.style.width = n + '%';
    if (n <= 30) stat.classList.add('low'); else stat.classList.remove('low');
  }

  function bindHpObserver() {
    var hp = document.getElementById('hp');
    if (!hp) return;
    var obs = new MutationObserver(syncHpBar);
    obs.observe(hp, { childList: true, characterData: true, subtree: true });
    syncHpBar();
  }

  // meta 里带上画布规格：宿主据此决定 iframe 里的画面多大。
  var meta = { panel: PANEL.enabled, width: CANVAS.width, height: CANVAS.height, contain: CANVAS.contain };
  var readyState = null;
  var readyError = null;

  window.borealisLab = {
    ready: function (ok, error) {
      readyState = ok === false ? 'error' : 'ready';
      readyError = error;
      window.parent.postMessage(
        { type: 'borealis:lab-ready', ok: ok !== false, error: error },
        window.location.origin
      );
    },
    meta: function (data) {
      if (data) meta = Object.assign({}, meta, data);
      window.parent.postMessage(
        Object.assign({ type: 'borealis:lab-meta' }, meta),
        window.location.origin
      );
    },
    setPanel: function (patch) {
      PANEL = Object.assign({}, PANEL, patch || {});
      renderPanel();
      bindHpObserver();
      if (PANEL.enabled !== meta.panel) window.borealisLab.meta({ panel: PANEL.enabled });
    }
  };

  window.postMessageToParent = function () { window.borealisLab.ready(true); };

  window.addEventListener('message', function (e) {
    if (e.source !== window.parent || !e.data) return;
    var d = e.data;
    if (d.type === 'borealis:lab-theme') applyTheme(d.theme, d.locale);
    else if (d.type === 'borealis:lab-meta-request') {
      window.borealisLab.meta();
      // 宿主在 iframe onLoad 时重发 meta 请求；借此补发可能丢失的 ready。
      if (readyState) window.borealisLab.ready(readyState === 'ready', readyError);
    }
    // 视图模式不再下发：normal / fill 由宿主换算成 --fit-w/--fit-h 注入。
    else if (d.type === 'borealis:lab-panel') {
      document.body.setAttribute('data-panel', d.open === false ? 'closed' : 'open');
    }
  });
  document.body.setAttribute('data-panel', 'open');

  // 先渲染面板（HUD 节点要先存在），再挂 HP 观察器。
  renderPanel();
  bindHpObserver();
  window.borealisLab.meta();
})();