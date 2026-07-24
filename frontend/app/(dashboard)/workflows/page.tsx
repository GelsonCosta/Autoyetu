import { fetchApi } from "@/lib/api";
import { WorkflowsTable } from "@/features/workflows/components/workflows-table";
import { WorkflowListResponse } from "@/features/workflows/types/workflow.types";
import { Suspense } from "react";
import { WorkflowsSkeleton } from "@/features/workflows/components/workflows-skeleton";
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

export default async function WorkflowsPage(props: {
  searchParams?: Promise<{ page?: string; limit?: string; search?: string }>;
}) {
  const searchParams = await props.searchParams;
  const page = searchParams?.page || "1";
  const limit = searchParams?.limit || "10";
  const search = searchParams?.search || "";

  return (
    <div className="p-4 md:p-8 max-w-6xl mx-auto w-full overflow-y-auto flex-1 space-y-6">
      <Breadcrumb className="mb-2">
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink render={<Link href="/dashboard" />}>Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbPage>Workflows</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <Suspense key={`${page}-${search}`} fallback={<WorkflowsSkeleton />}>
        <WorkflowTableFetcher page={page} limit={limit} search={search} />
      </Suspense>
    </div>
  );
}

async function WorkflowTableFetcher({
  page,
  limit,
  search,
}: {
  page: string;
  limit: string;
  search: string;
}) {
  let data: WorkflowListResponse | null = null;
  try {
    data = await fetchApi(
      `/workflows?page=${page}&limit=${limit}&search=${encodeURIComponent(
        search
      )}`,
      {
        cache: "no-store",
      }
    );
  } catch (error) {
    console.error("Failed to fetch workflows:", error);
  }

  return <WorkflowsTable data={data} />;
}
