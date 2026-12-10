/* =============================================================================
   boot.js —— 启动层
   =============================================================================
   只负责把 boot.wasm 拉起来，并通知宿主撤掉加载遮罩。不含业务逻辑。

   为什么就绪信号不能靠 iframe.onLoad：那只表示 HTML 文档加载完，此刻
   boot.wasm（2~4MB）往往还在下载。据此撤遮罩会立刻露出一片空白。
   ========================================================================== */
(function () {
  'use strict';

  (async () => {
    try {
      const go = new Go();
      const resp = await fetch('./boot.wasm');
      if (!resp.ok) throw new Error('boot.wasm ' + resp.status);

      // instantiateStreaming 要求 Content-Type 为 application/wasm。
      // 后端按扩展名自动设置，这里保留 arrayBuffer 兜底，
      // 避免代理层改动头信息时直接白屏。
      let mod;
      try {
        mod = await WebAssembly.instantiateStreaming(resp.clone(), go.importObject);
      } catch (e) {
        mod = await WebAssembly.instantiate(await resp.arrayBuffer(), go.importObject);
      }
      go.run(mod.instance);

      // 告诉宿主「可以撤掉加载遮罩了」。
      window.borealisLab.ready(true);
    } catch (e) {
      const el = document.getElementById('app');
      if (el) {
        el.textContent = '启动失败: ' + e.message;
        el.classList.add('c-red');
      }
      // 失败也要上报，否则遮罩会一直转下去。
      window.borealisLab.ready(false, String(e && e.message || e));
    }
  })();
})();
