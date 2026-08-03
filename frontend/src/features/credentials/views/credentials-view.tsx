import { fetchApi } from "@/lib/api";
import { CredentialsTable } from "@/features/credentials/components/credentials-table";
import { CredentialListResponse } from "@/features/credentials/types/credential.types";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import { Link, useSearch } from "@tanstack/react-router";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { useQuery } from "@tanstack/react-query";
import { useDocumentTitle } from "@/hooks/use-document-title";

export function CredentialsView() {
  useDocumentTitle("Credenciais");
  const searchParams = (useSearch({ strict: false }) as Record<string, any>) || {};
  const isArchived = searchParams.archived === "true";

  const { data, isLoading } = useQuery<CredentialListResponse | null>({
    queryKey: ["credentials", isArchived],
    queryFn: () => fetchApi(isArchived ? "/credentials?archived=true" : "/credentials"),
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
            <BreadcrumbPage>Credenciais</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <div className="flex flex-col space-y-4">
        <div className="flex justify-between items-center gap-4">
          <div>
            <h2 className="text-xl font-bold tracking-tight">As Minhas Credenciais</h2>
            <p className="text-sm text-muted-foreground">
              Gerencie chaves de API e segredos encriptados com segurança via AES-256-GCM.
            </p>
          </div>
        </div>

        <Tabs value={isArchived ? "archived" : "active"} className="w-full">
          <TabsList className="mb-4">
            <Link to="/credentials">
              <TabsTrigger value="active" data-state={!isArchived ? "active" : "inactive"}>
                Ativas
              </TabsTrigger>
            </Link>
            <Link to="/credentials" search={{ archived: "true" }}>
              <TabsTrigger value="archived" data-state={isArchived ? "active" : "inactive"}>
                Arquivadas
              </TabsTrigger>
            </Link>
          </TabsList>

          {isLoading ? (
            <div className="h-64 flex items-center justify-center border rounded-xl animate-pulse bg-muted/20">
              A carregar credenciais...
            </div>
          ) : (
            <CredentialsTable data={data || null} isArchived={isArchived} />
          )}
        </Tabs>
      </div>
    </div>
  );
}
