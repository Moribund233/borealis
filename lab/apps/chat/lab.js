/* =============================================================================
   chat/lab.js —— 宿主契约层
   =============================================================================
   与模板一致，区别只有两处：
     - CANVAS_W/H = 9:16（竖向阅读界面）
     - PANEL.enabled = false —— 本应用**没有面板**，宿主不显示开关按钮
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

  // ---- 画布规格：9:16 ----
  var CANVAS_W = 9;
  var CANVAS_H = 16;
  document.documentElement.style.setProperty('--canvas-w', CANVAS_W);
  document.documentElement.style.setProperty('--canvas-h', CANVAS_H);

  // ---- fill 策略：聊天是流式布局，fill 扩展宽度是**收益**（每行放更多内容），
  // 不需要等比。保持默认 'stretch' 即可；这里显式写出来是为了让读者一眼看到
  // 这个应用**评估过**这个选择，而不是漏配。
  var FILL_MODE = 'stretch';

  // ---- 面板：本应用不需要，enabled=false 且 index.html 里没有 <aside id="panel"> ----
  var PANEL = { enabled: false };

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
    }
  });

  document.body.setAttribute('data-view', 'normal');
  window.borealisLab.meta();
})();