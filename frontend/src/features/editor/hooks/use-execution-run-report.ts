"use client";

import { useEffect, useRef } from "react";
import { useAtomValue, useSetAtom } from "jotai";
import type { NodeStatus } from "@/components/node-status-indicator";
import { fetchApi } from "@/lib/api";
import { nodesAtom, nodeRunMetricsAtom, workflowRunSummaryAtom } from "../store/atoms";

/** One row of `execution_logs`, as `GET /executions/:id/logs` returns it. */
interface ExecutionLogRow {
  node_id: string;
  status: string;
  duration_ms?: number;
  error_message?: string;
  run_index?: number;
}

interface ExecutionRow {
  duration_ms?: number;
  status?: string;
}

/** Statuses after which a run will not change any further. */
const TERMINAL_STATUSES = new Set(["SUCCESS", "FAILED", "CANCELLED"]);

/**
 * Fills the canvas with what the server recorded, once a run has ended.
 *
 * The live WebSocket is what makes a run feel alive, but it is not a record: an event can be missed
 * while the socket reconnects, and a run started by a webhook is already under way by the time the
 * editor learns of it. `execution_logs` is the record — the same rows the executions page reads —
 * so this asks for them once at the end and reconciles the canvas with them.
 */
export function useExecutionRunReport() {
  const summary = useAtomValue(workflowRunSummaryAtom);
  const setSummary = useSetAtom(workflowRunSummaryAtom);
  const setNodeRunMetrics = useSetAtom(nodeRunMetricsAtom);
  const setNodes = useSetAtom(nodesAtom);

  // One hydration per execution, however many times the atom notifies.
  const hydratedRef = useRef<string | null>(null);

  const executionId = summary?.executionId ?? "";
  const isRunning = summary?.status === "running";
  const isFinal = summary?.status === "success" || summary?.status === "failed";

  // The terminal event travels over the same socket that carries the progress; if it is dropped,
  // the run bar would spin for ever. Asking the server while a run is in flight is cheap and gives
  // the bar a way out.
  useEffect(() => {
    if (!executionId || !isRunning) return;

    let cancelled = false;
    const timer = setInterval(
      () => {
        void (async () => {
          try {
            const execution: ExecutionRow | null = await fetchApi(`/executions/${executionId}`);
            if (cancelled || !execution?.status) return;
            const serverStatus = execution.status.toUpperCase();
            if (!TERMINAL_STATUSES.has(serverStatus)) return;
            setSummary((prev) =>
              prev && prev.executionId === executionId
                ? {
                    ...prev,
                    status: serverStatus === "SUCCESS" ? "success" : "failed",
                    durationMs: execution.duration_ms ?? prev.durationMs,
                  }
                : prev,
            );
          } catch {
            // Offline, or the execution is not readable — the next tick tries again.
          }
        })();
      },
      4000,
    );

    return () => {
      cancelled = true;
      clearInterval(timer);
    };
  }, [executionId, isRunning, setSummary]);

  useEffect(() => {
    if (!executionId || !isFinal || hydratedRef.current === executionId) return;
    hydratedRef.current = executionId;

    const controller = new AbortController();

    void (async () => {
      try {
        const [execution, logsRes] = await Promise.all([
          fetchApi(`/executions/${executionId}`).catch(() => null as ExecutionRow | null),
          fetchApi(`/executions/${executionId}/logs`).catch(() => null),
        ]);

        if (controller.signal.aborted) return;

        const logs: ExecutionLogRow[] = logsRes?.logs ?? [];
        if (logs.length === 0 && !execution) return;

        if (execution?.duration_ms) {
          setSummary((prev) =>
            prev && prev.executionId === executionId
              ? { ...prev, durationMs: execution.duration_ms }
              : prev,
          );
        }

        if (logs.length === 0) return;

        // A node inside a loop has one row per run. The last run is the one still standing on the
        // canvas, so its duration is the one shown; summing them would report a time no single
        // pass ever took.
        const perNode = new Map<string, ExecutionLogRow & { runs: number }>();
        for (const log of logs) {
          if (!log.node_id) continue;
          const existing = perNode.get(log.node_id);
          if (!existing || (log.run_index ?? 0) >= (existing.run_index ?? 0)) {
            perNode.set(log.node_id, { ...log, runs: (existing?.runs ?? 0) + 1 });
          } else {
            existing.runs += 1;
          }
        }

        setNodeRunMetrics((prev) => {
          const next = { ...prev };
          for (const [nodeId, log] of perNode) {
            next[nodeId] = {
              status: toNodeStatus(log.status),
              startedAt: prev[nodeId]?.startedAt,
              durationMs: log.duration_ms,
              error: log.error_message || prev[nodeId]?.error,
              runs: log.runs,
            };
          }
          return next;
        });

        // Reconcile the nodes with the record: whichever of the two knows about a failure, the
        // canvas ends up showing it.
        setNodes((prev) =>
          prev.map((node) => {
            const log = perNode.get(node.id);
            if (!log) return node;
            const status = toNodeStatus(log.status);
            const message = log.error_message || undefined;
            if ((node.data?.status as NodeStatus | undefined) === status && !message) return node;
            return {
              ...node,
              data: {
                ...node.data,
                status,
                error: status === "error" ? { message } : undefined,
              },
            };
          }),
        );
      } catch {
        // The live events already put something on screen; failing to enrich it is not worth a
        // message to the user.
      }
    })();

    return () => controller.abort();
  }, [executionId, isFinal, setSummary, setNodeRunMetrics, setNodes]);
}

function toNodeStatus(logStatus: string): NodeStatus {
  switch (logStatus) {
    case "success":
      return "success";
    case "error":
      return "error";
    case "paused":
      return "paused";
    case "running":
    case "pending":
      return "loading";
    default:
      return "initial";
  }
}
