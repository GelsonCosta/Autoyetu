import * as React from "react";
import { Link, useLocation } from "@tanstack/react-router";
import { LayoutDashboard, Users, Workflow as WorkflowIcon, LogOut, KeyRound, PlayCircle, Blocks, CalendarClock, Sun, Moon } from "lucide-react";
import { useAppTheme } from "@/lib/theme-store";

import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarRail,
  SidebarTrigger,
} from "@/components/ui/sidebar";
import { logoutAction } from "@/features/auth/actions/auth.actions";
import { WorkspaceSwitcher } from "@/features/workspaces/components/workspace-switcher";
import { Workspace } from "@/features/workspaces/types";
import { appPath } from "@/lib/app-path";

interface AppSidebarProps extends React.ComponentProps<typeof Sidebar> {
  userRole: string | null;
  workspaces: Workspace[];
  activeWorkspaceId: string;
}

export function AppSidebar({ userRole, workspaces, activeWorkspaceId, ...props }: AppSidebarProps) {
  const location = useLocation();
  const pathname = location.pathname;
  const { isDark, toggleTheme } = useAppTheme();

  const handleLogout = async () => {
    await logoutAction();
    window.location.href = appPath("/login");
  };

  return (
    <Sidebar collapsible="icon" {...props}>
      <SidebarHeader className="flex-col gap-4 border-b px-3 py-4">
        <div className="flex flex-row items-center justify-between group-data-[collapsible=icon]:justify-center">
          <Link to="/dashboard" className="flex items-center transition-opacity hover:opacity-90 group-data-[collapsible=icon]:hidden">
          <img src={appPath("/logo.png")} alt="Autoyetu" className="h-auto max-h-9 w-auto object-contain" />
          </Link>
          <SidebarTrigger className="hidden md:flex shrink-0" />
        </div>
        {/* Available to every role: workflows, credentials and executions are all scoped to the
            active workspace, so an admin also needs to switch between them. */}
        <WorkspaceSwitcher workspaces={workspaces} activeWorkspaceId={activeWorkspaceId} />
      </SidebarHeader>
      <SidebarContent>
        <SidebarGroup>
          <SidebarGroupLabel>Menu</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              <SidebarMenuItem>
                <SidebarMenuButton render={<Link to="/dashboard" />} isActive={pathname === "/dashboard"} tooltip="Visão Geral">
                  <LayoutDashboard />
                  <span>Visão Geral</span>
                </SidebarMenuButton>
              </SidebarMenuItem>
              <SidebarMenuItem>
                <SidebarMenuButton render={<Link to="/workflows" />} isActive={pathname?.startsWith("/workflows")} tooltip="Workflows">
                  <WorkflowIcon />
                  <span>Workflows</span>
                </SidebarMenuButton>
              </SidebarMenuItem>
              <SidebarMenuItem>
                <SidebarMenuButton render={<Link to="/credentials" />} isActive={pathname?.startsWith("/credentials")} tooltip="Credenciais">
                  <KeyRound />
                  <span>Credenciais</span>
                </SidebarMenuButton>
              </SidebarMenuItem>
              <SidebarMenuItem>
                <SidebarMenuButton render={<Link to="/custom-nodes" />} isActive={pathname?.startsWith("/custom-nodes")} tooltip={userRole === "admin" ? "Nós Nativos" : "Custom Nodes"}>
                  <Blocks />
                  <span>{userRole === "admin" ? "Nós Nativos" : "Custom Nodes"}</span>
                </SidebarMenuButton>
              </SidebarMenuItem>
              <SidebarMenuItem>
                <SidebarMenuButton render={<Link to="/executions" />} isActive={pathname?.startsWith("/executions")} tooltip="Execuções">
                  <PlayCircle />
                  <span>Execuções</span>
                </SidebarMenuButton>
              </SidebarMenuItem>
              <SidebarMenuItem>
                <SidebarMenuButton render={<Link to="/schedules" />} isActive={pathname?.startsWith("/schedules")} tooltip="Agendamentos">
                  <CalendarClock />
                  <span>Agendamentos</span>
                </SidebarMenuButton>
              </SidebarMenuItem>
              {userRole === "admin" && (
                <SidebarMenuItem>
                  <SidebarMenuButton render={<Link to="/users" />} isActive={pathname?.startsWith("/users")} tooltip="Utilizadores">
                    <Users />
                    <span>Utilizadores</span>
                  </SidebarMenuButton>
                </SidebarMenuItem>
              )}
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
      </SidebarContent>
      <SidebarFooter className="border-t p-3">
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton onClick={toggleTheme} tooltip={isDark ? "Tema Claro (Night Owl)" : "Tema Escuro (Syntactic Dark)"}>
              {isDark ? <Sun className="text-amber-400" /> : <Moon className="text-primary" />}
              <span>{isDark ? "Tema Claro" : "Tema Escuro"}</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
          <SidebarMenuItem>
            <SidebarMenuButton onClick={handleLogout} tooltip="Terminar Sessão" className="text-destructive hover:text-destructive hover:bg-destructive/10">
              <LogOut />
              <span>Terminar Sessão</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>
  );
}
