/**
 * 从数组里随机取 n 个不重复元素（部分洗牌）。
 *
 * 推荐位用：每次调用顺序都可能不同，但同一批数据里不会重复出现同一篇。
 */
export function pickRandom<T>(items: readonly T[], n: number): T[] {
  const pool = items.slice();
  const out: T[] = [];
  while (out.length < n && pool.length > 0) {
    out.push(pool.splice(Math.floor(Math.random() * pool.length), 1)[0]);
  }
  return out;
}
