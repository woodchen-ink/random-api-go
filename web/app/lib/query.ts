import { MutationCache, QueryCache, QueryClient } from "@tanstack/react-query"

import { ApiError } from "~/lib/api"

export const queryKeys = {
  session: ["session"] as const,
  home: ["home"] as const,
  endpoints: ["admin", "endpoints"] as const,
  syncProgress: ["admin", "sync-progress"] as const,
  rules: ["admin", "rules"] as const,
  connections: ["admin", "connections"] as const,
  homeConfig: ["admin", "home-config"] as const,
  domainStats: ["admin", "domain-stats"] as const,
  domainTrend: (days: number) => ["admin", "domain-trend", days] as const,
  domainPaths: (domain: string, range: string) =>
    ["admin", "domain-paths", domain, range] as const,
  blocked: ["admin", "blocked-domains"] as const,
}

export function createQueryClient() {
  // 任何接口返回登录失效: 清掉会话, 后台外壳随即切回登录页
  const onError = (err: unknown) => {
    if (err instanceof ApiError && err.code === 40101) {
      client.setQueryData(queryKeys.session, null)
    }
  }
  const client: QueryClient = new QueryClient({
    queryCache: new QueryCache({ onError }),
    mutationCache: new MutationCache({ onError }),
    defaultOptions: {
      queries: {
        staleTime: 30_000,
        refetchOnWindowFocus: false,
        // 登录失效 / 不存在 / 限流不重试, 其余最多重试一次
        retry: (count, err) =>
          !(
            err instanceof ApiError && [40101, 40401, 42901].includes(err.code)
          ) && count < 1,
      },
    },
  })
  return client
}
