import { fetchApi } from "@/lib/api";
import { CredentialsTable } from "@/features/credentials/components/credentials-table";
import { CredentialListResponse } from "@/features/credentials/types/credential.types";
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

import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";

export const dynamic = "force-dynamic";

export default async function CredentialsPage({ searchParams }: { searchParams: Promise<{ archived?: string }> }) {
  const params = await searchParams;
  const isArchived = params.archived === "true";

  return (
    <div className="p-4 md:p-8 max-w-6xl mx-auto w-full overflow-y-auto flex-1 space-y-6">
      <Breadcrumb className="mb-2">
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink render={<Link href="/dashboard" />}>Dashboard</BreadcrumbLink>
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
            <Link href="/credentials">
              <TabsTrigger value="active" data-state={!isArchived ? "active" : "inactive"}>
                Ativas
              </TabsTrigger>
            </Link>
            <Link href="/credentials?archived=true">
              <TabsTrigger value="archived" data-state={isArchived ? "active" : "inactive"}>
                Arquivadas
              </TabsTrigger>
            </Link>
          </TabsList>

          <Suspense fallback={<div className="h-64 flex items-center justify-center border rounded-xl animate-pulse bg-muted/20">A carregar credenciais...</div>}>
            <CredentialsFetcher isArchived={isArchived} />
          </Suspense>
        </Tabs>
      </div>
    </div>
  );
}

async function CredentialsFetcher({ isArchived }: { isArchived: boolean }) {
  let data: CredentialListResponse | null = null;
  try {
    const url = isArchived ? "/credentials?archived=true" : "/credentials";
    data = await fetchApi(url, {
      cache: "no-store",
    });
  } catch (error) {
    console.error("Failed to fetch credentials:", error);
  }

  return <CredentialsTable data={data} isArchived={isArchived} />;
}
