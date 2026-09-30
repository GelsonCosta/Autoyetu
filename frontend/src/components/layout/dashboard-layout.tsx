import React from "react";
import { AppSidebar } from "@/components/app-sidebar";
import { SidebarProvider, SidebarTrigger } from "@/components/ui/sidebar";
import { getRouteApi } from "@tanstack/react-router";
import { getWorkspaces } from "@/features/workspaces/actions/workspace.actions";
import Cookies from "js-cookie";
import { useQuery } from "@tanstack/react-query";

const routeApi = getRouteApi('/_dashboard');

export function DashboardLayout({ children }: { children: React.ReactNode }) {
  const { user } = routeApi.useRouteContext();
  const role = user?.role || "user";

  const { data: workspaces = [] } = useQuery({
    queryKey: ["workspaces"],
    queryFn: () => getWorkspaces(),
  });

  const activeWorkspaceId = Cookies.get("x-workspace-id") || (workspaces.length > 0 ? workspaces[0].id : "");

  return (
    <SidebarProvider>
      <AppSidebar
        user={user}
        userRole={role}
        workspaces={workspaces}
        activeWorkspaceId={activeWorkspaceId}
      />
      <div className="flex flex-1 flex-col overflow-hidden h-svh">
        <header className="flex h-14 shrink-0 items-center gap-2 border-b px-4 md:hidden">
          <SidebarTrigger />
        </header>
        <main className="flex-1 overflow-hidden flex flex-col min-h-0">
          {children}
        </main>
      </div>
    </SidebarProvider>
  );
}
