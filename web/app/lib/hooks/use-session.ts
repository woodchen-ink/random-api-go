import { useQuery } from "@tanstack/react-query"

import { ApiError, api } from "~/lib/api"
import { queryKeys } from "~/lib/query"
import type { SessionUser } from "~/lib/types"

/** 当前管理员; 未登录时 data 为 null (不抛错) */
export function useSession() {
  return useQuery({
    queryKey: queryKeys.session,
    queryFn: async () => {
      try {
        return await api.get<SessionUser>("/api/admin/session")
      } catch (e) {
        if (e instanceof ApiError && e.code === 40101) return null
        throw e
      }
    },
    staleTime: 5 * 60_000,
  })
}
