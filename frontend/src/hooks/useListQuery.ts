import { useCallback, useMemo, useState } from 'react';
import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query';

/** 后端分页响应的共同形状。 */
export interface Paginated<T> {
  list: T[];
  total: number;
  page: number;
  size: number;
}

interface Options {
  /** 每页条数，默认 20。 */
  pageSize?: number;
  /** 额外的查询条件（如按状态过滤）；变化时自动回到第 1 页。 */
  filter?: Record<string, string>;
}

/**
 * 后台列表页的统一取数状态（基于 React Query）。
 *
 * 相比早期的手写 `useState + useEffect + load()`：
 *   - 竞态由 React Query 处理，快速切换搜索/翻页不会被慢请求覆盖；
 *   - `placeholderData: keepPreviousData` 让翻页时保留上一页内容，不闪骨架屏；
 *   - 变更后由 invalidateQueries 统一失效，不再手工调 reload()。
 *
 * @param key 查询键前缀，例如 'admin-posts'
 * @param fetcher 接收 `{ search, page, page_size }` 返回分页数据
 */
export function useListQuery<T>(
  key: string,
  fetcher: (params: { search: string; page: number; page_size: number }) => Promise<Paginated<T>>,
  { pageSize = 20, filter = {} }: Options = {},
) {
  const [search, setSearchValue] = useState('');
  const [page, setPage] = useState(1);

  // filter 是对象字面量，按值序列化进 queryKey，避免每次渲染都触发取数。
  const filterKey = JSON.stringify(filter);

  const query = useQuery({
    queryKey: [key, { search, page, pageSize, filterKey }],
    queryFn: () => fetcher({ search, page, page_size: pageSize }),
    placeholderData: keepPreviousData,
  });

  /** 搜索词变化时回到第一页，否则可能停在一个已不存在的页码上。 */
  const setSearch = useCallback((value: string) => {
    setSearchValue(value);
    setPage(1);
  }, []);

  const data = query.data ?? null;
  const totalPages = data ? Math.max(1, Math.ceil(data.total / (data.size || pageSize))) : 1;

  return {
    data,
    loading: query.isLoading,
    isError: query.isError,
    error: query.error,
    refetch: query.refetch,
    search,
    setSearch,
    page,
    setPage,
    totalPages,
  };
}

/**
 * 后台写操作：成功后自动失效相关查询。
 *
 * 原先每个页面都在 `await createX(); load();` 里手工刷新，既啰嗦又容易漏。
 * 这里把"写后失效"收成一处，调用方只需给出要失效的键前缀。
 *
 * @param invalidate 成功后的失效范围，如 ['admin-posts']
 */
export function useAdminMutation<TArgs extends unknown[], TResult>(
  mutate: (...args: TArgs) => Promise<TResult>,
  invalidate: string[] = [],
) {
  const qc = useQueryClient();

  const run = useCallback(
    async (...args: TArgs) => {
      const result = await mutate(...args);
      // 前缀匹配：invalidate(['admin-posts']) 会失效 ['admin-posts', {...}] 这类键。
      await Promise.all(invalidate.map(key => qc.invalidateQueries({ queryKey: [key] })));
      return result;
    },
    // mutate 通常是模块级函数，用不上依赖；invalidate 是字面量数组，用 join 稳定化。
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [qc, invalidate.join(',')],
  );

  return useMemo(() => ({ run }), [run]);
}
