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

  // ---- 画布规格：320x200 经典分辨率 ----
  var CANVAS_W = 320;
  var CANVAS_H = 200;
  document.documentElement.style.setProperty('--canvas-w', CANVAS_W);
  document.documentElement.style.setProperty('--canvas-h', CANVAS_H);

  // ---- fill 策略：逐像素渲染的画面拉伸会失真，必须等比 ----
  // 'stretch'（默认）铺满 / 'contain' 等比内接
  var FILL_MODE = 'contain';
  if (FILL_MODE === 'contain') document.body.setAttribute('data-fill', 'contain');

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
    else if (d.type === 'borealis:lab-view') {
      document.body.setAttribute('data-view', d.view === 'fill' ? 'fill' : 'normal');
    } else if (d.type === 'borealis:lab-panel') {
      document.body.setAttribute('data-panel', d.open === false ? 'closed' : 'open');
    }
  });

  document.body.setAttribute('data-view', 'normal');
  document.body.setAttribute('data-panel', 'open');

  // 先渲染面板（HUD 节点要先存在），再挂 HP 观察器。
  renderPanel();
  bindHpObserver();
  window.borealisLab.meta();
})();