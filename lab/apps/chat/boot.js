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
      let resp;
      try { resp = await fetch('./boot.wasm'); }
      catch (e) { await new Promise(r => setTimeout(r, 800)); resp = await fetch('./boot.wasm'); }
      if (!resp.ok) throw new Error('boot.wasm ' + resp.status);

      let mod;
      try {
        mod = await WebAssembly.instantiateStreaming(resp.clone(), go.importObject);
      } catch (e) {
        mod = await WebAssembly.instantiate(await resp.arrayBuffer(), go.importObject);
      }
      go.run(mod.instance);

      // 通知宿主撤掉加载遮罩：与模板/其它应用一致，失败路径在下方也会上报。
      window.borealisLab.ready(true);
    } catch (e) {
      const s = document.getElementById('status');
      if (s) { s.textContent = '启动失败: ' + e.message; s.className = 'text-red'; }
      // 失败也要上报，否则遮罩会一直转下去。
      window.borealisLab.ready(false, String(e && e.message || e));
    }
  })();
})();