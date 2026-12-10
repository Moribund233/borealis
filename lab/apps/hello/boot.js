/* =============================================================================
   hello/boot.js —— 启动层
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

      // 等 Go 侧导出 labHello（main 里有轮询逻辑会用它）。
      const wait = ms => new Promise(r => setTimeout(r, ms));
      for (let i = 0; i < 50 && !window.labHello; i++) await wait(100);
      if (window.labHello) {
        document.getElementById('echo').textContent = window.labHello('borealis');
      }

      window.borealisLab.ready(true);
    } catch (e) {
      const el = document.getElementById('status');
      if (el) { el.textContent = '启动失败: ' + e.message; el.classList.add('c-red'); }
      window.borealisLab.ready(false, String(e && e.message || e));
    }
  })();
})();