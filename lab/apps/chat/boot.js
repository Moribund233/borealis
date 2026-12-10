/* =============================================================================
   chat/boot.js —— 启动层
   =============================================================================
   只负责拉起 boot.wasm。与模板一致，失败时把错误写进状态栏。
   ========================================================================== */
(function () {
  'use strict';

  (async () => {
    try {
      const go = new Go();
      const resp = await fetch('./boot.wasm');
      if (!resp.ok) throw new Error('boot.wasm ' + resp.status);

      let mod;
      try {
        mod = await WebAssembly.instantiateStreaming(resp.clone(), go.importObject);
      } catch (e) {
        mod = await WebAssembly.instantiate(await resp.arrayBuffer(), go.importObject);
      }
      go.run(mod.instance);
    } catch (e) {
      const s = document.getElementById('status');
      if (s) { s.textContent = '启动失败: ' + e.message; s.className = 'text-red'; }
      // 失败也要上报，否则遮罩会一直转下去。
      window.borealisLab.ready(false, String(e && e.message || e));
    }
  })();
})();
