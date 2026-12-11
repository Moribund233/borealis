/* =============================================================================
   lab.js —— 宿主契约层（每个应用都一样，一般不用改）
   =============================================================================
   这个文件只做「与宿主通信」，不含任何应用逻辑与业务样式：

     1. 主题同步       query 给初始值 + postMessage 跟随切换
     2. 画布规格       把 CANVAS_W x CANVAS_H 写进 CSS 变量
     3. 面板渲染       把 PANEL 数据画进 #panel（操作提示 + 自定义行）
     4. 状态上报       ready / meta（只是「有没有面板」）
     5. 视图与显隐     接收 borealis:lab-view / borealis:lab-panel

   为什么面板由应用画在 iframe 里：面板内容是应用自己的东西（计分板、血量、
   操作提示），宿主既不知道也不该知道。宿主只提供「这块地方」和「开关按钮」。
   ========================================================================== */
(function () {
  'use strict';

  // ---- 1. 主题同步 ----
  function applyTheme(theme, lang) {
    var r = document.documentElement;
    if (theme === 'light') { r.classList.add('light'); r.classList.remove('dark'); }
    else { r.classList.add('dark'); r.classList.remove('light'); }
    if (lang === 'zh' || lang === 'en') r.setAttribute('lang', lang === 'zh' ? 'zh-CN' : 'en');
  }

  var q = new URLSearchParams(location.search);
  applyTheme(q.get('theme') || 'dark', q.get('lang') || 'zh');

  // ---- 2. 画布规格 ----
  // 由 labtool new 写入，之后手改即可。宿主完全不参与。
  var CANVAS_W = 16;
  var CANVAS_H = 10;
  document.documentElement.style.setProperty('--canvas-w', CANVAS_W);
  document.documentElement.style.setProperty('--canvas-h', CANVAS_H);

  // ---- 2b. fill 策略（可选）----
  // 'stretch'（默认）：fill 时撑满整个可用矩形。适合流式布局、文字阅读类
  //                    —— 宽度涨了，每行能放更多内容，是收益。
  // 'contain'        ：fill 时等比放大到最大内接矩形，绝不改变宽高比。
  //                    适合像素画面、固定棋盘、游戏 —— 拉伸会让画面细节
  //                    与命中判定一起失真。
  //
  // 判断标准：**拉伸后内容会变形吗？** 会 → contain；不会 → stretch。
  var FILL_MODE = 'contain';
  if (FILL_MODE === 'contain') document.body.setAttribute('data-fill', 'contain');

  // ---- 3. 面板数据 ----
  // hints：操作提示（按键 + 说明），固定分段。
  // extra：应用自定义内容（HTML 字符串），用来放计分板、HUD 之类。
  // 没有面板的应用：把 panel 设为 false，并删掉 index.html 里的 <aside id="panel">。
  var PANEL = {
    enabled: true,
    title: '黑洞参数',
    hints: [
      { keys: ['拖动'], label: '环绕视角' },
      { keys: ['滚轮'], label: '观测距离' },
      { keys: ['空格'], label: '暂停盘面旋转' },
      { keys: ['R'], label: '复位' }
    ],
    // Go 侧只按 id 写数值，面板内容归应用自己管。
    extra: '<div class="stat"><span>观测距离</span><b id="stat-dist">18.0 Rs</b></div>' +
           '<div class="stat"><span>视角俯仰</span><b id="stat-pitch">6°</b></div>' +
           '<div class="stat"><span>帧率</span><b id="stat-fps">0</b></div>' +
           '<div class="stat"><span>ISCO 最大增益</span><b id="stat-g">×1.00</b></div>' +
           '<div class="stat"><span>天体类型</span><button id="obj-toggle" class="lab-btn">史瓦西黑洞</button></div>' +
           '<div class="stat"><span>自旋 a</span><button id="spin-toggle" class="lab-btn">a=0.90</button></div>' +
           '<div class="stat"><span>脉冲通量</span><b id="stat-flux">0.00</b></div>' +
           '<div class="stat"><span>第二黑洞</span><button id="bh2-toggle" class="lab-btn">添加</button></div>' +
           '<div class="stat"><span>两者间距</span><button id="bh2-sep" class="lab-btn">10 Rs</button></div>' +
           '<div class="stat"><span>伴洞半径</span><button id="bh2-mass" class="lab-btn">0.50 Rs</button></div>'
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

    // 操作提示段
    if (PANEL.hints && PANEL.hints.length) {
      html += '<div class="panel-section">';
      for (var i = 0; i < PANEL.hints.length; i++) {
        var h = PANEL.hints[i];
        html += '<div class="hint-row"><span class="hint-keys">';
        for (var j = 0; j < h.keys.length; j++) {
          html += '<kbd>' + esc(h.keys[j]) + '</kbd>';
        }
        html += '</span><span>' + esc(h.label) + '</span></div>';
      }
      html += '</div>';
    }

    // 自定义段（应用自己给 HTML）
    if (PANEL.extra) {
      html += '<div class="panel-section">' + PANEL.extra + '</div>';
    }

    // 始终用 textContent/受控拼接，不把用户输入塞进 innerHTML
    body.innerHTML = html;
  }

  // ---- 4. 宿主桥接 ----
  var meta = { panel: PANEL.enabled };

  window.borealisLab = {
    ready: function (ok, error) {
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
    // 应用可在运行时改面板内容
    setPanel: function (patch) {
      PANEL = Object.assign({}, PANEL, patch || {});
      renderPanel();
      if (PANEL.enabled !== meta.panel) window.borealisLab.meta({ panel: PANEL.enabled });
    }
  };

  // 供 Go 侧调用（保持与旧应用兼容）
  window.postMessageToParent = function () { window.borealisLab.ready(true); };

  // ---- 5. 消息处理 ----
  window.addEventListener('message', function (e) {
    if (e.source !== window.parent || !e.data) return;
    var d = e.data;

    if (d.type === 'borealis:lab-theme') {
      applyTheme(d.theme, d.locale);
    } else if (d.type === 'borealis:lab-meta-request') {
      window.borealisLab.meta();
    } else if (d.type === 'borealis:lab-view') {
      document.body.setAttribute('data-view', d.view === 'fill' ? 'fill' : 'normal');
    } else if (d.type === 'borealis:lab-panel') {
      document.body.setAttribute('data-panel', d.open === false ? 'closed' : 'open');
    }
  });

  // 首屏按 normal 渲染，等宿主通知再切
  document.body.setAttribute('data-view', q.get('view') === 'fill' ? 'fill' : 'normal');
  document.body.setAttribute('data-panel', 'open');

  renderPanel();
  window.borealisLab.meta();
})();
