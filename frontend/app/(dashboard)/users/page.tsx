import { fetchApi } from "@/lib/api";
import { UsersTable } from "@/features/users/components/users-table";
import { UserListResponse } from "@/features/users/types/user.types";
import { Suspense } from "react";
import { UsersSkeleton } from "@/features/users/components/users-skeleton";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import Link from "next/link";
import { getSessionRole } from "@/lib/session";
import { redirect } from "next/navigation";

export const dynamic = "force-dynamic";

export default async function UsersPage(props: {
  searchParams?: Promise<{ page?: string; limit?: string; search?: string }>;
}) {
  const role = await getSessionRole();
  if (role !== "admin") {
    redirect("/dashboard");
  }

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
            <BreadcrumbPage>Utilizadores</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <Suspense key={`${page}-${search}`} fallback={<UsersSkeleton />}>
        <UserTableFetcher page={page} limit={limit} search={search} />
      </Suspense>
    </div>
  );
}

async function UserTableFetcher({ page, limit, search }: { page: string; limit: string; search: string }) {
  let data: UserListResponse | null = null;
  try {
    data = await fetchApi(`/admin/users?page=${page}&limit=${limit}&search=${encodeURIComponent(search)}`, {
      cache: "no-store"
    });
  } catch (error) {
    console.error("Failed to fetch users:", error);
  }

  return <UsersTable data={data} />;
}
