"use client";

import { Execution, ExecutionLog } from "../types/execution.types";
import { ExecutionLogsViewer } from "./execution-logs-viewer";
import { useExecutionLogs } from "../hooks/use-execution-logs";

interface ExecutionDetailClientProps {
  execution: Execution | null;
  initialLogs: ExecutionLog[];
  executionId: string;
}

export function ExecutionDetailClient({
  execution,
  initialLogs,
  executionId,
}: ExecutionDetailClientProps) {
  const { logs } = useExecutionLogs(executionId, initialLogs);

  return (
    <ExecutionLogsViewer
      execution={execution}
      logs={logs}
    />
  );
}
