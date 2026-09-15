"use client";

import { useAtomValue, useSetAtom } from "jotai";
import { AlertCircleIcon, ArrowRightIcon, XIcon } from "lucide-react";
import { Link } from "@/lib/next-compat";
import { cn } from "@/lib/utils";
import { useElapsed } from "../hooks/use-elapsed";
import { formatDuration } from "../utils/format-duration";
import {
  edgesAtom,
  editorAtom,
  nodesAtom,
  nodeRunMetricsAtom,
  pendingNodeOpenAtom,
  workflowRunSummaryAtom,
} from "../store/atoms";

/**
 * What the last run did, on a strip between the header and the canvas.
 *
 * The canvas can show that a node went red, but not how long the run took or which node to look at
 * first — answering that used to mean leaving for the executions page. The counts are derived from
 * the per-node metrics and the canvas nodes rather than stored, so the strip and the nodes on the
 * canvas cannot drift apart.
 */
export function ExecutionRunBar() {
  const summary = useAtomValue(workflowRunSummaryAtom);
  const metrics = useAtomValue(nodeRunMetricsAtom);
  const nodes = useAtomValue(nodesAtom);
  const editor = useAtomValue(editorAtom);

  const setSummary = useSetAtom(workflowRunSummaryAtom);
  const setMetrics = useSetAtom(nodeRunMetricsAtom);
  const setNodes = useSetAtom(nodesAtom);
  const setEdges = useSetAtom(edgesAtom);
  const setPendingOpen = useSetAtom(pendingNodeOpenAtom);

  const isRunning = summary?.status === "running";
  const elapsed = useElapsed(isRunning ? summary?.startedAt : undefined);

  if (!summary) return null;

  const entries = Object.entries(metrics);
  const okCount = entries.filter(([, m]) => m.status === "success").length;
  const failures = entries.filter(([, m]) => m.status === "error");
  const runNodes = entries.length;
  const totalMs = isRunning ? elapsed : summary.durationMs;

  const openFailure = (nodeId: string) => {
    const node = nodes.find((n) => n.id === nodeId);
    if (node && editor?.setCenter) {
      // Roughly the node's own centre; the canvas places the header above it.
      editor.setCenter(node.position.x + 27, node.position.y + 27, { zoom: 1.1, duration: 500 });
    }
    setPendingOpen(nodeId);
  };

  const dismiss = () => {
    setSummary(null);
    setMetrics({});
    setNodes((prev) =>
      prev.map((node) => ({
        ...node,
        data: { ...node.data, status: "initial", error: undefined },
      })),
    );
    setEdges((prev) => prev.map((edge) => ({ ...edge, animated: false, style: {} })));
  };

  return (
    <div
      className={cn(
        "flex shrink-0 flex-wrap items-center gap-x-3 gap-y-1.5 border-b px-4 py-1.5 text-xs",
        isRunning
          ? "bg-muted/40 border-border"
          : summary.status === "failed"
            ? "bg-destructive/10 border-destructive/25"
            : "bg-emerald-500/10 border-emerald-500/20",
      )}
    >
      <div className="flex items-center gap-2 font-medium">
        {isRunning ? (
          <span className="text-muted-foreground">A executar…</span>
        ) : summary.status === "failed" ? (
          <>
            <span className="size-2 rounded-full bg-destructive" />
            <span className="text-destructive">Falhou</span>
          </>
        ) : (
          <>
            <span className="size-2 rounded-full bg-emerald-500" />
            <span className="text-emerald-700 dark:text-emerald-400">Concluído</span>
          </>
        )}
      </div>

      {totalMs !== undefined && (
        <span className="font-mono tabular-nums text-foreground/80">{formatDuration(totalMs)}</span>
      )}

      <span className="text-muted-foreground">
        {runNodes} {runNodes === 1 ? "nó" : "nós"}
        {okCount > 0 && <> · {okCount} ok</>}
        {failures.length > 0 && (
          <>
            {" · "}
            <span className="text-destructive">
              {failures.length} {failures.length === 1 ? "erro" : "erros"}
            </span>
          </>
        )}
      </span>

      {failures.length > 0 && (
        <div className="flex flex-wrap items-center gap-1.5">
          <span className="text-muted-foreground">Falhas:</span>
          {failures.map(([nodeId, metric]) => (
            <button
              key={nodeId}
              type="button"
              onClick={() => openFailure(nodeId)}
              title={metric.error || "Abrir o nó"}
              className="inline-flex max-w-56 cursor-pointer items-center gap-1 rounded border border-destructive/30 bg-destructive/10 px-1.5 py-0.5 text-destructive transition-colors hover:bg-destructive/20"
            >
              <AlertCircleIcon className="size-3 shrink-0" />
              <span className="truncate">{nodeLabel(nodes, nodeId)}</span>
            </button>
          ))}
        </div>
      )}

      <div className="ml-auto flex items-center gap-3">
        {summary.executionId && (
          <Link
            href={`/executions/${summary.executionId}`}
            className="inline-flex items-center gap-1 text-muted-foreground transition-colors hover:text-foreground"
          >
            Ver execução
            <ArrowRightIcon className="size-3" />
          </Link>
        )}
        <button
          type="button"
          onClick={dismiss}
          title="Limpar o resultado do canvas"
          className="cursor-pointer text-muted-foreground transition-colors hover:text-foreground"
        >
          <XIcon className="size-3.5" />
        </button>
      </div>
    </div>
  );
}

/** The name the canvas shows for a node, so a chip and its node read the same. */
function nodeLabel(nodes: { id: string; type?: string; data?: Record<string, unknown> }[], nodeId: string) {
  const node = nodes.find((n) => n.id === nodeId);
  if (!node) return nodeId.substring(0, 8);
  const data = node.data ?? {};
  return (
    (data.label as string) ||
    (data.name as string) ||
    node.type ||
    nodeId.substring(0, 8)
  );
}
