import { fetchApi } from "@/lib/api";
import { ExecutionLogsViewer } from "@/features/executions/components/execution-logs-viewer";
import { Execution, ExecutionLog } from "@/features/executions/types/execution.types";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import Link from "next/link";

export const dynamic = "force-dynamic";

export default async function ExecutionDetailPage(props: {
  params: Promise<{ id: string }>;
}) {
  const params = await props.params;
  const id = params.id;

  let execution: Execution | null = null;
  let logs: ExecutionLog[] = [];

  try {
    execution = await fetchApi(`/executions/${id}`, { cache: "no-store" });
    const logsRes = await fetchApi(`/executions/${id}/logs`, { cache: "no-store" });
    logs = logsRes?.logs || [];
  } catch (error) {
    console.error("Error loading execution logs:", error);
  }

  return (
    <div className="p-4 md:p-8 max-w-6xl mx-auto w-full overflow-y-auto flex-1 space-y-6">
      <Breadcrumb className="mb-2">
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink render={<Link href="/dashboard" />}>Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbLink render={<Link href="/executions" />}>Execuções</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbPage>Detalhes da Execução #{id.substring(0, 8)}</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <ExecutionLogsViewer execution={execution} logs={logs} />
    </div>
  );
}
