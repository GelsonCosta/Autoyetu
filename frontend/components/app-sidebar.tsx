"use client"

import * as React from "react"
import Link from "next/link"
import { usePathname } from "next/navigation"
import { LayoutDashboard, Users, Workflow as WorkflowIcon, LogOut, KeyRound, PlayCircle, Blocks, CalendarClock } from "lucide-react"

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
} from "@/components/ui/sidebar"
import { logoutAction } from "@/features/auth/actions/auth.actions"
import Image from "next/image"
import { WorkspaceSwitcher } from "@/features/workspaces/components/workspace-switcher"
import { Workspace } from "@/features/workspaces/types"

interface AppSidebarProps extends React.ComponentProps<typeof Sidebar> {
  userRole: string | null;
  workspaces: Workspace[];
  activeWorkspaceId: string;
}

export function AppSidebar({ userRole, workspaces, activeWorkspaceId, ...props }: AppSidebarProps) {
  const pathname = usePathname();

  const handleLogout = async () => {
    await logoutAction();
    window.location.href = "/login";
  };

  return (
    <Sidebar collapsible="icon" {...props}>
      <SidebarHeader className="flex-col gap-4 border-b px-3 py-4">
        <div className="flex flex-row items-center justify-between group-data-[collapsible=icon]:justify-center">
          <Link href="/dashboard" className="flex items-center transition-opacity hover:opacity-90 group-data-[collapsible=icon]:hidden">
            <Image src="/logo.png" alt="Autoyetu" width={130} height={38} className="h-auto max-h-9 w-auto object-contain" priority />
          </Link>
          <SidebarTrigger className="hidden md:flex shrink-0" />
        </div>
        <WorkspaceSwitcher workspaces={workspaces} activeWorkspaceId={activeWorkspaceId} />
      </SidebarHeader>
      <SidebarContent>
        <SidebarGroup>
          <SidebarGroupLabel>Menu</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              <SidebarMenuItem>
                <SidebarMenuButton render={<Link href="/dashboard" />} isActive={pathname === "/dashboard"} tooltip="Visão Geral">
                  <LayoutDashboard />
                  <span>Visão Geral</span>
                </SidebarMenuButton>
              </SidebarMenuItem>
              <SidebarMenuItem>
                <SidebarMenuButton render={<Link href="/workflows" />} isActive={pathname?.startsWith("/workflows")} tooltip="Workflows">
                  <WorkflowIcon />
                  <span>Workflows</span>
                </SidebarMenuButton>
              </SidebarMenuItem>
              <SidebarMenuItem>
                <SidebarMenuButton render={<Link href="/credentials" />} isActive={pathname?.startsWith("/credentials")} tooltip="Credenciais">
                  <KeyRound />
                  <span>Credenciais</span>
                </SidebarMenuButton>
              </SidebarMenuItem>
              <SidebarMenuItem>
                <SidebarMenuButton render={<Link href="/custom-nodes" />} isActive={pathname?.startsWith("/custom-nodes")} tooltip="Custom Nodes">
                  <Blocks />
                  <span>Custom Nodes</span>
                </SidebarMenuButton>
              </SidebarMenuItem>
              <SidebarMenuItem>
                <SidebarMenuButton render={<Link href="/executions" />} isActive={pathname?.startsWith("/executions")} tooltip="Execuções">
                  <PlayCircle />
                  <span>Execuções</span>
                </SidebarMenuButton>
              </SidebarMenuItem>
              <SidebarMenuItem>
                <SidebarMenuButton render={<Link href="/schedules" />} isActive={pathname?.startsWith("/schedules")} tooltip="Agendamentos">
                  <CalendarClock />
                  <span>Agendamentos</span>
                </SidebarMenuButton>
              </SidebarMenuItem>
              {userRole === "admin" && (
                <SidebarMenuItem>
                  <SidebarMenuButton render={<Link href="/users" />} isActive={pathname?.startsWith("/users")} tooltip="Utilizadores">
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
            <SidebarMenuButton onClick={handleLogout} tooltip="Terminar Sessão" className="text-destructive hover:text-destructive hover:bg-destructive/10">
              <LogOut />
              <span>Terminar Sessão</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>
  )
}
