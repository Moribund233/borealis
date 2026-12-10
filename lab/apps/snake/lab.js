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

  // ---- 画布规格：棋盘 24×24 格，正方形 ----
  var CANVAS_W = 1;
  var CANVAS_H = 1;
  document.documentElement.style.setProperty('--canvas-w', CANVAS_W);
  document.documentElement.style.setProperty('--canvas-h', CANVAS_H);

  // ---- fill 策略：像素棋盘拉伸会失真，必须等比 ----
  // 'stretch'（默认）铺满 / 'contain' 等比内接
  var FILL_MODE = 'contain';
  if (FILL_MODE === 'contain') document.body.setAttribute('data-fill', 'contain');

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

  var meta = { panel: PANEL.enabled };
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
    else if (d.type === 'borealis:lab-view') {
      document.body.setAttribute('data-view', d.view === 'fill' ? 'fill' : 'normal');
    } else if (d.type === 'borealis:lab-panel') {
      document.body.setAttribute('data-panel', d.open === false ? 'closed' : 'open');
    }
  });

  document.body.setAttribute('data-view', 'normal');
  document.body.setAttribute('data-panel', 'open');

  // 先渲染面板，Go 侧启动后才能找到 #score 等节点。
  renderPanel();
  window.borealisLab.meta();
})();