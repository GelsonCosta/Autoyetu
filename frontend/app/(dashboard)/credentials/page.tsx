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

export const dynamic = "force-dynamic";

export default async function CredentialsPage() {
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

      <Suspense fallback={<div className="h-64 flex items-center justify-center border rounded-xl animate-pulse bg-muted/20">A carregar credenciais...</div>}>
        <CredentialsFetcher />
      </Suspense>
    </div>
  );
}

async function CredentialsFetcher() {
  let data: CredentialListResponse | null = null;
  try {
    data = await fetchApi("/credentials", {
      cache: "no-store",
    });
  } catch (error) {
    console.error("Failed to fetch credentials:", error);
  }

  return <CredentialsTable data={data} />;
}
