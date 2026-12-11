/* =============================================================================
   chat/lab.js —— 宿主契约层
   =============================================================================
   与模板一致，区别只有三处：
     - CANVAS_W/H = 360x640（9:16 竖向阅读界面）
     - CONTAIN = false —— fill 时铺满而不是等比，演示「强制拉伸」策略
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

  // ---- 画布规格：设计尺寸（像素）----
  // 这是应用的**原始尺寸**：normal 模式按它 1:1 显示，也是 fill 等比缩放的基准。
  // 宿主不会去量 iframe 反推它，所以这里是唯一事实来源。
  //
  // 9:16 竖向阅读界面。上报的是**同比例的像素尺寸**而不是 9:16 本身——
  // normal 按像素 1:1 显示，写 9/16 会得到一个 9x16 像素的窗口。
  // 360x640 是手机上常见的竖屏逻辑分辨率，也是 9:16 的最小实用尺寸。
  var CANVAS_W = 360;
  var CANVAS_H = 640;
  document.documentElement.style.setProperty('--canvas-w', CANVAS_W);
  document.documentElement.style.setProperty('--canvas-h', CANVAS_H);

  // ---- fill 策略 ----
  // false = 铺满播放器（宽高各拉各的）。
  //
  // 这是「强制拉伸」的示例：聊天是流式文字布局，normal 下是 9:16 竖排手机，
  // fill 时铺满整个横向播放器——每行能放更多内容，宽度变大是**收益**而不是
  // 变形。对比 snake/doom（CONTAIN=true，等比内接），正好演示两种策略的差别。
  var CONTAIN = false;

  // ---- 上报给宿主的画布规格 ----
  // width/height 为 0 表示没有固定画面（流式布局），宿主会一直铺满。
  var CANVAS = { width: CANVAS_W, height: CANVAS_H, contain: CONTAIN };


  // ---- 面板：本应用不需要，enabled=false 且 index.html 里没有 <aside id="panel"> ----
  var PANEL = { enabled: false };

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
    // 本应用没有面板，所以也没有 borealis:lab-panel 分支。
  });

  window.borealisLab.meta();
})();