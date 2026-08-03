import { fetchApi } from "@/lib/api";
import { WorkflowListResponse } from "@/features/workflows/types/workflow.types";
import { FolderListResponse, Folder } from "@/features/folders/types";
import { Fragment } from "react";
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
import { Link, useSearch } from "@tanstack/react-router";
import { FileExplorer } from "@/features/explorer/components/file-explorer";
import { ChevronRight } from "lucide-react";
import { useQuery } from "@tanstack/react-query";
import { useDocumentTitle } from "@/hooks/use-document-title";

export function WorkflowsView() {
  useDocumentTitle("Workflows");
  const searchParams = (useSearch({ strict: false }) as Record<string, any>) || {};
  const page = searchParams.page || "1";
  const limit = searchParams.limit || "10";
  const search = searchParams.search || "";
  const folderId = searchParams.folderId || null;

  const { data: breadcrumbsData } = useQuery<Folder[]>({
    queryKey: ["folders-breadcrumbs", folderId],
    queryFn: async () => {
      if (!folderId) return [];
      try {
        const res: FolderListResponse = await fetchApi(`/folders?parent_id=${folderId}`);
        return res?.ancestors || [];
      } catch (e) {
        return [];
      }
    },
    enabled: !!folderId,
  });

  const { data: workflowsData, isLoading: isLoadingWorkflows } = useQuery<WorkflowListResponse | null>({
    queryKey: ["workflows", page, limit, search, folderId],
    queryFn: () =>
      fetchApi(
        `/workflows?page=${page}&limit=${limit}&search=${encodeURIComponent(search)}${folderId ? `&folder_id=${folderId}` : ""}`
      ),
  });

  const { data: foldersData, isLoading: isLoadingFolders } = useQuery<FolderListResponse | null>({
    queryKey: ["folders", folderId],
    queryFn: () => fetchApi(folderId ? `/folders?parent_id=${folderId}` : `/folders`),
  });

  const ancestors = breadcrumbsData || [];
  let folders = foldersData?.folders || [];
  if (search) {
    const s = search.toLowerCase();
    folders = folders.filter((f) => f.name.toLowerCase().includes(s));
  }

  const isLoading = isLoadingWorkflows || isLoadingFolders;

  return (
    <div className="p-4 md:p-8 max-w-6xl mx-auto w-full flex flex-col flex-1 h-full min-h-0 space-y-6">
      <Breadcrumb className="mb-2">
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink render={<Link to="/dashboard" />}>Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />

          {ancestors.length === 0 && !folderId ? (
            <BreadcrumbItem>
              <BreadcrumbPage>Workflows</BreadcrumbPage>
            </BreadcrumbItem>
          ) : (
            <BreadcrumbItem>
              <BreadcrumbLink render={<Link to="/workflows" />}>Workflows</BreadcrumbLink>
            </BreadcrumbItem>
          )}

          {ancestors.map((ancestor, index) => {
            const isLast = index === ancestors.length - 1;

            if (ancestors.length > 3 && index > 0 && index < ancestors.length - 2) {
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
              return null;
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
                    <BreadcrumbLink render={<Link to="/workflows" search={{ folderId: ancestor.id }} />}>
                      {ancestor.name}
                    </BreadcrumbLink>
                  )}
                </BreadcrumbItem>
              </Fragment>
            );
          })}
        </BreadcrumbList>
      </Breadcrumb>

      {isLoading ? (
        <WorkflowsSkeleton />
      ) : (
        <FileExplorer
          folders={folders}
          workflows={workflowsData?.workflows || []}
          currentFolderId={folderId}
          page={workflowsData?.page}
          totalPages={workflowsData?.totalPages}
          total={workflowsData?.total}
          folderPaths={workflowsData?.folder_paths}
        />
      )}
    </div>
  );
}
