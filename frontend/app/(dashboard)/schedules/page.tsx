import { fetchApi } from "@/lib/api";
import { SchedulesTable } from "@/features/schedules/components/schedules-table";
import { ScheduleListResponse } from "@/features/schedules/types/schedule.types";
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
import { CalendarClock } from "lucide-react";

export const dynamic = "force-dynamic";

export default async function SchedulesPage(props: {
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

      <Suspense key={`${page}-${limit}`} fallback={<div className="h-[400px] bg-muted/20 animate-pulse rounded-xl border border-border"></div>}>
        <SchedulesTableFetcher page={page} limit={limit} />
      </Suspense>
    </div>
  );
}

async function SchedulesTableFetcher({
  page,
  limit,
}: {
  page: string;
  limit: string;
}) {
  let data: ScheduleListResponse | null = null;
  try {
    data = await fetchApi(
      `/schedules?page=${page}&limit=${limit}`,
      {
        cache: "no-store",
      }
    );
  } catch (error) {
    console.error("Failed to fetch schedules:", error);
  }

  return <SchedulesTable data={data} />;
}
