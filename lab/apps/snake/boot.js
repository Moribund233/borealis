/* =============================================================================
   snake/boot.js —— 启动层
   =============================================================================
   只负责拉起 boot.wasm。与模板一致。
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
    } catch (e) {
      window.borealisLab.ready(false, String(e && e.message || e));
      const el = document.getElementById('app');
      if (el) el.innerHTML = '<div class="c-red">启动失败: ' + e.message + '</div>';
    }
  })();
})();