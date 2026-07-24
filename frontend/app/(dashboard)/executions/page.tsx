import { fetchApi } from "@/lib/api";
import { ExecutionsTable } from "@/features/executions/components/executions-table";
import { ExecutionListResponse } from "@/features/executions/types/execution.types";
import { Suspense } from "react";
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

export default async function ExecutionsPage(props: {
  searchParams?: Promise<{ page?: string; limit?: string }>;
}) {
  const searchParams = await props.searchParams;
  const page = searchParams?.page || "1";
  const limit = searchParams?.limit || "10";

  return (
    <div className="p-4 md:p-8 max-w-6xl mx-auto w-full overflow-y-auto flex-1 space-y-6">
      <Breadcrumb className="mb-2">
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink render={<Link href="/dashboard" />}>Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbPage>Execuções</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <Suspense fallback={<div className="h-64 flex items-center justify-center border rounded-xl animate-pulse bg-muted/20">A carregar histórico de execuções...</div>}>
        <ExecutionsFetcher page={page} limit={limit} />
      </Suspense>
    </div>
  );
}

async function ExecutionsFetcher({ page, limit }: { page: string; limit: string }) {
  let data: ExecutionListResponse | null = null;
  try {
    data = await fetchApi(`/executions?page=${page}&limit=${limit}`, {
      cache: "no-store",
    });
  } catch (error) {
    console.error("Failed to fetch executions:", error);
  }

  return <ExecutionsTable data={data} />;
}
