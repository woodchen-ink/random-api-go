import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "~/components/ui/dialog"
import type { DataSource, Endpoint, SourceType } from "~/lib/types"
import { SourceForm } from "./source-form"

/** 新建 / 编辑数据源; source 为 null 表示新建 */
export function SourceDialog({
  target,
  endpoints,
  onClose,
}: {
  target: {
    endpoint: Endpoint
    source: DataSource | null
    type?: SourceType
  } | null
  endpoints: Endpoint[]
  onClose: () => void
}) {
  return (
    <Dialog open={target !== null} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="flex max-h-[85dvh] flex-col sm:max-w-3xl">
        {target && (
          <>
            <DialogHeader>
              <DialogTitle>
                {target.source ? "编辑数据源" : "添加数据源"} ·{" "}
                {target.endpoint.name}
              </DialogTitle>
              <DialogDescription>
                每次请求随机选一个启用的数据源，失败时自动换下一个
              </DialogDescription>
            </DialogHeader>
            <SourceForm
              key={target.source?.id ?? `new-${target.type ?? "manual"}`}
              endpointId={target.endpoint.id}
              source={target.source}
              initialType={target.type}
              endpoints={endpoints.filter((e) => e.id !== target.endpoint.id)}
              onDone={onClose}
              onCancel={onClose}
            />
          </>
        )}
      </DialogContent>
    </Dialog>
  )
}
