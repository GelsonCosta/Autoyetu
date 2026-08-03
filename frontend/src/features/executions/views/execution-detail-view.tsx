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
import { Link } from "@tanstack/react-router";
import { NotFound } from "@/components/not-found";
import { useQuery } from "@tanstack/react-query";
import { useDocumentTitle } from "@/hooks/use-document-title";

const UUID_REGEX = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export function ExecutionDetailView({ id }: { id: string }) {
  useDocumentTitle(`Execução #${id ? id.substring(0, 8) : ""}`);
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

  const { data: execution, isLoading: isLoadingExecution } = useQuery<Execution | null>({
    queryKey: ["execution", id],
    queryFn: () => fetchApi(`/executions/${id}`),
  });

  const { data: logsRes, isLoading: isLoadingLogs } = useQuery<{ logs: ExecutionLog[] } | null>({
    queryKey: ["execution-logs", id],
    queryFn: () => fetchApi(`/executions/${id}/logs`),
    enabled: !!execution,
  });

  const isLoading = isLoadingExecution || isLoadingLogs;
  const logs = logsRes?.logs || [];

  if (isLoading) {
    return (
      <div className="p-4 md:p-8 max-w-6xl mx-auto w-full flex items-center justify-center border rounded-xl animate-pulse bg-muted/20">
        A carregar detalhes da execução...
      </div>
    );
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
            <BreadcrumbLink render={<Link to="/dashboard" />}>Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbLink render={<Link to="/executions" />}>Execuções</BreadcrumbLink>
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
