/* =============================================================================
   snake/lab.js —— 宿主契约层
   =============================================================================
   与模板一致，只有两处应用专有的配置：
     - CANVAS_W/H：棋盘是正方形
     - PANEL：操作提示 + 计分板自定义段
   计分板的数值由 Go 侧写入 #score / #best / #state（它们在 PANEL.extra 里）。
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
  // 这是应用的**原始尺寸**：normal 模式按它 1:1 显示，也是 fill 等比缩放的基准。
  // 宿主不会去量 iframe 反推它，所以这里是唯一事实来源。
  // 棋盘 24x24 格，正方形；拉伸会让格子变形
  var CANVAS_W = 480;
  var CANVAS_H = 480;
  document.documentElement.style.setProperty('--canvas-w', CANVAS_W);
  document.documentElement.style.setProperty('--canvas-h', CANVAS_H);

  // ---- fill 策略 ----
  // true = 等比缩放（不拉伸）；false = 铺满播放器。
  // 判断标准：拉伸后内容会变形吗？会 -> true。
  var CONTAIN = true;

  // ---- 上报给宿主的画布规格 ----
  // width/height 为 0 表示没有固定画面（流式布局），宿主会一直铺满。
  var CANVAS = { width: CANVAS_W, height: CANVAS_H, contain: CONTAIN };

  // ---- 面板数据：操作提示 + 计分板 ----
  var PANEL = {
    enabled: true,
    title: '计分板',
    hints: [
      { keys: ['↑', '↓', '←', '→'], label: '移动' },
      { keys: ['W', 'A', 'S', 'D'], label: '移动' },
      { keys: ['空格'], label: '暂停 / 重开' }
    ],
    // 自定义段：Go 侧往这些 id 里写数值。
    extra:
      '<div class="stat"><div class="label">分数</div><div class="value" id="score">0</div></div>' +
      '<div class="stat"><div class="label">最高分</div><div class="value" id="best">0</div></div>' +
      '<div class="stat"><div class="label">状态</div><div class="value" id="state">等待开始</div></div>' +
      '<div class="controls"><button id="pause" type="button">暂停</button>' +
      '<button id="restart" type="button">重开</button></div>'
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
    // 视图模式不再下发：normal / fill 由宿主换算成 --fit-w/--fit-h 直接注入，
    // 应用只需要铺满，不需要也不应该知道当前是哪种模式。
    else if (d.type === 'borealis:lab-panel') {
      document.body.setAttribute('data-panel', d.open === false ? 'closed' : 'open');
    }
  });
  document.body.setAttribute('data-panel', 'open');

  // 先渲染面板，Go 侧启动后才能找到 #score 等节点。
  renderPanel();
  window.borealisLab.meta();
})();