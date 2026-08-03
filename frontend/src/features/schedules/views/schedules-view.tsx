import { fetchApi } from "@/lib/api";
import { SchedulesTable } from "@/features/schedules/components/schedules-table";
import { ScheduleListResponse } from "@/features/schedules/types/schedule.types";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import { Link, useSearch } from "@tanstack/react-router";
import { CalendarClock } from "lucide-react";
import { useQuery } from "@tanstack/react-query";
import { useDocumentTitle } from "@/hooks/use-document-title";

export function SchedulesView() {
  useDocumentTitle("Agendamentos");
  const searchParams = (useSearch({ strict: false }) as Record<string, any>) || {};
  const page = searchParams.page || "1";
  const limit = searchParams.limit || "10";

  const { data, isLoading } = useQuery<ScheduleListResponse | null>({
    queryKey: ["schedules", page, limit],
    queryFn: () => fetchApi(`/schedules?page=${page}&limit=${limit}`),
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
            <BreadcrumbPage>Agendamentos</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <div className="flex flex-col gap-2">
        <h1 className="text-2xl font-bold flex items-center gap-2">
          <CalendarClock className="w-6 h-6 text-primary" />
          Agendamentos
        </h1>
        <p className="text-muted-foreground">
          Gira todas as automações e workflows com execuções agendadas de forma centralizada.
        </p>
      </div>

      {isLoading ? (
        <div className="h-[400px] bg-muted/20 animate-pulse rounded-xl border border-border"></div>
      ) : (
        <SchedulesTable data={data || null} />
      )}
    </div>
  );
}
