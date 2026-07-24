import { fetchApi } from "@/lib/api";
import { ExecutionDetailClient } from "@/features/executions/components/execution-detail-client";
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
import { NotFound } from "@/components/not-found";

export const dynamic = "force-dynamic";

const UUID_REGEX = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export default async function ExecutionDetailPage(props: {
  params: Promise<{ id: string }>;
}) {
  const params = await props.params;
  const id = params.id;

  if (!UUID_REGEX.test(id)) {
    return (
      <div className="p-4 md:p-8 max-w-6xl mx-auto w-full overflow-y-auto flex-1">
        <NotFound
          title="ID inválido"
          description="O identificador da execução não é válido."
          backHref="/executions"
          backLabel="Voltar às Execuções"
        />
      </div>
    );
  }

  let execution: Execution | null = null;
  let logs: ExecutionLog[] = [];

  try {
    execution = await fetchApi(`/executions/${id}`, { cache: "no-store" });
    const logsRes = await fetchApi(`/executions/${id}/logs`, { cache: "no-store" });
    logs = logsRes?.logs || [];
  } catch (error) {
    console.error("Error loading execution logs:", error);
  }

  if (!execution) {
    return (
      <div className="p-4 md:p-8 max-w-6xl mx-auto w-full overflow-y-auto flex-1">
        <NotFound
          title="Execução não encontrada"
          description="A execução que procura não existe ou foi removida."
          backHref="/executions"
          backLabel="Voltar às Execuções"
        />
      </div>
    );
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

      <ExecutionDetailClient
        execution={execution}
        initialLogs={logs}
        executionId={id}
      />
    </div>
  );
}
