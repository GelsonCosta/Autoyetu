import { AppSidebar } from "@/components/app-sidebar"
import { SidebarProvider, SidebarTrigger } from "@/components/ui/sidebar"
import { getSessionRole } from "@/lib/session"
import { getWorkspaces } from "@/features/workspaces/actions/workspace.actions"
import { cookies } from "next/headers"

export default async function DashboardLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const role = await getSessionRole();
  const workspaces = await getWorkspaces();
  
  const cookieStore = await cookies();
  const activeWorkspaceId = cookieStore.get("x-workspace-id")?.value || (workspaces.length > 0 ? workspaces[0].id : "");

  return (
    <SidebarProvider>
      <AppSidebar userRole={role} workspaces={workspaces} activeWorkspaceId={activeWorkspaceId} />
      <div className="flex flex-1 flex-col overflow-hidden h-svh">
        <header className="flex h-14 shrink-0 items-center gap-2 border-b px-4 md:hidden">
          <SidebarTrigger />
        </header>
        <main className="flex-1 overflow-hidden flex flex-col min-h-0">
          {children}
        </main>
      </div>
    </SidebarProvider>
  )
}
