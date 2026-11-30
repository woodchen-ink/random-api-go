import { useEffect, useState } from "react"
import {
  DndContext,
  type DragEndEvent,
  KeyboardSensor,
  PointerSensor,
  closestCenter,
  useSensor,
  useSensors,
} from "@dnd-kit/core"
import {
  SortableContext,
  arrayMove,
  sortableKeyboardCoordinates,
  useSortable,
  verticalListSortingStrategy,
} from "@dnd-kit/sortable"
import { CSS } from "@dnd-kit/utilities"
import { useMutation, useQueryClient } from "@tanstack/react-query"
import { EyeOff, GripVertical } from "lucide-react"
import { toast } from "sonner"

import { Skeleton } from "~/components/ui/skeleton"
import { api, errorText } from "~/lib/api"
import { queryKeys } from "~/lib/query"
import type { Endpoint } from "~/lib/types"
import { cn } from "~/lib/utils"

/** 左栏端点列表: 点选查看详情, 拖动手柄调整首页顺序 */
export function EndpointList({
  endpoints,
  loading,
  selectedId,
  onSelect,
}: {
  endpoints: Endpoint[] | undefined
  loading: boolean
  selectedId: number | null
  onSelect: (id: number) => void
}) {
  const queryClient = useQueryClient()
  const [rows, setRows] = useState<Endpoint[]>([])
  useEffect(() => setRows(endpoints ?? []), [endpoints])

  const reorder = useMutation({
    mutationFn: (ordered: Endpoint[]) =>
      api.put("/api/admin/endpoints/sort-order", {
        items: ordered.map((e, i) => ({ id: e.id, sortOrder: i + 1 })),
      }),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: queryKeys.endpoints }),
    onError: (e) => {
      toast.error(errorText(e))
      setRows(endpoints ?? [])
    },
  })
  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 4 } }),
    useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates })
  )
  const handleDragEnd = ({ active, over }: DragEndEvent) => {
    if (!over || active.id === over.id) return
    const from = rows.findIndex((r) => r.id === active.id)
    const to = rows.findIndex((r) => r.id === over.id)
    if (from < 0 || to < 0) return
    const next = arrayMove(rows, from, to)
    setRows(next)
    reorder.mutate(next)
  }

  if (loading) {
    return (
      <div className="space-y-1 p-2">
        {Array.from({ length: 8 }, (_, i) => (
          <Skeleton key={i} className="h-11" />
        ))}
      </div>
    )
  }
  if (rows.length === 0) {
    return (
      <p className="p-6 text-center text-sm text-foreground-muted">
        还没有端点
      </p>
    )
  }
  return (
    <DndContext
      sensors={sensors}
      collisionDetection={closestCenter}
      onDragEnd={handleDragEnd}
    >
      <SortableContext
        items={rows.map((r) => r.id)}
        strategy={verticalListSortingStrategy}
      >
        <ul className="space-y-0.5 p-1.5">
          {rows.map((e) => (
            <Item
              key={e.id}
              endpoint={e}
              selected={e.id === selectedId}
              onSelect={() => onSelect(e.id)}
            />
          ))}
        </ul>
      </SortableContext>
    </DndContext>
  )
}

function Item({
  endpoint: e,
  selected,
  onSelect,
}: {
  endpoint: Endpoint
  selected: boolean
  onSelect: () => void
}) {
  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id: e.id })
  const activeSources = e.dataSources.filter((s) => s.isActive).length
  return (
    <li
      ref={setNodeRef}
      style={{ transform: CSS.Transform.toString(transform), transition }}
      className={cn(
        "group flex items-center gap-1 rounded-md pr-2 transition-colors",
        selected ? "bg-brand-soft text-brand-strong" : "hover:bg-accent",
        isDragging && "relative z-10 bg-card shadow-card"
      )}
    >
      <button
        type="button"
        aria-label="拖动排序"
        className="flex h-11 cursor-grab items-center px-1 text-foreground-subtle opacity-40 group-hover:opacity-100 active:cursor-grabbing"
        {...attributes}
        {...listeners}
      >
        <GripVertical className="size-3.5" />
      </button>
      <button
        type="button"
        onClick={onSelect}
        className="flex min-w-0 flex-1 items-center gap-2 py-1.5 text-left"
      >
        <span
          className={cn(
            "size-1.5 shrink-0 rounded-full",
            e.isActive ? "bg-success" : "bg-foreground-subtle"
          )}
        />
        <span className="min-w-0 flex-1">
          <span
            className={cn(
              "block truncate text-sm",
              selected && "font-medium",
              !e.isActive && "text-foreground-subtle"
            )}
          >
            {e.name}
          </span>
          <span className="block truncate font-mono text-[11px] text-foreground-subtle">
            /{e.url}
          </span>
        </span>
        {!e.showOnHomepage && (
          <EyeOff
            className="size-3.5 shrink-0 text-foreground-subtle"
            aria-label="首页隐藏"
          />
        )}
        <span
          className={cn(
            "shrink-0 rounded px-1.5 font-mono text-[11px] tabular-nums",
            activeSources === 0
              ? "bg-warning-soft text-warning"
              : "text-foreground-subtle"
          )}
          title="启用的数据源数"
        >
          {activeSources}
        </span>
      </button>
    </li>
  )
}
