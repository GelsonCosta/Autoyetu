import { fetchApi } from "@/lib/api";
import { UsersTable } from "@/features/users/components/users-table";
import { UserListResponse } from "@/features/users/types/user.types";
import { UsersSkeleton } from "@/features/users/components/users-skeleton";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import { Link, useNavigate, useSearch, getRouteApi } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { useEffect } from "react";
import { useDocumentTitle } from "@/hooks/use-document-title";

const routeApi = getRouteApi('/_dashboard');

export function UsersView() {
  useDocumentTitle("Gestão de Utilizadores");
  const { user } = routeApi.useRouteContext();
  const role = user?.role || "user";
  const navigate = useNavigate();

  useEffect(() => {
    if (role && role !== "admin") {
      navigate({ to: "/dashboard" });
    }
  }, [role, navigate]);

  const searchParams = (useSearch({ strict: false }) as Record<string, any>) || {};
  const page = searchParams.page || "1";
  const limit = searchParams.limit || "10";
  const search = searchParams.search || "";

  const { data, isLoading } = useQuery<UserListResponse | null>({
    queryKey: ["admin-users", page, limit, search],
    queryFn: () => fetchApi(`/admin/users?page=${page}&limit=${limit}&search=${encodeURIComponent(search)}`),
    enabled: role === "admin",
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
            <BreadcrumbPage>Utilizadores</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      {isLoading ? <UsersSkeleton /> : <UsersTable data={data || null} />}
    </div>
  );
}
