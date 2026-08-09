import { fetchApi } from "@/lib/api";
import { ExecutionsTable } from "@/features/executions/components/executions-table";
import { ExecutionListResponse } from "@/features/executions/types/execution.types";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import { Link, useSearch } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { useDocumentTitle } from "@/hooks/use-document-title";

export function ExecutionsView() {
  useDocumentTitle("Execuções");
  const searchParams = (useSearch({ strict: false }) as Record<string, any>) || {};
  const page = searchParams.page || "1";
  const limit = searchParams.limit || "10";
  const status = searchParams.status || "all";

  const { data, isLoading } = useQuery<ExecutionListResponse | null>({
    queryKey: ["executions", page, limit, status],
    queryFn: () => {
      const params = new URLSearchParams({ page: String(page), limit: String(limit) });
      if (status && status !== "all") {
        params.set("status", status);
      }
      return fetchApi(`/executions?${params.toString()}`);
    },
  });

  return (
    <div className="p-4 md:p-8 max-w-6xl mx-auto w-full overflow-y-auto flex-1 space-y-6">
      <Breadcrumb className="mb-2">
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink render={<Link to="/dashboard" />}>Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbPage>Execuções</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      {isLoading ? (
        <div className="h-64 flex items-center justify-center border rounded-xl animate-pulse bg-muted/20">
          A carregar histórico de execuções...
        </div>
      ) : (
        <ExecutionsTable data={data || null} />
      )}
    </div>
  );
}
