"use client";

import { useAtomValue } from "jotai";
import { nodeRunMetricsAtom } from "../../store/atoms";
import { useElapsed } from "../../hooks/use-elapsed";
import { formatDuration } from "../../utils/format-duration";
import { cn } from "@/lib/utils";

/**
 * The time a node took in the last run, next to its name on the canvas.
 *
 * While the node is running there is no duration yet, so this ticks a local counter instead — the
 * elapsed time is what the user is waiting on.
 */
export function NodeRunDuration({ nodeId, className }: { nodeId: string; className?: string }) {
  const metric = useAtomValue(nodeRunMetricsAtom)[nodeId];
  const elapsed = useElapsed(metric?.status === "loading" ? metric.startedAt : undefined);

  if (!metric) return null;

  const ms = metric.status === "loading" ? elapsed : metric.durationMs;
  const label = ms === undefined ? null : formatDuration(ms);
  const retrying = metric.retry !== undefined && metric.status === "loading";

  if (!label && !retrying) return null;

  return (
    <span className={cn("inline-flex items-center gap-1 font-mono tabular-nums", className)}>
      {label && (
        <span
          className={cn(
            metric.status === "error"
              ? "text-destructive"
              : retrying
                ? "text-amber-600 dark:text-amber-400"
                : "text-muted-foreground",
          )}
        >
          {label}
        </span>
      )}
      {retrying && (
        <span
          className="text-amber-600 dark:text-amber-400"
          title={`Tentativa ${(metric.retry ?? 0) + 1}`}
        >
          ↻{metric.retry}
        </span>
      )}
      {metric.runs > 1 && (
        <span className="text-muted-foreground/70" title={`Executado ${metric.runs} vezes`}>
          ×{metric.runs}
        </span>
      )}
    </span>
  );
}
