/* =============================================================================
   hello/lab.js —— 宿主契约层
   =============================================================================
   与模板 lab.js 完全一致，只把 CANVAS_* 换成 hello 的画布规格。
   这一层改了就会与其它应用产生行为差异，非必要不要动。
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

  // ---- 画布规格：hello 是一块自适应卡片，用通用 16:10 ----
  var CANVAS_W = 16;
  var CANVAS_H = 10;
  document.documentElement.style.setProperty('--canvas-w', CANVAS_W);
  document.documentElement.style.setProperty('--canvas-h', CANVAS_H);

  // ---- fill 策略：纯 DOM 卡片，没有像素画面，铺满即可 ----
  // 'stretch'（默认）铺满 / 'contain' 等比内接
  var FILL_MODE = 'stretch';

  // ---- 面板数据：hello 演示「只有一个自定义段、没有操作提示」 ----
  var PANEL = {
    enabled: true,
    title: '示例',
    hints: [],
    extra: '<div class="c-dim" style="font-size:11px">此面板由应用自己渲染。<br>宿主只负责显示/隐藏。</div>'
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

  renderPanel();
  window.borealisLab.meta();
})();