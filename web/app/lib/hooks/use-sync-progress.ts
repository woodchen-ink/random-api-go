import { useQuery } from "@tanstack/react-query"

import { api } from "~/lib/api"
import { queryKeys } from "~/lib/query"
import type { SyncProgress } from "~/lib/types"

/** 各数据源最近一次同步进度: 有同步在跑时每秒轮询, 否则 10 秒一次 (后台定时同步也能看到) */
export function useSyncProgress() {
  return useQuery({
    queryKey: queryKeys.syncProgress,
    queryFn: () =>
      api.get<SyncProgress[]>("/api/admin/data-sources/sync-progress"),
    staleTime: 0,
    refetchInterval: (q) =>
      q.state.data?.some((p) => p.running) ? 1000 : 10_000,
  })
}
