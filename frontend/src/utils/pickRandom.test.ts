import { describe, it, expect } from 'vitest';
import { pickRandom } from './pickRandom';

describe('pickRandom', () => {
  const items = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10];

  it('取够指定数量且不重复', () => {
    const picked = pickRandom(items, 4);
    expect(picked).toHaveLength(4);
    expect(new Set(picked).size).toBe(4);
  });

  it('样本数超过数组长度时返回全部元素', () => {
    expect(pickRandom([1, 2], 5).sort()).toEqual([1, 2]);
  });

  it('n <= 0 或空数组返回空', () => {
    expect(pickRandom(items, 0)).toEqual([]);
    expect(pickRandom([], 4)).toEqual([]);
  });

  it('不修改原数组', () => {
    const copy = items.slice();
    pickRandom(items, 3);
    expect(items).toEqual(copy);
  });
});
