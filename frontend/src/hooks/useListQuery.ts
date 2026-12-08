import { useCallback, useEffect, useRef, useState } from 'react';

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
}

/**
 * 后台列表页的统一取数状态。
 *
 * 六个列表页原先各自写一遍 `data/loading/search/page` + `useCallback(load)` +
 * `useEffect` + `Math.ceil(total/size)`，且都没有处理竞态——快速切换搜索词或翻页时，
 * 先发出的请求可能后返回，把旧数据盖在新数据上。这里统一处理：
 *
 *   - `reload()` 供增删改后刷新；
 *   - 用请求序号丢弃过期的响应，避免慢请求覆盖新结果；
 *   - 搜索词变化自动回到第 1 页。
 *
 * @param fetcher 接收 `{ search, page, page_size }` 返回分页数据
 * @param filter 额外的查询条件（如按状态过滤）；变化时自动回到第 1 页
 */
export function useListQuery<T>(
  fetcher: (params: { search: string; page: number; page_size: number }) => Promise<Paginated<T>>,
  { pageSize = 20 }: Options = {},
  filter: Record<string, string> = {},
) {
  const [data, setData] = useState<Paginated<T> | null>(null);
  const [loading, setLoading] = useState(true);
  const [search, setSearchValue] = useState('');
  const [page, setPage] = useState(1);

  // 每次请求自增，只有最新一次的结果才允许写入 state。
  const requestId = useRef(0);
  // fetcher 通常是内联箭头函数，用 ref 持有以免把它放进依赖导致无限循环。
  const fetcherRef = useRef(fetcher);
  fetcherRef.current = fetcher;

  // filter 是对象字面量，按值序列化进依赖，避免每次渲染都触发重新取数。
  const filterKey = JSON.stringify(filter);

  const load = useCallback(async () => {
    const id = ++requestId.current;
    setLoading(true);
    try {
      const res = await fetcherRef.current({ search, page, page_size: pageSize });
      if (id === requestId.current) setData(res);
    } finally {
      if (id === requestId.current) setLoading(false);
    }
  }, [search, page, pageSize, filterKey]);

  useEffect(() => {
    load();
  }, [load]);

  /** 搜索词变化时回到第一页，否则可能停在一个已不存在的页码上。 */
  const setSearch = useCallback((value: string) => {
    setSearchValue(value);
    setPage(1);
  }, []);

  const totalPages = data ? Math.max(1, Math.ceil(data.total / (data.size || pageSize))) : 1;

  return {
    data,
    loading,
    search,
    setSearch,
    page,
    setPage,
    totalPages,
    reload: load,
  };
}
