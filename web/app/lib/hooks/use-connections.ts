import { useQuery } from "@tanstack/react-query"

import { api } from "~/lib/api"
import { queryKeys } from "~/lib/query"
import type { Connection } from "~/lib/types"

export function useConnections() {
  return useQuery({
    queryKey: queryKeys.connections,
    queryFn: () => api.get<Connection[]>("/api/admin/connections"),
  })
}
