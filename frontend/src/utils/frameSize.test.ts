import { describe, it, expect } from 'vitest';
import { computeFrameSize, NO_CANVAS, type CanvasSpec } from './frameSize';

/**
 * 这些界线靠肉眼看页面很难覆盖，改坏了却是「fill 没反应」或「画面被拉变形」，
 * 所以用测试钉死。
 */
describe('computeFrameSize', () => {
  const doom: CanvasSpec = { width: 320, height: 200, contain: true };
  const snake: CanvasSpec = { width: 480, height: 480, contain: true };
  const chat: CanvasSpec = { width: 0, height: 0, contain: false };
  const box = { w: 1330, h: 784 };

  describe('normal：按设计尺寸 1:1，不放大', () => {
    it('小画面保持原始像素，不被撑大', () => {
      expect(computeFrameSize('normal', doom, box)).toEqual({ width: 320, height: 200 });
    });

    it('装得下的画面也保持 1:1', () => {
      expect(computeFrameSize('normal', snake, box)).toEqual({ width: 480, height: 480 });
    });

    it('装不下时等比缩小，比例不变', () => {
      const big: CanvasSpec = { width: 4000, height: 2000, contain: true };
      const r = computeFrameSize('normal', big, { w: 800, h: 1000 });
      expect(r).toEqual({ width: 800, height: 400 });
      expect((r.width as number) / (r.height as number)).toBeCloseTo(2, 5);
    });
  });

  describe('fill + contain：等比最大内接矩形', () => {
    it('宽绰的盒子按高度受限', () => {
      // 784 * 1.6 = 1254.4 → 1254。页面实测 1253 是因为内容盒本身已取整过，
      // 差 1px 属正常，这里断言的是函数自身的算式。
      expect(computeFrameSize('fill', doom, box)).toEqual({ width: 1254, height: 784 });
    });

    it('瘦高的盒子按宽度受限', () => {
      const r = computeFrameSize('fill', doom, { w: 400, h: 1000 });
      expect(r).toEqual({ width: 400, height: 250 });
    });

    it('比例始终等于设计比例', () => {
      for (const b of [{ w: 1000, h: 300 }, { w: 300, h: 1000 }, { w: 800, h: 800 }]) {
        const r = computeFrameSize('fill', doom, b);
        expect((r.width as number) / (r.height as number)).toBeCloseTo(1.6, 2);
      }
    });
  });

  describe('fill + 非 contain：铺满，允许变形', () => {
    it('直接铺满整块播放器', () => {
      const spec: CanvasSpec = { width: 1280, height: 800, contain: false };
      expect(computeFrameSize('fill', spec, box)).toEqual({ width: '100%', height: '100%' });
    });

    it('竖向画面在横向播放器里被拉宽（chat 的例子）', () => {
      // chat: 9:16 竖屏 360x640，CONTAIN=false。
      // normal 保持竖屏；fill 铺满横向播放器——比例从 0.56 变成约 1.7，
      // 这是刻意的「强制拉伸」，不是 bug。
      const chat: CanvasSpec = { width: 360, height: 640, contain: false };
      expect(computeFrameSize('normal', chat, box)).toEqual({ width: 360, height: 640 });
      expect(computeFrameSize('fill', chat, box)).toEqual({ width: '100%', height: '100%' });
    });

    it('同一竖向画面若改成等比，则会按高度内接而不是拉宽', () => {
      // 与上一条对照：只把 contain 改成 true，fill 就不再变形。
      const contained: CanvasSpec = { width: 360, height: 640, contain: true };
      const r = computeFrameSize('fill', contained, box);
      expect(r).toEqual({ width: 441, height: 784 });
      expect((r.width as number) / (r.height as number)).toBeCloseTo(0.5625, 3);
    });
  });

  describe('没有固定画面（流式布局）', () => {
    it('两种模式都铺满', () => {
      expect(computeFrameSize('normal', chat, box)).toEqual({ width: '100%', height: '100%' });
      expect(computeFrameSize('fill', chat, box)).toEqual({ width: '100%', height: '100%' });
    });

    it('未上报规格等同流式布局', () => {
      expect(computeFrameSize('normal', NO_CANVAS, box)).toEqual({ width: '100%', height: '100%' });
    });
  });

  describe('容器尚未量到尺寸', () => {
    it('先占满，不返回 NaN 宽度', () => {
      expect(computeFrameSize('normal', doom, { w: 0, h: 0 })).toEqual({ width: '100%', height: '100%' });
    });
  });

  describe('normal 与 fill 必须真的不同', () => {
    it('对固定尺寸的应用，两种模式结果不一致', () => {
      const n = computeFrameSize('normal', doom, box);
      const f = computeFrameSize('fill', doom, box);
      expect(n).not.toEqual(f);
    });
  });
});
