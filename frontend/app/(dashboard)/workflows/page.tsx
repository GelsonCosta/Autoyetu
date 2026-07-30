import { fetchApi } from "@/lib/api";
import { WorkflowListResponse } from "@/features/workflows/types/workflow.types";
import { FolderListResponse, Folder } from "@/features/folders/types";
import { Suspense, Fragment } from "react";
import { WorkflowsSkeleton } from "@/features/workflows/components/workflows-skeleton";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
  BreadcrumbEllipsis,
} from "@/components/ui/breadcrumb";
import Link from "next/link";
import { FileExplorer } from "@/features/explorer/components/file-explorer";
import { ChevronRight } from "lucide-react";

export const dynamic = "force-dynamic";

export default async function WorkflowsPage(props: {
  searchParams?: Promise<{ page?: string; limit?: string; search?: string; folderId?: string }>;
}) {
  const searchParams = await props.searchParams;
  const page = searchParams?.page || "1";
  const limit = searchParams?.limit || "10";
  const search = searchParams?.search || "";
  const folderId = searchParams?.folderId || null;

  return (
    <div className="p-4 md:p-8 max-w-6xl mx-auto w-full flex flex-col flex-1 h-full min-h-0 space-y-6">
      <Suspense key={`${folderId}`} fallback={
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
      }>
        <BreadcrumbFetcher folderId={folderId} />
      </Suspense>

      <Suspense key={`${page}-${search}-${folderId}`} fallback={<WorkflowsSkeleton />}>
        <ExplorerFetcher page={page} limit={limit} search={search} folderId={folderId} />
      </Suspense>
    </div>
  );
}

async function BreadcrumbFetcher({ folderId }: { folderId: string | null }) {
  let ancestors: Folder[] = [];
  
  if (folderId) {
    try {
      const res: FolderListResponse = await fetchApi(`/folders?parent_id=${folderId}`, { cache: "no-store" });
      if (res && res.ancestors) {
        ancestors = res.ancestors;
      }
    } catch (e) {
      console.error(e);
    }
  }

  return (
    <Breadcrumb className="mb-2">
      <BreadcrumbList>
        <BreadcrumbItem>
          <BreadcrumbLink render={<Link href="/dashboard" />}>Dashboard</BreadcrumbLink>
        </BreadcrumbItem>
        <BreadcrumbSeparator />
        
        {ancestors.length === 0 && !folderId ? (
          <BreadcrumbItem>
            <BreadcrumbPage>Workflows</BreadcrumbPage>
          </BreadcrumbItem>
        ) : (
          <BreadcrumbItem>
            <BreadcrumbLink render={<Link href="/workflows" />}>Workflows</BreadcrumbLink>
          </BreadcrumbItem>
        )}

        {ancestors.map((ancestor, index) => {
          const isLast = index === ancestors.length - 1;
          const isFirst = index === 0;
          
          // Se tivermos mais de 3 níveis, colapsamos o meio
          if (ancestors.length > 3) {
            if (index > 0 && index < ancestors.length - 2) {
              // Apenas renderizamos o ellipsis no primeiro item colapsado
              if (index === 1) {
                return (
                  <Fragment key="ellipsis">
                    <BreadcrumbSeparator>
                      <ChevronRight className="w-3.5 h-3.5" />
                    </BreadcrumbSeparator>
                    <BreadcrumbItem>
                      <BreadcrumbEllipsis />
                    </BreadcrumbItem>
                  </Fragment>
                );
              }
              return null; // Omitir os restantes
            }
          }

          return (
            <Fragment key={ancestor.id}>
              <BreadcrumbSeparator>
                <ChevronRight className="w-3.5 h-3.5" />
              </BreadcrumbSeparator>
              <BreadcrumbItem>
                {isLast ? (
                  <BreadcrumbPage>{ancestor.name}</BreadcrumbPage>
                ) : (
                  <BreadcrumbLink render={<Link href={`/workflows?folderId=${ancestor.id}`} />}>
                    {ancestor.name}
                  </BreadcrumbLink>
                )}
              </BreadcrumbItem>
            </Fragment>
          );
        })}
      </BreadcrumbList>
    </Breadcrumb>
  );
}

async function ExplorerFetcher({
  page,
  limit,
  search,
  folderId
}: {
  page: string;
  limit: string;
  search: string;
  folderId: string | null;
}) {
  
  const [workflowsRes, foldersRes] = await Promise.allSettled([
    fetchApi(
      `/workflows?page=${page}&limit=${limit}&search=${encodeURIComponent(search)}${folderId ? `&folder_id=${folderId}` : ""}`,
      { cache: "no-store" }
    ),
    fetchApi(
      folderId ? `/folders?parent_id=${folderId}` : `/folders`,
      { cache: "no-store" }
    )
  ]);

  const workflowsData: WorkflowListResponse | null = workflowsRes.status === "fulfilled" ? workflowsRes.value : null;
  const foldersData: FolderListResponse | null = foldersRes.status === "fulfilled" ? foldersRes.value : null;

  let folders = foldersData?.folders || [];
  if (search) {
    const s = search.toLowerCase();
    folders = folders.filter((f) => f.name.toLowerCase().includes(s));
  }

  return (
    <FileExplorer 
      folders={folders} 
      workflows={workflowsData?.workflows || []} 
      currentFolderId={folderId}
      page={workflowsData?.page}
      totalPages={workflowsData?.totalPages}
      total={workflowsData?.total}
      folderPaths={workflowsData?.folder_paths}
    />
  );
}
