import * as React from "react";
import { Link, useLocation } from "@tanstack/react-router";
import { LayoutDashboard, Users, Workflow as WorkflowIcon, KeyRound, PlayCircle, Blocks, CalendarClock } from "lucide-react";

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
import { appPath } from "@/lib/app-path";
import { ProfileMenu } from "@/features/auth/components/profile-menu";
import type { AuthUser } from "@/lib/session";
import { WorkspaceSwitcher } from "@/features/workspaces/components/workspace-switcher";
import { Workspace } from "@/features/workspaces/types";

interface AppSidebarProps extends React.ComponentProps<typeof Sidebar> {
  user: AuthUser;
  userRole: string | null;
  workspaces: Workspace[];
  activeWorkspaceId: string;
}

export function AppSidebar({ user, userRole, workspaces, activeWorkspaceId, ...props }: AppSidebarProps) {
  const location = useLocation();
  const pathname = location.pathname;

  return (
    <Sidebar collapsible="icon" {...props}>
      <SidebarHeader className="flex-col gap-4 border-b px-3 py-4">
        <div className="flex flex-row items-center justify-between group-data-[collapsible=icon]:justify-center">
          <Link to="/dashboard" className="flex items-center transition-opacity hover:opacity-90 group-data-[collapsible=icon]:hidden">
          <img src={appPath("/logo.png")} alt="Autoyetu" className="size-9 shrink-0" />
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
          {/* O botão de terminar sessão saiu daqui: passou a ser o menu de perfil, que mostra com
              que conta se está a trabalhar e leva ao perfil. O do tema foi atrás dele — é uma
              preferência da conta, e ficava a ocupar uma linha da barra o tempo todo para uma
              coisa que se muda uma vez. */}
          <ProfileMenu user={user} />
        </SidebarMenu>
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>
  );
}
