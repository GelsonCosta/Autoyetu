# Merged Frontend TS/TSX Files

Total files: 204

---

## `frontend/next.config.ts`

```typescript
import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  async rewrites() {
    return [
      {
        source: "/api/:path*",
        destination: "http://localhost:8080/api/:path*",
      },
    ];
  },
};

export default nextConfig;
```

---

## `frontend/proxy.ts`

```typescript
import { NextResponse } from 'next/server';
import type { NextRequest } from 'next/server';

export default function proxy(request: NextRequest) {
  const token = request.cookies.get('token')?.value;
  const { pathname } = request.nextUrl;

  const isAuthPage = pathname === '/login' || pathname === '/register';
  const isProtectedPage = pathname.startsWith('/users') || pathname.startsWith('/dashboard') || pathname === '/';

  // If trying to access protected routes without a token, redirect to login
  if (isProtectedPage && !token) {
    return NextResponse.redirect(new URL('/login', request.url));
  }

  // If trying to access auth pages with a token, redirect to dashboard
  if (isAuthPage && token) {
    return NextResponse.redirect(new URL('/dashboard', request.url));
  }
  
  // If at root and authenticated, redirect to dashboard
  if (pathname === '/' && token) {
     return NextResponse.redirect(new URL('/dashboard', request.url));
  }

  return NextResponse.next();
}

export const config = {
  matcher: ['/((?!api|_next/static|_next/image|favicon.ico|logos).*)'],
};
```

---

## `frontend/src/components/app-sidebar.tsx`

```tsx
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
    window.location.href = "/app/login";
  };

  return (
    <Sidebar collapsible="icon" {...props}>
      <SidebarHeader className="flex-col gap-4 border-b px-3 py-4">
        <div className="flex flex-row items-center justify-between group-data-[collapsible=icon]:justify-center">
          <Link to="/dashboard" className="flex items-center transition-opacity hover:opacity-90 group-data-[collapsible=icon]:hidden">
            <img src="/logo.png" alt="Autoyetu" className="h-auto max-h-9 w-auto object-contain" />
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
                <SidebarMenuButton render={<Link to="/custom-nodes" />} isActive={pathname?.startsWith("/custom-nodes")} tooltip="Custom Nodes">
                  <Blocks />
                  <span>Custom Nodes</span>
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
```

---

## `frontend/src/components/base-handle.tsx`

```tsx
import type { ComponentProps } from "react";
import { Handle, type HandleProps } from "@xyflow/react";

import { cn } from "@/lib/utils";

export type BaseHandleProps = HandleProps;

export function BaseHandle({
  className,
  children,
  ...props
}: ComponentProps<typeof Handle>) {
  return (
    <Handle
      {...props}
      className={cn(
        "dark:border-secondary dark:bg-secondary h-[11px] w-[11px] rounded-full border border-slate-300 bg-slate-100 transition",
        className,
      )}
    >
      {children}
    </Handle>
  );
}
```

---

## `frontend/src/components/base-node.tsx`

```tsx
import { cn } from "@/lib/utils";
import { forwardRef, type HTMLAttributes } from "react";
import { NodeStatus } from "./node-status-indicator";
import { CheckCircle2Icon, Loader2Icon, XCircleIcon } from "lucide-react";

interface BaseNodeProps extends HTMLAttributes<HTMLDivElement> {
  status?: NodeStatus;
  hasWarning?: boolean;
}

export const BaseNode = forwardRef<HTMLDivElement, BaseNodeProps>(
  ({ className, status, hasWarning, children, ...props }, ref) => (
    <div
      ref={ref}
      className={cn(
        "relative rounded-sm border bg-card text-card-foreground hover:bg-accent",
        hasWarning ? "border-yellow-500 border-2" : "border-muted-foreground",
        className,
      )}
      tabIndex={0}
      {...props}
    >
      {children}
      {status === "error" && (
        <XCircleIcon className="absolute right-0.5 bottom-0.5 size-2 text-red-700 stroke-3" />
      )}
      {status === "success" && (
        <CheckCircle2Icon className="absolute right-0.5 bottom-0.5 size-2 text-green-700 stroke-3" />
      )}
      {status === "loading" && (
        <Loader2Icon className="absolute -right-0.5 -bottom-0.5 size-2 text-blue-700 stroke-3 animate-spin" />
      )}
    </div>
  ),
);
BaseNode.displayName = "BaseNode";

/**
 * A container for a consistent header layout intended to be used inside the
 * `<BaseNode />` component.
 */
export const BaseNodeHeader = forwardRef<
  HTMLElement,
  HTMLAttributes<HTMLElement>
>(({ className, ...props }, ref) => (
  <header
    ref={ref}
    {...props}
    className={cn(
      "mx-0 my-0 -mb-1 flex flex-row items-center justify-between gap-2 px-3 py-2",
      className,
    )}
  />
));
BaseNodeHeader.displayName = "BaseNodeHeader";

/**
 * The title text for the node.
 */
export const BaseNodeHeaderTitle = forwardRef<
  HTMLHeadingElement,
  HTMLAttributes<HTMLHeadingElement>
>(({ className, ...props }, ref) => (
  <h3
    ref={ref}
    data-slot="base-node-title"
    className={cn("user-select-none flex-1 font-semibold", className)}
    {...props}
  />
));
BaseNodeHeaderTitle.displayName = "BaseNodeHeaderTitle";

export const BaseNodeContent = forwardRef<
  HTMLDivElement,
  HTMLAttributes<HTMLDivElement>
>(({ className, ...props }, ref) => (
  <div
    ref={ref}
    data-slot="base-node-content"
    className={cn("flex flex-col gap-y-2 p-3", className)}
    {...props}
  />
));
BaseNodeContent.displayName = "BaseNodeContent";

export const BaseNodeFooter = forwardRef<
  HTMLDivElement,
  HTMLAttributes<HTMLDivElement>
>(({ className, ...props }, ref) => (
  <div
    ref={ref}
    data-slot="base-node-footer"
    className={cn(
      "flex flex-col items-center gap-y-2 border-t px-3 pb-3 pt-2",
      className,
    )}
    {...props}
  />
));
BaseNodeFooter.displayName = "BaseNodeFooter";
```

---

## `frontend/src/components/entity-components.tsx`

```tsx
import { AlertTriangleIcon, Loader2Icon, MoreVerticalIcon, PackageOpenIcon, PlusIcon, SearchIcon, TrashIcon } from "lucide-react";
import { Button } from "./ui/button";
import Link from "next/link";
import { Input } from "./ui/input";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "./ui/empty";
import { cn } from "@/lib/utils";
import {
  Card,
  CardContent,
  CardDescription,
  CardTitle,
} from "./ui/card";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "./ui/dropdown-menu";

type EntityHeaderProps = {
  title: string;
  description?: string;
  newButtonLabel?: string;
  disabled?: boolean;
  isCreating?: boolean;
} & (
  | { onNew: () => void; newButtonHref?: never }
  | { newButtonHref: string; onNew?: never }
  | { onNew?: never; newButtonHref?: never }
);

export const EntityHeader = ({
  title,
  description,
  onNew,
  newButtonHref,
  newButtonLabel,
  disabled,
  isCreating,
}: EntityHeaderProps) => {
  return (
    <div className="flex flex-row items-center justify-between gap-x-4">
      <div className="flex flex-col">
        <h1 className="text-lg md:text-xl font-semibold">{title}</h1>
        {description && (
          <p className="text-xs md:text-sm text-muted-foreground">
            {description}
          </p>
        )}
      </div>
      {onNew && !newButtonHref && (
        <Button 
          disabled={isCreating || disabled} 
          size="sm" 
          onClick={onNew}
        >
          <PlusIcon className="size-4" />
          {newButtonLabel}
        </Button>
      )}
      {newButtonHref && !onNew && (
        <Button 
          size="sm" 
          render={<Link href={newButtonHref} prefetch />}
        >
          <PlusIcon className="size-4" />
          {newButtonLabel}
        </Button>
      )}
    </div>
  );
};

type EntityContainerProps = {
  children: React.ReactNode;
  header?: React.ReactNode;
  search?: React.ReactNode;
  pagination?: React.ReactNode;
};

export const EntityContainer = ({
  children,
  header,
  search,
  pagination,
}: EntityContainerProps) => {
  return (
    <div className="p-4 md:px-10 md:py-6 h-full">
      <div className="mx-auto max-w-screen-xl w-full flex flex-col gap-y-8 h-full">
        {header}
        <div className="flex flex-col gap-y-4 h-full">
          {search}
          {children}
        </div>
        {pagination}
      </div>
    </div>
  )
};

interface EntitySearchProps {
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
};

export const EntitySearch = ({
  value,
  onChange,
  placeholder = "Search",
}: EntitySearchProps) => {
  return (
    <div className="relative ml-auto">
      <SearchIcon className="size-3.5 absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" />
      <Input 
        className="max-w-[200px] bg-background shadow-none border-border pl-8"
        placeholder={placeholder}
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
    </div>
  );
};

interface EntityPaginationProps {
  page: number;
  totalPages: number;
  onPageChange: (page: number) => void;
  disabled?: boolean;
};

export const EntityPagination = ({
  page,
  totalPages,
  onPageChange,
  disabled,
}: EntityPaginationProps) => {
  return (
    <div className="flex items-center justify-between gap-x-2 w-full">
      <div className="flex-1 text-sm text-muted-foreground">
        Page {page} of {totalPages || 1}
      </div>
      <div className="flex items-center justify-end space-x-2 py-4">
        <Button
          disabled={page === 1 || disabled}
          variant="outline"
          size="sm"
          onClick={() => onPageChange(Math.max(1, page - 1))}
        >
          Previous
        </Button>
        <Button
          disabled={page === totalPages || totalPages === 0 || disabled}
          variant="outline"
          size="sm"
          onClick={() => onPageChange(Math.min(totalPages, page + 1))}
        >
          Next
        </Button>
      </div>
    </div>
  )
};

interface StateViewProps {
  message?: string;
};

export const LoadingView = ({
  message,
}: StateViewProps) => {
  return (
    <div className="flex justify-center items-center h-full flex-1 flex-col gap-y-4">
      <Loader2Icon className="size-6 animate-spin text-primary" />
      {!!message && (
        <p className="text-sm text-muted-foreground">
          {message}
        </p>
      )}
    </div>
  );
};


export const ErrorView = ({
  message,
}: StateViewProps) => {
  return (
    <div className="flex justify-center items-center h-full flex-1 flex-col gap-y-4">
      <AlertTriangleIcon className="size-6 text-primary" />
      {!!message && (
        <p className="text-sm text-muted-foreground">
          {message}
        </p>
      )}
    </div>
  );
};

interface EmptyViewProps extends StateViewProps {
  onNew?: () => void;
};

export const EmptyView = ({
  message,
  onNew
}: EmptyViewProps) => {
  return (
    <Empty className="border border-dashed bg-white">
      <EmptyHeader>
        <EmptyMedia variant="icon">
          <PackageOpenIcon />
        </EmptyMedia>
      </EmptyHeader>
      <EmptyTitle>
        No items
      </EmptyTitle>
      {!!message && (
        <EmptyDescription>
          {message}
        </EmptyDescription>
      )}
      {!!onNew && (
        <EmptyContent>
          <Button onClick={onNew}>
            Add item
          </Button>
        </EmptyContent>
      )}
    </Empty>
  );
};

interface EntityListProps<T> {
  items: T[];
  renderItem: (item: T, index: number) => React.ReactNode;
  getKey?: (item: T, index: number) => string | number;
  emptyView?: React.ReactNode;
  className?: string;
};

export function EntityList<T>({
  items,
  renderItem,
  getKey,
  emptyView,
  className,
}: EntityListProps<T>) {
  if (items.length === 0 && emptyView) {
    return (
      <div className="flex-1 flex justify-center items-center">
        <div className="max-w-sm mx-auto">{emptyView}</div>
      </div>
    );
  }

  return (
    <div className={cn(
      "flex flex-col gap-y-4",
      className,
    )}>
      {items.map((item, index) => (
        <div key={getKey ? getKey(item, index) : index}>
          {renderItem(item, index)}
        </div>
      ))}
    </div>
  );
};

interface EntityItemProps {
  href: string;
  title: string;
  subtitle?: React.ReactNode;
  image?: React.ReactNode;
  actions?: React.ReactNode;
  onRemove?: () => void | Promise<void>;
  isRemoving?: boolean;
  className?: string;
};

export const EntityItem = ({
  href,
  title,
  subtitle,
  image,
  actions,
  onRemove,
  isRemoving,
  className,
}: EntityItemProps) => {
  const handleRemove = async (e: React.MouseEvent) => {
    e.preventDefault();
    e.stopPropagation();

    if (isRemoving) {
      return;
    }

    if (onRemove) {
      await onRemove();
    }
  }

  return (
    <Link href={href} prefetch>
      <Card
        className={cn(
          "p-4 shadow-none hover:shadow cursor-pointer",
          isRemoving && "opacity-50 cursor-not-allowed",
          className,
        )}
      >
        <CardContent className="flex flex-row items-center justify-between p-0">
          <div className="flex items-center gap-3">
            {image}
            <div>
              <CardTitle className="text-base font-medium">
                {title}
              </CardTitle>
              {!!subtitle && (
                <CardDescription className="text-xs">
                  {subtitle}
                </CardDescription>
              )}
            </div>
          </div>
          {(actions || onRemove) && (
            <div className="flex gap-x-4 items-center">
              {actions}
              {onRemove && (
                <DropdownMenu>
                  <DropdownMenuTrigger
                    render={
                      <Button
                        size="icon"
                        variant="ghost"
                        onClick={(e) => e.stopPropagation()} 
                      >
                        <MoreVerticalIcon className="size-4" />
                      </Button>
                    }
                  />
                  <DropdownMenuContent
                    align="end"
                    onClick={(e) => e.stopPropagation()}
                  >
                    <DropdownMenuItem onClick={handleRemove}>
                      <TrashIcon className="size-4" />
                      Delete
                    </DropdownMenuItem>
                  </DropdownMenuContent>
                </DropdownMenu>
              )}
            </div>
          )}
        </CardContent>
      </Card>
    </Link>
  )
};
```

---

## `frontend/src/components/layout/auth-layout.tsx`

```tsx
import React from "react";
import { Link } from "@tanstack/react-router";

export function AuthLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="relative flex min-h-svh flex-col justify-center items-center p-6 md:p-10 bg-radial-[circle_at_top] from-primary/10 via-background to-background overflow-hidden">
      {/* Decorative blurred background shapes */}
      <div className="absolute top-[-20%] left-[-10%] -z-10 h-[600px] w-[600px] rounded-full bg-primary/10 blur-[120px] opacity-70 animate-pulse duration-[8000ms]" />
      <div className="absolute bottom-[-20%] right-[-10%] -z-10 h-[600px] w-[600px] rounded-full bg-orange-600/5 blur-[120px] opacity-70" />

      <div className="flex w-full max-w-md flex-col gap-8 z-10">
        <Link to="/" className="flex items-center self-center transition-transform hover:scale-102 duration-200">
          <img src="/logo.png" alt="Autoyetu" className="h-auto max-h-16 w-auto object-contain drop-shadow-sm" />
        </Link>
        {children}
      </div>
    </div>
  );
}
```

---

## `frontend/src/components/layout/dashboard-layout.tsx`

```tsx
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
  );
}
```

---

## `frontend/src/components/node-status-indicator.tsx`

```tsx
import { type ReactNode } from "react";
import { LoaderCircle } from "lucide-react";

import { cn } from "@/lib/utils";

export type NodeStatus = "loading" | "success" | "error" | "initial" | "paused";

export type NodeStatusVariant = "overlay" | "border";

export type NodeStatusIndicatorProps = {
  status?: NodeStatus;
  variant?: NodeStatusVariant;
  children: ReactNode;
  className?: string;
};

export const SpinnerLoadingIndicator = ({
  children,
}: {
  children: ReactNode;
}) => {
  return (
    <div className="relative">
      <StatusBorder className="border-blue-700/40">{children}</StatusBorder>

      <div className="absolute inset-0 z-50 rounded-[7px] bg-background/50 backdrop-blur-sm" />
      <div className="absolute inset-0 z-50">
        <span className="absolute left-[calc(50%-1.25rem)] top-[calc(50%-1.25rem)] inline-block h-10 w-10 animate-ping rounded-full bg-blue-700/20" />

        <LoaderCircle className="absolute left-[calc(50%-0.75rem)] top-[calc(50%-0.75rem)] size-6 animate-spin text-blue-700" />
      </div>
    </div>
  );
};

export const BorderLoadingIndicator = ({
  children,
  className,
}: {
  children: ReactNode;
  className?: string;
}) => {
  return (
    <>
      <div className="absolute -left-[2px] -top-[2px] h-[calc(100%+4px)] w-[calc(100%+4px)]">
        <style>
          {`
        @keyframes spin {
          from { transform: translate(-50%, -50%) rotate(0deg); }
          to { transform: translate(-50%, -50%) rotate(360deg); }
        }
        .spinner {
          animation: spin 2s linear infinite;
          position: absolute;
          left: 50%;
          top: 50%;
          width: 140%;
          aspect-ratio: 1;
          transform-origin: center;
        }
      `}
        </style>
        <div
          className={cn(
            "absolute inset-0 overflow-hidden rounded-sm",
            className,
          )}
        >
          <div className="spinner rounded-full bg-[conic-gradient(from_0deg_at_50%_50%,_rgba(42,67,233,0.5)_0deg,_rgba(42,138,246,0)_360deg)]" />
        </div>
      </div>
      {children}
    </>
  );
};

const StatusBorder = ({
  children,
  className,
}: {
  children: ReactNode;
  className?: string;
}) => {
  return (
    <>
      <div
        className={cn(
          "absolute -left-[2px] -top-[2px] h-[calc(100%+4px)] w-[calc(100%+4px)] rounded-md border-3",
          className,
        )}
      />
      {children}
    </>
  );
};

export const NodeStatusIndicator = ({
  status,
  variant = "border",
  children,
  className,
}: NodeStatusIndicatorProps) => {
  switch (status) {
    case "loading":
      switch (variant) {
        case "overlay":
          return <SpinnerLoadingIndicator>{children}</SpinnerLoadingIndicator>;
        case "border":
          return (
            <BorderLoadingIndicator className={className}>
              {children}
            </BorderLoadingIndicator>
          );
        default:
          return <>{children}</>;
      }
    case "success":
      return (
        <StatusBorder className={cn("border-green-700/50", className)}>
          {children}
        </StatusBorder>
      );
    case "error":
      return (
        <StatusBorder className={cn("border-red-700/50", className)}>
          {children}
        </StatusBorder>
      );
    case "paused":
      return (
        <StatusBorder className={cn("border-amber-500/50", className)}>
          {children}
        </StatusBorder>
      );
    default:
      return <>{children}</>;
  }
};
```

---

## `frontend/src/components/not-found.tsx`

```tsx
import { AlertCircleIcon } from "lucide-react";
import Link from "next/link";
import { Button } from "@/components/ui/button";

interface NotFoundProps {
  title?: string;
  description?: string;
  backHref?: string;
  backLabel?: string;
}

export function NotFound({
  title = "Recurso não encontrado",
  description = "O item que procura não existe ou foi removido.",
  backHref = "/dashboard",
  backLabel = "Voltar ao Dashboard",
}: NotFoundProps) {
  return (
    <div className="flex flex-col items-center justify-center h-full min-h-[400px] gap-4">
      <AlertCircleIcon className="w-12 h-12 text-muted-foreground" />
      <div className="text-center space-y-2">
        <h2 className="text-lg font-semibold">{title}</h2>
        <p className="text-sm text-muted-foreground">{description}</p>
      </div>
      <Button variant="outline">
        <Link href={backHref}>{backLabel}</Link>
      </Button>
    </div>
  );
}
```

---

## `frontend/src/components/placeholder-node.tsx`

```tsx
"use client";

import React, { useCallback, type ReactNode } from "react";
import {
  useReactFlow,
  useNodeId,
  Handle,
  Position,
  type NodeProps,
} from "@xyflow/react";

import { BaseNode } from "@/components/base-node";

export type PlaceholderNodeProps = Partial<NodeProps> & {
  children?: ReactNode;
  onClick?: (e: React.MouseEvent) => void;
};

export function PlaceholderNode({ children, onClick }: PlaceholderNodeProps) {
  const id = useNodeId();
  const { setEdges } = useReactFlow();

  const handleClick = useCallback(
    (e: React.MouseEvent) => {
      if (onClick) {
        onClick(e);
        return;
      }

      if (!id) return;

      setEdges((edges) =>
        edges.map((edge) =>
          edge.target === id ? { ...edge, animated: false } : edge,
        ),
      );
    },
    [id, onClick, setEdges],
  );

  return (
    <BaseNode
      className="bg-card w-auto h-auto border-dashed border-gray-500 p-4 text-center text-gray-400 shadow-none hover:border-primary hover:bg-gray-50 transition-colors cursor-pointer"
      onClick={handleClick}
    >
      {children}
      <Handle
        type="target"
        style={{ visibility: "hidden" }}
        position={Position.Top}
        isConnectable={false}
      />
      <Handle
        type="source"
        style={{ visibility: "hidden" }}
        position={Position.Bottom}
        isConnectable={false}
      />
    </BaseNode>
  );
}
```

---

## `frontend/src/components/providers.tsx`

```tsx
"use client";

import { useState } from "react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";

export function Providers({ children }: { children: React.ReactNode }) {
  const [queryClient] = useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: {
            staleTime: 60 * 1000,
          },
        },
      })
  );

  return (
    <QueryClientProvider client={queryClient}>
      {children}
    </QueryClientProvider>
  );
}
```

---

## `frontend/src/components/ui/accordion.tsx`

```tsx
import { Accordion as AccordionPrimitive } from "@base-ui/react/accordion"

import { cn } from "@/lib/utils"
import { ChevronDownIcon, ChevronUpIcon } from "lucide-react"

function Accordion({ className, ...props }: AccordionPrimitive.Root.Props) {
  return (
    <AccordionPrimitive.Root
      data-slot="accordion"
      className={cn("flex w-full flex-col", className)}
      {...props}
    />
  )
}

function AccordionItem({ className, ...props }: AccordionPrimitive.Item.Props) {
  return (
    <AccordionPrimitive.Item
      data-slot="accordion-item"
      className={cn("not-last:border-b", className)}
      {...props}
    />
  )
}

function AccordionTrigger({
  className,
  children,
  ...props
}: AccordionPrimitive.Trigger.Props) {
  return (
    <AccordionPrimitive.Header className="flex">
      <AccordionPrimitive.Trigger
        data-slot="accordion-trigger"
        className={cn(
          "group/accordion-trigger relative flex flex-1 items-start justify-between rounded-lg border border-transparent py-2.5 text-left text-sm font-medium transition-all outline-none hover:underline focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:after:border-ring aria-disabled:pointer-events-none aria-disabled:opacity-50 **:data-[slot=accordion-trigger-icon]:ml-auto **:data-[slot=accordion-trigger-icon]:size-4 **:data-[slot=accordion-trigger-icon]:text-muted-foreground",
          className
        )}
        {...props}
      >
        {children}
        <ChevronDownIcon data-slot="accordion-trigger-icon" className="pointer-events-none shrink-0 group-aria-expanded/accordion-trigger:hidden" />
        <ChevronUpIcon data-slot="accordion-trigger-icon" className="pointer-events-none hidden shrink-0 group-aria-expanded/accordion-trigger:inline" />
      </AccordionPrimitive.Trigger>
    </AccordionPrimitive.Header>
  )
}

function AccordionContent({
  className,
  children,
  ...props
}: AccordionPrimitive.Panel.Props) {
  return (
    <AccordionPrimitive.Panel
      data-slot="accordion-content"
      className="overflow-hidden text-sm data-open:animate-accordion-down data-closed:animate-accordion-up"
      {...props}
    >
      <div
        className={cn(
          "h-(--accordion-panel-height) pt-0 pb-2.5 data-ending-style:h-0 data-starting-style:h-0 [&_a]:underline [&_a]:underline-offset-3 [&_a]:hover:text-foreground [&_p:not(:last-child)]:mb-4",
          className
        )}
      >
        {children}
      </div>
    </AccordionPrimitive.Panel>
  )
}

export { Accordion, AccordionItem, AccordionTrigger, AccordionContent }
```

---

## `frontend/src/components/ui/alert-dialog.tsx`

```tsx
"use client"

import * as React from "react"
import { AlertDialog as AlertDialogPrimitive } from "@base-ui/react/alert-dialog"

import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"

function AlertDialog({ ...props }: AlertDialogPrimitive.Root.Props) {
  return <AlertDialogPrimitive.Root data-slot="alert-dialog" {...props} />
}

function AlertDialogTrigger({ ...props }: AlertDialogPrimitive.Trigger.Props) {
  return (
    <AlertDialogPrimitive.Trigger data-slot="alert-dialog-trigger" {...props} />
  )
}

function AlertDialogPortal({ ...props }: AlertDialogPrimitive.Portal.Props) {
  return (
    <AlertDialogPrimitive.Portal data-slot="alert-dialog-portal" {...props} />
  )
}

function AlertDialogOverlay({
  className,
  ...props
}: AlertDialogPrimitive.Backdrop.Props) {
  return (
    <AlertDialogPrimitive.Backdrop
      data-slot="alert-dialog-overlay"
      className={cn(
        "fixed inset-0 isolate z-50 bg-black/10 duration-100 supports-backdrop-filter:backdrop-blur-xs data-open:animate-in data-open:fade-in-0 data-closed:animate-out data-closed:fade-out-0",
        className
      )}
      {...props}
    />
  )
}

function AlertDialogContent({
  className,
  size = "default",
  ...props
}: AlertDialogPrimitive.Popup.Props & {
  size?: "default" | "sm"
}) {
  return (
    <AlertDialogPortal>
      <AlertDialogOverlay />
      <AlertDialogPrimitive.Popup
        data-slot="alert-dialog-content"
        data-size={size}
        className={cn(
          "group/alert-dialog-content fixed top-1/2 left-1/2 z-50 grid w-full -translate-x-1/2 -translate-y-1/2 gap-4 rounded-xl bg-popover p-4 text-popover-foreground ring-1 ring-foreground/10 duration-100 outline-none data-[size=default]:max-w-xs data-[size=sm]:max-w-xs data-[size=default]:sm:max-w-sm data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:fade-out-0 data-closed:zoom-out-95",
          className
        )}
        {...props}
      />
    </AlertDialogPortal>
  )
}

function AlertDialogHeader({
  className,
  ...props
}: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="alert-dialog-header"
      className={cn(
        "grid grid-rows-[auto_1fr] place-items-center gap-1.5 text-center has-data-[slot=alert-dialog-media]:grid-rows-[auto_auto_1fr] has-data-[slot=alert-dialog-media]:gap-x-4 sm:group-data-[size=default]/alert-dialog-content:place-items-start sm:group-data-[size=default]/alert-dialog-content:text-left sm:group-data-[size=default]/alert-dialog-content:has-data-[slot=alert-dialog-media]:grid-rows-[auto_1fr]",
        className
      )}
      {...props}
    />
  )
}

function AlertDialogFooter({
  className,
  ...props
}: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="alert-dialog-footer"
      className={cn(
        "-mx-4 -mb-4 flex flex-col-reverse gap-2 rounded-b-xl border-t bg-muted/50 p-4 group-data-[size=sm]/alert-dialog-content:grid group-data-[size=sm]/alert-dialog-content:grid-cols-2 sm:flex-row sm:justify-end",
        className
      )}
      {...props}
    />
  )
}

function AlertDialogMedia({
  className,
  ...props
}: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="alert-dialog-media"
      className={cn(
        "mb-2 inline-flex size-10 items-center justify-center rounded-md bg-muted sm:group-data-[size=default]/alert-dialog-content:row-span-2 *:[svg:not([class*='size-'])]:size-6",
        className
      )}
      {...props}
    />
  )
}

function AlertDialogTitle({
  className,
  ...props
}: React.ComponentProps<typeof AlertDialogPrimitive.Title>) {
  return (
    <AlertDialogPrimitive.Title
      data-slot="alert-dialog-title"
      className={cn(
        "font-heading text-base font-medium sm:group-data-[size=default]/alert-dialog-content:group-has-data-[slot=alert-dialog-media]/alert-dialog-content:col-start-2",
        className
      )}
      {...props}
    />
  )
}

function AlertDialogDescription({
  className,
  ...props
}: React.ComponentProps<typeof AlertDialogPrimitive.Description>) {
  return (
    <AlertDialogPrimitive.Description
      data-slot="alert-dialog-description"
      className={cn(
        "text-sm text-balance text-muted-foreground md:text-pretty *:[a]:underline *:[a]:underline-offset-3 *:[a]:hover:text-foreground",
        className
      )}
      {...props}
    />
  )
}

function AlertDialogAction({
  className,
  ...props
}: React.ComponentProps<typeof Button>) {
  return (
    <Button
      data-slot="alert-dialog-action"
      className={cn(className)}
      {...props}
    />
  )
}

function AlertDialogCancel({
  className,
  variant = "outline",
  size = "default",
  ...props
}: AlertDialogPrimitive.Close.Props &
  Pick<React.ComponentProps<typeof Button>, "variant" | "size">) {
  return (
    <AlertDialogPrimitive.Close
      data-slot="alert-dialog-cancel"
      className={cn(className)}
      render={<Button variant={variant} size={size} />}
      {...props}
    />
  )
}

export {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogMedia,
  AlertDialogOverlay,
  AlertDialogPortal,
  AlertDialogTitle,
  AlertDialogTrigger,
}
```

---

## `frontend/src/components/ui/alert.tsx`

```tsx
import * as React from "react"
import { cva, type VariantProps } from "class-variance-authority"

import { cn } from "@/lib/utils"

const alertVariants = cva(
  "group/alert relative grid w-full gap-0.5 rounded-lg border px-2.5 py-2 text-left text-sm has-data-[slot=alert-action]:relative has-data-[slot=alert-action]:pr-18 has-[>svg]:grid-cols-[auto_1fr] has-[>svg]:gap-x-2 *:[svg]:row-span-2 *:[svg]:translate-y-0.5 *:[svg]:text-current *:[svg:not([class*='size-'])]:size-4",
  {
    variants: {
      variant: {
        default: "bg-card text-card-foreground",
        destructive:
          "bg-card text-destructive *:data-[slot=alert-description]:text-destructive/90 *:[svg]:text-current",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  }
)

function Alert({
  className,
  variant,
  ...props
}: React.ComponentProps<"div"> & VariantProps<typeof alertVariants>) {
  return (
    <div
      data-slot="alert"
      role="alert"
      className={cn(alertVariants({ variant }), className)}
      {...props}
    />
  )
}

function AlertTitle({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="alert-title"
      className={cn(
        "font-medium group-has-[>svg]/alert:col-start-2 [&_a]:underline [&_a]:underline-offset-3 [&_a]:hover:text-foreground",
        className
      )}
      {...props}
    />
  )
}

function AlertDescription({
  className,
  ...props
}: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="alert-description"
      className={cn(
        "text-sm text-balance text-muted-foreground md:text-pretty [&_a]:underline [&_a]:underline-offset-3 [&_a]:hover:text-foreground [&_p:not(:last-child)]:mb-4",
        className
      )}
      {...props}
    />
  )
}

function AlertAction({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="alert-action"
      className={cn("absolute top-2 right-2", className)}
      {...props}
    />
  )
}

export { Alert, AlertTitle, AlertDescription, AlertAction }
```

---

## `frontend/src/components/ui/aspect-ratio.tsx`

```tsx
import { cn } from "@/lib/utils"

function AspectRatio({
  ratio,
  className,
  ...props
}: React.ComponentProps<"div"> & { ratio: number }) {
  return (
    <div
      data-slot="aspect-ratio"
      style={
        {
          "--ratio": ratio,
        } as React.CSSProperties
      }
      className={cn("relative aspect-(--ratio)", className)}
      {...props}
    />
  )
}

export { AspectRatio }
```

---

## `frontend/src/components/ui/attachment.tsx`

```tsx
import * as React from "react"
import { mergeProps } from "@base-ui/react/merge-props"
import { useRender } from "@base-ui/react/use-render"
import { cva, type VariantProps } from "class-variance-authority"

import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"

const attachmentVariants = cva(
  "group/attachment relative flex w-fit max-w-full min-w-0 shrink-0 flex-wrap rounded-xl border bg-card text-card-foreground transition-colors focus-within:ring-1 focus-within:ring-ring/50 has-[>a,>button]:hover:bg-muted/50 data-[state=error]:border-destructive/30 data-[state=idle]:border-dashed",
  {
    variants: {
      size: {
        default:
          "gap-2 text-sm has-data-[slot=attachment-content]:px-2.5 has-data-[slot=attachment-content]:py-2 has-data-[slot=attachment-media]:p-2",
        sm: "gap-2.5 text-xs has-data-[slot=attachment-content]:px-2 has-data-[slot=attachment-content]:py-1.5 has-data-[slot=attachment-media]:p-1.5",
        xs: "gap-1.5 rounded-lg text-xs has-data-[slot=attachment-content]:px-1.5 has-data-[slot=attachment-content]:py-1 has-data-[slot=attachment-media]:p-1",
      },
      orientation: {
        horizontal: "min-w-40 items-center",
        vertical: "w-24 flex-col has-data-[slot=attachment-content]:w-30",
      },
    },
  }
)

function Attachment({
  className,
  state = "done",
  size = "default",
  orientation = "horizontal",
  ...props
}: React.ComponentProps<"div"> &
  VariantProps<typeof attachmentVariants> & {
    state?: "idle" | "uploading" | "processing" | "error" | "done"
  }) {
  return (
    <div
      data-slot="attachment"
      data-state={state}
      data-size={size}
      data-orientation={orientation}
      className={cn(attachmentVariants({ size, orientation }), className)}
      {...props}
    />
  )
}

const attachmentMediaVariants = cva(
  "relative flex aspect-square w-10 shrink-0 items-center justify-center overflow-hidden rounded-lg bg-muted text-foreground group-data-[orientation=vertical]/attachment:w-full group-data-[size=sm]/attachment:w-8 group-data-[size=xs]/attachment:w-7 group-data-[size=xs]/attachment:rounded-md group-data-[state=error]/attachment:bg-destructive/10 group-data-[state=error]/attachment:text-destructive group-data-[orientation=vertical]/attachment:*:data-[slot=spinner]:size-6! [&_svg]:pointer-events-none [&_svg:not([class*='size-'])]:size-4 group-data-[orientation=vertical]/attachment:[&_svg:not([class*='size-'])]:size-6 group-data-[size=xs]/attachment:[&_svg:not([class*='size-'])]:size-3.5",
  {
    variants: {
      variant: {
        icon: "",
        image:
          "opacity-60 group-data-[state=done]/attachment:opacity-100 group-data-[state=idle]/attachment:opacity-100 *:[img]:aspect-square *:[img]:w-full *:[img]:object-cover",
      },
    },
    defaultVariants: {
      variant: "icon",
    },
  }
)

function AttachmentMedia({
  className,
  variant = "icon",
  ...props
}: React.ComponentProps<"div"> & VariantProps<typeof attachmentMediaVariants>) {
  return (
    <div
      data-slot="attachment-media"
      data-variant={variant}
      className={cn(attachmentMediaVariants({ variant }), className)}
      {...props}
    />
  )
}

function AttachmentContent({
  className,
  ...props
}: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="attachment-content"
      className={cn(
        "max-w-full min-w-0 flex-1 leading-tight group-data-[orientation=vertical]/attachment:px-1",
        className
      )}
      {...props}
    />
  )
}

function AttachmentTitle({
  className,
  ...props
}: React.ComponentProps<"span">) {
  return (
    <span
      data-slot="attachment-title"
      className={cn(
        "block max-w-full min-w-0 truncate font-medium group-data-[state=processing]/attachment:shimmer group-data-[state=uploading]/attachment:shimmer",
        className
      )}
      {...props}
    />
  )
}

function AttachmentDescription({
  className,
  ...props
}: React.ComponentProps<"span">) {
  return (
    <span
      data-slot="attachment-description"
      className={cn(
        "mt-0.5 block min-w-0 truncate text-xs text-muted-foreground group-data-[state=error]/attachment:text-destructive/80",
        "max-w-full",
        className
      )}
      {...props}
    />
  )
}

function AttachmentActions({
  className,
  ...props
}: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="attachment-actions"
      className={cn(
        "relative z-20 flex shrink-0 items-center group-data-[orientation=vertical]/attachment:absolute group-data-[orientation=vertical]/attachment:top-3 group-data-[orientation=vertical]/attachment:right-3 group-data-[orientation=vertical]/attachment:gap-1",
        className
      )}
      {...props}
    />
  )
}

function AttachmentAction({
  className,
  variant,
  size = "icon-xs",
  ...props
}: React.ComponentProps<typeof Button>) {
  return (
    <Button
      data-slot="attachment-action"
      variant={variant ?? "ghost"}
      size={size}
      className={cn(className)}
      {...props}
    />
  )
}

function AttachmentTrigger({
  className,
  render,
  type,
  ...props
}: useRender.ComponentProps<"button">) {
  return useRender({
    defaultTagName: "button",
    props: mergeProps<"button">(
      {
        type: render ? type : (type ?? "button"),
        className: cn("absolute inset-0 z-10 outline-none", className),
      },
      props
    ),
    render,
    state: {
      slot: "attachment-trigger",
    },
  })
}

function AttachmentGroup({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="attachment-group"
      className={cn(
        "flex min-w-0 scroll-fade-x snap-x snap-mandatory scroll-px-1 scrollbar-none gap-3 overflow-x-auto overscroll-x-contain py-1 *:data-[slot=attachment]:flex-none *:data-[slot=attachment]:snap-start",
        className
      )}
      {...props}
    />
  )
}

export {
  Attachment,
  AttachmentGroup,
  AttachmentMedia,
  AttachmentContent,
  AttachmentTitle,
  AttachmentDescription,
  AttachmentActions,
  AttachmentAction,
  AttachmentTrigger,
}
```

---

## `frontend/src/components/ui/avatar.tsx`

```tsx
"use client"

import * as React from "react"
import { Avatar as AvatarPrimitive } from "@base-ui/react/avatar"

import { cn } from "@/lib/utils"

function Avatar({
  className,
  size = "default",
  ...props
}: AvatarPrimitive.Root.Props & {
  size?: "default" | "sm" | "lg"
}) {
  return (
    <AvatarPrimitive.Root
      data-slot="avatar"
      data-size={size}
      className={cn(
        "group/avatar relative flex size-8 shrink-0 rounded-full select-none after:absolute after:inset-0 after:rounded-full after:border after:border-border after:mix-blend-darken data-[size=lg]:size-10 data-[size=sm]:size-6 dark:after:mix-blend-lighten",
        className
      )}
      {...props}
    />
  )
}

function AvatarImage({ className, ...props }: AvatarPrimitive.Image.Props) {
  return (
    <AvatarPrimitive.Image
      data-slot="avatar-image"
      className={cn(
        "aspect-square size-full rounded-full object-cover",
        className
      )}
      {...props}
    />
  )
}

function AvatarFallback({
  className,
  ...props
}: AvatarPrimitive.Fallback.Props) {
  return (
    <AvatarPrimitive.Fallback
      data-slot="avatar-fallback"
      className={cn(
        "flex size-full items-center justify-center rounded-full bg-muted text-sm text-muted-foreground group-data-[size=sm]/avatar:text-xs",
        className
      )}
      {...props}
    />
  )
}

function AvatarBadge({ className, ...props }: React.ComponentProps<"span">) {
  return (
    <span
      data-slot="avatar-badge"
      className={cn(
        "absolute right-0 bottom-0 z-10 inline-flex items-center justify-center rounded-full bg-primary text-primary-foreground bg-blend-color ring-2 ring-background select-none",
        "group-data-[size=sm]/avatar:size-2 group-data-[size=sm]/avatar:[&>svg]:hidden",
        "group-data-[size=default]/avatar:size-2.5 group-data-[size=default]/avatar:[&>svg]:size-2",
        "group-data-[size=lg]/avatar:size-3 group-data-[size=lg]/avatar:[&>svg]:size-2",
        className
      )}
      {...props}
    />
  )
}

function AvatarGroup({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="avatar-group"
      className={cn(
        "group/avatar-group flex -space-x-2 *:data-[slot=avatar]:ring-2 *:data-[slot=avatar]:ring-background",
        className
      )}
      {...props}
    />
  )
}

function AvatarGroupCount({
  className,
  ...props
}: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="avatar-group-count"
      className={cn(
        "relative flex size-8 shrink-0 items-center justify-center rounded-full bg-muted text-sm text-muted-foreground ring-2 ring-background group-has-data-[size=lg]/avatar-group:size-10 group-has-data-[size=sm]/avatar-group:size-6 [&>svg]:size-4 group-has-data-[size=lg]/avatar-group:[&>svg]:size-5 group-has-data-[size=sm]/avatar-group:[&>svg]:size-3",
        className
      )}
      {...props}
    />
  )
}

export {
  Avatar,
  AvatarImage,
  AvatarFallback,
  AvatarGroup,
  AvatarGroupCount,
  AvatarBadge,
}
```

---

## `frontend/src/components/ui/badge.tsx`

```tsx
import { mergeProps } from "@base-ui/react/merge-props"
import { useRender } from "@base-ui/react/use-render"
import { cva, type VariantProps } from "class-variance-authority"

import { cn } from "@/lib/utils"

const badgeVariants = cva(
  "group/badge inline-flex h-5 w-fit shrink-0 items-center justify-center gap-1 overflow-hidden rounded-4xl border border-transparent px-2 py-0.5 text-xs font-medium whitespace-nowrap transition-all focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 aria-invalid:border-destructive aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 [&>svg]:pointer-events-none [&>svg]:size-3!",
  {
    variants: {
      variant: {
        default: "bg-primary text-primary-foreground [a]:hover:bg-primary/80",
        secondary:
          "bg-secondary text-secondary-foreground [a]:hover:bg-secondary/80",
        destructive:
          "bg-destructive/10 text-destructive focus-visible:ring-destructive/20 dark:bg-destructive/20 dark:focus-visible:ring-destructive/40 [a]:hover:bg-destructive/20",
        outline:
          "border-border text-foreground [a]:hover:bg-muted [a]:hover:text-muted-foreground",
        ghost:
          "hover:bg-muted hover:text-muted-foreground dark:hover:bg-muted/50",
        link: "text-primary underline-offset-4 hover:underline",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  }
)

function Badge({
  className,
  variant = "default",
  render,
  ...props
}: useRender.ComponentProps<"span"> & VariantProps<typeof badgeVariants>) {
  return useRender({
    defaultTagName: "span",
    props: mergeProps<"span">(
      {
        className: cn(badgeVariants({ variant }), className),
      },
      props
    ),
    render,
    state: {
      slot: "badge",
      variant,
    },
  })
}

export { Badge, badgeVariants }
```

---

## `frontend/src/components/ui/breadcrumb.tsx`

```tsx
import * as React from "react"
import { mergeProps } from "@base-ui/react/merge-props"
import { useRender } from "@base-ui/react/use-render"

import { cn } from "@/lib/utils"
import { ChevronRightIcon, MoreHorizontalIcon } from "lucide-react"

function Breadcrumb({ className, ...props }: React.ComponentProps<"nav">) {
  return (
    <nav
      aria-label="breadcrumb"
      data-slot="breadcrumb"
      className={cn(className)}
      {...props}
    />
  )
}

function BreadcrumbList({ className, ...props }: React.ComponentProps<"ol">) {
  return (
    <ol
      data-slot="breadcrumb-list"
      className={cn(
        "flex flex-wrap items-center gap-1.5 text-sm wrap-break-word text-muted-foreground",
        className
      )}
      {...props}
    />
  )
}

function BreadcrumbItem({ className, ...props }: React.ComponentProps<"li">) {
  return (
    <li
      data-slot="breadcrumb-item"
      className={cn("inline-flex items-center gap-1", className)}
      {...props}
    />
  )
}

function BreadcrumbLink({
  className,
  render,
  ...props
}: useRender.ComponentProps<"a">) {
  return useRender({
    defaultTagName: "a",
    props: mergeProps<"a">(
      {
        className: cn("transition-colors hover:text-foreground", className),
      },
      props
    ),
    render,
    state: {
      slot: "breadcrumb-link",
    },
  })
}

function BreadcrumbPage({ className, ...props }: React.ComponentProps<"span">) {
  return (
    <span
      data-slot="breadcrumb-page"
      role="link"
      aria-disabled="true"
      aria-current="page"
      className={cn("font-normal text-foreground", className)}
      {...props}
    />
  )
}

function BreadcrumbSeparator({
  children,
  className,
  ...props
}: React.ComponentProps<"li">) {
  return (
    <li
      data-slot="breadcrumb-separator"
      role="presentation"
      aria-hidden="true"
      className={cn("[&>svg]:size-3.5", className)}
      {...props}
    >
      {children ?? (
        <ChevronRightIcon />
      )}
    </li>
  )
}

function BreadcrumbEllipsis({
  className,
  ...props
}: React.ComponentProps<"span">) {
  return (
    <span
      data-slot="breadcrumb-ellipsis"
      role="presentation"
      aria-hidden="true"
      className={cn(
        "flex size-5 items-center justify-center [&>svg]:size-4",
        className
      )}
      {...props}
    >
      <MoreHorizontalIcon
      />
      <span className="sr-only">More</span>
    </span>
  )
}

export {
  Breadcrumb,
  BreadcrumbList,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbPage,
  BreadcrumbSeparator,
  BreadcrumbEllipsis,
}
```

---

## `frontend/src/components/ui/bubble.tsx`

```tsx
import * as React from "react"
import { mergeProps } from "@base-ui/react/merge-props"
import { useRender } from "@base-ui/react/use-render"
import { cva, type VariantProps } from "class-variance-authority"

import { cn } from "@/lib/utils"

function BubbleGroup({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="bubble-group"
      className={cn("flex min-w-0 flex-col gap-2", className)}
      {...props}
    />
  )
}

const bubbleVariants = cva(
  "group/bubble relative flex w-fit max-w-[80%] min-w-0 flex-col gap-1 group-data-[align=end]/message:self-end data-[align=end]:self-end data-[variant=ghost]:max-w-full",
  {
    variants: {
      variant: {
        default:
          "*:data-[slot=bubble-content]:bg-primary *:data-[slot=bubble-content]:text-primary-foreground [&>[data-slot=bubble-content]:is(button,a):hover]:bg-primary/80",
        secondary:
          "*:data-[slot=bubble-content]:bg-secondary *:data-[slot=bubble-content]:text-secondary-foreground [&>[data-slot=bubble-content]:is(button,a):hover]:bg-[color-mix(in_oklch,var(--secondary),var(--foreground)_5%)]",
        muted:
          "*:data-[slot=bubble-content]:bg-muted [&>[data-slot=bubble-content]:is(button,a):hover]:bg-[color-mix(in_oklch,var(--muted),var(--foreground)_5%)]",
        tinted:
          "*:data-[slot=bubble-content]:bg-[oklch(from_var(--primary)_0.93_calc(c*0.4)_h)] *:data-[slot=bubble-content]:text-foreground dark:*:data-[slot=bubble-content]:bg-[oklch(from_var(--primary)_0.3_calc(c*0.4)_h)] [&>[data-slot=bubble-content]:is(button,a):hover]:bg-[oklch(from_var(--primary)_0.88_calc(c*0.5)_h)] dark:[&>[data-slot=bubble-content]:is(button,a):hover]:bg-[oklch(from_var(--primary)_0.35_calc(c*0.5)_h)]",
        outline:
          "*:data-[slot=bubble-content]:border-border *:data-[slot=bubble-content]:bg-background [&>[data-slot=bubble-content]:is(button,a):hover]:bg-muted [&>[data-slot=bubble-content]:is(button,a):hover]:text-foreground dark:[&>[data-slot=bubble-content]:is(button,a):hover]:bg-input/30",
        ghost:
          "border-none *:data-[slot=bubble-content]:rounded-none *:data-[slot=bubble-content]:bg-transparent *:data-[slot=bubble-content]:p-0 [&>[data-slot=bubble-content]:is(button,a):hover]:bg-muted [&>[data-slot=bubble-content]:is(button,a):hover]:text-foreground dark:[&>[data-slot=bubble-content]:is(button,a):hover]:bg-muted/50",
        destructive:
          "*:data-[slot=bubble-content]:bg-destructive/10 *:data-[slot=bubble-content]:text-destructive dark:*:data-[slot=bubble-content]:bg-destructive/20 [&>[data-slot=bubble-content]:is(button,a):hover]:bg-destructive/20 dark:[&>[data-slot=bubble-content]:is(button,a):hover]:bg-destructive/30",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  }
)

function Bubble({
  variant = "default",
  align = "start",
  className,
  ...props
}: React.ComponentProps<"div"> &
  VariantProps<typeof bubbleVariants> & {
    align?: "start" | "end"
  }) {
  return (
    <div
      data-slot="bubble"
      data-variant={variant}
      data-align={align}
      className={cn(bubbleVariants({ variant }), className)}
      {...props}
    />
  )
}

function BubbleContent({
  className,
  render,
  ...props
}: useRender.ComponentProps<"div">) {
  return useRender({
    defaultTagName: "div",
    props: mergeProps<"div">(
      {
        className: cn(
          "w-fit max-w-full min-w-0 overflow-hidden rounded-xl border border-transparent px-3 py-2 text-sm leading-relaxed wrap-break-word group-data-[align=end]/bubble:self-end [button]:text-left [button,a]:transition-colors [button,a]:outline-none [button,a]:focus-visible:border-ring [button,a]:focus-visible:ring-3 [button,a]:focus-visible:ring-ring/50",
          className
        ),
      },
      props
    ),
    render,
    state: {
      slot: "bubble-content",
    },
  })
}

const bubbleReactionsVariants = cva(
  "absolute z-10 flex w-fit shrink-0 items-center justify-center gap-1 rounded-full bg-muted px-1.5 py-0.5 text-sm ring-3 ring-card has-[button]:p-0",
  {
    variants: {
      side: {
        top: "top-0 -translate-y-3/4",
        bottom: "bottom-0 translate-y-3/4",
      },
      align: {
        start: "left-3",
        end: "right-3",
      },
    },
    defaultVariants: {
      side: "bottom",
      align: "end",
    },
  }
)

function BubbleReactions({
  side = "bottom",
  align = "end",
  className,
  ...props
}: React.ComponentProps<"div"> & {
  align?: "start" | "end"
  side?: "top" | "bottom"
}) {
  return (
    <div
      data-slot="bubble-reactions"
      data-align={align}
      data-side={side}
      className={cn(bubbleReactionsVariants({ side, align }), className)}
      {...props}
    />
  )
}

export { BubbleGroup, Bubble, BubbleContent, BubbleReactions }
```

---

## `frontend/src/components/ui/button-group.tsx`

```tsx
import { mergeProps } from "@base-ui/react/merge-props"
import { useRender } from "@base-ui/react/use-render"
import { cva, type VariantProps } from "class-variance-authority"

import { cn } from "@/lib/utils"
import { Separator } from "@/components/ui/separator"

const buttonGroupVariants = cva(
  "flex w-fit items-stretch *:focus-visible:relative *:focus-visible:z-10 has-[>[data-slot=button-group]]:gap-2 has-[select[aria-hidden=true]:last-child]:[&>[data-slot=select-trigger]:last-of-type]:rounded-r-lg [&>[data-slot=select-trigger]:not([class*='w-'])]:w-fit [&>input]:flex-1",
  {
    variants: {
      orientation: {
        horizontal:
          "*:data-slot:rounded-r-none [&>[data-slot]:not(:has(~[data-slot]))]:rounded-r-lg! [&>[data-slot]~[data-slot]]:rounded-l-none [&>[data-slot]~[data-slot]]:border-l-0",
        vertical:
          "flex-col *:data-slot:rounded-b-none [&>[data-slot]:not(:has(~[data-slot]))]:rounded-b-lg! [&>[data-slot]~[data-slot]]:rounded-t-none [&>[data-slot]~[data-slot]]:border-t-0",
      },
    },
    defaultVariants: {
      orientation: "horizontal",
    },
  }
)

function ButtonGroup({
  className,
  orientation,
  ...props
}: React.ComponentProps<"div"> & VariantProps<typeof buttonGroupVariants>) {
  return (
    <div
      role="group"
      data-slot="button-group"
      data-orientation={orientation}
      className={cn(buttonGroupVariants({ orientation }), className)}
      {...props}
    />
  )
}

function ButtonGroupText({
  className,
  render,
  ...props
}: useRender.ComponentProps<"div">) {
  return useRender({
    defaultTagName: "div",
    props: mergeProps<"div">(
      {
        className: cn(
          "flex items-center gap-2 rounded-lg border bg-muted px-2.5 text-sm font-medium [&_svg]:pointer-events-none [&_svg:not([class*='size-'])]:size-4",
          className
        ),
      },
      props
    ),
    render,
    state: {
      slot: "button-group-text",
    },
  })
}

function ButtonGroupSeparator({
  className,
  orientation = "vertical",
  ...props
}: React.ComponentProps<typeof Separator>) {
  return (
    <Separator
      data-slot="button-group-separator"
      orientation={orientation}
      className={cn(
        "relative self-stretch bg-input data-horizontal:mx-px data-horizontal:w-auto data-vertical:my-px data-vertical:h-auto",
        className
      )}
      {...props}
    />
  )
}

export {
  ButtonGroup,
  ButtonGroupSeparator,
  ButtonGroupText,
  buttonGroupVariants,
}
```

---

## `frontend/src/components/ui/button.tsx`

```tsx
import { Button as ButtonPrimitive } from "@base-ui/react/button"
import { cva, type VariantProps } from "class-variance-authority"

import { cn } from "@/lib/utils"

const buttonVariants = cva(
  "group/button inline-flex shrink-0 items-center justify-center rounded-lg border border-transparent bg-clip-padding text-sm font-medium whitespace-nowrap transition-all outline-none select-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 active:not-aria-[haspopup]:translate-y-px disabled:pointer-events-none disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-3 aria-invalid:ring-destructive/20 dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/40 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
  {
    variants: {
      variant: {
        default: "bg-primary text-primary-foreground hover:bg-primary/80",
        outline:
          "border-border bg-background hover:bg-muted hover:text-foreground aria-expanded:bg-muted aria-expanded:text-foreground dark:border-input dark:bg-input/30 dark:hover:bg-input/50",
        secondary:
          "bg-secondary text-secondary-foreground hover:bg-[color-mix(in_oklch,var(--secondary),var(--foreground)_5%)] aria-expanded:bg-secondary aria-expanded:text-secondary-foreground",
        ghost:
          "hover:bg-muted hover:text-foreground aria-expanded:bg-muted aria-expanded:text-foreground dark:hover:bg-muted/50",
        destructive:
          "bg-destructive/10 text-destructive hover:bg-destructive/20 focus-visible:border-destructive/40 focus-visible:ring-destructive/20 dark:bg-destructive/20 dark:hover:bg-destructive/30 dark:focus-visible:ring-destructive/40",
        link: "text-primary underline-offset-4 hover:underline",
      },
      size: {
        default:
          "h-10 gap-2 px-4 text-sm",
        xs: "h-7 gap-1 rounded-md px-2 text-xs",
        sm: "h-9 gap-1.5 rounded-md px-3 text-sm",
        lg: "h-11 gap-2 px-6 text-base",
        icon: "size-10",
        "icon-xs":
          "size-7 rounded-md",
        "icon-sm":
          "size-8 rounded-md",
        "icon-lg": "size-11",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  }
)

function Button({
  className,
  variant = "default",
  size = "default",
  ...props
}: ButtonPrimitive.Props & VariantProps<typeof buttonVariants>) {
  return (
    <ButtonPrimitive
      data-slot="button"
      className={cn(buttonVariants({ variant, size, className }))}
      {...props}
    />
  )
}

export { Button, buttonVariants }
```

---

## `frontend/src/components/ui/calendar.tsx`

```tsx
"use client"

import * as React from "react"
import {
  DayPicker,
  getDefaultClassNames,
  type DayButton,
  type Locale,
} from "react-day-picker"

import { cn } from "@/lib/utils"
import { Button, buttonVariants } from "@/components/ui/button"
import { ChevronLeftIcon, ChevronRightIcon, ChevronDownIcon } from "lucide-react"

function Calendar({
  className,
  classNames,
  showOutsideDays = true,
  captionLayout = "label",
  buttonVariant = "ghost",
  locale,
  formatters,
  components,
  ...props
}: React.ComponentProps<typeof DayPicker> & {
  buttonVariant?: React.ComponentProps<typeof Button>["variant"]
}) {
  const defaultClassNames = getDefaultClassNames()

  return (
    <DayPicker
      showOutsideDays={showOutsideDays}
      className={cn(
        "group/calendar bg-background p-2 [--cell-radius:var(--radius-md)] [--cell-size:--spacing(7)] in-data-[slot=card-content]:bg-transparent in-data-[slot=popover-content]:bg-transparent",
        String.raw`rtl:**:[.rdp-button\_next>svg]:rotate-180`,
        String.raw`rtl:**:[.rdp-button\_previous>svg]:rotate-180`,
        className
      )}
      captionLayout={captionLayout}
      locale={locale}
      formatters={{
        formatMonthDropdown: (date) =>
          date.toLocaleString(locale?.code, { month: "short" }),
        ...formatters,
      }}
      classNames={{
        root: cn("w-fit", defaultClassNames.root),
        months: cn(
          "relative flex flex-col gap-4 md:flex-row",
          defaultClassNames.months
        ),
        month: cn("flex w-full flex-col gap-4", defaultClassNames.month),
        nav: cn(
          "absolute inset-x-0 top-0 flex w-full items-center justify-between gap-1",
          defaultClassNames.nav
        ),
        button_previous: cn(
          buttonVariants({ variant: buttonVariant }),
          "size-(--cell-size) p-0 select-none aria-disabled:opacity-50",
          defaultClassNames.button_previous
        ),
        button_next: cn(
          buttonVariants({ variant: buttonVariant }),
          "size-(--cell-size) p-0 select-none aria-disabled:opacity-50",
          defaultClassNames.button_next
        ),
        month_caption: cn(
          "flex h-(--cell-size) w-full items-center justify-center px-(--cell-size)",
          defaultClassNames.month_caption
        ),
        dropdowns: cn(
          "flex h-(--cell-size) w-full items-center justify-center gap-1.5 text-sm font-medium",
          defaultClassNames.dropdowns
        ),
        dropdown_root: cn(
          "relative rounded-(--cell-radius)",
          defaultClassNames.dropdown_root
        ),
        dropdown: cn(
          "absolute inset-0 bg-popover opacity-0",
          defaultClassNames.dropdown
        ),
        caption_label: cn(
          "font-medium select-none",
          captionLayout === "label"
            ? "text-sm"
            : "flex items-center gap-1 rounded-(--cell-radius) text-sm [&>svg]:size-3.5 [&>svg]:text-muted-foreground",
          defaultClassNames.caption_label
        ),
        month_grid: cn("w-full border-collapse", defaultClassNames.month_grid),
        weekdays: cn("flex", defaultClassNames.weekdays),
        weekday: cn(
          "flex-1 rounded-(--cell-radius) text-[0.8rem] font-normal text-muted-foreground select-none",
          defaultClassNames.weekday
        ),
        week: cn("mt-2 flex w-full", defaultClassNames.week),
        week_number_header: cn(
          "w-(--cell-size) select-none",
          defaultClassNames.week_number_header
        ),
        week_number: cn(
          "text-[0.8rem] text-muted-foreground select-none",
          defaultClassNames.week_number
        ),
        day: cn(
          "group/day relative aspect-square h-full w-full rounded-(--cell-radius) p-0 text-center select-none [&:last-child[data-selected=true]_button]:rounded-r-(--cell-radius)",
          props.showWeekNumber
            ? "[&:nth-child(2)[data-selected=true]_button]:rounded-l-(--cell-radius)"
            : "[&:first-child[data-selected=true]_button]:rounded-l-(--cell-radius)",
          defaultClassNames.day
        ),
        range_start: cn(
          "relative isolate z-0 rounded-l-(--cell-radius) bg-muted after:absolute after:inset-y-0 after:right-0 after:w-4 after:bg-muted",
          defaultClassNames.range_start
        ),
        range_middle: cn("rounded-none", defaultClassNames.range_middle),
        range_end: cn(
          "relative isolate z-0 rounded-r-(--cell-radius) bg-muted after:absolute after:inset-y-0 after:left-0 after:w-4 after:bg-muted",
          defaultClassNames.range_end
        ),
        today: cn(
          "rounded-(--cell-radius) bg-muted text-foreground data-[selected=true]:rounded-none",
          defaultClassNames.today
        ),
        outside: cn(
          "text-muted-foreground aria-selected:text-muted-foreground",
          defaultClassNames.outside
        ),
        disabled: cn(
          "text-muted-foreground opacity-50",
          defaultClassNames.disabled
        ),
        hidden: cn("invisible", defaultClassNames.hidden),
        ...classNames,
      }}
      components={{
        Root: ({ className, rootRef, ...props }) => {
          return (
            <div
              data-slot="calendar"
              ref={rootRef}
              className={cn(className)}
              {...props}
            />
          )
        },
        Chevron: ({ className, orientation, ...props }) => {
          if (orientation === "left") {
            return (
              <ChevronLeftIcon className={cn("size-4", className)} {...props} />
            )
          }

          if (orientation === "right") {
            return (
              <ChevronRightIcon className={cn("size-4", className)} {...props} />
            )
          }

          return (
            <ChevronDownIcon className={cn("size-4", className)} {...props} />
          )
        },
        DayButton: ({ ...props }) => (
          <CalendarDayButton locale={locale} {...props} />
        ),
        WeekNumber: ({ children, ...props }) => {
          return (
            <td {...props}>
              <div className="flex size-(--cell-size) items-center justify-center text-center">
                {children}
              </div>
            </td>
          )
        },
        ...components,
      }}
      {...props}
    />
  )
}

function CalendarDayButton({
  className,
  day,
  modifiers,
  locale,
  ...props
}: React.ComponentProps<typeof DayButton> & { locale?: Partial<Locale> }) {
  const defaultClassNames = getDefaultClassNames()

  const ref = React.useRef<HTMLButtonElement>(null)
  React.useEffect(() => {
    if (modifiers.focused) ref.current?.focus()
  }, [modifiers.focused])

  return (
    <Button
      variant="ghost"
      size="icon"
      data-day={day.date.toLocaleDateString(locale?.code)}
      data-selected-single={
        modifiers.selected &&
        !modifiers.range_start &&
        !modifiers.range_end &&
        !modifiers.range_middle
      }
      data-range-start={modifiers.range_start}
      data-range-end={modifiers.range_end}
      data-range-middle={modifiers.range_middle}
      className={cn(
        "relative isolate z-10 flex aspect-square size-auto w-full min-w-(--cell-size) flex-col gap-1 border-0 leading-none font-normal group-data-[focused=true]/day:relative group-data-[focused=true]/day:z-10 group-data-[focused=true]/day:border-ring group-data-[focused=true]/day:ring-[3px] group-data-[focused=true]/day:ring-ring/50 data-[range-end=true]:rounded-(--cell-radius) data-[range-end=true]:rounded-r-(--cell-radius) data-[range-end=true]:bg-primary data-[range-end=true]:text-primary-foreground data-[range-middle=true]:rounded-none data-[range-middle=true]:bg-muted data-[range-middle=true]:text-foreground data-[range-start=true]:rounded-(--cell-radius) data-[range-start=true]:rounded-l-(--cell-radius) data-[range-start=true]:bg-primary data-[range-start=true]:text-primary-foreground data-[selected-single=true]:bg-primary data-[selected-single=true]:text-primary-foreground dark:hover:text-foreground [&>span]:text-xs [&>span]:opacity-70",
        defaultClassNames.day,
        className
      )}
      {...props}
    />
  )
}

export { Calendar, CalendarDayButton }
```

---

## `frontend/src/components/ui/card.tsx`

```tsx
import * as React from "react"

import { cn } from "@/lib/utils"

function Card({
  className,
  size = "default",
  ...props
}: React.ComponentProps<"div"> & { size?: "default" | "sm" }) {
  return (
    <div
      data-slot="card"
      data-size={size}
      className={cn(
        "group/card flex flex-col gap-(--card-spacing) overflow-hidden rounded-xl bg-card py-(--card-spacing) text-sm text-card-foreground ring-1 ring-foreground/10 [--card-spacing:--spacing(4)] has-data-[slot=card-footer]:pb-0 has-[>img:first-child]:pt-0 data-[size=sm]:[--card-spacing:--spacing(3)] data-[size=sm]:has-data-[slot=card-footer]:pb-0 *:[img:first-child]:rounded-t-xl *:[img:last-child]:rounded-b-xl",
        className
      )}
      {...props}
    />
  )
}

function CardHeader({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="card-header"
      className={cn(
        "group/card-header @container/card-header grid auto-rows-min items-start gap-1 rounded-t-xl px-(--card-spacing) has-data-[slot=card-action]:grid-cols-[1fr_auto] has-data-[slot=card-description]:grid-rows-[auto_auto] [.border-b]:pb-(--card-spacing)",
        className
      )}
      {...props}
    />
  )
}

function CardTitle({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="card-title"
      className={cn(
        "font-heading text-base leading-snug font-medium group-data-[size=sm]/card:text-sm",
        className
      )}
      {...props}
    />
  )
}

function CardDescription({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="card-description"
      className={cn("text-sm text-muted-foreground", className)}
      {...props}
    />
  )
}

function CardAction({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="card-action"
      className={cn(
        "col-start-2 row-span-2 row-start-1 self-start justify-self-end",
        className
      )}
      {...props}
    />
  )
}

function CardContent({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="card-content"
      className={cn("px-(--card-spacing)", className)}
      {...props}
    />
  )
}

function CardFooter({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="card-footer"
      className={cn(
        "flex items-center rounded-b-xl border-t bg-muted/50 p-(--card-spacing)",
        className
      )}
      {...props}
    />
  )
}

export {
  Card,
  CardHeader,
  CardFooter,
  CardTitle,
  CardAction,
  CardDescription,
  CardContent,
}
```

---

## `frontend/src/components/ui/carousel.tsx`

```tsx
"use client"

import * as React from "react"
import useEmblaCarousel, {
  type UseEmblaCarouselType,
} from "embla-carousel-react"

import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import { ChevronLeftIcon, ChevronRightIcon } from "lucide-react"

type CarouselApi = UseEmblaCarouselType[1]
type UseCarouselParameters = Parameters<typeof useEmblaCarousel>
type CarouselOptions = UseCarouselParameters[0]
type CarouselPlugin = UseCarouselParameters[1]

type CarouselProps = {
  opts?: CarouselOptions
  plugins?: CarouselPlugin
  orientation?: "horizontal" | "vertical"
  setApi?: (api: CarouselApi) => void
}

type CarouselContextProps = {
  carouselRef: ReturnType<typeof useEmblaCarousel>[0]
  api: ReturnType<typeof useEmblaCarousel>[1]
  scrollPrev: () => void
  scrollNext: () => void
  canScrollPrev: boolean
  canScrollNext: boolean
} & CarouselProps

const CarouselContext = React.createContext<CarouselContextProps | null>(null)

function useCarousel() {
  const context = React.useContext(CarouselContext)

  if (!context) {
    throw new Error("useCarousel must be used within a <Carousel />")
  }

  return context
}

function Carousel({
  orientation = "horizontal",
  opts,
  setApi,
  plugins,
  className,
  children,
  ...props
}: React.ComponentProps<"div"> & CarouselProps) {
  const [carouselRef, api] = useEmblaCarousel(
    {
      ...opts,
      axis: orientation === "horizontal" ? "x" : "y",
    },
    plugins
  )
  const [canScrollPrev, setCanScrollPrev] = React.useState(false)
  const [canScrollNext, setCanScrollNext] = React.useState(false)

  const onSelect = React.useCallback((api: CarouselApi) => {
    if (!api) return
    setCanScrollPrev(api.canScrollPrev())
    setCanScrollNext(api.canScrollNext())
  }, [])

  const scrollPrev = React.useCallback(() => {
    api?.scrollPrev()
  }, [api])

  const scrollNext = React.useCallback(() => {
    api?.scrollNext()
  }, [api])

  const handleKeyDown = React.useCallback(
    (event: React.KeyboardEvent<HTMLDivElement>) => {
      if (event.key === "ArrowLeft") {
        event.preventDefault()
        scrollPrev()
      } else if (event.key === "ArrowRight") {
        event.preventDefault()
        scrollNext()
      }
    },
    [scrollPrev, scrollNext]
  )

  React.useEffect(() => {
    if (!api || !setApi) return
    setApi(api)
  }, [api, setApi])

  React.useEffect(() => {
    if (!api) return
    onSelect(api)
    api.on("reInit", onSelect)
    api.on("select", onSelect)

    return () => {
      api?.off("select", onSelect)
    }
  }, [api, onSelect])

  return (
    <CarouselContext.Provider
      value={{
        carouselRef,
        api: api,
        opts,
        orientation:
          orientation || (opts?.axis === "y" ? "vertical" : "horizontal"),
        scrollPrev,
        scrollNext,
        canScrollPrev,
        canScrollNext,
      }}
    >
      <div
        onKeyDownCapture={handleKeyDown}
        className={cn("relative", className)}
        role="region"
        aria-roledescription="carousel"
        data-slot="carousel"
        {...props}
      >
        {children}
      </div>
    </CarouselContext.Provider>
  )
}

function CarouselContent({ className, ...props }: React.ComponentProps<"div">) {
  const { carouselRef, orientation } = useCarousel()

  return (
    <div
      ref={carouselRef}
      className="overflow-hidden"
      data-slot="carousel-content"
    >
      <div
        className={cn(
          "flex",
          orientation === "horizontal" ? "-ml-4" : "-mt-4 flex-col",
          className
        )}
        {...props}
      />
    </div>
  )
}

function CarouselItem({ className, ...props }: React.ComponentProps<"div">) {
  const { orientation } = useCarousel()

  return (
    <div
      role="group"
      aria-roledescription="slide"
      data-slot="carousel-item"
      className={cn(
        "min-w-0 shrink-0 grow-0 basis-full",
        orientation === "horizontal" ? "pl-4" : "pt-4",
        className
      )}
      {...props}
    />
  )
}

function CarouselPrevious({
  className,
  variant = "outline",
  size = "icon-sm",
  ...props
}: React.ComponentProps<typeof Button>) {
  const { orientation, scrollPrev, canScrollPrev } = useCarousel()

  return (
    <Button
      data-slot="carousel-previous"
      variant={variant}
      size={size}
      className={cn(
        "absolute touch-manipulation rounded-full",
        orientation === "horizontal"
          ? "inset-y-0 -left-12 my-auto"
          : "-top-12 left-1/2 -translate-x-1/2 rotate-90",
        className
      )}
      disabled={!canScrollPrev}
      onClick={scrollPrev}
      {...props}
    >
      <ChevronLeftIcon />
      <span className="sr-only">Previous slide</span>
    </Button>
  )
}

function CarouselNext({
  className,
  variant = "outline",
  size = "icon-sm",
  ...props
}: React.ComponentProps<typeof Button>) {
  const { orientation, scrollNext, canScrollNext } = useCarousel()

  return (
    <Button
      data-slot="carousel-next"
      variant={variant}
      size={size}
      className={cn(
        "absolute touch-manipulation rounded-full",
        orientation === "horizontal"
          ? "inset-y-0 -right-12 my-auto"
          : "-bottom-12 left-1/2 -translate-x-1/2 rotate-90",
        className
      )}
      disabled={!canScrollNext}
      onClick={scrollNext}
      {...props}
    >
      <ChevronRightIcon />
      <span className="sr-only">Next slide</span>
    </Button>
  )
}

export {
  type CarouselApi,
  Carousel,
  CarouselContent,
  CarouselItem,
  CarouselPrevious,
  CarouselNext,
  useCarousel,
}
```

---

## `frontend/src/components/ui/chart.tsx`

```tsx
"use client"

import * as React from "react"
import * as RechartsPrimitive from "recharts"
import type { TooltipValueType } from "recharts"

import { cn } from "@/lib/utils"

// Format: { THEME_NAME: CSS_SELECTOR }
const THEMES = { light: "", dark: ".dark" } as const

const INITIAL_DIMENSION = { width: 320, height: 200 } as const
type TooltipNameType = number | string

export type ChartConfig = Record<
  string,
  {
    label?: React.ReactNode
    icon?: React.ComponentType
  } & (
    | { color?: string; theme?: never }
    | { color?: never; theme: Record<keyof typeof THEMES, string> }
  )
>

type ChartContextProps = {
  config: ChartConfig
}

const ChartContext = React.createContext<ChartContextProps | null>(null)

function useChart() {
  const context = React.useContext(ChartContext)

  if (!context) {
    throw new Error("useChart must be used within a <ChartContainer />")
  }

  return context
}

function ChartContainer({
  id,
  className,
  children,
  config,
  initialDimension = INITIAL_DIMENSION,
  ...props
}: React.ComponentProps<"div"> & {
  config: ChartConfig
  children: React.ComponentProps<
    typeof RechartsPrimitive.ResponsiveContainer
  >["children"]
  initialDimension?: {
    width: number
    height: number
  }
}) {
  const uniqueId = React.useId()
  const chartId = `chart-${id ?? uniqueId.replace(/:/g, "")}`

  return (
    <ChartContext.Provider value={{ config }}>
      <div
        data-slot="chart"
        data-chart={chartId}
        className={cn(
          "flex aspect-video justify-center text-xs [&_.recharts-cartesian-axis-tick_text]:fill-muted-foreground [&_.recharts-cartesian-grid_line[stroke='#ccc']]:stroke-border/50 [&_.recharts-curve.recharts-tooltip-cursor]:stroke-border [&_.recharts-dot[stroke='#fff']]:stroke-transparent [&_.recharts-layer]:outline-hidden [&_.recharts-polar-grid_[stroke='#ccc']]:stroke-border [&_.recharts-radial-bar-background-sector]:fill-muted [&_.recharts-rectangle.recharts-tooltip-cursor]:fill-muted [&_.recharts-reference-line_[stroke='#ccc']]:stroke-border [&_.recharts-sector]:outline-hidden [&_.recharts-sector[stroke='#fff']]:stroke-transparent [&_.recharts-surface]:outline-hidden",
          className
        )}
        {...props}
      >
        <ChartStyle id={chartId} config={config} />
        <RechartsPrimitive.ResponsiveContainer
          initialDimension={initialDimension}
        >
          {children}
        </RechartsPrimitive.ResponsiveContainer>
      </div>
    </ChartContext.Provider>
  )
}

const ChartStyle = ({ id, config }: { id: string; config: ChartConfig }) => {
  const colorConfig = Object.entries(config).filter(
    ([, config]) => config.theme ?? config.color
  )

  if (!colorConfig.length) {
    return null
  }

  return (
    <style
      dangerouslySetInnerHTML={{
        __html: Object.entries(THEMES)
          .map(
            ([theme, prefix]) => `
${prefix} [data-chart=${id}] {
${colorConfig
  .map(([key, itemConfig]) => {
    const color =
      itemConfig.theme?.[theme as keyof typeof itemConfig.theme] ??
      itemConfig.color
    return color ? `  --color-${key}: ${color};` : null
  })
  .join("\n")}
}
`
          )
          .join("\n"),
      }}
    />
  )
}

const ChartTooltip = RechartsPrimitive.Tooltip

function ChartTooltipContent({
  active,
  payload,
  className,
  indicator = "dot",
  hideLabel = false,
  hideIndicator = false,
  label,
  labelFormatter,
  labelClassName,
  formatter,
  color,
  nameKey,
  labelKey,
}: React.ComponentProps<typeof RechartsPrimitive.Tooltip> &
  React.ComponentProps<"div"> & {
    hideLabel?: boolean
    hideIndicator?: boolean
    indicator?: "line" | "dot" | "dashed"
    nameKey?: string
    labelKey?: string
  } & Omit<
    RechartsPrimitive.DefaultTooltipContentProps<
      TooltipValueType,
      TooltipNameType
    >,
    "accessibilityLayer"
  >) {
  const { config } = useChart()

  const tooltipLabel = React.useMemo(() => {
    if (hideLabel || !payload?.length) {
      return null
    }

    const [item] = payload
    const key = `${labelKey ?? item?.dataKey ?? item?.name ?? "value"}`
    const itemConfig = getPayloadConfigFromPayload(config, item, key)
    const value =
      !labelKey && typeof label === "string"
        ? (config[label]?.label ?? label)
        : itemConfig?.label

    if (labelFormatter) {
      return (
        <div className={cn("font-medium", labelClassName)}>
          {labelFormatter(value, payload)}
        </div>
      )
    }

    if (!value) {
      return null
    }

    return <div className={cn("font-medium", labelClassName)}>{value}</div>
  }, [
    label,
    labelFormatter,
    payload,
    hideLabel,
    labelClassName,
    config,
    labelKey,
  ])

  if (!active || !payload?.length) {
    return null
  }

  const nestLabel = payload.length === 1 && indicator !== "dot"

  return (
    <div
      className={cn(
        "grid min-w-32 items-start gap-1.5 rounded-lg border border-border/50 bg-background px-2.5 py-1.5 text-xs shadow-xl",
        className
      )}
    >
      {!nestLabel ? tooltipLabel : null}
      <div className="grid gap-1.5">
        {payload
          .filter((item) => item.type !== "none")
          .map((item, index) => {
            const key = `${nameKey ?? item.name ?? item.dataKey ?? "value"}`
            const itemConfig = getPayloadConfigFromPayload(config, item, key)
            const indicatorColor = color ?? item.payload?.fill ?? item.color

            return (
              <div
                key={index}
                className={cn(
                  "flex w-full flex-wrap items-stretch gap-2 [&>svg]:h-2.5 [&>svg]:w-2.5 [&>svg]:text-muted-foreground",
                  indicator === "dot" && "items-center"
                )}
              >
                {formatter && item?.value !== undefined && item.name ? (
                  formatter(item.value, item.name, item, index, item.payload)
                ) : (
                  <>
                    {itemConfig?.icon ? (
                      <itemConfig.icon />
                    ) : (
                      !hideIndicator && (
                        <div
                          className={cn(
                            "shrink-0 rounded-[2px] border-(--color-border) bg-(--color-bg)",
                            {
                              "h-2.5 w-2.5": indicator === "dot",
                              "w-1": indicator === "line",
                              "w-0 border-[1.5px] border-dashed bg-transparent":
                                indicator === "dashed",
                              "my-0.5": nestLabel && indicator === "dashed",
                            }
                          )}
                          style={
                            {
                              "--color-bg": indicatorColor,
                              "--color-border": indicatorColor,
                            } as React.CSSProperties
                          }
                        />
                      )
                    )}
                    <div
                      className={cn(
                        "flex flex-1 justify-between leading-none",
                        nestLabel ? "items-end" : "items-center"
                      )}
                    >
                      <div className="grid gap-1.5">
                        {nestLabel ? tooltipLabel : null}
                        <span className="text-muted-foreground">
                          {itemConfig?.label ?? item.name}
                        </span>
                      </div>
                      {item.value != null && (
                        <span className="font-mono font-medium text-foreground tabular-nums">
                          {typeof item.value === "number"
                            ? item.value.toLocaleString()
                            : String(item.value)}
                        </span>
                      )}
                    </div>
                  </>
                )}
              </div>
            )
          })}
      </div>
    </div>
  )
}

const ChartLegend = RechartsPrimitive.Legend

function ChartLegendContent({
  className,
  hideIcon = false,
  payload,
  verticalAlign = "bottom",
  nameKey,
}: React.ComponentProps<"div"> & {
  hideIcon?: boolean
  nameKey?: string
} & RechartsPrimitive.DefaultLegendContentProps) {
  const { config } = useChart()

  if (!payload?.length) {
    return null
  }

  return (
    <div
      className={cn(
        "flex items-center justify-center gap-4",
        verticalAlign === "top" ? "pb-3" : "pt-3",
        className
      )}
    >
      {payload
        .filter((item) => item.type !== "none")
        .map((item, index) => {
          const key = `${nameKey ?? item.dataKey ?? "value"}`
          const itemConfig = getPayloadConfigFromPayload(config, item, key)

          return (
            <div
              key={index}
              className={cn(
                "flex items-center gap-1.5 [&>svg]:h-3 [&>svg]:w-3 [&>svg]:text-muted-foreground"
              )}
            >
              {itemConfig?.icon && !hideIcon ? (
                <itemConfig.icon />
              ) : (
                <div
                  className="h-2 w-2 shrink-0 rounded-[2px]"
                  style={{
                    backgroundColor: item.color,
                  }}
                />
              )}
              {itemConfig?.label}
            </div>
          )
        })}
    </div>
  )
}

function getPayloadConfigFromPayload(
  config: ChartConfig,
  payload: unknown,
  key: string
) {
  if (typeof payload !== "object" || payload === null) {
    return undefined
  }

  const payloadPayload =
    "payload" in payload &&
    typeof payload.payload === "object" &&
    payload.payload !== null
      ? payload.payload
      : undefined

  let configLabelKey: string = key

  if (
    key in payload &&
    typeof payload[key as keyof typeof payload] === "string"
  ) {
    configLabelKey = payload[key as keyof typeof payload] as string
  } else if (
    payloadPayload &&
    key in payloadPayload &&
    typeof payloadPayload[key as keyof typeof payloadPayload] === "string"
  ) {
    configLabelKey = payloadPayload[
      key as keyof typeof payloadPayload
    ] as string
  }

  return configLabelKey in config ? config[configLabelKey] : config[key]
}

export {
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
  ChartLegend,
  ChartLegendContent,
  ChartStyle,
}
```

---

## `frontend/src/components/ui/checkbox.tsx`

```tsx
"use client"

import { Checkbox as CheckboxPrimitive } from "@base-ui/react/checkbox"

import { cn } from "@/lib/utils"
import { CheckIcon } from "lucide-react"

function Checkbox({ className, ...props }: CheckboxPrimitive.Root.Props) {
  return (
    <CheckboxPrimitive.Root
      data-slot="checkbox"
      className={cn(
        "peer relative flex size-4 shrink-0 items-center justify-center rounded-[4px] border border-input transition-colors outline-none group-has-disabled/field:opacity-50 after:absolute after:-inset-x-3 after:-inset-y-2 focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-3 aria-invalid:ring-destructive/20 aria-invalid:aria-checked:border-primary dark:bg-input/30 dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/40 data-checked:border-primary data-checked:bg-primary data-checked:text-primary-foreground dark:data-checked:bg-primary",
        className
      )}
      {...props}
    >
      <CheckboxPrimitive.Indicator
        data-slot="checkbox-indicator"
        className="grid place-content-center text-current transition-none [&>svg]:size-3.5"
      >
        <CheckIcon
        />
      </CheckboxPrimitive.Indicator>
    </CheckboxPrimitive.Root>
  )
}

export { Checkbox }
```

---

## `frontend/src/components/ui/collapsible.tsx`

```tsx
"use client";

import { Collapsible as CollapsiblePrimitive } from "@base-ui/react/collapsible";
import { cn } from "@/lib/utils";

function Collapsible({ ...props }: CollapsiblePrimitive.Root.Props) {
  return <CollapsiblePrimitive.Root data-slot="collapsible" {...props} />;
}

function CollapsibleTrigger({ className, ...props }: CollapsiblePrimitive.Trigger.Props) {
  return (
    <CollapsiblePrimitive.Trigger
      data-slot="collapsible-trigger"
      className={cn("group/collapsible-trigger transition-all outline-none", className)}
      {...props}
    />
  );
}

function CollapsibleContent({ className, children, ...props }: CollapsiblePrimitive.Panel.Props) {
  return (
    <CollapsiblePrimitive.Panel
      data-slot="collapsible-content"
      className="grid text-sm transition-[grid-template-rows,opacity] duration-200 ease-out data-open:grid-rows-[1fr] data-open:opacity-100 data-closed:grid-rows-[0fr] data-closed:opacity-0 data-ending-style:grid-rows-[0fr] data-starting-style:grid-rows-[0fr]"
      {...props}
    >
      <div className={cn("overflow-hidden min-h-0 w-full", className)}>
        {children}
      </div>
    </CollapsiblePrimitive.Panel>
  );
}

export { Collapsible, CollapsibleTrigger, CollapsibleContent };
```

---

## `frontend/src/components/ui/combobox.tsx`

```tsx
"use client"

import * as React from "react"
import { Combobox as ComboboxPrimitive } from "@base-ui/react"

import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupInput,
} from "@/components/ui/input-group"
import { ChevronDownIcon, XIcon, CheckIcon } from "lucide-react"

const Combobox = ComboboxPrimitive.Root

function ComboboxValue({ ...props }: ComboboxPrimitive.Value.Props) {
  return <ComboboxPrimitive.Value data-slot="combobox-value" {...props} />
}

function ComboboxTrigger({
  className,
  children,
  ...props
}: ComboboxPrimitive.Trigger.Props) {
  return (
    <ComboboxPrimitive.Trigger
      data-slot="combobox-trigger"
      className={cn("[&_svg:not([class*='size-'])]:size-4", className)}
      {...props}
    >
      {children}
      <ChevronDownIcon className="pointer-events-none size-4 text-muted-foreground" />
    </ComboboxPrimitive.Trigger>
  )
}

function ComboboxClear({ className, ...props }: ComboboxPrimitive.Clear.Props) {
  return (
    <ComboboxPrimitive.Clear
      data-slot="combobox-clear"
      render={<InputGroupButton variant="ghost" size="icon-xs" />}
      className={cn(className)}
      {...props}
    >
      <XIcon className="pointer-events-none" />
    </ComboboxPrimitive.Clear>
  )
}

function ComboboxInput({
  className,
  children,
  disabled = false,
  showTrigger = true,
  showClear = false,
  ...props
}: ComboboxPrimitive.Input.Props & {
  showTrigger?: boolean
  showClear?: boolean
}) {
  return (
    <InputGroup className={cn("w-auto", className)}>
      <ComboboxPrimitive.Input
        render={<InputGroupInput disabled={disabled} />}
        {...props}
      />
      <InputGroupAddon align="inline-end">
        {showTrigger && (
          <InputGroupButton
            size="icon-xs"
            variant="ghost"
            render={<ComboboxTrigger />}
            data-slot="input-group-button"
            className="group-has-data-[slot=combobox-clear]/input-group:hidden data-pressed:bg-transparent"
            disabled={disabled}
          />
        )}
        {showClear && <ComboboxClear disabled={disabled} />}
      </InputGroupAddon>
      {children}
    </InputGroup>
  )
}

function ComboboxContent({
  className,
  side = "bottom",
  sideOffset = 6,
  align = "start",
  alignOffset = 0,
  anchor,
  ...props
}: ComboboxPrimitive.Popup.Props &
  Pick<
    ComboboxPrimitive.Positioner.Props,
    "side" | "align" | "sideOffset" | "alignOffset" | "anchor"
  >) {
  return (
    <ComboboxPrimitive.Portal>
      <ComboboxPrimitive.Positioner
        side={side}
        sideOffset={sideOffset}
        align={align}
        alignOffset={alignOffset}
        anchor={anchor}
        className="isolate z-50"
      >
        <ComboboxPrimitive.Popup
          data-slot="combobox-content"
          data-chips={!!anchor}
          className={cn("group/combobox-content relative max-h-(--available-height) w-(--anchor-width) max-w-(--available-width) min-w-[calc(var(--anchor-width)+--spacing(7))] origin-(--transform-origin) overflow-hidden rounded-lg bg-popover text-popover-foreground shadow-md ring-1 ring-foreground/10 duration-100 data-[chips=true]:min-w-(--anchor-width) data-[side=bottom]:slide-in-from-top-2 data-[side=inline-end]:slide-in-from-left-2 data-[side=inline-start]:slide-in-from-right-2 data-[side=left]:slide-in-from-right-2 data-[side=right]:slide-in-from-left-2 data-[side=top]:slide-in-from-bottom-2 *:data-[slot=input-group]:m-1 *:data-[slot=input-group]:mb-0 *:data-[slot=input-group]:h-8 *:data-[slot=input-group]:border-input/30 *:data-[slot=input-group]:bg-input/30 *:data-[slot=input-group]:shadow-none data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:fade-out-0 data-closed:zoom-out-95", className )}
          {...props}
        />
      </ComboboxPrimitive.Positioner>
    </ComboboxPrimitive.Portal>
  )
}

function ComboboxList({ className, ...props }: ComboboxPrimitive.List.Props) {
  return (
    <ComboboxPrimitive.List
      data-slot="combobox-list"
      className={cn(
        "no-scrollbar max-h-[min(calc(--spacing(72)---spacing(9)),calc(var(--available-height)---spacing(9)))] scroll-py-1 overflow-y-auto overscroll-contain p-1 data-empty:p-0",
        className
      )}
      {...props}
    />
  )
}

function ComboboxItem({
  className,
  children,
  ...props
}: ComboboxPrimitive.Item.Props) {
  return (
    <ComboboxPrimitive.Item
      data-slot="combobox-item"
      className={cn(
        "relative flex w-full cursor-default items-center gap-2 rounded-md py-1 pr-8 pl-1.5 text-sm outline-hidden select-none data-highlighted:bg-accent data-highlighted:text-accent-foreground not-data-[variant=destructive]:data-highlighted:**:text-accent-foreground data-disabled:pointer-events-none data-disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
        className
      )}
      {...props}
    >
      {children}
      <ComboboxPrimitive.ItemIndicator
        render={
          <span className="pointer-events-none absolute right-2 flex size-4 items-center justify-center" />
        }
      >
        <CheckIcon className="pointer-events-none" />
      </ComboboxPrimitive.ItemIndicator>
    </ComboboxPrimitive.Item>
  )
}

function ComboboxGroup({ className, ...props }: ComboboxPrimitive.Group.Props) {
  return (
    <ComboboxPrimitive.Group
      data-slot="combobox-group"
      className={cn(className)}
      {...props}
    />
  )
}

function ComboboxLabel({
  className,
  ...props
}: ComboboxPrimitive.GroupLabel.Props) {
  return (
    <ComboboxPrimitive.GroupLabel
      data-slot="combobox-label"
      className={cn("px-2 py-1.5 text-xs text-muted-foreground", className)}
      {...props}
    />
  )
}

function ComboboxCollection({ ...props }: ComboboxPrimitive.Collection.Props) {
  return (
    <ComboboxPrimitive.Collection data-slot="combobox-collection" {...props} />
  )
}

function ComboboxEmpty({ className, ...props }: ComboboxPrimitive.Empty.Props) {
  return (
    <ComboboxPrimitive.Empty
      data-slot="combobox-empty"
      className={cn(
        "hidden w-full justify-center py-2 text-center text-sm text-muted-foreground group-data-empty/combobox-content:flex",
        className
      )}
      {...props}
    />
  )
}

function ComboboxSeparator({
  className,
  ...props
}: ComboboxPrimitive.Separator.Props) {
  return (
    <ComboboxPrimitive.Separator
      data-slot="combobox-separator"
      className={cn("-mx-1 my-1 h-px bg-border", className)}
      {...props}
    />
  )
}

function ComboboxChips({
  className,
  ...props
}: React.ComponentPropsWithRef<typeof ComboboxPrimitive.Chips> &
  ComboboxPrimitive.Chips.Props) {
  return (
    <ComboboxPrimitive.Chips
      data-slot="combobox-chips"
      className={cn(
        "flex min-h-8 flex-wrap items-center gap-1 rounded-lg border border-input bg-transparent bg-clip-padding px-2.5 py-1 text-sm transition-colors focus-within:border-ring focus-within:ring-3 focus-within:ring-ring/50 has-aria-invalid:border-destructive has-aria-invalid:ring-3 has-aria-invalid:ring-destructive/20 has-data-[slot=combobox-chip]:px-1 dark:bg-input/30 dark:has-aria-invalid:border-destructive/50 dark:has-aria-invalid:ring-destructive/40",
        className
      )}
      {...props}
    />
  )
}

function ComboboxChip({
  className,
  children,
  showRemove = true,
  ...props
}: ComboboxPrimitive.Chip.Props & {
  showRemove?: boolean
}) {
  return (
    <ComboboxPrimitive.Chip
      data-slot="combobox-chip"
      className={cn(
        "flex h-[calc(--spacing(5.25))] w-fit items-center justify-center gap-1 rounded-sm bg-muted px-1.5 text-xs font-medium whitespace-nowrap text-foreground has-disabled:pointer-events-none has-disabled:cursor-not-allowed has-disabled:opacity-50 has-data-[slot=combobox-chip-remove]:pr-0",
        className
      )}
      {...props}
    >
      {children}
      {showRemove && (
        <ComboboxPrimitive.ChipRemove
          render={<Button variant="ghost" size="icon-xs" />}
          className="-ml-1 opacity-50 hover:opacity-100"
          data-slot="combobox-chip-remove"
        >
          <XIcon className="pointer-events-none" />
        </ComboboxPrimitive.ChipRemove>
      )}
    </ComboboxPrimitive.Chip>
  )
}

function ComboboxChipsInput({
  className,
  ...props
}: ComboboxPrimitive.Input.Props) {
  return (
    <ComboboxPrimitive.Input
      data-slot="combobox-chip-input"
      className={cn("min-w-16 flex-1 outline-none", className)}
      {...props}
    />
  )
}

function useComboboxAnchor() {
  return React.useRef<HTMLDivElement | null>(null)
}

export {
  Combobox,
  ComboboxInput,
  ComboboxContent,
  ComboboxList,
  ComboboxItem,
  ComboboxGroup,
  ComboboxLabel,
  ComboboxCollection,
  ComboboxEmpty,
  ComboboxSeparator,
  ComboboxChips,
  ComboboxChip,
  ComboboxChipsInput,
  ComboboxTrigger,
  ComboboxValue,
  useComboboxAnchor,
}
```

---

## `frontend/src/components/ui/command.tsx`

```tsx
"use client"

import * as React from "react"
import { Command as CommandPrimitive } from "cmdk"

import { cn } from "@/lib/utils"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  InputGroup,
  InputGroupAddon,
} from "@/components/ui/input-group"
import { SearchIcon, CheckIcon } from "lucide-react"

function Command({
  className,
  ...props
}: React.ComponentProps<typeof CommandPrimitive>) {
  return (
    <CommandPrimitive
      data-slot="command"
      className={cn(
        "flex size-full flex-col overflow-hidden rounded-xl! bg-popover p-1 text-popover-foreground",
        className
      )}
      {...props}
    />
  )
}

function CommandDialog({
  title = "Command Palette",
  description = "Search for a command to run...",
  children,
  className,
  showCloseButton = false,
  ...props
}: Omit<React.ComponentProps<typeof Dialog>, "children"> & {
  title?: string
  description?: string
  className?: string
  showCloseButton?: boolean
  children: React.ReactNode
}) {
  return (
    <Dialog {...props}>
      <DialogHeader className="sr-only">
        <DialogTitle>{title}</DialogTitle>
        <DialogDescription>{description}</DialogDescription>
      </DialogHeader>
      <DialogContent
        className={cn(
          "top-1/3 translate-y-0 overflow-hidden rounded-xl! p-0",
          className
        )}
        showCloseButton={showCloseButton}
      >
        {children}
      </DialogContent>
    </Dialog>
  )
}

function CommandInput({
  className,
  ...props
}: React.ComponentProps<typeof CommandPrimitive.Input>) {
  return (
    <div data-slot="command-input-wrapper" className="p-1 pb-0">
      <InputGroup className="h-8! rounded-lg! border-input/30 bg-input/30 shadow-none! *:data-[slot=input-group-addon]:pl-2!">
        <CommandPrimitive.Input
          data-slot="command-input"
          className={cn(
            "w-full text-sm outline-hidden disabled:cursor-not-allowed disabled:opacity-50",
            className
          )}
          {...props}
        />
        <InputGroupAddon>
          <SearchIcon className="size-4 shrink-0 opacity-50" />
        </InputGroupAddon>
      </InputGroup>
    </div>
  )
}

function CommandList({
  className,
  ...props
}: React.ComponentProps<typeof CommandPrimitive.List>) {
  return (
    <CommandPrimitive.List
      data-slot="command-list"
      className={cn(
        "no-scrollbar max-h-72 scroll-py-1 overflow-x-hidden overflow-y-auto outline-none",
        className
      )}
      {...props}
    />
  )
}

function CommandEmpty({
  className,
  ...props
}: React.ComponentProps<typeof CommandPrimitive.Empty>) {
  return (
    <CommandPrimitive.Empty
      data-slot="command-empty"
      className={cn("py-6 text-center text-sm", className)}
      {...props}
    />
  )
}

function CommandGroup({
  className,
  ...props
}: React.ComponentProps<typeof CommandPrimitive.Group>) {
  return (
    <CommandPrimitive.Group
      data-slot="command-group"
      className={cn(
        "overflow-hidden p-1 text-foreground **:[[cmdk-group-heading]]:px-2 **:[[cmdk-group-heading]]:py-1.5 **:[[cmdk-group-heading]]:text-xs **:[[cmdk-group-heading]]:font-medium **:[[cmdk-group-heading]]:text-muted-foreground",
        className
      )}
      {...props}
    />
  )
}

function CommandSeparator({
  className,
  ...props
}: React.ComponentProps<typeof CommandPrimitive.Separator>) {
  return (
    <CommandPrimitive.Separator
      data-slot="command-separator"
      className={cn("-mx-1 h-px bg-border", className)}
      {...props}
    />
  )
}

function CommandItem({
  className,
  children,
  ...props
}: React.ComponentProps<typeof CommandPrimitive.Item>) {
  return (
    <CommandPrimitive.Item
      data-slot="command-item"
      className={cn(
        "group/command-item relative flex cursor-default items-center gap-2 rounded-sm px-2 py-1.5 text-sm outline-hidden select-none in-data-[slot=dialog-content]:rounded-lg! data-[disabled=true]:pointer-events-none data-[disabled=true]:opacity-50 data-selected:bg-muted data-selected:text-foreground [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4 data-selected:*:[svg]:text-foreground",
        className
      )}
      {...props}
    >
      {children}
      <CheckIcon className="ml-auto opacity-0 group-has-data-[slot=command-shortcut]/command-item:hidden group-data-[checked=true]/command-item:opacity-100" />
    </CommandPrimitive.Item>
  )
}

function CommandShortcut({
  className,
  ...props
}: React.ComponentProps<"span">) {
  return (
    <span
      data-slot="command-shortcut"
      className={cn(
        "ml-auto text-xs tracking-widest text-muted-foreground group-data-selected/command-item:text-foreground",
        className
      )}
      {...props}
    />
  )
}

export {
  Command,
  CommandDialog,
  CommandInput,
  CommandList,
  CommandEmpty,
  CommandGroup,
  CommandItem,
  CommandShortcut,
  CommandSeparator,
}
```

---

## `frontend/src/components/ui/context-menu.tsx`

```tsx
"use client"

import * as React from "react"
import { ContextMenu as ContextMenuPrimitive } from "@base-ui/react/context-menu"

import { cn } from "@/lib/utils"
import { ChevronRightIcon, CheckIcon } from "lucide-react"

function ContextMenu({ ...props }: ContextMenuPrimitive.Root.Props) {
  return <ContextMenuPrimitive.Root data-slot="context-menu" {...props} />
}

function ContextMenuPortal({ ...props }: ContextMenuPrimitive.Portal.Props) {
  return (
    <ContextMenuPrimitive.Portal data-slot="context-menu-portal" {...props} />
  )
}

function ContextMenuTrigger({
  className,
  ...props
}: ContextMenuPrimitive.Trigger.Props) {
  return (
    <ContextMenuPrimitive.Trigger
      data-slot="context-menu-trigger"
      className={cn("select-none", className)}
      {...props}
    />
  )
}

function ContextMenuContent({
  className,
  align = "start",
  alignOffset = 4,
  side = "right",
  sideOffset = 0,
  ...props
}: ContextMenuPrimitive.Popup.Props &
  Pick<
    ContextMenuPrimitive.Positioner.Props,
    "align" | "alignOffset" | "side" | "sideOffset"
  >) {
  return (
    <ContextMenuPrimitive.Portal>
      <ContextMenuPrimitive.Positioner
        className="isolate z-50 outline-none"
        align={align}
        alignOffset={alignOffset}
        side={side}
        sideOffset={sideOffset}
      >
        <ContextMenuPrimitive.Popup
          data-slot="context-menu-content"
          className={cn("z-50 max-h-(--available-height) min-w-36 origin-(--transform-origin) overflow-x-hidden overflow-y-auto rounded-lg bg-popover p-1 text-popover-foreground shadow-md ring-1 ring-foreground/10 duration-100 outline-none data-[side=bottom]:slide-in-from-top-2 data-[side=inline-end]:slide-in-from-left-2 data-[side=inline-start]:slide-in-from-right-2 data-[side=left]:slide-in-from-right-2 data-[side=right]:slide-in-from-left-2 data-[side=top]:slide-in-from-bottom-2 data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:fade-out-0 data-closed:zoom-out-95", className )}
          {...props}
        />
      </ContextMenuPrimitive.Positioner>
    </ContextMenuPrimitive.Portal>
  )
}

function ContextMenuGroup({ ...props }: ContextMenuPrimitive.Group.Props) {
  return (
    <ContextMenuPrimitive.Group data-slot="context-menu-group" {...props} />
  )
}

function ContextMenuLabel({
  className,
  inset,
  ...props
}: ContextMenuPrimitive.GroupLabel.Props & {
  inset?: boolean
}) {
  return (
    <ContextMenuPrimitive.GroupLabel
      data-slot="context-menu-label"
      data-inset={inset}
      className={cn(
        "px-1.5 py-1 text-xs font-medium text-muted-foreground data-inset:pl-7",
        className
      )}
      {...props}
    />
  )
}

function ContextMenuItem({
  className,
  inset,
  variant = "default",
  ...props
}: ContextMenuPrimitive.Item.Props & {
  inset?: boolean
  variant?: "default" | "destructive"
}) {
  return (
    <ContextMenuPrimitive.Item
      data-slot="context-menu-item"
      data-inset={inset}
      data-variant={variant}
      className={cn(
        "group/context-menu-item relative flex cursor-default items-center gap-1.5 rounded-md px-1.5 py-1 text-sm outline-hidden select-none focus:bg-accent focus:text-accent-foreground data-inset:pl-7 data-[variant=destructive]:text-destructive data-[variant=destructive]:focus:bg-destructive/10 data-[variant=destructive]:focus:text-destructive dark:data-[variant=destructive]:focus:bg-destructive/20 data-disabled:pointer-events-none data-disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4 focus:*:[svg]:text-accent-foreground data-[variant=destructive]:*:[svg]:text-destructive",
        className
      )}
      {...props}
    />
  )
}

function ContextMenuSub({ ...props }: ContextMenuPrimitive.SubmenuRoot.Props) {
  return (
    <ContextMenuPrimitive.SubmenuRoot data-slot="context-menu-sub" {...props} />
  )
}

function ContextMenuSubTrigger({
  className,
  inset,
  children,
  ...props
}: ContextMenuPrimitive.SubmenuTrigger.Props & {
  inset?: boolean
}) {
  return (
    <ContextMenuPrimitive.SubmenuTrigger
      data-slot="context-menu-sub-trigger"
      data-inset={inset}
      className={cn(
        "flex cursor-default items-center gap-1.5 rounded-md px-1.5 py-1 text-sm outline-hidden select-none focus:bg-accent focus:text-accent-foreground data-inset:pl-7 data-open:bg-accent data-open:text-accent-foreground [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
        className
      )}
      {...props}
    >
      {children}
      <ChevronRightIcon className="ml-auto" />
    </ContextMenuPrimitive.SubmenuTrigger>
  )
}

function ContextMenuSubContent({
  ...props
}: React.ComponentProps<typeof ContextMenuContent>) {
  return (
    <ContextMenuContent
      data-slot="context-menu-sub-content"
      className="shadow-lg"
      side="right"
      {...props}
    />
  )
}

function ContextMenuCheckboxItem({
  className,
  children,
  checked,
  inset,
  ...props
}: ContextMenuPrimitive.CheckboxItem.Props & {
  inset?: boolean
}) {
  return (
    <ContextMenuPrimitive.CheckboxItem
      data-slot="context-menu-checkbox-item"
      data-inset={inset}
      className={cn(
        "relative flex cursor-default items-center gap-1.5 rounded-md py-1 pr-8 pl-1.5 text-sm outline-hidden select-none focus:bg-accent focus:text-accent-foreground data-inset:pl-7 data-disabled:pointer-events-none data-disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
        className
      )}
      checked={checked}
      {...props}
    >
      <span className="pointer-events-none absolute right-2">
        <ContextMenuPrimitive.CheckboxItemIndicator>
          <CheckIcon
          />
        </ContextMenuPrimitive.CheckboxItemIndicator>
      </span>
      {children}
    </ContextMenuPrimitive.CheckboxItem>
  )
}

function ContextMenuRadioGroup({
  ...props
}: ContextMenuPrimitive.RadioGroup.Props) {
  return (
    <ContextMenuPrimitive.RadioGroup
      data-slot="context-menu-radio-group"
      {...props}
    />
  )
}

function ContextMenuRadioItem({
  className,
  children,
  inset,
  ...props
}: ContextMenuPrimitive.RadioItem.Props & {
  inset?: boolean
}) {
  return (
    <ContextMenuPrimitive.RadioItem
      data-slot="context-menu-radio-item"
      data-inset={inset}
      className={cn(
        "relative flex cursor-default items-center gap-1.5 rounded-md py-1 pr-8 pl-1.5 text-sm outline-hidden select-none focus:bg-accent focus:text-accent-foreground data-inset:pl-7 data-disabled:pointer-events-none data-disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
        className
      )}
      {...props}
    >
      <span className="pointer-events-none absolute right-2">
        <ContextMenuPrimitive.RadioItemIndicator>
          <CheckIcon
          />
        </ContextMenuPrimitive.RadioItemIndicator>
      </span>
      {children}
    </ContextMenuPrimitive.RadioItem>
  )
}

function ContextMenuSeparator({
  className,
  ...props
}: ContextMenuPrimitive.Separator.Props) {
  return (
    <ContextMenuPrimitive.Separator
      data-slot="context-menu-separator"
      className={cn("-mx-1 my-1 h-px bg-border", className)}
      {...props}
    />
  )
}

function ContextMenuShortcut({
  className,
  ...props
}: React.ComponentProps<"span">) {
  return (
    <span
      data-slot="context-menu-shortcut"
      className={cn(
        "ml-auto text-xs tracking-widest text-muted-foreground group-focus/context-menu-item:text-accent-foreground",
        className
      )}
      {...props}
    />
  )
}

export {
  ContextMenu,
  ContextMenuTrigger,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuCheckboxItem,
  ContextMenuRadioItem,
  ContextMenuLabel,
  ContextMenuSeparator,
  ContextMenuShortcut,
  ContextMenuGroup,
  ContextMenuPortal,
  ContextMenuSub,
  ContextMenuSubContent,
  ContextMenuSubTrigger,
  ContextMenuRadioGroup,
}
```

---

## `frontend/src/components/ui/dialog.tsx`

```tsx
"use client"

import * as React from "react"
import { Dialog as DialogPrimitive } from "@base-ui/react/dialog"

import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import { XIcon } from "lucide-react"

function Dialog({ ...props }: DialogPrimitive.Root.Props) {
  return <DialogPrimitive.Root data-slot="dialog" {...props} />
}

function DialogTrigger({ ...props }: DialogPrimitive.Trigger.Props) {
  return <DialogPrimitive.Trigger data-slot="dialog-trigger" {...props} />
}

function DialogPortal({ ...props }: DialogPrimitive.Portal.Props) {
  return <DialogPrimitive.Portal data-slot="dialog-portal" {...props} />
}

function DialogClose({ ...props }: DialogPrimitive.Close.Props) {
  return <DialogPrimitive.Close data-slot="dialog-close" {...props} />
}

function DialogOverlay({
  className,
  ...props
}: DialogPrimitive.Backdrop.Props) {
  return (
    <DialogPrimitive.Backdrop
      data-slot="dialog-overlay"
      className={cn(
        "fixed inset-0 isolate z-50 bg-black/10 duration-100 supports-backdrop-filter:backdrop-blur-xs data-open:animate-in data-open:fade-in-0 data-closed:animate-out data-closed:fade-out-0",
        className
      )}
      {...props}
    />
  )
}

function DialogContent({
  className,
  children,
  showCloseButton = true,
  ...props
}: DialogPrimitive.Popup.Props & {
  showCloseButton?: boolean
}) {
  return (
    <DialogPortal>
      <DialogOverlay />
      <DialogPrimitive.Popup
        data-slot="dialog-content"
        className={cn(
          "fixed top-1/2 left-1/2 z-50 grid w-full max-w-[calc(100%-2rem)] -translate-x-1/2 -translate-y-1/2 gap-4 rounded-xl bg-popover p-4 text-sm text-popover-foreground ring-1 ring-foreground/10 duration-100 outline-none sm:max-w-sm data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:fade-out-0 data-closed:zoom-out-95",
          className
        )}
        {...props}
      >
        {children}
        {showCloseButton && (
          <DialogPrimitive.Close
            data-slot="dialog-close"
            render={
              <Button
                variant="ghost"
                className="absolute top-2 right-2"
                size="icon-sm"
              />
            }
          >
            <XIcon
            />
            <span className="sr-only">Close</span>
          </DialogPrimitive.Close>
        )}
      </DialogPrimitive.Popup>
    </DialogPortal>
  )
}

function DialogHeader({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="dialog-header"
      className={cn("flex flex-col gap-2", className)}
      {...props}
    />
  )
}

function DialogFooter({
  className,
  showCloseButton = false,
  children,
  ...props
}: React.ComponentProps<"div"> & {
  showCloseButton?: boolean
}) {
  return (
    <div
      data-slot="dialog-footer"
      className={cn(
        "-mx-4 -mb-4 flex flex-col-reverse gap-2 rounded-b-xl border-t bg-muted/50 p-4 sm:flex-row sm:justify-end",
        className
      )}
      {...props}
    >
      {children}
      {showCloseButton && (
        <DialogPrimitive.Close render={<Button variant="outline" />}>
          Close
        </DialogPrimitive.Close>
      )}
    </div>
  )
}

function DialogTitle({ className, ...props }: DialogPrimitive.Title.Props) {
  return (
    <DialogPrimitive.Title
      data-slot="dialog-title"
      className={cn(
        "font-heading text-base leading-none font-medium",
        className
      )}
      {...props}
    />
  )
}

function DialogDescription({
  className,
  ...props
}: DialogPrimitive.Description.Props) {
  return (
    <DialogPrimitive.Description
      data-slot="dialog-description"
      className={cn(
        "text-sm text-muted-foreground *:[a]:underline *:[a]:underline-offset-3 *:[a]:hover:text-foreground",
        className
      )}
      {...props}
    />
  )
}

export {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogOverlay,
  DialogPortal,
  DialogTitle,
  DialogTrigger,
}
```

---

## `frontend/src/components/ui/direction.tsx`

```tsx
"use client"

export {
  DirectionProvider,
  useDirection,
} from "@base-ui/react/direction-provider"
```

---

## `frontend/src/components/ui/drawer.tsx`

```tsx
"use client"

import * as React from "react"
import { Drawer as DrawerPrimitive } from "@base-ui/react/drawer"

import { cn } from "@/lib/utils"

type DrawerContextProps = {
  hasSnapPoints: boolean
  modal: DrawerPrimitive.Root.Props["modal"]
  showSwipeHandle: boolean
  swipeDirection: NonNullable<DrawerPrimitive.Root.Props["swipeDirection"]>
}

const DrawerContext = React.createContext<DrawerContextProps | null>(null)

function useDrawer() {
  const context = React.useContext(DrawerContext)

  if (!context) {
    throw new Error("useDrawer must be used within a Drawer.")
  }

  return context
}

function Drawer({
  modal = true,
  showSwipeHandle = false,
  snapPoints,
  swipeDirection = "down",
  ...props
}: DrawerPrimitive.Root.Props & {
  showSwipeHandle?: boolean
}) {
  const hasSnapPoints = snapPoints != null && snapPoints.length > 0
  const contextValue = React.useMemo(
    () => ({ hasSnapPoints, modal, showSwipeHandle, swipeDirection }),
    [hasSnapPoints, modal, showSwipeHandle, swipeDirection]
  )

  return (
    <DrawerContext.Provider value={contextValue}>
      <DrawerPrimitive.Root
        data-slot="drawer"
        modal={modal}
        snapPoints={snapPoints}
        swipeDirection={swipeDirection}
        {...props}
      />
    </DrawerContext.Provider>
  )
}

function DrawerTrigger({ ...props }: DrawerPrimitive.Trigger.Props) {
  return <DrawerPrimitive.Trigger data-slot="drawer-trigger" {...props} />
}

function DrawerPortal({ ...props }: DrawerPrimitive.Portal.Props) {
  return <DrawerPrimitive.Portal data-slot="drawer-portal" {...props} />
}

function DrawerClose({ ...props }: DrawerPrimitive.Close.Props) {
  return <DrawerPrimitive.Close data-slot="drawer-close" {...props} />
}

function DrawerOverlay({
  className,
  ...props
}: DrawerPrimitive.Backdrop.Props) {
  return (
    <DrawerPrimitive.Backdrop
      data-slot="drawer-overlay"
      className={cn(
        "fixed inset-0 z-50 min-h-dvh bg-black/10 opacity-[max(var(--drawer-overlay-min-opacity,0),calc(1-var(--drawer-swipe-progress)))] transition-opacity duration-450 ease-[cubic-bezier(0.32,0.72,0,1)] select-none data-ending-style:pointer-events-none data-ending-style:opacity-0 data-ending-style:duration-[calc(var(--drawer-swipe-strength)*400ms)] data-snap-points:[--drawer-overlay-min-opacity:0.5] data-starting-style:opacity-0 data-swiping:duration-0 supports-backdrop-filter:backdrop-blur-xs supports-[-webkit-touch-callout:none]:absolute",
        className
      )}
      {...props}
    />
  )
}

function DrawerSwipeHandle({
  className,
  ...props
}: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="drawer-swipe-handle"
      aria-hidden="true"
      className={cn(
        "relative z-10 flex shrink-0 cursor-grab transition-opacity duration-200 group-data-nested-drawer-open/drawer-popup:opacity-0 group-data-nested-drawer-swiping/drawer-popup:opacity-100 group-data-[swipe-axis=x]/drawer-popup:h-full group-data-[swipe-axis=x]/drawer-popup:w-3 group-data-[swipe-axis=x]/drawer-popup:items-center group-data-[swipe-axis=y]/drawer-popup:h-3 group-data-[swipe-axis=y]/drawer-popup:w-full group-data-[swipe-axis=y]/drawer-popup:justify-center group-data-[swipe-direction=down]/drawer-popup:items-end group-data-[swipe-direction=left]/drawer-popup:order-last group-data-[swipe-direction=left]/drawer-popup:justify-start group-data-[swipe-direction=right]/drawer-popup:justify-end group-data-[swipe-direction=up]/drawer-popup:order-last group-data-[swipe-direction=up]/drawer-popup:items-start after:block after:shrink-0 after:rounded-full after:bg-muted group-data-[swipe-axis=x]/drawer-popup:after:h-24 group-data-[swipe-axis=x]/drawer-popup:after:w-1 group-data-[swipe-axis=y]/drawer-popup:after:h-1 group-data-[swipe-axis=y]/drawer-popup:after:w-24 active:cursor-grabbing",
        className
      )}
      {...props}
    />
  )
}

function DrawerContent({
  className,
  children,
  ...props
}: DrawerPrimitive.Popup.Props) {
  const { hasSnapPoints, modal, showSwipeHandle, swipeDirection } = useDrawer()
  const swipeAxis =
    swipeDirection === "down" || swipeDirection === "up" ? "y" : "x"

  return (
    <DrawerPortal data-slot="drawer-portal">
      {modal === true && (
        <DrawerOverlay data-snap-points={hasSnapPoints ? "" : undefined} />
      )}
      <DrawerPrimitive.Viewport
        data-slot="drawer-viewport"
        data-modal={modal}
        className="pointer-events-none fixed inset-0 z-50 select-none data-[modal=true]:pointer-events-auto"
      >
        <DrawerPrimitive.Popup
          data-slot="drawer-popup"
          data-swipe-axis={swipeAxis}
          data-snap-points={hasSnapPoints ? "" : undefined}
          className={cn(
            // Base.
            "group/drawer-popup pointer-events-auto fixed z-50 m-(--drawer-inset,0px) flex h-(--drawer-content-height) max-h-(--drawer-content-max-height,none) min-h-0 w-(--drawer-content-width,auto) transform-[translate3d(var(--translate-x,0px),var(--translate-y,0px),0)_scale(var(--stack-scale))] flex-col bg-popover text-sm text-popover-foreground transition-[transform,height,opacity,filter] duration-450 ease-[cubic-bezier(0.22,1,0.36,1)] will-change-transform outline-none select-none [interpolate-size:allow-keywords] data-[swipe-direction=down]:rounded-t-xl data-[swipe-direction=down]:border-t data-[swipe-direction=left]:rounded-r-xl data-[swipe-direction=left]:border-r data-[swipe-direction=right]:rounded-l-xl data-[swipe-direction=right]:border-l data-[swipe-direction=up]:rounded-b-xl data-[swipe-direction=up]:border-b",
            // Nested.
            "data-nested-drawer-open:overflow-hidden data-nested-drawer-open:brightness-95",
            // Bleed.
            "after:pointer-events-none after:absolute after:bg-(--drawer-bleed-background,var(--color-popover)) data-[swipe-axis=x]:after:inset-y-0 data-[swipe-axis=x]:after:w-(--bleed) data-[swipe-axis=y]:after:inset-x-0 data-[swipe-axis=y]:after:h-(--bleed) data-[swipe-direction=down]:after:top-full data-[swipe-direction=left]:after:right-full data-[swipe-direction=right]:after:left-full data-[swipe-direction=up]:after:bottom-full",
            // Sizing.
            "[--drawer-content-height:var(--drawer-height,auto)] data-[swipe-axis=x]:[--drawer-content-width:75%] data-[swipe-axis=y]:[--drawer-content-max-height:calc(100dvh-6rem)] data-[swipe-axis=y]:data-snap-points:[--drawer-content-height:100dvh] data-[swipe-axis=x]:sm:[--drawer-content-width:24rem]",
            // Stack.
            "[--bleed:3rem] [--peek:1rem] [--stack-height:var(--drawer-frontmost-height,var(--drawer-height,0px))] [--stack-peek-offset:max(0px,calc((var(--nested-drawers)-var(--stack-progress))*var(--peek)))] [--stack-progress:clamp(0,var(--drawer-swipe-progress),1)] [--stack-scale-base:max(0,calc(1-(var(--nested-drawers)*var(--stack-step))))] [--stack-scale:clamp(0,calc(var(--stack-scale-base)+(var(--stack-step)*var(--stack-progress))),1)] [--stack-shrink:calc(1-var(--stack-scale))] [--stack-step:0.05]",
            // Transitions.
            "data-ending-style:transform-(--closed-transform) data-ending-style:opacity-[0.9999] data-ending-style:duration-[calc(var(--drawer-swipe-strength)*400ms)] data-nested-drawer-swiping:duration-0 data-ending-style:data-nested-drawer-swiping:duration-[calc(var(--drawer-swipe-strength)*400ms)] data-starting-style:transform-(--closed-transform) data-swiping:duration-0 data-ending-style:data-swiping:duration-[calc(var(--drawer-swipe-strength)*400ms)]",
            // Axis: y.
            "data-[swipe-axis=y]:inset-x-0 data-[swipe-axis=y]:data-nested-drawer-open:h-(--stack-height)",
            // Axis: x.
            "data-[swipe-axis=x]:inset-y-0 data-[swipe-axis=x]:flex-row",
            // Direction: down.
            "data-[swipe-direction=down]:bottom-0 data-[swipe-direction=down]:origin-bottom data-[swipe-direction=down]:[--closed-transform:translate3d(0,calc(100%+var(--drawer-inset,0px)+2px),0)] data-[swipe-direction=down]:[--translate-y:calc(var(--drawer-snap-point-offset,0px)+var(--drawer-swipe-movement-y)-var(--stack-peek-offset)-(var(--stack-shrink)*var(--stack-height)))]",
            // Direction: up.
            "data-[swipe-direction=up]:top-0 data-[swipe-direction=up]:origin-top data-[swipe-direction=up]:[--closed-transform:translate3d(0,calc(-100%-var(--drawer-inset,0px)-2px),0)] data-[swipe-direction=up]:[--translate-y:calc(var(--drawer-snap-point-offset,0px)+var(--drawer-swipe-movement-y)+var(--stack-peek-offset)+(var(--stack-shrink)*var(--stack-height)))]",
            // Direction: left.
            "data-[swipe-direction=left]:left-0 data-[swipe-direction=left]:origin-left data-[swipe-direction=left]:[--closed-transform:translate3d(calc(-100%-var(--drawer-inset,0px)-2px),0,0)] data-[swipe-direction=left]:[--translate-x:calc(var(--drawer-swipe-movement-x)+var(--stack-peek-offset)+(var(--stack-shrink)*100%))]",
            // Direction: right.
            "data-[swipe-direction=right]:right-0 data-[swipe-direction=right]:origin-right data-[swipe-direction=right]:[--closed-transform:translate3d(calc(100%+var(--drawer-inset,0px)+2px),0,0)] data-[swipe-direction=right]:[--translate-x:calc(var(--drawer-swipe-movement-x)-var(--stack-peek-offset)-(var(--stack-shrink)*100%))]",
            className
          )}
          {...props}
        >
          {showSwipeHandle && <DrawerSwipeHandle />}
          <DrawerPrimitive.Content
            data-slot="drawer-content"
            className={cn(
              "flex min-h-0 flex-1 flex-col overflow-hidden overscroll-contain rounded-[inherit] transition-opacity duration-300 ease-[cubic-bezier(0.45,1.005,0,1.005)] select-text group-data-nested-drawer-open/drawer-popup:opacity-0 group-data-nested-drawer-swiping/drawer-popup:opacity-100 group-data-swiping/drawer-popup:select-none"
            )}
          >
            {children}
          </DrawerPrimitive.Content>
        </DrawerPrimitive.Popup>
      </DrawerPrimitive.Viewport>
    </DrawerPortal>
  )
}

function DrawerHeader({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="drawer-header"
      className={cn(
        "flex shrink-0 flex-col gap-0.5 p-4 pb-0 group-data-[swipe-axis=y]/drawer-popup:text-center md:gap-0.5 md:text-left",
        className
      )}
      {...props}
    />
  )
}

function DrawerFooter({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="drawer-footer"
      className={cn("mt-auto flex shrink-0 flex-col gap-2 p-4 pt-0", className)}
      {...props}
    />
  )
}

function DrawerTitle({ className, ...props }: DrawerPrimitive.Title.Props) {
  return (
    <DrawerPrimitive.Title
      data-slot="drawer-title"
      className={cn(
        "font-heading text-base font-medium text-foreground",
        className
      )}
      {...props}
    />
  )
}

function DrawerDescription({
  className,
  ...props
}: DrawerPrimitive.Description.Props) {
  return (
    <DrawerPrimitive.Description
      data-slot="drawer-description"
      className={cn("text-sm text-balance text-muted-foreground", className)}
      {...props}
    />
  )
}

export {
  Drawer,
  DrawerPortal,
  DrawerOverlay,
  DrawerSwipeHandle,
  DrawerTrigger,
  DrawerClose,
  DrawerContent,
  DrawerHeader,
  DrawerFooter,
  DrawerTitle,
  DrawerDescription,
}
```

---

## `frontend/src/components/ui/dropdown-menu.tsx`

```tsx
"use client"

import * as React from "react"
import { Menu as MenuPrimitive } from "@base-ui/react/menu"

import { cn } from "@/lib/utils"
import { ChevronRightIcon, CheckIcon } from "lucide-react"

function DropdownMenu({ ...props }: MenuPrimitive.Root.Props) {
  return <MenuPrimitive.Root data-slot="dropdown-menu" {...props} />
}

function DropdownMenuPortal({ ...props }: MenuPrimitive.Portal.Props) {
  return <MenuPrimitive.Portal data-slot="dropdown-menu-portal" {...props} />
}

function DropdownMenuTrigger({ ...props }: MenuPrimitive.Trigger.Props) {
  return <MenuPrimitive.Trigger data-slot="dropdown-menu-trigger" {...props} />
}

function DropdownMenuContent({
  align = "start",
  alignOffset = 0,
  side = "bottom",
  sideOffset = 4,
  className,
  ...props
}: MenuPrimitive.Popup.Props &
  Pick<
    MenuPrimitive.Positioner.Props,
    "align" | "alignOffset" | "side" | "sideOffset"
  >) {
  return (
    <MenuPrimitive.Portal>
      <MenuPrimitive.Positioner
        className="isolate z-50 outline-none"
        align={align}
        alignOffset={alignOffset}
        side={side}
        sideOffset={sideOffset}
      >
        <MenuPrimitive.Popup
          data-slot="dropdown-menu-content"
          className={cn("z-50 max-h-(--available-height) w-(--anchor-width) min-w-32 origin-(--transform-origin) overflow-x-hidden overflow-y-auto rounded-lg bg-popover p-1 text-popover-foreground shadow-md ring-1 ring-foreground/10 duration-100 outline-none data-[side=bottom]:slide-in-from-top-2 data-[side=inline-end]:slide-in-from-left-2 data-[side=inline-start]:slide-in-from-right-2 data-[side=left]:slide-in-from-right-2 data-[side=right]:slide-in-from-left-2 data-[side=top]:slide-in-from-bottom-2 data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:overflow-hidden data-closed:fade-out-0 data-closed:zoom-out-95", className )}
          {...props}
        />
      </MenuPrimitive.Positioner>
    </MenuPrimitive.Portal>
  )
}

function DropdownMenuGroup({ ...props }: MenuPrimitive.Group.Props) {
  return <MenuPrimitive.Group data-slot="dropdown-menu-group" {...props} />
}

function DropdownMenuLabel({
  className,
  inset,
  ...props
}: MenuPrimitive.GroupLabel.Props & {
  inset?: boolean
}) {
  return (
    <MenuPrimitive.GroupLabel
      data-slot="dropdown-menu-label"
      data-inset={inset}
      className={cn(
        "px-1.5 py-1 text-xs font-medium text-muted-foreground data-inset:pl-7",
        className
      )}
      {...props}
    />
  )
}

function DropdownMenuItem({
  className,
  inset,
  variant = "default",
  ...props
}: MenuPrimitive.Item.Props & {
  inset?: boolean
  variant?: "default" | "destructive"
}) {
  return (
    <MenuPrimitive.Item
      data-slot="dropdown-menu-item"
      data-inset={inset}
      data-variant={variant}
      className={cn(
        "group/dropdown-menu-item relative flex cursor-default items-center gap-1.5 rounded-md px-1.5 py-1 text-sm outline-hidden select-none focus:bg-accent focus:text-accent-foreground not-data-[variant=destructive]:focus:**:text-accent-foreground data-inset:pl-7 data-[variant=destructive]:text-destructive data-[variant=destructive]:focus:bg-destructive/10 data-[variant=destructive]:focus:text-destructive dark:data-[variant=destructive]:focus:bg-destructive/20 data-disabled:pointer-events-none data-disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4 data-[variant=destructive]:*:[svg]:text-destructive",
        className
      )}
      {...props}
    />
  )
}

function DropdownMenuSub({ ...props }: MenuPrimitive.SubmenuRoot.Props) {
  return <MenuPrimitive.SubmenuRoot data-slot="dropdown-menu-sub" {...props} />
}

function DropdownMenuSubTrigger({
  className,
  inset,
  children,
  ...props
}: MenuPrimitive.SubmenuTrigger.Props & {
  inset?: boolean
}) {
  return (
    <MenuPrimitive.SubmenuTrigger
      data-slot="dropdown-menu-sub-trigger"
      data-inset={inset}
      className={cn(
        "flex cursor-default items-center gap-1.5 rounded-md px-1.5 py-1 text-sm outline-hidden select-none focus:bg-accent focus:text-accent-foreground not-data-[variant=destructive]:focus:**:text-accent-foreground data-inset:pl-7 data-popup-open:bg-accent data-popup-open:text-accent-foreground data-open:bg-accent data-open:text-accent-foreground [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
        className
      )}
      {...props}
    >
      {children}
      <ChevronRightIcon className="ml-auto" />
    </MenuPrimitive.SubmenuTrigger>
  )
}

function DropdownMenuSubContent({
  align = "start",
  alignOffset = -3,
  side = "right",
  sideOffset = 0,
  className,
  ...props
}: React.ComponentProps<typeof DropdownMenuContent>) {
  return (
    <DropdownMenuContent
      data-slot="dropdown-menu-sub-content"
      className={cn("w-auto min-w-[96px] rounded-lg bg-popover p-1 text-popover-foreground shadow-lg ring-1 ring-foreground/10 duration-100 data-[side=bottom]:slide-in-from-top-2 data-[side=left]:slide-in-from-right-2 data-[side=right]:slide-in-from-left-2 data-[side=top]:slide-in-from-bottom-2 data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:fade-out-0 data-closed:zoom-out-95", className )}
      align={align}
      alignOffset={alignOffset}
      side={side}
      sideOffset={sideOffset}
      {...props}
    />
  )
}

function DropdownMenuCheckboxItem({
  className,
  children,
  checked,
  inset,
  ...props
}: MenuPrimitive.CheckboxItem.Props & {
  inset?: boolean
}) {
  return (
    <MenuPrimitive.CheckboxItem
      data-slot="dropdown-menu-checkbox-item"
      data-inset={inset}
      className={cn(
        "relative flex cursor-default items-center gap-1.5 rounded-md py-1 pr-8 pl-1.5 text-sm outline-hidden select-none focus:bg-accent focus:text-accent-foreground focus:**:text-accent-foreground data-inset:pl-7 data-disabled:pointer-events-none data-disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
        className
      )}
      checked={checked}
      {...props}
    >
      <span
        className="pointer-events-none absolute right-2 flex items-center justify-center"
        data-slot="dropdown-menu-checkbox-item-indicator"
      >
        <MenuPrimitive.CheckboxItemIndicator>
          <CheckIcon
          />
        </MenuPrimitive.CheckboxItemIndicator>
      </span>
      {children}
    </MenuPrimitive.CheckboxItem>
  )
}

function DropdownMenuRadioGroup({ ...props }: MenuPrimitive.RadioGroup.Props) {
  return (
    <MenuPrimitive.RadioGroup
      data-slot="dropdown-menu-radio-group"
      {...props}
    />
  )
}

function DropdownMenuRadioItem({
  className,
  children,
  inset,
  ...props
}: MenuPrimitive.RadioItem.Props & {
  inset?: boolean
}) {
  return (
    <MenuPrimitive.RadioItem
      data-slot="dropdown-menu-radio-item"
      data-inset={inset}
      className={cn(
        "relative flex cursor-default items-center gap-1.5 rounded-md py-1 pr-8 pl-1.5 text-sm outline-hidden select-none focus:bg-accent focus:text-accent-foreground focus:**:text-accent-foreground data-inset:pl-7 data-disabled:pointer-events-none data-disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
        className
      )}
      {...props}
    >
      <span
        className="pointer-events-none absolute right-2 flex items-center justify-center"
        data-slot="dropdown-menu-radio-item-indicator"
      >
        <MenuPrimitive.RadioItemIndicator>
          <CheckIcon
          />
        </MenuPrimitive.RadioItemIndicator>
      </span>
      {children}
    </MenuPrimitive.RadioItem>
  )
}

function DropdownMenuSeparator({
  className,
  ...props
}: MenuPrimitive.Separator.Props) {
  return (
    <MenuPrimitive.Separator
      data-slot="dropdown-menu-separator"
      className={cn("-mx-1 my-1 h-px bg-border", className)}
      {...props}
    />
  )
}

function DropdownMenuShortcut({
  className,
  ...props
}: React.ComponentProps<"span">) {
  return (
    <span
      data-slot="dropdown-menu-shortcut"
      className={cn(
        "ml-auto text-xs tracking-widest text-muted-foreground group-focus/dropdown-menu-item:text-accent-foreground",
        className
      )}
      {...props}
    />
  )
}

export {
  DropdownMenu,
  DropdownMenuPortal,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuLabel,
  DropdownMenuItem,
  DropdownMenuCheckboxItem,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuShortcut,
  DropdownMenuSub,
  DropdownMenuSubTrigger,
  DropdownMenuSubContent,
}
```

---

## `frontend/src/components/ui/empty.tsx`

```tsx
import { cva, type VariantProps } from "class-variance-authority"

import { cn } from "@/lib/utils"

function Empty({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="empty"
      className={cn(
        "flex w-full min-w-0 flex-1 flex-col items-center justify-center gap-4 rounded-xl border-dashed p-6 text-center text-balance",
        className
      )}
      {...props}
    />
  )
}

function EmptyHeader({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="empty-header"
      className={cn("flex max-w-sm flex-col items-center gap-2", className)}
      {...props}
    />
  )
}

const emptyMediaVariants = cva(
  "mb-2 flex shrink-0 items-center justify-center [&_svg]:pointer-events-none [&_svg]:shrink-0",
  {
    variants: {
      variant: {
        default: "bg-transparent",
        icon: "flex size-8 shrink-0 items-center justify-center rounded-lg bg-muted text-foreground [&_svg:not([class*='size-'])]:size-4",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  }
)

function EmptyMedia({
  className,
  variant = "default",
  ...props
}: React.ComponentProps<"div"> & VariantProps<typeof emptyMediaVariants>) {
  return (
    <div
      data-slot="empty-icon"
      data-variant={variant}
      className={cn(emptyMediaVariants({ variant, className }))}
      {...props}
    />
  )
}

function EmptyTitle({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="empty-title"
      className={cn(
        "font-heading text-sm font-medium tracking-tight",
        className
      )}
      {...props}
    />
  )
}

function EmptyDescription({ className, ...props }: React.ComponentProps<"p">) {
  return (
    <div
      data-slot="empty-description"
      className={cn(
        "text-sm/relaxed text-muted-foreground [&>a]:underline [&>a]:underline-offset-4 [&>a:hover]:text-primary",
        className
      )}
      {...props}
    />
  )
}

function EmptyContent({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="empty-content"
      className={cn(
        "flex w-full max-w-sm min-w-0 flex-col items-center gap-2.5 text-sm text-balance",
        className
      )}
      {...props}
    />
  )
}

export {
  Empty,
  EmptyHeader,
  EmptyTitle,
  EmptyDescription,
  EmptyContent,
  EmptyMedia,
}
```

---

## `frontend/src/components/ui/field.tsx`

```tsx
"use client"

import { useMemo } from "react"
import { cva, type VariantProps } from "class-variance-authority"

import { cn } from "@/lib/utils"
import { Label } from "@/components/ui/label"
import { Separator } from "@/components/ui/separator"

function FieldSet({ className, ...props }: React.ComponentProps<"fieldset">) {
  return (
    <fieldset
      data-slot="field-set"
      className={cn(
        "flex flex-col gap-4 has-[>[data-slot=checkbox-group]]:gap-3 has-[>[data-slot=radio-group]]:gap-3",
        className
      )}
      {...props}
    />
  )
}

function FieldLegend({
  className,
  variant = "legend",
  ...props
}: React.ComponentProps<"legend"> & { variant?: "legend" | "label" }) {
  return (
    <legend
      data-slot="field-legend"
      data-variant={variant}
      className={cn(
        "mb-1.5 font-medium data-[variant=label]:text-sm data-[variant=legend]:text-base",
        className
      )}
      {...props}
    />
  )
}

function FieldGroup({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="field-group"
      className={cn(
        "group/field-group @container/field-group flex w-full flex-col gap-5 data-[slot=checkbox-group]:gap-3 *:data-[slot=field-group]:gap-4",
        className
      )}
      {...props}
    />
  )
}

const fieldVariants = cva(
  "group/field flex w-full gap-2 data-[invalid=true]:text-destructive",
  {
    variants: {
      orientation: {
        vertical: "flex-col *:w-full [&>.sr-only]:w-auto",
        horizontal:
          "flex-row items-center has-[>[data-slot=field-content]]:items-start *:data-[slot=field-label]:flex-auto has-[>[data-slot=field-content]]:[&>[role=checkbox],[role=radio]]:mt-px",
        responsive:
          "flex-col *:w-full @md/field-group:flex-row @md/field-group:items-center @md/field-group:*:w-auto @md/field-group:has-[>[data-slot=field-content]]:items-start @md/field-group:*:data-[slot=field-label]:flex-auto [&>.sr-only]:w-auto @md/field-group:has-[>[data-slot=field-content]]:[&>[role=checkbox],[role=radio]]:mt-px",
      },
    },
    defaultVariants: {
      orientation: "vertical",
    },
  }
)

function Field({
  className,
  orientation = "vertical",
  ...props
}: React.ComponentProps<"div"> & VariantProps<typeof fieldVariants>) {
  return (
    <div
      role="group"
      data-slot="field"
      data-orientation={orientation}
      className={cn(fieldVariants({ orientation }), className)}
      {...props}
    />
  )
}

function FieldContent({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="field-content"
      className={cn(
        "group/field-content flex flex-1 flex-col gap-0.5 leading-snug",
        className
      )}
      {...props}
    />
  )
}

function FieldLabel({
  className,
  ...props
}: React.ComponentProps<typeof Label>) {
  return (
    <Label
      data-slot="field-label"
      className={cn(
        "group/field-label peer/field-label flex w-fit gap-2 leading-snug group-data-[disabled=true]/field:opacity-50 has-data-checked:border-primary/30 has-data-checked:bg-primary/5 has-[>[data-slot=field]]:rounded-lg has-[>[data-slot=field]]:border *:data-[slot=field]:p-2.5 dark:has-data-checked:border-primary/20 dark:has-data-checked:bg-primary/10",
        "has-[>[data-slot=field]]:w-full has-[>[data-slot=field]]:flex-col",
        className
      )}
      {...props}
    />
  )
}

function FieldTitle({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="field-label"
      className={cn(
        "flex w-fit items-center gap-2 text-sm font-medium group-data-[disabled=true]/field:opacity-50",
        className
      )}
      {...props}
    />
  )
}

function FieldDescription({ className, ...props }: React.ComponentProps<"p">) {
  return (
    <p
      data-slot="field-description"
      className={cn(
        "text-left text-sm leading-normal font-normal text-muted-foreground group-has-data-horizontal/field:text-balance [[data-variant=legend]+&]:-mt-1.5",
        "last:mt-0 nth-last-2:-mt-1",
        "[&>a]:underline [&>a]:underline-offset-4 [&>a:hover]:text-primary",
        className
      )}
      {...props}
    />
  )
}

function FieldSeparator({
  children,
  className,
  ...props
}: React.ComponentProps<"div"> & {
  children?: React.ReactNode
}) {
  return (
    <div
      data-slot="field-separator"
      data-content={!!children}
      className={cn(
        "relative -my-2 h-5 text-sm group-data-[variant=outline]/field-group:-mb-2",
        className
      )}
      {...props}
    >
      <Separator className="absolute inset-0 top-1/2" />
      {children && (
        <span
          className="relative mx-auto block w-fit bg-background px-2 text-muted-foreground"
          data-slot="field-separator-content"
        >
          {children}
        </span>
      )}
    </div>
  )
}

function FieldError({
  className,
  children,
  errors,
  ...props
}: React.ComponentProps<"div"> & {
  errors?: Array<{ message?: string } | undefined>
}) {
  const content = useMemo(() => {
    if (children) {
      return children
    }

    if (!errors?.length) {
      return null
    }

    const uniqueErrors = [
      ...new Map(errors.map((error) => [error?.message, error])).values(),
    ]

    if (uniqueErrors?.length == 1) {
      return uniqueErrors[0]?.message
    }

    return (
      <ul className="ml-4 flex list-disc flex-col gap-1">
        {uniqueErrors.map(
          (error, index) =>
            error?.message && <li key={index}>{error.message}</li>
        )}
      </ul>
    )
  }, [children, errors])

  if (!content) {
    return null
  }

  return (
    <div
      role="alert"
      data-slot="field-error"
      className={cn("text-sm font-normal text-destructive", className)}
      {...props}
    >
      {content}
    </div>
  )
}

export {
  Field,
  FieldLabel,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLegend,
  FieldSeparator,
  FieldSet,
  FieldContent,
  FieldTitle,
}
```

---

## `frontend/src/components/ui/hover-card.tsx`

```tsx
"use client"

import { PreviewCard as PreviewCardPrimitive } from "@base-ui/react/preview-card"

import { cn } from "@/lib/utils"

function HoverCard({ ...props }: PreviewCardPrimitive.Root.Props) {
  return <PreviewCardPrimitive.Root data-slot="hover-card" {...props} />
}

function HoverCardTrigger({ ...props }: PreviewCardPrimitive.Trigger.Props) {
  return (
    <PreviewCardPrimitive.Trigger data-slot="hover-card-trigger" {...props} />
  )
}

function HoverCardContent({
  className,
  side = "bottom",
  sideOffset = 4,
  align = "center",
  alignOffset = 4,
  ...props
}: PreviewCardPrimitive.Popup.Props &
  Pick<
    PreviewCardPrimitive.Positioner.Props,
    "align" | "alignOffset" | "side" | "sideOffset"
  >) {
  return (
    <PreviewCardPrimitive.Portal data-slot="hover-card-portal">
      <PreviewCardPrimitive.Positioner
        align={align}
        alignOffset={alignOffset}
        side={side}
        sideOffset={sideOffset}
        className="isolate z-50"
      >
        <PreviewCardPrimitive.Popup
          data-slot="hover-card-content"
          className={cn(
            "z-50 w-64 origin-(--transform-origin) rounded-lg bg-popover p-2.5 text-sm text-popover-foreground shadow-md ring-1 ring-foreground/10 outline-hidden duration-100 data-[side=bottom]:slide-in-from-top-2 data-[side=inline-end]:slide-in-from-left-2 data-[side=inline-start]:slide-in-from-right-2 data-[side=left]:slide-in-from-right-2 data-[side=right]:slide-in-from-left-2 data-[side=top]:slide-in-from-bottom-2 data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:fade-out-0 data-closed:zoom-out-95",
            className
          )}
          {...props}
        />
      </PreviewCardPrimitive.Positioner>
    </PreviewCardPrimitive.Portal>
  )
}

export { HoverCard, HoverCardTrigger, HoverCardContent }
```

---

## `frontend/src/components/ui/input-group.tsx`

```tsx
"use client"

import * as React from "react"
import { cva, type VariantProps } from "class-variance-authority"

import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"

function InputGroup({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="input-group"
      role="group"
      className={cn(
        "group/input-group relative flex h-8 w-full min-w-0 items-center rounded-lg border border-input transition-colors outline-none in-data-[slot=combobox-content]:focus-within:border-inherit in-data-[slot=combobox-content]:focus-within:ring-0 has-disabled:bg-input/50 has-disabled:opacity-50 has-[[data-slot=input-group-control]:focus-visible]:border-ring has-[[data-slot=input-group-control]:focus-visible]:ring-3 has-[[data-slot=input-group-control]:focus-visible]:ring-ring/50 has-[[data-slot][aria-invalid=true]]:border-destructive has-[[data-slot][aria-invalid=true]]:ring-3 has-[[data-slot][aria-invalid=true]]:ring-destructive/20 has-[>[data-align=block-end]]:h-auto has-[>[data-align=block-end]]:flex-col has-[>[data-align=block-start]]:h-auto has-[>[data-align=block-start]]:flex-col has-[>textarea]:h-auto dark:bg-input/30 dark:has-disabled:bg-input/80 dark:has-[[data-slot][aria-invalid=true]]:ring-destructive/40 has-[>[data-align=block-end]]:[&>input]:pt-3 has-[>[data-align=block-start]]:[&>input]:pb-3 has-[>[data-align=inline-end]]:[&>input]:pr-1.5 has-[>[data-align=inline-start]]:[&>input]:pl-1.5",
        className
      )}
      {...props}
    />
  )
}

const inputGroupAddonVariants = cva(
  "flex h-auto cursor-text items-center justify-center gap-2 py-1.5 text-sm font-medium text-muted-foreground select-none group-data-[disabled=true]/input-group:opacity-50 [&>kbd]:rounded-[calc(var(--radius)-5px)] [&>svg:not([class*='size-'])]:size-4",
  {
    variants: {
      align: {
        "inline-start":
          "order-first pl-2 has-[>button]:ml-[-0.3rem] has-[>kbd]:ml-[-0.15rem]",
        "inline-end":
          "order-last pr-2 has-[>button]:mr-[-0.3rem] has-[>kbd]:mr-[-0.15rem]",
        "block-start":
          "order-first w-full justify-start px-2.5 pt-2 group-has-[>input]/input-group:pt-2 [.border-b]:pb-2",
        "block-end":
          "order-last w-full justify-start px-2.5 pb-2 group-has-[>input]/input-group:pb-2 [.border-t]:pt-2",
      },
    },
    defaultVariants: {
      align: "inline-start",
    },
  }
)

function InputGroupAddon({
  className,
  align = "inline-start",
  ...props
}: React.ComponentProps<"div"> & VariantProps<typeof inputGroupAddonVariants>) {
  return (
    <div
      role="group"
      data-slot="input-group-addon"
      data-align={align}
      className={cn(inputGroupAddonVariants({ align }), className)}
      onClick={(e) => {
        if ((e.target as HTMLElement).closest("button")) {
          return
        }
        e.currentTarget.parentElement?.querySelector("input")?.focus()
      }}
      {...props}
    />
  )
}

const inputGroupButtonVariants = cva(
  "flex items-center gap-2 text-sm shadow-none",
  {
    variants: {
      size: {
        xs: "h-6 gap-1 rounded-[calc(var(--radius)-3px)] px-1.5 [&>svg:not([class*='size-'])]:size-3.5",
        sm: "",
        "icon-xs":
          "size-6 rounded-[calc(var(--radius)-3px)] p-0 has-[>svg]:p-0",
        "icon-sm": "size-8 p-0 has-[>svg]:p-0",
      },
    },
    defaultVariants: {
      size: "xs",
    },
  }
)

function InputGroupButton({
  className,
  type = "button",
  variant = "ghost",
  size = "xs",
  ...props
}: Omit<React.ComponentProps<typeof Button>, "size" | "type"> &
  VariantProps<typeof inputGroupButtonVariants> & {
    type?: "button" | "submit" | "reset"
  }) {
  return (
    <Button
      type={type}
      data-size={size}
      variant={variant}
      className={cn(inputGroupButtonVariants({ size }), className)}
      {...props}
    />
  )
}

function InputGroupText({ className, ...props }: React.ComponentProps<"span">) {
  return (
    <span
      className={cn(
        "flex items-center gap-2 text-sm text-muted-foreground [&_svg]:pointer-events-none [&_svg:not([class*='size-'])]:size-4",
        className
      )}
      {...props}
    />
  )
}

function InputGroupInput({
  className,
  ...props
}: React.ComponentProps<"input">) {
  return (
    <Input
      data-slot="input-group-control"
      className={cn(
        "flex-1 rounded-none border-0 bg-transparent shadow-none ring-0 focus-visible:ring-0 disabled:bg-transparent aria-invalid:ring-0 dark:bg-transparent dark:disabled:bg-transparent",
        className
      )}
      {...props}
    />
  )
}

function InputGroupTextarea({
  className,
  ...props
}: React.ComponentProps<"textarea">) {
  return (
    <Textarea
      data-slot="input-group-control"
      className={cn(
        "flex-1 resize-none rounded-none border-0 bg-transparent py-2 shadow-none ring-0 focus-visible:ring-0 disabled:bg-transparent aria-invalid:ring-0 dark:bg-transparent dark:disabled:bg-transparent",
        className
      )}
      {...props}
    />
  )
}

export {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupText,
  InputGroupInput,
  InputGroupTextarea,
}
```

---

## `frontend/src/components/ui/input-otp.tsx`

```tsx
"use client"

import * as React from "react"
import { OTPInput, OTPInputContext } from "input-otp"

import { cn } from "@/lib/utils"
import { MinusIcon } from "lucide-react"

function InputOTP({
  className,
  containerClassName,
  ...props
}: React.ComponentProps<typeof OTPInput> & {
  containerClassName?: string
}) {
  return (
    <OTPInput
      data-slot="input-otp"
      containerClassName={cn(
        "cn-input-otp flex items-center has-disabled:opacity-50",
        containerClassName
      )}
      spellCheck={false}
      className={cn("disabled:cursor-not-allowed", className)}
      {...props}
    />
  )
}

function InputOTPGroup({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="input-otp-group"
      className={cn(
        "flex items-center rounded-lg has-aria-invalid:border-destructive has-aria-invalid:ring-3 has-aria-invalid:ring-destructive/20 dark:has-aria-invalid:ring-destructive/40",
        className
      )}
      {...props}
    />
  )
}

function InputOTPSlot({
  index,
  className,
  ...props
}: React.ComponentProps<"div"> & {
  index: number
}) {
  const inputOTPContext = React.useContext(OTPInputContext)
  const { char, hasFakeCaret, isActive } = inputOTPContext?.slots[index] ?? {}

  return (
    <div
      data-slot="input-otp-slot"
      data-active={isActive}
      className={cn(
        "relative flex size-8 items-center justify-center border-y border-r border-input text-sm transition-all outline-none first:rounded-l-lg first:border-l last:rounded-r-lg aria-invalid:border-destructive data-[active=true]:z-10 data-[active=true]:border-ring data-[active=true]:ring-3 data-[active=true]:ring-ring/50 data-[active=true]:aria-invalid:border-destructive data-[active=true]:aria-invalid:ring-destructive/20 dark:bg-input/30 dark:data-[active=true]:aria-invalid:ring-destructive/40",
        className
      )}
      {...props}
    >
      {char}
      {hasFakeCaret && (
        <div className="pointer-events-none absolute inset-0 flex items-center justify-center">
          <div className="h-4 w-px animate-caret-blink bg-foreground duration-1000" />
        </div>
      )}
    </div>
  )
}

function InputOTPSeparator({ ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="input-otp-separator"
      className="flex items-center [&_svg:not([class*='size-'])]:size-4"
      role="separator"
      {...props}
    >
      <MinusIcon
      />
    </div>
  )
}

export { InputOTP, InputOTPGroup, InputOTPSlot, InputOTPSeparator }
```

---

## `frontend/src/components/ui/input.tsx`

```tsx
import * as React from "react"
import { Input as InputPrimitive } from "@base-ui/react/input"

import { cn } from "@/lib/utils"

function Input({ className, type, ...props }: React.ComponentProps<"input">) {
  return (
    <InputPrimitive
      type={type}
      data-slot="input"
      className={cn(
        "h-10 w-full min-w-0 rounded-lg border border-input bg-transparent px-3.5 py-2 text-sm transition-colors outline-none file:inline-flex file:h-6 file:border-0 file:bg-transparent file:text-sm file:font-medium file:text-foreground placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:pointer-events-none disabled:cursor-not-allowed disabled:bg-input/50 disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-3 aria-invalid:ring-destructive/20 dark:bg-input/30 dark:disabled:bg-input/80 dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/40",
        className
      )}
      {...props}
    />
  )
}

export { Input }
```

---

## `frontend/src/components/ui/item.tsx`

```tsx
import * as React from "react"
import { mergeProps } from "@base-ui/react/merge-props"
import { useRender } from "@base-ui/react/use-render"
import { cva, type VariantProps } from "class-variance-authority"

import { cn } from "@/lib/utils"
import { Separator } from "@/components/ui/separator"

function ItemGroup({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      role="list"
      data-slot="item-group"
      className={cn(
        "group/item-group flex w-full flex-col gap-4 has-data-[size=sm]:gap-2.5 has-data-[size=xs]:gap-2",
        className
      )}
      {...props}
    />
  )
}

function ItemSeparator({
  className,
  ...props
}: React.ComponentProps<typeof Separator>) {
  return (
    <Separator
      data-slot="item-separator"
      orientation="horizontal"
      className={cn("my-2", className)}
      {...props}
    />
  )
}

const itemVariants = cva(
  "group/item flex w-full flex-wrap items-center rounded-lg border text-sm transition-colors duration-100 outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 [a]:transition-colors [a]:hover:bg-muted",
  {
    variants: {
      variant: {
        default: "border-transparent",
        outline: "border-border",
        muted: "border-transparent bg-muted/50",
      },
      size: {
        default: "gap-2.5 px-3 py-2.5",
        sm: "gap-2.5 px-3 py-2.5",
        xs: "gap-2 px-2.5 py-2 in-data-[slot=dropdown-menu-content]:p-0",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  }
)

function Item({
  className,
  variant = "default",
  size = "default",
  render,
  ...props
}: useRender.ComponentProps<"div"> & VariantProps<typeof itemVariants>) {
  return useRender({
    defaultTagName: "div",
    props: mergeProps<"div">(
      {
        className: cn(itemVariants({ variant, size, className })),
      },
      props
    ),
    render,
    state: {
      slot: "item",
      variant,
      size,
    },
  })
}

const itemMediaVariants = cva(
  "flex shrink-0 items-center justify-center gap-2 group-has-data-[slot=item-description]/item:translate-y-0.5 group-has-data-[slot=item-description]/item:self-start [&_svg]:pointer-events-none",
  {
    variants: {
      variant: {
        default: "bg-transparent",
        icon: "[&_svg:not([class*='size-'])]:size-4",
        image:
          "size-10 overflow-hidden rounded-sm group-data-[size=sm]/item:size-8 group-data-[size=xs]/item:size-6 [&_img]:size-full [&_img]:object-cover",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  }
)

function ItemMedia({
  className,
  variant = "default",
  ...props
}: React.ComponentProps<"div"> & VariantProps<typeof itemMediaVariants>) {
  return (
    <div
      data-slot="item-media"
      data-variant={variant}
      className={cn(itemMediaVariants({ variant, className }))}
      {...props}
    />
  )
}

function ItemContent({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="item-content"
      className={cn(
        "flex flex-1 flex-col gap-1 group-data-[size=xs]/item:gap-0 [&+[data-slot=item-content]]:flex-none",
        className
      )}
      {...props}
    />
  )
}

function ItemTitle({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="item-title"
      className={cn(
        "line-clamp-1 flex w-fit items-center gap-2 text-sm leading-snug font-medium underline-offset-4",
        className
      )}
      {...props}
    />
  )
}

function ItemDescription({ className, ...props }: React.ComponentProps<"p">) {
  return (
    <p
      data-slot="item-description"
      className={cn(
        "line-clamp-2 text-left text-sm leading-normal font-normal text-muted-foreground group-data-[size=xs]/item:text-xs [&>a]:underline [&>a]:underline-offset-4 [&>a:hover]:text-primary",
        className
      )}
      {...props}
    />
  )
}

function ItemActions({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="item-actions"
      className={cn("flex items-center gap-2", className)}
      {...props}
    />
  )
}

function ItemHeader({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="item-header"
      className={cn(
        "flex basis-full items-center justify-between gap-2",
        className
      )}
      {...props}
    />
  )
}

function ItemFooter({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="item-footer"
      className={cn(
        "flex basis-full items-center justify-between gap-2",
        className
      )}
      {...props}
    />
  )
}

export {
  Item,
  ItemMedia,
  ItemContent,
  ItemActions,
  ItemGroup,
  ItemSeparator,
  ItemTitle,
  ItemDescription,
  ItemHeader,
  ItemFooter,
}
```

---

## `frontend/src/components/ui/kbd.tsx`

```tsx
import { cn } from "@/lib/utils"

function Kbd({ className, ...props }: React.ComponentProps<"kbd">) {
  return (
    <kbd
      data-slot="kbd"
      className={cn(
        "pointer-events-none inline-flex h-5 w-fit min-w-5 items-center justify-center gap-1 rounded-sm bg-muted px-1 font-sans text-xs font-medium text-muted-foreground select-none in-data-[slot=tooltip-content]:bg-background/20 in-data-[slot=tooltip-content]:text-background dark:in-data-[slot=tooltip-content]:bg-background/10 [&_svg:not([class*='size-'])]:size-3",
        className
      )}
      {...props}
    />
  )
}

function KbdGroup({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <kbd
      data-slot="kbd-group"
      className={cn("inline-flex items-center gap-1", className)}
      {...props}
    />
  )
}

export { Kbd, KbdGroup }
```

---

## `frontend/src/components/ui/label.tsx`

```tsx
"use client"

import * as React from "react"

import { cn } from "@/lib/utils"

function Label({ className, ...props }: React.ComponentProps<"label">) {
  return (
    <label
      data-slot="label"
      className={cn(
        "flex items-center gap-2 text-sm leading-none font-medium select-none group-data-[disabled=true]:pointer-events-none group-data-[disabled=true]:opacity-50 peer-disabled:cursor-not-allowed peer-disabled:opacity-50",
        className
      )}
      {...props}
    />
  )
}

export { Label }
```

---

## `frontend/src/components/ui/marker.tsx`

```tsx
import * as React from "react"
import { mergeProps } from "@base-ui/react/merge-props"
import { useRender } from "@base-ui/react/use-render"
import { cva, type VariantProps } from "class-variance-authority"

import { cn } from "@/lib/utils"

const markerVariants = cva(
  "group/marker relative flex min-h-4 w-full items-center gap-2 text-left text-sm text-muted-foreground [&_svg:not([class*='size-'])]:size-4 [a]:underline [a]:underline-offset-3 [a]:hover:text-foreground",
  {
    variants: {
      variant: {
        default: "",
        separator:
          "before:mr-1 before:h-px before:min-w-0 before:flex-1 before:bg-border after:ml-1 after:h-px after:min-w-0 after:flex-1 after:bg-border",
        border: "border-b border-border pb-2",
      },
    },
  }
)

function Marker({
  className,
  variant = "default",
  render,
  ...props
}: useRender.ComponentProps<"div"> & VariantProps<typeof markerVariants>) {
  return useRender({
    defaultTagName: "div",
    props: mergeProps<"div">(
      {
        className: cn(markerVariants({ variant, className })),
      },
      props
    ),
    render,
    state: {
      slot: "marker",
      variant,
    },
  })
}

function MarkerIcon({ className, ...props }: React.ComponentProps<"span">) {
  return (
    <span
      data-slot="marker-icon"
      aria-hidden="true"
      className={cn(
        "size-4 shrink-0 [&_svg:not([class*='size-'])]:size-4",
        className
      )}
      {...props}
    />
  )
}

function MarkerContent({ className, ...props }: React.ComponentProps<"span">) {
  return (
    <span
      data-slot="marker-content"
      className={cn(
        "min-w-0 wrap-break-word group-data-[variant=separator]/marker:flex-none group-data-[variant=separator]/marker:text-center *:[a]:underline *:[a]:underline-offset-3 *:[a]:hover:text-foreground",
        className
      )}
      {...props}
    />
  )
}

export { Marker, MarkerIcon, MarkerContent, markerVariants }
```

---

## `frontend/src/components/ui/menubar.tsx`

```tsx
"use client"

import * as React from "react"
import { Menu as MenuPrimitive } from "@base-ui/react/menu"
import { Menubar as MenubarPrimitive } from "@base-ui/react/menubar"

import { cn } from "@/lib/utils"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuPortal,
  DropdownMenuRadioGroup,
  DropdownMenuSeparator,
  DropdownMenuShortcut,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { CheckIcon } from "lucide-react"

function Menubar({ className, ...props }: MenubarPrimitive.Props) {
  return (
    <MenubarPrimitive
      data-slot="menubar"
      className={cn(
        "flex h-8 items-center gap-0.5 rounded-lg border p-[3px]",
        className
      )}
      {...props}
    />
  )
}

function MenubarMenu({ ...props }: React.ComponentProps<typeof DropdownMenu>) {
  return <DropdownMenu data-slot="menubar-menu" {...props} />
}

function MenubarGroup({
  ...props
}: React.ComponentProps<typeof DropdownMenuGroup>) {
  return <DropdownMenuGroup data-slot="menubar-group" {...props} />
}

function MenubarPortal({
  ...props
}: React.ComponentProps<typeof DropdownMenuPortal>) {
  return <DropdownMenuPortal data-slot="menubar-portal" {...props} />
}

function MenubarTrigger({
  className,
  ...props
}: React.ComponentProps<typeof DropdownMenuTrigger>) {
  return (
    <DropdownMenuTrigger
      data-slot="menubar-trigger"
      className={cn(
        "flex items-center rounded-sm px-1.5 py-[2px] text-sm font-medium outline-hidden select-none hover:bg-muted aria-expanded:bg-muted",
        className
      )}
      {...props}
    />
  )
}

function MenubarContent({
  className,
  align = "start",
  alignOffset = -4,
  sideOffset = 8,
  ...props
}: React.ComponentProps<typeof DropdownMenuContent>) {
  return (
    <DropdownMenuContent
      data-slot="menubar-content"
      align={align}
      alignOffset={alignOffset}
      sideOffset={sideOffset}
      className={cn("min-w-36 rounded-lg bg-popover p-1 text-popover-foreground shadow-md ring-1 ring-foreground/10 duration-100 data-[side=bottom]:slide-in-from-top-2 data-[side=inline-end]:slide-in-from-left-2 data-[side=inline-start]:slide-in-from-right-2 data-[side=left]:slide-in-from-right-2 data-[side=right]:slide-in-from-left-2 data-[side=top]:slide-in-from-bottom-2 data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95", className )}
      {...props}
    />
  )
}

function MenubarItem({
  className,
  inset,
  variant = "default",
  ...props
}: React.ComponentProps<typeof DropdownMenuItem>) {
  return (
    <DropdownMenuItem
      data-slot="menubar-item"
      data-inset={inset}
      data-variant={variant}
      className={cn(
        "group/menubar-item gap-1.5 rounded-md px-1.5 py-1 text-sm focus:bg-accent focus:text-accent-foreground not-data-[variant=destructive]:focus:**:text-accent-foreground data-inset:pl-7 data-[variant=destructive]:text-destructive data-[variant=destructive]:focus:bg-destructive/10 data-[variant=destructive]:focus:text-destructive dark:data-[variant=destructive]:focus:bg-destructive/20 data-disabled:opacity-50 [&_svg:not([class*='size-'])]:size-4 data-[variant=destructive]:*:[svg]:text-destructive!",
        className
      )}
      {...props}
    />
  )
}

function MenubarCheckboxItem({
  className,
  children,
  checked,
  inset,
  ...props
}: MenuPrimitive.CheckboxItem.Props & {
  inset?: boolean
}) {
  return (
    <MenuPrimitive.CheckboxItem
      data-slot="menubar-checkbox-item"
      data-inset={inset}
      className={cn(
        "relative flex cursor-default items-center gap-1.5 rounded-md py-1 pr-1.5 pl-7 text-sm outline-hidden select-none focus:bg-accent focus:text-accent-foreground focus:**:text-accent-foreground data-inset:pl-7 data-disabled:pointer-events-none data-disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0",
        className
      )}
      checked={checked}
      {...props}
    >
      <span className="pointer-events-none absolute left-1.5 flex size-4 items-center justify-center [&_svg:not([class*='size-'])]:size-4">
        <MenuPrimitive.CheckboxItemIndicator>
          <CheckIcon
          />
        </MenuPrimitive.CheckboxItemIndicator>
      </span>
      {children}
    </MenuPrimitive.CheckboxItem>
  )
}

function MenubarRadioGroup({
  ...props
}: React.ComponentProps<typeof DropdownMenuRadioGroup>) {
  return <DropdownMenuRadioGroup data-slot="menubar-radio-group" {...props} />
}

function MenubarRadioItem({
  className,
  children,
  inset,
  ...props
}: MenuPrimitive.RadioItem.Props & {
  inset?: boolean
}) {
  return (
    <MenuPrimitive.RadioItem
      data-slot="menubar-radio-item"
      data-inset={inset}
      className={cn(
        "relative flex cursor-default items-center gap-1.5 rounded-md py-1 pr-1.5 pl-7 text-sm outline-hidden select-none focus:bg-accent focus:text-accent-foreground focus:**:text-accent-foreground data-inset:pl-7 data-disabled:pointer-events-none data-disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
        className
      )}
      {...props}
    >
      <span className="pointer-events-none absolute left-1.5 flex size-4 items-center justify-center [&_svg:not([class*='size-'])]:size-4">
        <MenuPrimitive.RadioItemIndicator>
          <CheckIcon
          />
        </MenuPrimitive.RadioItemIndicator>
      </span>
      {children}
    </MenuPrimitive.RadioItem>
  )
}

function MenubarLabel({
  className,
  inset,
  ...props
}: React.ComponentProps<typeof DropdownMenuLabel> & {
  inset?: boolean
}) {
  return (
    <DropdownMenuLabel
      data-slot="menubar-label"
      data-inset={inset}
      className={cn(
        "px-1.5 py-1 text-sm font-medium data-inset:pl-7",
        className
      )}
      {...props}
    />
  )
}

function MenubarSeparator({
  className,
  ...props
}: React.ComponentProps<typeof DropdownMenuSeparator>) {
  return (
    <DropdownMenuSeparator
      data-slot="menubar-separator"
      className={cn("-mx-1 my-1 h-px bg-border", className)}
      {...props}
    />
  )
}

function MenubarShortcut({
  className,
  ...props
}: React.ComponentProps<typeof DropdownMenuShortcut>) {
  return (
    <DropdownMenuShortcut
      data-slot="menubar-shortcut"
      className={cn(
        "ml-auto text-xs tracking-widest text-muted-foreground group-focus/menubar-item:text-accent-foreground",
        className
      )}
      {...props}
    />
  )
}

function MenubarSub({
  ...props
}: React.ComponentProps<typeof DropdownMenuSub>) {
  return <DropdownMenuSub data-slot="menubar-sub" {...props} />
}

function MenubarSubTrigger({
  className,
  inset,
  ...props
}: React.ComponentProps<typeof DropdownMenuSubTrigger> & {
  inset?: boolean
}) {
  return (
    <DropdownMenuSubTrigger
      data-slot="menubar-sub-trigger"
      data-inset={inset}
      className={cn(
        "gap-1.5 rounded-md px-1.5 py-1 text-sm focus:bg-accent focus:text-accent-foreground data-inset:pl-7 data-open:bg-accent data-open:text-accent-foreground [&_svg:not([class*='size-'])]:size-4",
        className
      )}
      {...props}
    />
  )
}

function MenubarSubContent({
  className,
  ...props
}: React.ComponentProps<typeof DropdownMenuSubContent>) {
  return (
    <DropdownMenuSubContent
      data-slot="menubar-sub-content"
      className={cn("min-w-32 rounded-lg bg-popover p-1 text-popover-foreground shadow-lg ring-1 ring-foreground/10 duration-100 data-[side=bottom]:slide-in-from-top-2 data-[side=left]:slide-in-from-right-2 data-[side=right]:slide-in-from-left-2 data-[side=top]:slide-in-from-bottom-2 data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:fade-out-0 data-closed:zoom-out-95", className )}
      {...props}
    />
  )
}

export {
  Menubar,
  MenubarPortal,
  MenubarMenu,
  MenubarTrigger,
  MenubarContent,
  MenubarGroup,
  MenubarSeparator,
  MenubarLabel,
  MenubarItem,
  MenubarShortcut,
  MenubarCheckboxItem,
  MenubarRadioGroup,
  MenubarRadioItem,
  MenubarSub,
  MenubarSubTrigger,
  MenubarSubContent,
}
```

---

## `frontend/src/components/ui/message-scroller.tsx`

```tsx
"use client"

import * as React from "react"
import {
  MessageScroller as MessageScrollerPrimitive,
  useMessageScroller,
  useMessageScrollerScrollable,
  useMessageScrollerVisibility,
} from "@shadcn/react/message-scroller"

import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import { ArrowDownIcon } from "lucide-react"

function MessageScrollerProvider(
  props: React.ComponentProps<typeof MessageScrollerPrimitive.Provider>
) {
  return <MessageScrollerPrimitive.Provider {...props} />
}

function MessageScroller({
  className,
  ...props
}: React.ComponentProps<typeof MessageScrollerPrimitive.Root>) {
  return (
    <MessageScrollerPrimitive.Root
      data-slot="message-scroller"
      className={cn(
        "group/message-scroller relative flex size-full min-h-0 flex-col overflow-hidden",
        className
      )}
      {...props}
    />
  )
}

function MessageScrollerViewport({
  className,
  ...props
}: React.ComponentProps<typeof MessageScrollerPrimitive.Viewport>) {
  return (
    <MessageScrollerPrimitive.Viewport
      data-slot="message-scroller-viewport"
      className={cn(
        "size-full min-h-0 min-w-0 scroll-fade-b scrollbar-thin scrollbar-gutter-stable overflow-y-auto overscroll-contain contain-content data-autoscrolling:scrollbar-thumb-transparent data-autoscrolling:scrollbar-track-transparent",
        className
      )}
      {...props}
    />
  )
}

function MessageScrollerContent({
  className,
  ...props
}: React.ComponentProps<typeof MessageScrollerPrimitive.Content>) {
  return (
    <MessageScrollerPrimitive.Content
      data-slot="message-scroller-content"
      className={cn("flex h-max min-h-full flex-col gap-6", className)}
      {...props}
    />
  )
}

function MessageScrollerItem({
  className,
  scrollAnchor = false,
  ...props
}: React.ComponentProps<typeof MessageScrollerPrimitive.Item>) {
  return (
    <MessageScrollerPrimitive.Item
      data-slot="message-scroller-item"
      scrollAnchor={scrollAnchor}
      className={cn(
        "min-w-0 shrink-0 [contain-intrinsic-size:auto_10rem] [content-visibility:auto]",
        className
      )}
      {...props}
    />
  )
}

function MessageScrollerButton({
  direction = "end",
  className,
  children,
  render,
  variant = "secondary",
  size = "icon-sm",
  ...props
}: React.ComponentProps<typeof MessageScrollerPrimitive.Button> &
  Pick<React.ComponentProps<typeof Button>, "variant" | "size">) {
  return (
    <MessageScrollerPrimitive.Button
      data-slot="message-scroller-button"
      data-direction={direction}
      data-variant={variant}
      data-size={size}
      direction={direction}
      className={cn(
        "absolute inset-s-1/2 -translate-x-1/2 border-border bg-background text-foreground transition-[translate,scale,opacity] duration-200 hover:bg-muted hover:text-foreground data-[active=false]:pointer-events-none data-[active=false]:scale-95 data-[active=false]:opacity-0 data-[active=false]:duration-400 data-[active=false]:ease-[cubic-bezier(0.7,0,0.84,0)] data-[active=true]:translate-y-0 data-[active=true]:scale-100 data-[active=true]:opacity-100 data-[active=true]:ease-[cubic-bezier(0.23,1,0.32,1)] data-[direction=end]:bottom-4 data-[direction=end]:data-[active=false]:translate-y-full data-[direction=start]:top-4 data-[direction=start]:data-[active=false]:-translate-y-full rtl:translate-x-1/2 data-[direction=start]:[&_svg]:rotate-180",
        className
      )}
      render={render ?? <Button variant={variant} size={size} />}
      {...props}
    >
      {children ?? (
        <>
          <ArrowDownIcon
          />
          <span className="sr-only">
            {direction === "end" ? "Scroll to end" : "Scroll to start"}
          </span>
        </>
      )}
    </MessageScrollerPrimitive.Button>
  )
}

export {
  MessageScrollerProvider,
  MessageScroller,
  MessageScrollerViewport,
  MessageScrollerContent,
  MessageScrollerItem,
  MessageScrollerButton,
  useMessageScroller,
  useMessageScrollerScrollable,
  useMessageScrollerVisibility,
}
```

---

## `frontend/src/components/ui/message.tsx`

```tsx
import * as React from "react"

import { cn } from "@/lib/utils"

function MessageGroup({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="message-group"
      className={cn("flex min-w-0 flex-col gap-2", className)}
      {...props}
    />
  )
}

function Message({
  className,
  align = "start",
  ...props
}: React.ComponentProps<"div"> & { align?: "start" | "end" }) {
  return (
    <div
      data-slot="message"
      data-align={align}
      className={cn(
        "group/message relative flex w-full min-w-0 gap-2 text-sm data-[align=end]:flex-row-reverse",
        className
      )}
      {...props}
    />
  )
}

function MessageAvatar({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="message-avatar"
      className={cn(
        "flex w-fit min-w-8 shrink-0 items-center justify-center self-end overflow-hidden rounded-full bg-muted group-has-data-[slot=message-footer]/message:-translate-y-8",
        className
      )}
      {...props}
    />
  )
}

function MessageContent({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="message-content"
      className={cn(
        "flex w-full min-w-0 flex-col gap-2.5 wrap-break-word group-data-[align=end]/message:*:data-slot:self-end",
        className
      )}
      {...props}
    />
  )
}

function MessageHeader({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="message-header"
      className={cn(
        "flex max-w-full min-w-0 items-center px-3 text-xs font-medium text-muted-foreground group-has-data-[variant=ghost]/message:px-0",
        className
      )}
      {...props}
    />
  )
}

function MessageFooter({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="message-footer"
      className={cn(
        "flex max-w-full min-w-0 items-center px-3 text-xs font-medium text-muted-foreground group-has-data-[variant=ghost]/message:px-0 group-data-[align=end]/message:justify-end",
        className
      )}
      {...props}
    />
  )
}

export {
  MessageGroup,
  Message,
  MessageAvatar,
  MessageContent,
  MessageFooter,
  MessageHeader,
}
```

---

## `frontend/src/components/ui/native-select.tsx`

```tsx
import * as React from "react"

import { cn } from "@/lib/utils"
import { ChevronDownIcon } from "lucide-react"

type NativeSelectProps = Omit<React.ComponentProps<"select">, "size"> & {
  size?: "sm" | "default"
}

function NativeSelect({
  className,
  size = "default",
  ...props
}: NativeSelectProps) {
  return (
    <div
      className={cn(
        "group/native-select relative w-fit has-[select:disabled]:opacity-50",
        className
      )}
      data-slot="native-select-wrapper"
      data-size={size}
    >
      <select
        data-slot="native-select"
        data-size={size}
        className="h-8 w-full min-w-0 appearance-none rounded-lg border border-input bg-transparent py-1 pr-8 pl-2.5 text-sm transition-colors outline-none select-none selection:bg-primary selection:text-primary-foreground placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:pointer-events-none disabled:cursor-not-allowed aria-invalid:border-destructive aria-invalid:ring-3 aria-invalid:ring-destructive/20 data-[size=sm]:h-7 data-[size=sm]:rounded-[min(var(--radius-md),10px)] data-[size=sm]:py-0.5 dark:bg-input/30 dark:hover:bg-input/50 dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/40"
        {...props}
      />
      <ChevronDownIcon className="pointer-events-none absolute top-1/2 right-2.5 size-4 -translate-y-1/2 text-muted-foreground select-none" aria-hidden="true" data-slot="native-select-icon" />
    </div>
  )
}

function NativeSelectOption({
  className,
  ...props
}: React.ComponentProps<"option">) {
  return (
    <option
      data-slot="native-select-option"
      className={cn("bg-[Canvas] text-[CanvasText]", className)}
      {...props}
    />
  )
}

function NativeSelectOptGroup({
  className,
  ...props
}: React.ComponentProps<"optgroup">) {
  return (
    <optgroup
      data-slot="native-select-optgroup"
      className={cn("bg-[Canvas] text-[CanvasText]", className)}
      {...props}
    />
  )
}

export { NativeSelect, NativeSelectOptGroup, NativeSelectOption }
```

---

## `frontend/src/components/ui/navigation-menu.tsx`

```tsx
import { NavigationMenu as NavigationMenuPrimitive } from "@base-ui/react/navigation-menu"
import { cva } from "class-variance-authority"

import { cn } from "@/lib/utils"
import { ChevronDownIcon } from "lucide-react"

function NavigationMenu({
  align = "start",
  className,
  children,
  ...props
}: NavigationMenuPrimitive.Root.Props &
  Pick<NavigationMenuPrimitive.Positioner.Props, "align">) {
  return (
    <NavigationMenuPrimitive.Root
      data-slot="navigation-menu"
      className={cn(
        "group/navigation-menu relative flex max-w-max flex-1 items-center justify-center",
        className
      )}
      {...props}
    >
      {children}
      <NavigationMenuPositioner align={align} />
    </NavigationMenuPrimitive.Root>
  )
}

function NavigationMenuList({
  className,
  ...props
}: React.ComponentPropsWithRef<typeof NavigationMenuPrimitive.List>) {
  return (
    <NavigationMenuPrimitive.List
      data-slot="navigation-menu-list"
      className={cn(
        "group flex flex-1 list-none items-center justify-center gap-0",
        className
      )}
      {...props}
    />
  )
}

function NavigationMenuItem({
  className,
  ...props
}: React.ComponentPropsWithRef<typeof NavigationMenuPrimitive.Item>) {
  return (
    <NavigationMenuPrimitive.Item
      data-slot="navigation-menu-item"
      className={cn("relative", className)}
      {...props}
    />
  )
}

const navigationMenuTriggerStyle = cva(
  "group/navigation-menu-trigger inline-flex h-9 w-max items-center justify-center rounded-lg px-2.5 py-1.5 text-sm font-medium transition-all outline-none hover:bg-muted focus:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-1 disabled:pointer-events-none disabled:opacity-50 data-popup-open:bg-muted/50 data-popup-open:hover:bg-muted data-open:bg-muted/50 data-open:hover:bg-muted data-open:focus:bg-muted"
)

function NavigationMenuTrigger({
  className,
  children,
  ...props
}: NavigationMenuPrimitive.Trigger.Props) {
  return (
    <NavigationMenuPrimitive.Trigger
      data-slot="navigation-menu-trigger"
      className={cn(navigationMenuTriggerStyle(), "group", className)}
      {...props}
    >
      {children}{" "}
      <ChevronDownIcon className="relative top-px ml-1 size-3 transition duration-300 group-data-popup-open/navigation-menu-trigger:rotate-180 group-data-open/navigation-menu-trigger:rotate-180" aria-hidden="true" />
    </NavigationMenuPrimitive.Trigger>
  )
}

function NavigationMenuContent({
  className,
  ...props
}: NavigationMenuPrimitive.Content.Props) {
  return (
    <NavigationMenuPrimitive.Content
      data-slot="navigation-menu-content"
      className={cn(
        "data-ending-style:data-activation-direction=left:translate-x-[50%] data-ending-style:data-activation-direction=right:translate-x-[-50%] data-starting-style:data-activation-direction=left:translate-x-[-50%] data-starting-style:data-activation-direction=right:translate-x-[50%] h-full w-auto p-1 transition-[opacity,transform,translate] duration-[0.35s] ease-[cubic-bezier(0.22,1,0.36,1)] group-data-[viewport=false]/navigation-menu:rounded-lg group-data-[viewport=false]/navigation-menu:bg-popover group-data-[viewport=false]/navigation-menu:text-popover-foreground group-data-[viewport=false]/navigation-menu:shadow group-data-[viewport=false]/navigation-menu:ring-1 group-data-[viewport=false]/navigation-menu:ring-foreground/10 group-data-[viewport=false]/navigation-menu:duration-300 data-ending-style:opacity-0 data-starting-style:opacity-0 data-[motion=from-end]:slide-in-from-right-52 data-[motion=from-start]:slide-in-from-left-52 data-[motion=to-end]:slide-out-to-right-52 data-[motion=to-start]:slide-out-to-left-52 data-[motion^=from-]:animate-in data-[motion^=from-]:fade-in data-[motion^=to-]:animate-out data-[motion^=to-]:fade-out **:data-[slot=navigation-menu-link]:focus:ring-0 **:data-[slot=navigation-menu-link]:focus:outline-none group-data-[viewport=false]/navigation-menu:data-open:animate-in group-data-[viewport=false]/navigation-menu:data-open:fade-in-0 group-data-[viewport=false]/navigation-menu:data-open:zoom-in-95 group-data-[viewport=false]/navigation-menu:data-closed:animate-out group-data-[viewport=false]/navigation-menu:data-closed:fade-out-0 group-data-[viewport=false]/navigation-menu:data-closed:zoom-out-95",
        className
      )}
      {...props}
    />
  )
}

function NavigationMenuPositioner({
  className,
  side = "bottom",
  sideOffset = 8,
  align = "start",
  alignOffset = 0,
  ...props
}: NavigationMenuPrimitive.Positioner.Props) {
  return (
    <NavigationMenuPrimitive.Portal>
      <NavigationMenuPrimitive.Positioner
        side={side}
        sideOffset={sideOffset}
        align={align}
        alignOffset={alignOffset}
        className={cn(
          "isolate z-50 h-(--positioner-height) w-(--positioner-width) max-w-(--available-width) transition-[top,left,right,bottom] duration-[0.35s] ease-[cubic-bezier(0.22,1,0.36,1)] data-instant:transition-none data-[side=bottom]:before:top-[-10px] data-[side=bottom]:before:right-0 data-[side=bottom]:before:left-0",
          className
        )}
        {...props}
      >
        <NavigationMenuPrimitive.Popup className="data-[ending-style]:easing-[ease] xs:w-(--popup-width) relative h-(--popup-height) w-(--popup-width) origin-(--transform-origin) rounded-lg bg-popover text-popover-foreground shadow ring-1 ring-foreground/10 transition-[opacity,transform,width,height,scale,translate] duration-[0.35s] ease-[cubic-bezier(0.22,1,0.36,1)] outline-none data-ending-style:scale-90 data-ending-style:opacity-0 data-ending-style:duration-150 data-starting-style:scale-90 data-starting-style:opacity-0">
          <NavigationMenuPrimitive.Viewport className="relative size-full overflow-hidden" />
        </NavigationMenuPrimitive.Popup>
      </NavigationMenuPrimitive.Positioner>
    </NavigationMenuPrimitive.Portal>
  )
}

function NavigationMenuLink({
  className,
  ...props
}: NavigationMenuPrimitive.Link.Props) {
  return (
    <NavigationMenuPrimitive.Link
      data-slot="navigation-menu-link"
      className={cn(
        "flex items-center gap-2 rounded-lg p-2 text-sm transition-all outline-none hover:bg-muted focus:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-1 in-data-[slot=navigation-menu-content]:rounded-md data-active:bg-muted/50 data-active:hover:bg-muted data-active:focus:bg-muted [&_svg:not([class*='size-'])]:size-4",
        className
      )}
      {...props}
    />
  )
}

function NavigationMenuIndicator({
  className,
  ...props
}: React.ComponentPropsWithRef<typeof NavigationMenuPrimitive.Icon>) {
  return (
    <NavigationMenuPrimitive.Icon
      data-slot="navigation-menu-indicator"
      className={cn(
        "top-full z-1 flex h-1.5 items-end justify-center overflow-hidden data-[state=hidden]:animate-out data-[state=hidden]:fade-out data-[state=visible]:animate-in data-[state=visible]:fade-in",
        className
      )}
      {...props}
    >
      <div className="relative top-[60%] h-2 w-2 rotate-45 rounded-tl-sm bg-border shadow-md" />
    </NavigationMenuPrimitive.Icon>
  )
}

export {
  NavigationMenu,
  NavigationMenuContent,
  NavigationMenuIndicator,
  NavigationMenuItem,
  NavigationMenuLink,
  NavigationMenuList,
  NavigationMenuTrigger,
  navigationMenuTriggerStyle,
  NavigationMenuPositioner,
}
```

---

## `frontend/src/components/ui/pagination.tsx`

```tsx
import * as React from "react"

import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import { ChevronLeftIcon, ChevronRightIcon, MoreHorizontalIcon } from "lucide-react"

function Pagination({ className, ...props }: React.ComponentProps<"nav">) {
  return (
    <nav
      role="navigation"
      aria-label="pagination"
      data-slot="pagination"
      className={cn("mx-auto flex w-full justify-center", className)}
      {...props}
    />
  )
}

function PaginationContent({
  className,
  ...props
}: React.ComponentProps<"ul">) {
  return (
    <ul
      data-slot="pagination-content"
      className={cn("flex items-center gap-0.5", className)}
      {...props}
    />
  )
}

function PaginationItem({ ...props }: React.ComponentProps<"li">) {
  return <li data-slot="pagination-item" {...props} />
}

type PaginationLinkProps = {
  isActive?: boolean
} & Pick<React.ComponentProps<typeof Button>, "size"> &
  React.ComponentProps<"a">

function PaginationLink({
  className,
  isActive,
  size = "icon",
  ...props
}: PaginationLinkProps) {
  return (
    <Button
      variant={isActive ? "outline" : "ghost"}
      size={size}
      className={cn(className)}
      nativeButton={false}
      render={
        <a
          aria-current={isActive ? "page" : undefined}
          data-slot="pagination-link"
          data-active={isActive}
          {...props}
        />
      }
    />
  )
}

function PaginationPrevious({
  className,
  text = "Previous",
  ...props
}: React.ComponentProps<typeof PaginationLink> & { text?: string }) {
  return (
    <PaginationLink
      aria-label="Go to previous page"
      size="default"
      className={cn("pl-1.5!", className)}
      {...props}
    >
      <ChevronLeftIcon data-icon="inline-start" />
      <span className="hidden sm:block">{text}</span>
    </PaginationLink>
  )
}

function PaginationNext({
  className,
  text = "Next",
  ...props
}: React.ComponentProps<typeof PaginationLink> & { text?: string }) {
  return (
    <PaginationLink
      aria-label="Go to next page"
      size="default"
      className={cn("pr-1.5!", className)}
      {...props}
    >
      <span className="hidden sm:block">{text}</span>
      <ChevronRightIcon data-icon="inline-end" />
    </PaginationLink>
  )
}

function PaginationEllipsis({
  className,
  ...props
}: React.ComponentProps<"span">) {
  return (
    <span
      aria-hidden
      data-slot="pagination-ellipsis"
      className={cn(
        "flex size-8 items-center justify-center [&_svg:not([class*='size-'])]:size-4",
        className
      )}
      {...props}
    >
      <MoreHorizontalIcon
      />
      <span className="sr-only">More pages</span>
    </span>
  )
}

export {
  Pagination,
  PaginationContent,
  PaginationEllipsis,
  PaginationItem,
  PaginationLink,
  PaginationNext,
  PaginationPrevious,
}
```

---

## `frontend/src/components/ui/popover.tsx`

```tsx
"use client"

import * as React from "react"
import { Popover as PopoverPrimitive } from "@base-ui/react/popover"

import { cn } from "@/lib/utils"

function Popover({ ...props }: PopoverPrimitive.Root.Props) {
  return <PopoverPrimitive.Root data-slot="popover" {...props} />
}

function PopoverTrigger({ ...props }: PopoverPrimitive.Trigger.Props) {
  return <PopoverPrimitive.Trigger data-slot="popover-trigger" {...props} />
}

function PopoverContent({
  className,
  align = "center",
  alignOffset = 0,
  side = "bottom",
  sideOffset = 4,
  ...props
}: PopoverPrimitive.Popup.Props &
  Pick<
    PopoverPrimitive.Positioner.Props,
    "align" | "alignOffset" | "side" | "sideOffset"
  >) {
  return (
    <PopoverPrimitive.Portal>
      <PopoverPrimitive.Positioner
        align={align}
        alignOffset={alignOffset}
        side={side}
        sideOffset={sideOffset}
        className="isolate z-50"
      >
        <PopoverPrimitive.Popup
          data-slot="popover-content"
          className={cn(
            "z-50 flex w-72 origin-(--transform-origin) flex-col gap-2.5 rounded-lg bg-popover p-2.5 text-sm text-popover-foreground shadow-md ring-1 ring-foreground/10 outline-hidden duration-100 data-[side=bottom]:slide-in-from-top-2 data-[side=inline-end]:slide-in-from-left-2 data-[side=inline-start]:slide-in-from-right-2 data-[side=left]:slide-in-from-right-2 data-[side=right]:slide-in-from-left-2 data-[side=top]:slide-in-from-bottom-2 data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:fade-out-0 data-closed:zoom-out-95",
            className
          )}
          {...props}
        />
      </PopoverPrimitive.Positioner>
    </PopoverPrimitive.Portal>
  )
}

function PopoverHeader({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="popover-header"
      className={cn("flex flex-col gap-0.5 text-sm", className)}
      {...props}
    />
  )
}

function PopoverTitle({ className, ...props }: PopoverPrimitive.Title.Props) {
  return (
    <PopoverPrimitive.Title
      data-slot="popover-title"
      className={cn("font-medium", className)}
      {...props}
    />
  )
}

function PopoverDescription({
  className,
  ...props
}: PopoverPrimitive.Description.Props) {
  return (
    <PopoverPrimitive.Description
      data-slot="popover-description"
      className={cn("text-muted-foreground", className)}
      {...props}
    />
  )
}

export {
  Popover,
  PopoverContent,
  PopoverDescription,
  PopoverHeader,
  PopoverTitle,
  PopoverTrigger,
}
```

---

## `frontend/src/components/ui/progress.tsx`

```tsx
"use client"

import { Progress as ProgressPrimitive } from "@base-ui/react/progress"

import { cn } from "@/lib/utils"

function Progress({
  className,
  children,
  value,
  ...props
}: ProgressPrimitive.Root.Props) {
  return (
    <ProgressPrimitive.Root
      value={value}
      data-slot="progress"
      className={cn("flex flex-wrap gap-3", className)}
      {...props}
    >
      {children}
      <ProgressTrack>
        <ProgressIndicator />
      </ProgressTrack>
    </ProgressPrimitive.Root>
  )
}

function ProgressTrack({ className, ...props }: ProgressPrimitive.Track.Props) {
  return (
    <ProgressPrimitive.Track
      className={cn(
        "relative flex h-1 w-full items-center overflow-x-hidden rounded-full bg-muted",
        className
      )}
      data-slot="progress-track"
      {...props}
    />
  )
}

function ProgressIndicator({
  className,
  ...props
}: ProgressPrimitive.Indicator.Props) {
  return (
    <ProgressPrimitive.Indicator
      data-slot="progress-indicator"
      className={cn("h-full bg-primary transition-all", className)}
      {...props}
    />
  )
}

function ProgressLabel({ className, ...props }: ProgressPrimitive.Label.Props) {
  return (
    <ProgressPrimitive.Label
      className={cn("text-sm font-medium", className)}
      data-slot="progress-label"
      {...props}
    />
  )
}

function ProgressValue({ className, ...props }: ProgressPrimitive.Value.Props) {
  return (
    <ProgressPrimitive.Value
      className={cn(
        "ml-auto text-sm text-muted-foreground tabular-nums",
        className
      )}
      data-slot="progress-value"
      {...props}
    />
  )
}

export {
  Progress,
  ProgressTrack,
  ProgressIndicator,
  ProgressLabel,
  ProgressValue,
}
```

---

## `frontend/src/components/ui/radio-group.tsx`

```tsx
"use client"

import { Radio as RadioPrimitive } from "@base-ui/react/radio"
import { RadioGroup as RadioGroupPrimitive } from "@base-ui/react/radio-group"

import { cn } from "@/lib/utils"

function RadioGroup({ className, ...props }: RadioGroupPrimitive.Props) {
  return (
    <RadioGroupPrimitive
      data-slot="radio-group"
      className={cn("grid w-full gap-2", className)}
      {...props}
    />
  )
}

function RadioGroupItem({ className, ...props }: RadioPrimitive.Root.Props) {
  return (
    <RadioPrimitive.Root
      data-slot="radio-group-item"
      className={cn(
        "group/radio-group-item peer relative flex aspect-square size-4 shrink-0 rounded-full border border-input outline-none after:absolute after:-inset-x-3 after:-inset-y-2 focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-3 aria-invalid:ring-destructive/20 aria-invalid:aria-checked:border-primary dark:bg-input/30 dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/40 data-checked:border-primary data-checked:bg-primary data-checked:text-primary-foreground dark:data-checked:bg-primary",
        className
      )}
      {...props}
    >
      <RadioPrimitive.Indicator
        data-slot="radio-group-indicator"
        className="flex size-4 items-center justify-center"
      >
        <span className="absolute top-1/2 left-1/2 size-2 -translate-x-1/2 -translate-y-1/2 rounded-full bg-primary-foreground" />
      </RadioPrimitive.Indicator>
    </RadioPrimitive.Root>
  )
}

export { RadioGroup, RadioGroupItem }
```

---

## `frontend/src/components/ui/resizable.tsx`

```tsx
"use client"

import * as ResizablePrimitive from "react-resizable-panels"

import { cn } from "@/lib/utils"

function ResizablePanelGroup({
  className,
  ...props
}: ResizablePrimitive.GroupProps) {
  return (
    <ResizablePrimitive.Group
      data-slot="resizable-panel-group"
      className={cn(
        "flex h-full w-full aria-[orientation=vertical]:flex-col",
        className
      )}
      {...props}
    />
  )
}

function ResizablePanel({ ...props }: ResizablePrimitive.PanelProps) {
  return <ResizablePrimitive.Panel data-slot="resizable-panel" {...props} />
}

function ResizableHandle({
  withHandle,
  className,
  ...props
}: ResizablePrimitive.SeparatorProps & {
  withHandle?: boolean
}) {
  return (
    <ResizablePrimitive.Separator
      data-slot="resizable-handle"
      className={cn(
        "relative flex w-px items-center justify-center bg-border ring-offset-background after:absolute after:inset-y-0 after:left-1/2 after:w-1 after:-translate-x-1/2 focus-visible:ring-1 focus-visible:ring-ring focus-visible:outline-hidden aria-[orientation=horizontal]:h-px aria-[orientation=horizontal]:w-full aria-[orientation=horizontal]:after:left-0 aria-[orientation=horizontal]:after:h-1 aria-[orientation=horizontal]:after:w-full aria-[orientation=horizontal]:after:translate-x-0 aria-[orientation=horizontal]:after:-translate-y-1/2 [&[aria-orientation=horizontal]>div]:rotate-90",
        className
      )}
      {...props}
    >
      {withHandle && (
        <div className="z-10 flex h-6 w-1 shrink-0 rounded-lg bg-border" />
      )}
    </ResizablePrimitive.Separator>
  )
}

export { ResizableHandle, ResizablePanel, ResizablePanelGroup }
```

---

## `frontend/src/components/ui/scroll-area.tsx`

```tsx
"use client"

import * as React from "react"
import { ScrollArea as ScrollAreaPrimitive } from "@base-ui/react/scroll-area"

import { cn } from "@/lib/utils"

function ScrollArea({
  className,
  children,
  ...props
}: ScrollAreaPrimitive.Root.Props) {
  return (
    <ScrollAreaPrimitive.Root
      data-slot="scroll-area"
      className={cn("relative", className)}
      {...props}
    >
      <ScrollAreaPrimitive.Viewport
        data-slot="scroll-area-viewport"
        className="size-full rounded-[inherit] transition-[color,box-shadow] outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-1"
      >
        {children}
      </ScrollAreaPrimitive.Viewport>
      <ScrollBar />
      <ScrollAreaPrimitive.Corner />
    </ScrollAreaPrimitive.Root>
  )
}

function ScrollBar({
  className,
  orientation = "vertical",
  ...props
}: ScrollAreaPrimitive.Scrollbar.Props) {
  return (
    <ScrollAreaPrimitive.Scrollbar
      data-slot="scroll-area-scrollbar"
      data-orientation={orientation}
      orientation={orientation}
      className={cn(
        "flex touch-none p-px transition-colors select-none data-horizontal:h-2.5 data-horizontal:flex-col data-horizontal:border-t data-horizontal:border-t-transparent data-vertical:h-full data-vertical:w-2.5 data-vertical:border-l data-vertical:border-l-transparent",
        className
      )}
      {...props}
    >
      <ScrollAreaPrimitive.Thumb
        data-slot="scroll-area-thumb"
        className="relative flex-1 rounded-full bg-border"
      />
    </ScrollAreaPrimitive.Scrollbar>
  )
}

export { ScrollArea, ScrollBar }
```

---

## `frontend/src/components/ui/select.tsx`

```tsx
"use client"

import * as React from "react"
import { Select as SelectPrimitive } from "@base-ui/react/select"

import { cn } from "@/lib/utils"
import { ChevronDownIcon, CheckIcon, ChevronUpIcon } from "lucide-react"

const Select = SelectPrimitive.Root

function SelectGroup({ className, ...props }: SelectPrimitive.Group.Props) {
  return (
    <SelectPrimitive.Group
      data-slot="select-group"
      className={cn("scroll-my-1 p-1", className)}
      {...props}
    />
  )
}

function SelectValue({ className, ...props }: SelectPrimitive.Value.Props) {
  return (
    <SelectPrimitive.Value
      data-slot="select-value"
      className={cn("flex flex-1 text-left", className)}
      {...props}
    />
  )
}

function SelectTrigger({
  className,
  size = "default",
  children,
  ...props
}: SelectPrimitive.Trigger.Props & {
  size?: "sm" | "default"
}) {
  return (
    <SelectPrimitive.Trigger
      data-slot="select-trigger"
      data-size={size}
      className={cn(
        "flex w-fit items-center justify-between gap-1.5 rounded-lg border border-input bg-transparent py-2 pr-2 pl-2.5 text-sm whitespace-nowrap transition-colors outline-none select-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-3 aria-invalid:ring-destructive/20 data-placeholder:text-muted-foreground data-[size=default]:h-8 data-[size=sm]:h-7 data-[size=sm]:rounded-[min(var(--radius-md),10px)] *:data-[slot=select-value]:line-clamp-1 *:data-[slot=select-value]:flex *:data-[slot=select-value]:items-center *:data-[slot=select-value]:gap-1.5 dark:bg-input/30 dark:hover:bg-input/50 dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/40 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
        className
      )}
      {...props}
    >
      {children}
      <SelectPrimitive.Icon
        render={
          <ChevronDownIcon className="pointer-events-none size-4 text-muted-foreground" />
        }
      />
    </SelectPrimitive.Trigger>
  )
}

function SelectContent({
  className,
  children,
  side = "bottom",
  sideOffset = 4,
  align = "center",
  alignOffset = 0,
  alignItemWithTrigger = true,
  ...props
}: SelectPrimitive.Popup.Props &
  Pick<
    SelectPrimitive.Positioner.Props,
    "align" | "alignOffset" | "side" | "sideOffset" | "alignItemWithTrigger"
  >) {
  return (
    <SelectPrimitive.Portal>
      <SelectPrimitive.Positioner
        side={side}
        sideOffset={sideOffset}
        align={align}
        alignOffset={alignOffset}
        alignItemWithTrigger={alignItemWithTrigger}
        className="isolate z-50"
      >
        <SelectPrimitive.Popup
          data-slot="select-content"
          data-align-trigger={alignItemWithTrigger}
          className={cn("relative isolate z-50 max-h-(--available-height) w-(--anchor-width) min-w-36 origin-(--transform-origin) overflow-x-hidden overflow-y-auto rounded-lg bg-popover text-popover-foreground shadow-md ring-1 ring-foreground/10 duration-100 data-[align-trigger=true]:animate-none data-[side=bottom]:slide-in-from-top-2 data-[side=inline-end]:slide-in-from-left-2 data-[side=inline-start]:slide-in-from-right-2 data-[side=left]:slide-in-from-right-2 data-[side=right]:slide-in-from-left-2 data-[side=top]:slide-in-from-bottom-2 data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:fade-out-0 data-closed:zoom-out-95", className )}
          {...props}
        >
          <SelectScrollUpButton />
          <SelectPrimitive.List>{children}</SelectPrimitive.List>
          <SelectScrollDownButton />
        </SelectPrimitive.Popup>
      </SelectPrimitive.Positioner>
    </SelectPrimitive.Portal>
  )
}

function SelectLabel({
  className,
  ...props
}: SelectPrimitive.GroupLabel.Props) {
  return (
    <SelectPrimitive.GroupLabel
      data-slot="select-label"
      className={cn("px-1.5 py-1 text-xs text-muted-foreground", className)}
      {...props}
    />
  )
}

function SelectItem({
  className,
  children,
  ...props
}: SelectPrimitive.Item.Props) {
  return (
    <SelectPrimitive.Item
      data-slot="select-item"
      className={cn(
        "relative flex w-full cursor-default items-center gap-1.5 rounded-md py-1 pr-8 pl-1.5 text-sm outline-hidden select-none focus:bg-accent focus:text-accent-foreground not-data-[variant=destructive]:focus:**:text-accent-foreground data-disabled:pointer-events-none data-disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4 *:[span]:last:flex *:[span]:last:items-center *:[span]:last:gap-2",
        className
      )}
      {...props}
    >
      <SelectPrimitive.ItemText className="flex flex-1 shrink-0 gap-2 whitespace-nowrap">
        {children}
      </SelectPrimitive.ItemText>
      <SelectPrimitive.ItemIndicator
        render={
          <span className="pointer-events-none absolute right-2 flex size-4 items-center justify-center" />
        }
      >
        <CheckIcon className="pointer-events-none" />
      </SelectPrimitive.ItemIndicator>
    </SelectPrimitive.Item>
  )
}

function SelectSeparator({
  className,
  ...props
}: SelectPrimitive.Separator.Props) {
  return (
    <SelectPrimitive.Separator
      data-slot="select-separator"
      className={cn("pointer-events-none -mx-1 my-1 h-px bg-border", className)}
      {...props}
    />
  )
}

function SelectScrollUpButton({
  className,
  ...props
}: React.ComponentProps<typeof SelectPrimitive.ScrollUpArrow>) {
  return (
    <SelectPrimitive.ScrollUpArrow
      data-slot="select-scroll-up-button"
      className={cn(
        "top-0 z-10 flex w-full cursor-default items-center justify-center bg-popover py-1 [&_svg:not([class*='size-'])]:size-4",
        className
      )}
      {...props}
    >
      <ChevronUpIcon
      />
    </SelectPrimitive.ScrollUpArrow>
  )
}

function SelectScrollDownButton({
  className,
  ...props
}: React.ComponentProps<typeof SelectPrimitive.ScrollDownArrow>) {
  return (
    <SelectPrimitive.ScrollDownArrow
      data-slot="select-scroll-down-button"
      className={cn(
        "bottom-0 z-10 flex w-full cursor-default items-center justify-center bg-popover py-1 [&_svg:not([class*='size-'])]:size-4",
        className
      )}
      {...props}
    >
      <ChevronDownIcon
      />
    </SelectPrimitive.ScrollDownArrow>
  )
}

export {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectLabel,
  SelectScrollDownButton,
  SelectScrollUpButton,
  SelectSeparator,
  SelectTrigger,
  SelectValue,
}
```

---

## `frontend/src/components/ui/separator.tsx`

```tsx
"use client"

import { Separator as SeparatorPrimitive } from "@base-ui/react/separator"

import { cn } from "@/lib/utils"

function Separator({
  className,
  orientation = "horizontal",
  ...props
}: SeparatorPrimitive.Props) {
  return (
    <SeparatorPrimitive
      data-slot="separator"
      orientation={orientation}
      className={cn(
        "shrink-0 bg-border data-horizontal:h-px data-horizontal:w-full data-vertical:w-px data-vertical:self-stretch",
        className
      )}
      {...props}
    />
  )
}

export { Separator }
```

---

## `frontend/src/components/ui/sheet.tsx`

```tsx
"use client"

import * as React from "react"
import { Dialog as SheetPrimitive } from "@base-ui/react/dialog"

import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import { XIcon } from "lucide-react"

function Sheet({ ...props }: SheetPrimitive.Root.Props) {
  return <SheetPrimitive.Root data-slot="sheet" {...props} />
}

function SheetTrigger({ ...props }: SheetPrimitive.Trigger.Props) {
  return <SheetPrimitive.Trigger data-slot="sheet-trigger" {...props} />
}

function SheetClose({ ...props }: SheetPrimitive.Close.Props) {
  return <SheetPrimitive.Close data-slot="sheet-close" {...props} />
}

function SheetPortal({ ...props }: SheetPrimitive.Portal.Props) {
  return <SheetPrimitive.Portal data-slot="sheet-portal" {...props} />
}

function SheetOverlay({ className, ...props }: SheetPrimitive.Backdrop.Props) {
  return (
    <SheetPrimitive.Backdrop
      data-slot="sheet-overlay"
      className={cn(
        "fixed inset-0 z-50 bg-black/10 transition-opacity duration-150 data-ending-style:opacity-0 data-starting-style:opacity-0 supports-backdrop-filter:backdrop-blur-xs",
        className
      )}
      {...props}
    />
  )
}

function SheetContent({
  className,
  children,
  side = "right",
  showCloseButton = true,
  ...props
}: SheetPrimitive.Popup.Props & {
  side?: "top" | "right" | "bottom" | "left"
  showCloseButton?: boolean
}) {
  return (
    <SheetPortal>
      <SheetOverlay />
      <SheetPrimitive.Popup
        data-slot="sheet-content"
        data-side={side}
        className={cn(
          "fixed z-50 flex flex-col gap-4 bg-popover bg-clip-padding text-sm text-popover-foreground shadow-lg transition duration-200 ease-in-out data-ending-style:opacity-0 data-starting-style:opacity-0 data-[side=bottom]:inset-x-0 data-[side=bottom]:bottom-0 data-[side=bottom]:h-auto data-[side=bottom]:border-t data-[side=bottom]:data-ending-style:translate-y-[2.5rem] data-[side=bottom]:data-starting-style:translate-y-[2.5rem] data-[side=left]:inset-y-0 data-[side=left]:left-0 data-[side=left]:h-full data-[side=left]:w-3/4 data-[side=left]:border-r data-[side=left]:data-ending-style:translate-x-[-2.5rem] data-[side=left]:data-starting-style:translate-x-[-2.5rem] data-[side=right]:inset-y-0 data-[side=right]:right-0 data-[side=right]:h-full data-[side=right]:w-3/4 data-[side=right]:border-l data-[side=right]:data-ending-style:translate-x-[2.5rem] data-[side=right]:data-starting-style:translate-x-[2.5rem] data-[side=top]:inset-x-0 data-[side=top]:top-0 data-[side=top]:h-auto data-[side=top]:border-b data-[side=top]:data-ending-style:translate-y-[-2.5rem] data-[side=top]:data-starting-style:translate-y-[-2.5rem] data-[side=left]:sm:max-w-sm data-[side=right]:sm:max-w-sm",
          className
        )}
        {...props}
      >
        {children}
        {showCloseButton && (
          <SheetPrimitive.Close
            data-slot="sheet-close"
            render={
              <Button
                variant="ghost"
                className="absolute top-3 right-3"
                size="icon-sm"
              />
            }
          >
            <XIcon
            />
            <span className="sr-only">Close</span>
          </SheetPrimitive.Close>
        )}
      </SheetPrimitive.Popup>
    </SheetPortal>
  )
}

function SheetHeader({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="sheet-header"
      className={cn("flex flex-col gap-0.5 p-4", className)}
      {...props}
    />
  )
}

function SheetFooter({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="sheet-footer"
      className={cn("mt-auto flex flex-col gap-2 p-4", className)}
      {...props}
    />
  )
}

function SheetTitle({ className, ...props }: SheetPrimitive.Title.Props) {
  return (
    <SheetPrimitive.Title
      data-slot="sheet-title"
      className={cn(
        "font-heading text-base font-medium text-foreground",
        className
      )}
      {...props}
    />
  )
}

function SheetDescription({
  className,
  ...props
}: SheetPrimitive.Description.Props) {
  return (
    <SheetPrimitive.Description
      data-slot="sheet-description"
      className={cn("text-sm text-muted-foreground", className)}
      {...props}
    />
  )
}

export {
  Sheet,
  SheetTrigger,
  SheetClose,
  SheetContent,
  SheetHeader,
  SheetFooter,
  SheetTitle,
  SheetDescription,
}
```

---

## `frontend/src/components/ui/sidebar.tsx`

```tsx
"use client"

import * as React from "react"
import { mergeProps } from "@base-ui/react/merge-props"
import { useRender } from "@base-ui/react/use-render"
import { cva, type VariantProps } from "class-variance-authority"

import { useIsMobile } from "@/hooks/use-mobile"
import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Separator } from "@/components/ui/separator"
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { PanelLeftIcon } from "lucide-react"

const SIDEBAR_COOKIE_NAME = "sidebar_state"
const SIDEBAR_COOKIE_MAX_AGE = 60 * 60 * 24 * 7
const SIDEBAR_WIDTH = "16rem"
const SIDEBAR_WIDTH_MOBILE = "18rem"
const SIDEBAR_WIDTH_ICON = "3rem"
const SIDEBAR_KEYBOARD_SHORTCUT = "b"

type SidebarContextProps = {
  state: "expanded" | "collapsed"
  open: boolean
  setOpen: (open: boolean) => void
  openMobile: boolean
  setOpenMobile: (open: boolean) => void
  isMobile: boolean
  toggleSidebar: () => void
}

const SidebarContext = React.createContext<SidebarContextProps | null>(null)

function useSidebar() {
  const context = React.useContext(SidebarContext)
  if (!context) {
    throw new Error("useSidebar must be used within a SidebarProvider.")
  }

  return context
}

function SidebarProvider({
  defaultOpen = true,
  open: openProp,
  onOpenChange: setOpenProp,
  className,
  style,
  children,
  ...props
}: React.ComponentProps<"div"> & {
  defaultOpen?: boolean
  open?: boolean
  onOpenChange?: (open: boolean) => void
}) {
  const isMobile = useIsMobile()
  const [openMobile, setOpenMobile] = React.useState(false)

  // This is the internal state of the sidebar.
  // We use openProp and setOpenProp for control from outside the component.
  const [_open, _setOpen] = React.useState(defaultOpen)
  const open = openProp ?? _open
  const setOpen = React.useCallback(
    (value: boolean | ((value: boolean) => boolean)) => {
      const openState = typeof value === "function" ? value(open) : value
      if (setOpenProp) {
        setOpenProp(openState)
      } else {
        _setOpen(openState)
      }

      // This sets the cookie to keep the sidebar state.
      document.cookie = `${SIDEBAR_COOKIE_NAME}=${openState}; path=/; max-age=${SIDEBAR_COOKIE_MAX_AGE}`
    },
    [setOpenProp, open]
  )

  // Helper to toggle the sidebar.
  const toggleSidebar = React.useCallback(() => {
    return isMobile ? setOpenMobile((open) => !open) : setOpen((open) => !open)
  }, [isMobile, setOpen, setOpenMobile])

  // Adds a keyboard shortcut to toggle the sidebar.
  React.useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      if (
        event.key === SIDEBAR_KEYBOARD_SHORTCUT &&
        (event.metaKey || event.ctrlKey)
      ) {
        event.preventDefault()
        toggleSidebar()
      }
    }

    window.addEventListener("keydown", handleKeyDown)
    return () => window.removeEventListener("keydown", handleKeyDown)
  }, [toggleSidebar])

  // We add a state so that we can do data-state="expanded" or "collapsed".
  // This makes it easier to style the sidebar with Tailwind classes.
  const state = open ? "expanded" : "collapsed"

  const contextValue = React.useMemo<SidebarContextProps>(
    () => ({
      state,
      open,
      setOpen,
      isMobile,
      openMobile,
      setOpenMobile,
      toggleSidebar,
    }),
    [state, open, setOpen, isMobile, openMobile, setOpenMobile, toggleSidebar]
  )

  return (
    <SidebarContext.Provider value={contextValue}>
      <div
        data-slot="sidebar-wrapper"
        style={
          {
            "--sidebar-width": SIDEBAR_WIDTH,
            "--sidebar-width-icon": SIDEBAR_WIDTH_ICON,
            ...style,
          } as React.CSSProperties
        }
        className={cn(
          "group/sidebar-wrapper flex min-h-svh w-full has-data-[variant=inset]:bg-sidebar",
          className
        )}
        {...props}
      >
        {children}
      </div>
    </SidebarContext.Provider>
  )
}

function Sidebar({
  side = "left",
  variant = "sidebar",
  collapsible = "offcanvas",
  className,
  children,
  dir,
  ...props
}: React.ComponentProps<"div"> & {
  side?: "left" | "right"
  variant?: "sidebar" | "floating" | "inset"
  collapsible?: "offcanvas" | "icon" | "none"
}) {
  const { isMobile, state, openMobile, setOpenMobile } = useSidebar()

  if (collapsible === "none") {
    return (
      <div
        data-slot="sidebar"
        className={cn(
          "flex h-full w-(--sidebar-width) flex-col bg-sidebar text-sidebar-foreground",
          className
        )}
        {...props}
      >
        {children}
      </div>
    )
  }

  if (isMobile) {
    return (
      <Sheet open={openMobile} onOpenChange={setOpenMobile} {...props}>
        <SheetContent
          dir={dir}
          data-sidebar="sidebar"
          data-slot="sidebar"
          data-mobile="true"
          className="w-(--sidebar-width) bg-sidebar p-0 text-sidebar-foreground [&>button]:hidden"
          style={
            {
              "--sidebar-width": SIDEBAR_WIDTH_MOBILE,
            } as React.CSSProperties
          }
          side={side}
        >
          <SheetHeader className="sr-only">
            <SheetTitle>Sidebar</SheetTitle>
            <SheetDescription>Displays the mobile sidebar.</SheetDescription>
          </SheetHeader>
          <div className="flex h-full w-full flex-col">{children}</div>
        </SheetContent>
      </Sheet>
    )
  }

  return (
    <div
      className="group peer hidden text-sidebar-foreground md:block"
      data-state={state}
      data-collapsible={state === "collapsed" ? collapsible : ""}
      data-variant={variant}
      data-side={side}
      data-slot="sidebar"
    >
      {/* This is what handles the sidebar gap on desktop */}
      <div
        data-slot="sidebar-gap"
        className={cn(
          "relative w-(--sidebar-width) bg-transparent transition-[width] duration-200 ease-linear",
          "group-data-[collapsible=offcanvas]:w-0",
          "group-data-[side=right]:rotate-180",
          variant === "floating" || variant === "inset"
            ? "group-data-[collapsible=icon]:w-[calc(var(--sidebar-width-icon)+(--spacing(4)))]"
            : "group-data-[collapsible=icon]:w-(--sidebar-width-icon)"
        )}
      />
      <div
        data-slot="sidebar-container"
        data-side={side}
        className={cn(
          "fixed inset-y-0 z-10 hidden h-svh w-(--sidebar-width) transition-[left,right,width] duration-200 ease-linear data-[side=left]:left-0 data-[side=left]:group-data-[collapsible=offcanvas]:left-[calc(var(--sidebar-width)*-1)] data-[side=right]:right-0 data-[side=right]:group-data-[collapsible=offcanvas]:right-[calc(var(--sidebar-width)*-1)] md:flex",
          // Adjust the padding for floating and inset variants.
          variant === "floating" || variant === "inset"
            ? "p-2 group-data-[collapsible=icon]:w-[calc(var(--sidebar-width-icon)+(--spacing(4))+2px)]"
            : "group-data-[collapsible=icon]:w-(--sidebar-width-icon) group-data-[side=left]:border-r group-data-[side=right]:border-l",
          className
        )}
        {...props}
      >
        <div
          data-sidebar="sidebar"
          data-slot="sidebar-inner"
          className="flex size-full flex-col bg-sidebar group-data-[variant=floating]:rounded-lg group-data-[variant=floating]:shadow-sm group-data-[variant=floating]:ring-1 group-data-[variant=floating]:ring-sidebar-border"
        >
          {children}
        </div>
      </div>
    </div>
  )
}

function SidebarTrigger({
  className,
  onClick,
  ...props
}: React.ComponentProps<typeof Button>) {
  const { toggleSidebar } = useSidebar()

  return (
    <Button
      data-sidebar="trigger"
      data-slot="sidebar-trigger"
      variant="ghost"
      size="icon-sm"
      className={cn(className)}
      onClick={(event) => {
        onClick?.(event)
        toggleSidebar()
      }}
      {...props}
    >
      <PanelLeftIcon />
      <span className="sr-only">Toggle Sidebar</span>
    </Button>
  )
}

function SidebarRail({ className, ...props }: React.ComponentProps<"button">) {
  const { toggleSidebar } = useSidebar()

  return (
    <button
      data-sidebar="rail"
      data-slot="sidebar-rail"
      aria-label="Toggle Sidebar"
      tabIndex={-1}
      onClick={toggleSidebar}
      title="Toggle Sidebar"
      className={cn(
        "absolute inset-y-0 z-20 hidden w-4 transition-all ease-linear group-data-[side=left]:-right-4 group-data-[side=right]:left-0 after:absolute after:inset-y-0 after:start-1/2 after:w-[2px] hover:after:bg-sidebar-border sm:flex ltr:-translate-x-1/2 rtl:-translate-x-1/2",
        "in-data-[side=left]:cursor-w-resize in-data-[side=right]:cursor-e-resize",
        "[[data-side=left][data-state=collapsed]_&]:cursor-e-resize [[data-side=right][data-state=collapsed]_&]:cursor-w-resize",
        "group-data-[collapsible=offcanvas]:translate-x-0 group-data-[collapsible=offcanvas]:after:left-full hover:group-data-[collapsible=offcanvas]:bg-sidebar",
        "[[data-side=left][data-collapsible=offcanvas]_&]:-right-2",
        "[[data-side=right][data-collapsible=offcanvas]_&]:-left-2",
        className
      )}
      {...props}
    />
  )
}

function SidebarInset({ className, ...props }: React.ComponentProps<"main">) {
  return (
    <main
      data-slot="sidebar-inset"
      className={cn(
        "relative flex w-full flex-1 flex-col bg-background md:peer-data-[variant=inset]:m-2 md:peer-data-[variant=inset]:ml-0 md:peer-data-[variant=inset]:rounded-xl md:peer-data-[variant=inset]:shadow-sm md:peer-data-[variant=inset]:peer-data-[state=collapsed]:ml-2",
        className
      )}
      {...props}
    />
  )
}

function SidebarInput({
  className,
  ...props
}: React.ComponentProps<typeof Input>) {
  return (
    <Input
      data-slot="sidebar-input"
      data-sidebar="input"
      className={cn("h-8 w-full bg-background shadow-none", className)}
      {...props}
    />
  )
}

function SidebarHeader({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="sidebar-header"
      data-sidebar="header"
      className={cn("flex flex-col gap-2 p-2", className)}
      {...props}
    />
  )
}

function SidebarFooter({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="sidebar-footer"
      data-sidebar="footer"
      className={cn("flex flex-col gap-2 p-2", className)}
      {...props}
    />
  )
}

function SidebarSeparator({
  className,
  ...props
}: React.ComponentProps<typeof Separator>) {
  return (
    <Separator
      data-slot="sidebar-separator"
      data-sidebar="separator"
      className={cn("mx-2 w-auto bg-sidebar-border", className)}
      {...props}
    />
  )
}

function SidebarContent({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="sidebar-content"
      data-sidebar="content"
      className={cn(
        "no-scrollbar flex min-h-0 flex-1 flex-col gap-0 overflow-auto group-data-[collapsible=icon]:overflow-hidden",
        className
      )}
      {...props}
    />
  )
}

function SidebarGroup({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="sidebar-group"
      data-sidebar="group"
      className={cn("relative flex w-full min-w-0 flex-col p-2", className)}
      {...props}
    />
  )
}

function SidebarGroupLabel({
  className,
  render,
  ...props
}: useRender.ComponentProps<"div"> & React.ComponentProps<"div">) {
  return useRender({
    defaultTagName: "div",
    props: mergeProps<"div">(
      {
        className: cn(
          "flex h-8 shrink-0 items-center rounded-md px-2 text-xs font-medium text-sidebar-foreground/70 ring-sidebar-ring outline-hidden transition-[margin,opacity] duration-200 ease-linear group-data-[collapsible=icon]:-mt-8 group-data-[collapsible=icon]:opacity-0 focus-visible:ring-2 [&>svg]:size-4 [&>svg]:shrink-0",
          className
        ),
      },
      props
    ),
    render,
    state: {
      slot: "sidebar-group-label",
      sidebar: "group-label",
    },
  })
}

function SidebarGroupAction({
  className,
  render,
  ...props
}: useRender.ComponentProps<"button"> & React.ComponentProps<"button">) {
  return useRender({
    defaultTagName: "button",
    props: mergeProps<"button">(
      {
        className: cn(
          "absolute top-3.5 right-3 flex aspect-square w-5 items-center justify-center rounded-md p-0 text-sidebar-foreground ring-sidebar-ring outline-hidden transition-transform group-data-[collapsible=icon]:hidden after:absolute after:-inset-2 hover:bg-sidebar-accent hover:text-sidebar-accent-foreground focus-visible:ring-2 md:after:hidden [&>svg]:size-4 [&>svg]:shrink-0",
          className
        ),
      },
      props
    ),
    render,
    state: {
      slot: "sidebar-group-action",
      sidebar: "group-action",
    },
  })
}

function SidebarGroupContent({
  className,
  ...props
}: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="sidebar-group-content"
      data-sidebar="group-content"
      className={cn("w-full text-sm", className)}
      {...props}
    />
  )
}

function SidebarMenu({ className, ...props }: React.ComponentProps<"ul">) {
  return (
    <ul
      data-slot="sidebar-menu"
      data-sidebar="menu"
      className={cn("flex w-full min-w-0 flex-col gap-0", className)}
      {...props}
    />
  )
}

function SidebarMenuItem({ className, ...props }: React.ComponentProps<"li">) {
  return (
    <li
      data-slot="sidebar-menu-item"
      data-sidebar="menu-item"
      className={cn("group/menu-item relative", className)}
      {...props}
    />
  )
}

const sidebarMenuButtonVariants = cva(
  "peer/menu-button group/menu-button flex w-full items-center gap-2 overflow-hidden rounded-md p-2 text-left text-sm ring-sidebar-ring outline-hidden transition-[width,height,padding] group-has-data-[sidebar=menu-action]/menu-item:pr-8 group-data-[collapsible=icon]:size-8! group-data-[collapsible=icon]:p-2! hover:bg-sidebar-accent hover:text-sidebar-accent-foreground focus-visible:ring-2 active:bg-sidebar-accent active:text-sidebar-accent-foreground disabled:pointer-events-none disabled:opacity-50 aria-disabled:pointer-events-none aria-disabled:opacity-50 data-open:hover:bg-sidebar-accent data-open:hover:text-sidebar-accent-foreground data-active:bg-sidebar-accent data-active:font-medium data-active:text-sidebar-accent-foreground [&_svg]:size-4 [&_svg]:shrink-0 [&>span:last-child]:truncate",
  {
    variants: {
      variant: {
        default: "hover:bg-sidebar-accent hover:text-sidebar-accent-foreground",
        outline:
          "bg-background shadow-[0_0_0_1px_var(--sidebar-border)] hover:bg-sidebar-accent hover:text-sidebar-accent-foreground hover:shadow-[0_0_0_1px_var(--sidebar-accent)]",
      },
      size: {
        default: "h-8 text-sm",
        sm: "h-7 text-xs",
        lg: "h-12 text-sm group-data-[collapsible=icon]:p-0!",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  }
)

function SidebarMenuButton({
  render,
  isActive = false,
  variant = "default",
  size = "default",
  tooltip,
  className,
  ...props
}: useRender.ComponentProps<"button"> &
  React.ComponentProps<"button"> & {
    isActive?: boolean
    tooltip?: string | React.ComponentProps<typeof TooltipContent>
  } & VariantProps<typeof sidebarMenuButtonVariants>) {
  const { isMobile, state } = useSidebar()
  const comp = useRender({
    defaultTagName: "button",
    props: mergeProps<"button">(
      {
        className: cn(sidebarMenuButtonVariants({ variant, size }), className),
      },
      props
    ),
    render: !tooltip ? render : <TooltipTrigger render={render} />,
    state: {
      slot: "sidebar-menu-button",
      sidebar: "menu-button",
      size,
      active: isActive,
    },
  })

  if (!tooltip) {
    return comp
  }

  if (typeof tooltip === "string") {
    tooltip = {
      children: tooltip,
    }
  }

  return (
    <Tooltip>
      {comp}
      <TooltipContent
        side="right"
        align="center"
        hidden={state !== "collapsed" || isMobile}
        {...tooltip}
      />
    </Tooltip>
  )
}

function SidebarMenuAction({
  className,
  render,
  showOnHover = false,
  ...props
}: useRender.ComponentProps<"button"> &
  React.ComponentProps<"button"> & {
    showOnHover?: boolean
  }) {
  return useRender({
    defaultTagName: "button",
    props: mergeProps<"button">(
      {
        className: cn(
          "absolute top-1.5 right-1 flex aspect-square w-5 items-center justify-center rounded-md p-0 text-sidebar-foreground ring-sidebar-ring outline-hidden transition-transform group-data-[collapsible=icon]:hidden peer-hover/menu-button:text-sidebar-accent-foreground peer-data-[size=default]/menu-button:top-1.5 peer-data-[size=lg]/menu-button:top-2.5 peer-data-[size=sm]/menu-button:top-1 after:absolute after:-inset-2 hover:bg-sidebar-accent hover:text-sidebar-accent-foreground focus-visible:ring-2 md:after:hidden [&>svg]:size-4 [&>svg]:shrink-0",
          showOnHover &&
            "group-focus-within/menu-item:opacity-100 group-hover/menu-item:opacity-100 peer-data-active/menu-button:text-sidebar-accent-foreground aria-expanded:opacity-100 md:opacity-0",
          className
        ),
      },
      props
    ),
    render,
    state: {
      slot: "sidebar-menu-action",
      sidebar: "menu-action",
    },
  })
}

function SidebarMenuBadge({
  className,
  ...props
}: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="sidebar-menu-badge"
      data-sidebar="menu-badge"
      className={cn(
        "pointer-events-none absolute right-1 flex h-5 min-w-5 items-center justify-center rounded-md px-1 text-xs font-medium text-sidebar-foreground tabular-nums select-none group-data-[collapsible=icon]:hidden peer-hover/menu-button:text-sidebar-accent-foreground peer-data-[size=default]/menu-button:top-1.5 peer-data-[size=lg]/menu-button:top-2.5 peer-data-[size=sm]/menu-button:top-1 peer-data-active/menu-button:text-sidebar-accent-foreground",
        className
      )}
      {...props}
    />
  )
}

function SidebarMenuSkeleton({
  className,
  showIcon = false,
  ...props
}: React.ComponentProps<"div"> & {
  showIcon?: boolean
}) {
  // Random width between 50 to 90%.
  const [width] = React.useState(() => {
    return `${Math.floor(Math.random() * 40) + 50}%`
  })

  return (
    <div
      data-slot="sidebar-menu-skeleton"
      data-sidebar="menu-skeleton"
      className={cn("flex h-8 items-center gap-2 rounded-md px-2", className)}
      {...props}
    >
      {showIcon && (
        <Skeleton
          className="size-4 rounded-md"
          data-sidebar="menu-skeleton-icon"
        />
      )}
      <Skeleton
        className="h-4 max-w-(--skeleton-width) flex-1"
        data-sidebar="menu-skeleton-text"
        style={
          {
            "--skeleton-width": width,
          } as React.CSSProperties
        }
      />
    </div>
  )
}

function SidebarMenuSub({ className, ...props }: React.ComponentProps<"ul">) {
  return (
    <ul
      data-slot="sidebar-menu-sub"
      data-sidebar="menu-sub"
      className={cn(
        "mx-3.5 flex min-w-0 translate-x-px flex-col gap-1 border-l border-sidebar-border px-2.5 py-0.5 group-data-[collapsible=icon]:hidden",
        className
      )}
      {...props}
    />
  )
}

function SidebarMenuSubItem({
  className,
  ...props
}: React.ComponentProps<"li">) {
  return (
    <li
      data-slot="sidebar-menu-sub-item"
      data-sidebar="menu-sub-item"
      className={cn("group/menu-sub-item relative", className)}
      {...props}
    />
  )
}

function SidebarMenuSubButton({
  render,
  size = "md",
  isActive = false,
  className,
  ...props
}: useRender.ComponentProps<"a"> &
  React.ComponentProps<"a"> & {
    size?: "sm" | "md"
    isActive?: boolean
  }) {
  return useRender({
    defaultTagName: "a",
    props: mergeProps<"a">(
      {
        className: cn(
          "flex h-7 min-w-0 -translate-x-px items-center gap-2 overflow-hidden rounded-md px-2 text-sidebar-foreground ring-sidebar-ring outline-hidden group-data-[collapsible=icon]:hidden hover:bg-sidebar-accent hover:text-sidebar-accent-foreground focus-visible:ring-2 active:bg-sidebar-accent active:text-sidebar-accent-foreground disabled:pointer-events-none disabled:opacity-50 aria-disabled:pointer-events-none aria-disabled:opacity-50 data-[size=md]:text-sm data-[size=sm]:text-xs data-active:bg-sidebar-accent data-active:text-sidebar-accent-foreground [&>span:last-child]:truncate [&>svg]:size-4 [&>svg]:shrink-0 [&>svg]:text-sidebar-accent-foreground",
          className
        ),
      },
      props
    ),
    render,
    state: {
      slot: "sidebar-menu-sub-button",
      sidebar: "menu-sub-button",
      size,
      active: isActive,
    },
  })
}

export {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupAction,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarInput,
  SidebarInset,
  SidebarMenu,
  SidebarMenuAction,
  SidebarMenuBadge,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarMenuSkeleton,
  SidebarMenuSub,
  SidebarMenuSubButton,
  SidebarMenuSubItem,
  SidebarProvider,
  SidebarRail,
  SidebarSeparator,
  SidebarTrigger,
  useSidebar,
}
```

---

## `frontend/src/components/ui/skeleton.tsx`

```tsx
import { cn } from "@/lib/utils"

function Skeleton({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="skeleton"
      className={cn("animate-pulse rounded-md bg-muted", className)}
      {...props}
    />
  )
}

export { Skeleton }
```

---

## `frontend/src/components/ui/slider.tsx`

```tsx
import { Slider as SliderPrimitive } from "@base-ui/react/slider"

import { cn } from "@/lib/utils"

function Slider({
  className,
  defaultValue,
  value,
  min = 0,
  max = 100,
  ...props
}: SliderPrimitive.Root.Props) {
  const _values = Array.isArray(value)
    ? value
    : Array.isArray(defaultValue)
      ? defaultValue
      : [min, max]

  return (
    <SliderPrimitive.Root
      className={cn("data-horizontal:w-full data-vertical:h-full", className)}
      data-slot="slider"
      defaultValue={defaultValue}
      value={value}
      min={min}
      max={max}
      thumbAlignment="edge"
      {...props}
    >
      <SliderPrimitive.Control className="relative flex w-full touch-none items-center select-none data-disabled:opacity-50 data-vertical:h-full data-vertical:min-h-40 data-vertical:w-auto data-vertical:flex-col">
        <SliderPrimitive.Track
          data-slot="slider-track"
          className="relative grow overflow-hidden rounded-full bg-muted select-none data-horizontal:h-1 data-horizontal:w-full data-vertical:h-full data-vertical:w-1"
        >
          <SliderPrimitive.Indicator
            data-slot="slider-range"
            className="bg-primary select-none data-horizontal:h-full data-vertical:w-full"
          />
        </SliderPrimitive.Track>
        {Array.from({ length: _values.length }, (_, index) => (
          <SliderPrimitive.Thumb
            data-slot="slider-thumb"
            key={index}
            className="relative block size-3 shrink-0 rounded-full border border-ring bg-white ring-ring/50 transition-[color,box-shadow] select-none after:absolute after:-inset-2 hover:ring-3 focus-visible:ring-3 focus-visible:outline-hidden active:ring-3 disabled:pointer-events-none disabled:opacity-50"
          />
        ))}
      </SliderPrimitive.Control>
    </SliderPrimitive.Root>
  )
}

export { Slider }
```

---

## `frontend/src/components/ui/sonner.tsx`

```tsx
"use client"

import { useTheme } from "next-themes"
import { Toaster as Sonner, type ToasterProps } from "sonner"
import { CircleCheckIcon, InfoIcon, TriangleAlertIcon, OctagonXIcon, Loader2Icon } from "lucide-react"

const Toaster = ({ ...props }: ToasterProps) => {
  const { theme = "system" } = useTheme()

  return (
    <Sonner
      theme={theme as ToasterProps["theme"]}
      className="toaster group"
      icons={{
        success: (
          <CircleCheckIcon className="size-4" />
        ),
        info: (
          <InfoIcon className="size-4" />
        ),
        warning: (
          <TriangleAlertIcon className="size-4" />
        ),
        error: (
          <OctagonXIcon className="size-4" />
        ),
        loading: (
          <Loader2Icon className="size-4 animate-spin" />
        ),
      }}
      style={
        {
          "--normal-bg": "var(--popover)",
          "--normal-text": "var(--popover-foreground)",
          "--normal-border": "var(--border)",
          "--border-radius": "var(--radius)",
        } as React.CSSProperties
      }
      toastOptions={{
        classNames: {
          toast: "cn-toast",
        },
      }}
      {...props}
    />
  )
}

export { Toaster }
```

---

## `frontend/src/components/ui/spinner.tsx`

```tsx
import { cn } from "@/lib/utils"
import { Loader2Icon } from "lucide-react"

function Spinner({ className, ...props }: React.ComponentProps<"svg">) {
  return (
    <Loader2Icon data-slot="spinner" role="status" aria-label="Loading" className={cn("size-4 animate-spin", className)} {...props} />
  )
}

export { Spinner }
```

---

## `frontend/src/components/ui/switch.tsx`

```tsx
"use client"

import { Switch as SwitchPrimitive } from "@base-ui/react/switch"

import { cn } from "@/lib/utils"

function Switch({
  className,
  size = "default",
  ...props
}: SwitchPrimitive.Root.Props & {
  size?: "sm" | "default"
}) {
  return (
    <SwitchPrimitive.Root
      data-slot="switch"
      data-size={size}
      className={cn(
        "peer group/switch relative inline-flex shrink-0 items-center rounded-full border border-transparent transition-all outline-none after:absolute after:-inset-x-3 after:-inset-y-2 focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 aria-invalid:border-destructive aria-invalid:ring-3 aria-invalid:ring-destructive/20 data-[size=default]:h-[18.4px] data-[size=default]:w-[32px] data-[size=sm]:h-[14px] data-[size=sm]:w-[24px] dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/40 data-checked:bg-primary data-unchecked:bg-input dark:data-unchecked:bg-input/80 data-disabled:cursor-not-allowed data-disabled:opacity-50",
        className
      )}
      {...props}
    >
      <SwitchPrimitive.Thumb
        data-slot="switch-thumb"
        className="pointer-events-none block rounded-full bg-background ring-0 transition-transform group-data-[size=default]/switch:size-4 group-data-[size=sm]/switch:size-3 group-data-[size=default]/switch:data-checked:translate-x-[calc(100%-2px)] group-data-[size=sm]/switch:data-checked:translate-x-[calc(100%-2px)] dark:data-checked:bg-primary-foreground group-data-[size=default]/switch:data-unchecked:translate-x-0 group-data-[size=sm]/switch:data-unchecked:translate-x-0 dark:data-unchecked:bg-foreground"
      />
    </SwitchPrimitive.Root>
  )
}

export { Switch }
```

---

## `frontend/src/components/ui/table.tsx`

```tsx
"use client"

import * as React from "react"

import { cn } from "@/lib/utils"

function Table({ className, ...props }: React.ComponentProps<"table">) {
  return (
    <div
      data-slot="table-container"
      className="relative w-full overflow-auto h-full"
    >
      <table
        data-slot="table"
        className={cn("w-full caption-bottom text-sm", className)}
        {...props}
      />
    </div>
  )
}

function TableHeader({ className, ...props }: React.ComponentProps<"thead">) {
  return (
    <thead
      data-slot="table-header"
      className={cn("[&_tr]:border-b", className)}
      {...props}
    />
  )
}

function TableBody({ className, ...props }: React.ComponentProps<"tbody">) {
  return (
    <tbody
      data-slot="table-body"
      className={cn("[&_tr:last-child]:border-0", className)}
      {...props}
    />
  )
}

function TableFooter({ className, ...props }: React.ComponentProps<"tfoot">) {
  return (
    <tfoot
      data-slot="table-footer"
      className={cn(
        "border-t bg-muted/50 font-medium [&>tr]:last:border-b-0",
        className
      )}
      {...props}
    />
  )
}

function TableRow({ className, ...props }: React.ComponentProps<"tr">) {
  return (
    <tr
      data-slot="table-row"
      className={cn(
        "border-b transition-colors hover:bg-muted/50 has-aria-expanded:bg-muted/50 data-[state=selected]:bg-muted",
        className
      )}
      {...props}
    />
  )
}

function TableHead({ className, ...props }: React.ComponentProps<"th">) {
  return (
    <th
      data-slot="table-head"
      className={cn(
        "h-10 px-2 text-left align-middle font-medium whitespace-nowrap text-foreground [&:has([role=checkbox])]:pr-0",
        className
      )}
      {...props}
    />
  )
}

function TableCell({ className, ...props }: React.ComponentProps<"td">) {
  return (
    <td
      data-slot="table-cell"
      className={cn(
        "p-2 align-middle whitespace-nowrap [&:has([role=checkbox])]:pr-0",
        className
      )}
      {...props}
    />
  )
}

function TableCaption({
  className,
  ...props
}: React.ComponentProps<"caption">) {
  return (
    <caption
      data-slot="table-caption"
      className={cn("mt-4 text-sm text-muted-foreground", className)}
      {...props}
    />
  )
}

export {
  Table,
  TableHeader,
  TableBody,
  TableFooter,
  TableHead,
  TableRow,
  TableCell,
  TableCaption,
}
```

---

## `frontend/src/components/ui/tabs.tsx`

```tsx
"use client"

import { Tabs as TabsPrimitive } from "@base-ui/react/tabs"
import { cva, type VariantProps } from "class-variance-authority"

import { cn } from "@/lib/utils"

function Tabs({
  className,
  orientation = "horizontal",
  ...props
}: TabsPrimitive.Root.Props) {
  return (
    <TabsPrimitive.Root
      data-slot="tabs"
      data-orientation={orientation}
      className={cn(
        "group/tabs flex gap-2 data-horizontal:flex-col",
        className
      )}
      {...props}
    />
  )
}

const tabsListVariants = cva(
  "group/tabs-list inline-flex w-fit items-center justify-center rounded-lg p-[3px] text-muted-foreground group-data-horizontal/tabs:h-8 group-data-vertical/tabs:h-fit group-data-vertical/tabs:flex-col data-[variant=line]:rounded-none",
  {
    variants: {
      variant: {
        default: "bg-muted",
        line: "gap-1 bg-transparent",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  }
)

function TabsList({
  className,
  variant = "default",
  ...props
}: TabsPrimitive.List.Props & VariantProps<typeof tabsListVariants>) {
  return (
    <TabsPrimitive.List
      data-slot="tabs-list"
      data-variant={variant}
      className={cn(tabsListVariants({ variant }), className)}
      {...props}
    />
  )
}

function TabsTrigger({ className, ...props }: TabsPrimitive.Tab.Props) {
  return (
    <TabsPrimitive.Tab
      data-slot="tabs-trigger"
      className={cn(
        "relative inline-flex h-[calc(100%-1px)] flex-1 items-center justify-center gap-1.5 rounded-md border border-transparent px-1.5 py-0.5 text-sm font-medium whitespace-nowrap text-foreground/60 transition-all group-data-vertical/tabs:w-full group-data-vertical/tabs:justify-start hover:text-foreground focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-1 focus-visible:outline-ring disabled:pointer-events-none disabled:opacity-50 has-data-[icon=inline-end]:pr-1 has-data-[icon=inline-start]:pl-1 aria-disabled:pointer-events-none aria-disabled:opacity-50 dark:text-muted-foreground dark:hover:text-foreground group-data-[variant=default]/tabs-list:data-active:shadow-sm group-data-[variant=line]/tabs-list:data-active:shadow-none [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
        "group-data-[variant=line]/tabs-list:bg-transparent group-data-[variant=line]/tabs-list:data-active:bg-transparent dark:group-data-[variant=line]/tabs-list:data-active:border-transparent dark:group-data-[variant=line]/tabs-list:data-active:bg-transparent",
        "data-active:bg-background data-active:text-foreground dark:data-active:border-input dark:data-active:bg-input/30 dark:data-active:text-foreground",
        "after:absolute after:bg-foreground after:opacity-0 after:transition-opacity group-data-horizontal/tabs:after:inset-x-0 group-data-horizontal/tabs:after:bottom-[-5px] group-data-horizontal/tabs:after:h-0.5 group-data-vertical/tabs:after:inset-y-0 group-data-vertical/tabs:after:-right-1 group-data-vertical/tabs:after:w-0.5 group-data-[variant=line]/tabs-list:data-active:after:opacity-100",
        className
      )}
      {...props}
    />
  )
}

function TabsContent({ className, ...props }: TabsPrimitive.Panel.Props) {
  return (
    <TabsPrimitive.Panel
      data-slot="tabs-content"
      className={cn("flex-1 text-sm outline-none", className)}
      {...props}
    />
  )
}

export { Tabs, TabsList, TabsTrigger, TabsContent, tabsListVariants }
```

---

## `frontend/src/components/ui/textarea.tsx`

```tsx
import * as React from "react"

import { cn } from "@/lib/utils"

function Textarea({ className, ...props }: React.ComponentProps<"textarea">) {
  return (
    <textarea
      data-slot="textarea"
      className={cn(
        "flex field-sizing-content min-h-16 w-full rounded-lg border border-input bg-transparent px-2.5 py-2 text-base transition-colors outline-none placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:bg-input/50 disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-3 aria-invalid:ring-destructive/20 md:text-sm dark:bg-input/30 dark:disabled:bg-input/80 dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/40",
        className
      )}
      {...props}
    />
  )
}

export { Textarea }
```

---

## `frontend/src/components/ui/toggle-group.tsx`

```tsx
"use client"

import * as React from "react"
import { Toggle as TogglePrimitive } from "@base-ui/react/toggle"
import { ToggleGroup as ToggleGroupPrimitive } from "@base-ui/react/toggle-group"
import { type VariantProps } from "class-variance-authority"

import { cn } from "@/lib/utils"
import { toggleVariants } from "@/components/ui/toggle"

const ToggleGroupContext = React.createContext<
  VariantProps<typeof toggleVariants> & {
    spacing?: number
    orientation?: "horizontal" | "vertical"
  }
>({
  size: "default",
  variant: "default",
  spacing: 2,
  orientation: "horizontal",
})

function ToggleGroup({
  className,
  variant,
  size,
  spacing = 2,
  orientation = "horizontal",
  children,
  ...props
}: ToggleGroupPrimitive.Props &
  VariantProps<typeof toggleVariants> & {
    spacing?: number
    orientation?: "horizontal" | "vertical"
  }) {
  return (
    <ToggleGroupPrimitive
      data-slot="toggle-group"
      data-variant={variant}
      data-size={size}
      data-spacing={spacing}
      data-orientation={orientation}
      style={{ "--gap": spacing } as React.CSSProperties}
      className={cn(
        "group/toggle-group flex w-fit flex-row items-center gap-[--spacing(var(--gap))] rounded-lg data-[size=sm]:rounded-[min(var(--radius-md),10px)] data-vertical:flex-col data-vertical:items-stretch",
        className
      )}
      {...props}
    >
      <ToggleGroupContext.Provider
        value={{ variant, size, spacing, orientation }}
      >
        {children}
      </ToggleGroupContext.Provider>
    </ToggleGroupPrimitive>
  )
}

function ToggleGroupItem({
  className,
  children,
  variant = "default",
  size = "default",
  ...props
}: TogglePrimitive.Props & VariantProps<typeof toggleVariants>) {
  const context = React.useContext(ToggleGroupContext)

  return (
    <TogglePrimitive
      data-slot="toggle-group-item"
      data-variant={context.variant || variant}
      data-size={context.size || size}
      data-spacing={context.spacing}
      className={cn(
        "shrink-0 group-data-[spacing=0]/toggle-group:rounded-none group-data-[spacing=0]/toggle-group:px-2 focus:z-10 focus-visible:z-10 group-data-[spacing=0]/toggle-group:has-data-[icon=inline-end]:pr-1.5 group-data-[spacing=0]/toggle-group:has-data-[icon=inline-start]:pl-1.5 group-data-horizontal/toggle-group:data-[spacing=0]:first:rounded-l-lg group-data-vertical/toggle-group:data-[spacing=0]:first:rounded-t-lg group-data-horizontal/toggle-group:data-[spacing=0]:last:rounded-r-lg group-data-vertical/toggle-group:data-[spacing=0]:last:rounded-b-lg group-data-horizontal/toggle-group:data-[spacing=0]:data-[variant=outline]:border-l-0 group-data-vertical/toggle-group:data-[spacing=0]:data-[variant=outline]:border-t-0 group-data-horizontal/toggle-group:data-[spacing=0]:data-[variant=outline]:first:border-l group-data-vertical/toggle-group:data-[spacing=0]:data-[variant=outline]:first:border-t",
        toggleVariants({
          variant: context.variant || variant,
          size: context.size || size,
        }),
        className
      )}
      {...props}
    >
      {children}
    </TogglePrimitive>
  )
}

export { ToggleGroup, ToggleGroupItem }
```

---

## `frontend/src/components/ui/toggle.tsx`

```tsx
"use client"

import { Toggle as TogglePrimitive } from "@base-ui/react/toggle"
import { cva, type VariantProps } from "class-variance-authority"

import { cn } from "@/lib/utils"

const toggleVariants = cva(
  "group/toggle inline-flex items-center justify-center gap-1 rounded-lg text-sm font-medium whitespace-nowrap transition-all outline-none hover:bg-muted hover:text-foreground focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:pointer-events-none disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-destructive/20 aria-pressed:bg-muted data-[state=on]:bg-muted dark:aria-invalid:ring-destructive/40 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
  {
    variants: {
      variant: {
        default: "bg-transparent",
        outline: "border border-input bg-transparent hover:bg-muted",
      },
      size: {
        default:
          "h-8 min-w-8 px-2.5 has-data-[icon=inline-end]:pr-2 has-data-[icon=inline-start]:pl-2",
        sm: "h-7 min-w-7 rounded-[min(var(--radius-md),12px)] px-2.5 text-[0.8rem] has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&_svg:not([class*='size-'])]:size-3.5",
        lg: "h-9 min-w-9 px-2.5 has-data-[icon=inline-end]:pr-2 has-data-[icon=inline-start]:pl-2",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  }
)

function Toggle({
  className,
  variant = "default",
  size = "default",
  ...props
}: TogglePrimitive.Props & VariantProps<typeof toggleVariants>) {
  return (
    <TogglePrimitive
      data-slot="toggle"
      className={cn(toggleVariants({ variant, size, className }))}
      {...props}
    />
  )
}

export { Toggle, toggleVariants }
```

---

## `frontend/src/components/ui/tooltip.tsx`

```tsx
"use client"

import { Tooltip as TooltipPrimitive } from "@base-ui/react/tooltip"

import { cn } from "@/lib/utils"

function TooltipProvider({
  delay = 0,
  ...props
}: TooltipPrimitive.Provider.Props) {
  return (
    <TooltipPrimitive.Provider
      data-slot="tooltip-provider"
      delay={delay}
      {...props}
    />
  )
}

function Tooltip({ ...props }: TooltipPrimitive.Root.Props) {
  return <TooltipPrimitive.Root data-slot="tooltip" {...props} />
}

function TooltipTrigger({ ...props }: TooltipPrimitive.Trigger.Props) {
  return <TooltipPrimitive.Trigger data-slot="tooltip-trigger" {...props} />
}

function TooltipContent({
  className,
  side = "top",
  sideOffset = 4,
  align = "center",
  alignOffset = 0,
  children,
  ...props
}: TooltipPrimitive.Popup.Props &
  Pick<
    TooltipPrimitive.Positioner.Props,
    "align" | "alignOffset" | "side" | "sideOffset"
  >) {
  return (
    <TooltipPrimitive.Portal>
      <TooltipPrimitive.Positioner
        align={align}
        alignOffset={alignOffset}
        side={side}
        sideOffset={sideOffset}
        className="isolate z-50"
      >
        <TooltipPrimitive.Popup
          data-slot="tooltip-content"
          className={cn(
            "z-50 inline-flex w-fit max-w-xs origin-(--transform-origin) items-center gap-1.5 rounded-md bg-foreground px-3 py-1.5 text-xs text-background has-data-[slot=kbd]:pr-1.5 data-[side=bottom]:slide-in-from-top-2 data-[side=inline-end]:slide-in-from-left-2 data-[side=inline-start]:slide-in-from-right-2 data-[side=left]:slide-in-from-right-2 data-[side=right]:slide-in-from-left-2 data-[side=top]:slide-in-from-bottom-2 **:data-[slot=kbd]:relative **:data-[slot=kbd]:isolate **:data-[slot=kbd]:z-50 **:data-[slot=kbd]:rounded-sm data-[state=delayed-open]:animate-in data-[state=delayed-open]:fade-in-0 data-[state=delayed-open]:zoom-in-95 data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:fade-out-0 data-closed:zoom-out-95",
            className
          )}
          {...props}
        >
          {children}
          <TooltipPrimitive.Arrow className="z-50 size-2.5 translate-y-[calc(-50%-2px)] rotate-45 rounded-[2px] bg-foreground fill-foreground data-[side=bottom]:top-1 data-[side=inline-end]:top-1/2! data-[side=inline-end]:-left-1 data-[side=inline-end]:-translate-y-1/2 data-[side=inline-start]:top-1/2! data-[side=inline-start]:-right-1 data-[side=inline-start]:-translate-y-1/2 data-[side=left]:top-1/2! data-[side=left]:-right-1 data-[side=left]:-translate-y-1/2 data-[side=right]:top-1/2! data-[side=right]:-left-1 data-[side=right]:-translate-y-1/2 data-[side=top]:-bottom-2.5" />
        </TooltipPrimitive.Popup>
      </TooltipPrimitive.Positioner>
    </TooltipPrimitive.Portal>
  )
}

export { Tooltip, TooltipTrigger, TooltipContent, TooltipProvider }
```

---

## `frontend/src/features/auth/actions/auth.actions.ts`

```typescript
import { fetchApi } from "@/lib/api";
import Cookies from "js-cookie";
import { LoginFormValues, RegisterFormValues } from "../schemas/auth.schema";

export async function loginAction(data: LoginFormValues) {
  try {
    const res = await fetchApi("/auth/login", {
      method: "POST",
      body: JSON.stringify(data),
    });

    if (res.token) {
      Cookies.remove("x-workspace-id");
      Cookies.set("token", res.token, {
        expires: 1, // 1 day
        path: "/",
        sameSite: "lax",
      });
      return { success: true, user: res.user };
    }
    
    return { success: false, error: "Falha ao receber token" };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function registerAction(data: RegisterFormValues) {
  try {
    const res = await fetchApi("/auth/register", {
      method: "POST",
      body: JSON.stringify({
        name: data.name,
        email: data.email,
        password: data.password,
      }),
    });

    if (res.token) {
      Cookies.remove("x-workspace-id");
      Cookies.set("token", res.token, {
        expires: 1, // 1 day
        path: "/",
        sameSite: "lax",
      });
      return { success: true, user: res.user };
    }

    return { success: false, error: "Falha ao receber token" };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function logoutAction() {
  try {
    await fetchApi("/auth/logout", { method: "POST" });
  } catch (error) {
    console.error("Erro ao efetuar logout:", error);
  }
  Cookies.remove("x-workspace-id");
}
```

---

## `frontend/src/features/auth/actions/get-ws-token.ts`

```typescript
import Cookies from "js-cookie";

export async function getWsToken(): Promise<string | null> {
  return Cookies.get("token") || null;
}
```

---

## `frontend/src/features/auth/components/login-form.tsx`

```tsx
"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { loginSchema, LoginFormValues } from "../schemas/auth.schema";
import { loginAction } from "../actions/auth.actions";

export function LoginForm() {
  const router = useRouter();

  const form = useForm<LoginFormValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: {
      email: "",
      password: "",
    },
  });

  const onSubmit = async (values: LoginFormValues) => {
    const res = await loginAction(values);
    if (res.success) {
      toast.success("Início de sessão com sucesso!");
      router.push("/users");
    } else {
      toast.error(res.error || "Erro ao iniciar sessão");
    }
  };

  const isPending = form.formState.isSubmitting;

  return (
    <div className="flex flex-col gap-6">
      <Card className="rounded-2xl border bg-card/85 backdrop-blur-md shadow-xl border-border/80 p-3 sm:p-5 transition-all duration-300">
        <CardHeader className="text-center pb-4 space-y-1.5">
          <CardTitle className="text-2xl font-bold tracking-tight">Bem-vindo de volta</CardTitle>
          <CardDescription className="text-sm text-muted-foreground">Inicie sessão para continuar</CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={form.handleSubmit(onSubmit)}>
            <div className="space-y-5">
              <div className="space-y-4">
                <div className="grid gap-2">
                  <Label htmlFor="email">Email</Label>
                  <Input
                    id="email"
                    type="email"
                    placeholder="exemplo@email.com"
                    {...form.register("email")}
                    className="focus-visible:ring-primary/20 focus-visible:border-primary"
                  />
                  {form.formState.errors.email && (
                    <p className="text-sm text-destructive">
                      {form.formState.errors.email.message}
                    </p>
                  )}
                </div>
                <div className="grid gap-2">
                  <Label htmlFor="password">Palavra-passe</Label>
                  <Input
                    id="password"
                    type="password"
                    placeholder="*********"
                    {...form.register("password")}
                    className="focus-visible:ring-primary/20 focus-visible:border-primary"
                  />
                  {form.formState.errors.password && (
                    <p className="text-sm text-destructive">
                      {form.formState.errors.password.message}
                    </p>
                  )}
                </div>
                <Button type="submit" className="w-full font-semibold transition-all duration-200 active:scale-[0.98]" disabled={isPending}>
                  {isPending ? "A iniciar sessão..." : "Iniciar Sessão"}
                </Button>
              </div>
              <div className="text-center text-sm text-muted-foreground pt-2 border-t border-border/50">
                Não tem uma conta?{" "}
                <Link href="/register" className="text-primary hover:underline font-medium underline-offset-4">
                  Registe-se
                </Link>
              </div>
            </div>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
```

---

## `frontend/src/features/auth/components/register-form.tsx`

```tsx
"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { registerSchema, RegisterFormValues } from "../schemas/auth.schema";
import { registerAction } from "../actions/auth.actions";

export function RegisterForm() {
  const router = useRouter();

  const form = useForm<RegisterFormValues>({
    resolver: zodResolver(registerSchema),
    defaultValues: {
      name: "",
      email: "",
      password: "",
      confirmPassword: "",
    },
  });

  const onSubmit = async (values: RegisterFormValues) => {
    const res = await registerAction(values);
    if (res.success) {
      toast.success("Conta criada com sucesso!");
      router.push("/users");
    } else {
      toast.error(res.error || "Erro ao criar conta");
    }
  };

  const isPending = form.formState.isSubmitting;

  return (
    <div className="flex flex-col gap-6">
      <Card className="rounded-2xl border bg-card/85 backdrop-blur-md shadow-xl border-border/80 p-3 sm:p-5 transition-all duration-300">
        <CardHeader className="text-center pb-4 space-y-1.5">
          <CardTitle className="text-2xl font-bold tracking-tight">Começar</CardTitle>
          <CardDescription className="text-sm text-muted-foreground">Crie a sua conta para começar</CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={form.handleSubmit(onSubmit)}>
            <div className="space-y-5">
              <div className="space-y-4">
                <div className="grid gap-2">
                  <Label htmlFor="name">Nome</Label>
                  <Input
                    id="name"
                    placeholder="João Silva"
                    {...form.register("name")}
                    className="focus-visible:ring-primary/20 focus-visible:border-primary"
                  />
                  {form.formState.errors.name && (
                    <p className="text-sm text-destructive">
                      {form.formState.errors.name.message}
                    </p>
                  )}
                </div>
                <div className="grid gap-2">
                  <Label htmlFor="email">Email</Label>
                  <Input
                    id="email"
                    type="email"
                    placeholder="exemplo@email.com"
                    {...form.register("email")}
                    className="focus-visible:ring-primary/20 focus-visible:border-primary"
                  />
                  {form.formState.errors.email && (
                    <p className="text-sm text-destructive">
                      {form.formState.errors.email.message}
                    </p>
                  )}
                </div>
                <div className="grid gap-2">
                  <Label htmlFor="password">Palavra-passe</Label>
                  <Input
                    id="password"
                    type="password"
                    placeholder="*********"
                    {...form.register("password")}
                    className="focus-visible:ring-primary/20 focus-visible:border-primary"
                  />
                  {form.formState.errors.password && (
                    <p className="text-sm text-destructive">
                      {form.formState.errors.password.message}
                    </p>
                  )}
                </div>
                <div className="grid gap-2">
                  <Label htmlFor="confirmPassword">Confirmar Palavra-passe</Label>
                  <Input
                    id="confirmPassword"
                    type="password"
                    placeholder="*********"
                    {...form.register("confirmPassword")}
                    className="focus-visible:ring-primary/20 focus-visible:border-primary"
                  />
                  {form.formState.errors.confirmPassword && (
                    <p className="text-sm text-destructive">
                      {form.formState.errors.confirmPassword.message}
                    </p>
                  )}
                </div>
                <Button type="submit" className="w-full font-semibold transition-all duration-200 active:scale-[0.98]" disabled={isPending}>
                  {isPending ? "A criar conta..." : "Registar"}
                </Button>
              </div>
              <div className="text-center text-sm text-muted-foreground pt-2 border-t border-border/50">
                Já tem uma conta?{" "}
                <Link href="/login" className="text-primary hover:underline font-medium underline-offset-4">
                  Iniciar sessão
                </Link>
              </div>
            </div>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
```

---

## `frontend/src/features/auth/schemas/auth.schema.ts`

```typescript
import { z } from "zod";

export const loginSchema = z.object({
  email: z.string().email("Por favor insira um endereço de email válido"),
  password: z.string().min(1, "A palavra-passe é obrigatória"),
});

export type LoginFormValues = z.infer<typeof loginSchema>;

export const registerSchema = z.object({
  name: z.string().min(2, "O nome deve ter pelo menos 2 caracteres").max(50),
  email: z.string().email("Por favor insira um endereço de email válido"),
  password: z.string().min(6, "A palavra-passe deve ter pelo menos 6 caracteres"),
  confirmPassword: z.string(),
}).refine((data) => data.password === data.confirmPassword, {
  message: "As palavras-passe não coincidem",
  path: ["confirmPassword"],
});

export type RegisterFormValues = z.infer<typeof registerSchema>;
```

---

## `frontend/src/features/auth/views/login-view.tsx`

```tsx
import { LoginForm } from "@/features/auth/components/login-form";
import { useDocumentTitle } from "@/hooks/use-document-title";

export function LoginView() {
  useDocumentTitle("Iniciar Sessão");
  return <LoginForm />;
}
```

---

## `frontend/src/features/auth/views/register-view.tsx`

```tsx
import { RegisterForm } from "@/features/auth/components/register-form";
import { useDocumentTitle } from "@/hooks/use-document-title";

export function RegisterView() {
  useDocumentTitle("Criar Conta");
  return <RegisterForm />;
}
```

---

## `frontend/src/features/credentials/actions/credential.actions.ts`

```typescript
import { fetchApi } from "@/lib/api";

export async function listCredentialsAction() {
  try {
    const res = await fetchApi("/credentials");
    return { success: true, credentials: (res as any)?.credentials || [] };
  } catch (error: any) {
    return { success: false, error: error.message, credentials: [] };
  }
}

export async function createCredentialAction(data: { name: string; value: string; type: string }) {
  try {
    const res = await fetchApi("/credentials", {
      method: "POST",
      body: JSON.stringify(data),
    });
    
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function updateCredentialAction(id: string, data: { name?: string; value?: string; type?: string }) {
  try {
    const res = await fetchApi(`/credentials/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    });
    
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function deleteCredentialAction(id: string) {
  try {
    const res = await fetchApi(`/credentials/${id}`, {
      method: "DELETE",
    });
    
    return { success: true, message: (res as any)?.message };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function getDecryptedCredentialAction(id: string) {
  try {
    const res = await fetchApi(`/credentials/${id}`);
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function registerOAuthAppAction(data: {
  name: string;
  client_id: string;
  client_secret: string;
  auth_url: string;
  token_url: string;
  scopes?: string;
}) {
  try {
    const res = await fetchApi("/oauth-apps", {
      method: "POST",
      body: JSON.stringify(data),
    });
    return { success: true, app: res };
  } catch (error: any) {
    return { success: false, error: error.message || "Falha ao cadastrar app OAuth2" };
  }
}

export async function listOAuthAppsAction() {
  try {
    const res = await fetchApi("/oauth-apps");
    return { success: true, apps: (res as any)?.apps || [] };
  } catch (error: any) {
    return { success: false, error: error.message, apps: [] };
  }
}

export async function connectOAuthAppAction(appId: string) {
  try {
    const res = await fetchApi(`/oauth-apps/${appId}/connect`, {
      method: "GET",
    });
    return {
      success: true,
      auth_url: (res as any)?.auth_url as string,
    };
  } catch (error: any) {
    return { success: false, error: error.message || "Falha ao gerar URL de conexão OAuth2" };
  }
}

export async function updateOAuthAppAction(
  id: string,
  data: {
    name?: string;
    client_id?: string;
    client_secret?: string;
    auth_url?: string;
    token_url?: string;
    scopes?: string;
  }
) {
  try {
    const res = await fetchApi(`/oauth-apps/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    });
    return { success: true, app: res };
  } catch (error: any) {
    return { success: false, error: error.message || "Falha ao atualizar app OAuth2" };
  }
}

export async function deleteOAuthAppAction(id: string) {
  try {
    await fetchApi(`/oauth-apps/${id}`, {
      method: "DELETE",
    });
    return { success: true };
  } catch (error: any) {
    return { success: false, error: error.message || "Falha ao eliminar app OAuth2" };
  }
}

export async function restoreCredentialAction(id: string) {
  try {
    const res = await fetchApi(`/credentials/${id}/restore`, {
      method: "POST",
    });
    
    return { success: true, message: (res as any)?.message };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}
```

---

## `frontend/src/features/credentials/components/create-credential-modal.tsx`

```tsx
import { useState, useEffect, useTransition } from "react";
import { toast } from "sonner";
import {
  KeyRound,
  Plus,
  ShieldCheck,
  ExternalLink,
  Globe,
  ArrowLeft,
  Pencil,
  Trash2,
  ChevronDown,
  ChevronUp,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/components/ui/tabs";
import {
  createCredentialAction,
  listOAuthAppsAction,
  registerOAuthAppAction,
  updateOAuthAppAction,
  deleteOAuthAppAction,
  connectOAuthAppAction,
} from "../actions/credential.actions";
import { OAuthApp } from "../types/credential.types";
import {
  OAUTH_PRESETS,
  OAuthPreset,
  getOAuthPresetByApp,
} from "../config/oauth-presets";
import { useQueryClient } from "@tanstack/react-query";

export function CreateCredentialModal() {
  const [open, setOpen] = useState(false);
  const [isPending, startTransition] = useTransition();
  const queryClient = useQueryClient();

  // State for manual key
  const [name, setName] = useState("");
  const [value, setValue] = useState("");
  const [type, setType] = useState("OPENAI");

  // State for OAuth Apps
  const [oauthApps, setOauthApps] = useState<OAuthApp[]>([]);
  const [showRegisterApp, setShowRegisterApp] = useState(false);
  const [editingAppId, setEditingAppId] = useState<string | null>(null);
  const [appToDelete, setAppToDelete] = useState<{ id: string; name: string } | null>(null);

  // Preset Selection & Form State
  const [selectedPresetId, setSelectedPresetId] = useState<string>("google");
  const [showAdvancedUrls, setShowAdvancedUrls] = useState<boolean>(false);

  const [appName, setAppName] = useState("");
  const [clientId, setClientId] = useState("");
  const [clientSecret, setClientSecret] = useState("");
  const [authUrl, setAuthUrl] = useState("");
  const [tokenUrl, setTokenUrl] = useState("");
  const [scopes, setScopes] = useState("");

  const loadOAuthApps = () => {
    listOAuthAppsAction().then((res) => {
      if (res.success) {
        setOauthApps(res.apps);
      }
    });
  };

  useEffect(() => {
    if (open) {
      loadOAuthApps();
    }
  }, [open]);

  // Listen for OAuth completion window message or popup closure
  useEffect(() => {
    const handleMessage = (event: MessageEvent) => {
      if (event.data === "oauth_success" || event.data?.type === "oauth_success") {
        toast.success("Conexão OAuth2 autorizada com sucesso!");
        queryClient.invalidateQueries({ queryKey: ["credentials"] });
      }
    };
    window.addEventListener("message", handleMessage);
    return () => window.removeEventListener("message", handleMessage);
  }, [queryClient]);

  const applyPreset = (preset: OAuthPreset) => {
    setSelectedPresetId(preset.id);
    if (preset.id !== "custom") {
      setAppName(preset.name.split("/")[0].trim() + " App");
      setAuthUrl(preset.auth_url);
      setTokenUrl(preset.token_url);
      setScopes(preset.default_scopes);
      setShowAdvancedUrls(false);
    } else {
      setShowAdvancedUrls(true);
    }
  };

  const resetOAuthForm = () => {
    setEditingAppId(null);
    setSelectedPresetId("google");
    const defaultPreset = OAUTH_PRESETS[0]; // Google
    setAppName(defaultPreset.name.split("/")[0].trim() + " App");
    setClientId("");
    setClientSecret("");
    setAuthUrl(defaultPreset.auth_url);
    setTokenUrl(defaultPreset.token_url);
    setScopes(defaultPreset.default_scopes);
    setShowAdvancedUrls(false);
  };

  const handleSelectPresetChange = (presetId: string) => {
    const found = OAUTH_PRESETS.find((p) => p.id === presetId);
    if (found) {
      applyPreset(found);
    }
  };

  const handleSubmitManual = (e: React.FormEvent) => {
    e.preventDefault();
    if (!name || !value) {
      toast.error("Preencha o nome e o valor da credencial");
      return;
    }

    startTransition(async () => {
      const res = await createCredentialAction({ name, value, type });
      if (res.success) {
        toast.success("Credencial encriptada (AES-256) e salva com sucesso");
        queryClient.invalidateQueries({ queryKey: ["credentials"] });
        setOpen(false);
        setName("");
        setValue("");
        setType("OPENAI");
      } else {
        toast.error(res.error || "Falha ao criar credencial");
      }
    });
  };

  const handleSaveOAuthApp = (e: React.FormEvent) => {
    e.preventDefault();
    if (!appName || !clientId || !authUrl || !tokenUrl) {
      toast.error("Preencha os campos obrigatórios da aplicação OAuth2");
      return;
    }

    if (!editingAppId && !clientSecret) {
      toast.error("Preencha o Client Secret da nova aplicação");
      return;
    }

    startTransition(async () => {
      let res;
      if (editingAppId) {
        res = await updateOAuthAppAction(editingAppId, {
          name: appName,
          client_id: clientId,
          client_secret: clientSecret || undefined,
          auth_url: authUrl,
          token_url: tokenUrl,
          scopes: scopes || "",
        });
      } else {
        res = await registerOAuthAppAction({
          name: appName,
          client_id: clientId,
          client_secret: clientSecret,
          auth_url: authUrl,
          token_url: tokenUrl,
          scopes: scopes || undefined,
        });
      }

      if (res.success) {
        toast.success(
          editingAppId
            ? `Aplicação '${appName}' atualizada com sucesso!`
            : `Aplicação '${appName}' cadastrada com sucesso!`,
        );
        queryClient.invalidateQueries({ queryKey: ["oauth-apps"] });
        setShowRegisterApp(false);
        resetOAuthForm();
        loadOAuthApps();
      } else {
        toast.error(res.error || "Falha ao guardar aplicação OAuth2");
      }
    });
  };

  const handleStartEdit = (app: OAuthApp) => {
    setEditingAppId(app.id);
    const matched = getOAuthPresetByApp(app.name, app.auth_url);
    setSelectedPresetId(matched.id);
    setAppName(app.name);
    setClientId(app.client_id);
    setClientSecret("");
    setAuthUrl(app.auth_url);
    setTokenUrl(app.token_url);
    setScopes(app.scopes || "");
    setShowAdvancedUrls(matched.id === "custom");
    setShowRegisterApp(true);
  };

  const handleDeleteApp = (appId: string, appName: string) => {
    setAppToDelete({ id: appId, name: appName });
  };

  const confirmDeleteApp = () => {
    if (!appToDelete) return;
    const { id, name } = appToDelete;
    startTransition(async () => {
      const res = await deleteOAuthAppAction(id);
      if (res.success) {
        toast.success(`Aplicação '${name}' eliminada com sucesso.`);
        queryClient.invalidateQueries({ queryKey: ["oauth-apps"] });
        loadOAuthApps();
        setAppToDelete(null);
      } else {
        toast.error(res.error || "Falha ao eliminar aplicação OAuth2");
        setAppToDelete(null);
      }
    });
  };

  const handleConnectApp = (appId: string, appName: string) => {
    startTransition(async () => {
      const res = await connectOAuthAppAction(appId);
      if (res.success && res.auth_url) {
        toast.info(`A abrir janela de autorização para ${appName}...`);
        const width = 600;
        const height = 700;
        const left = window.screenX + (window.outerWidth - width) / 2;
        const top = window.screenY + (window.outerHeight - height) / 2;

        const popup = window.open(
          res.auth_url,
          `oauth_${appId}`,
          `width=${width},height=${height},left=${left},top=${top},status=no,toolbar=no,menubar=no`,
        );

        if (popup) {
          const timer = setInterval(() => {
            if (popup.closed) {
              clearInterval(timer);
              queryClient.invalidateQueries({ queryKey: ["credentials"] });
            }
          }, 800);
        }

        setOpen(false);
      } else {
        toast.error(res.error || "Falha ao gerar URL de autorização");
      }
    });
  };

  const currentPreset = OAUTH_PRESETS.find((p) => p.id === selectedPresetId) || OAUTH_PRESETS[0];

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <Button onClick={() => setOpen(true)} className="gap-2 font-medium">
        <Plus className="w-4 h-4" />
        Nova Credencial
      </Button>
      <DialogContent className="sm:max-w-[540px] max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <KeyRound className="w-5 h-5 text-primary" />
            Adicionar Credencial
          </DialogTitle>
          <DialogDescription>
            Credenciais manuais e conexões OAuth2 são encriptadas via AES-256 no servidor.
          </DialogDescription>
        </DialogHeader>

        <Tabs defaultValue="manual" className="w-full">
          <TabsList className="grid w-full grid-cols-2">
            <TabsTrigger value="manual">Chave / Token Manual</TabsTrigger>
            <TabsTrigger value="oauth2">Conexões OAuth2</TabsTrigger>
          </TabsList>

          {/* TAB 1: Manual Key/Token */}
          <TabsContent value="manual" className="mt-4">
            <form onSubmit={handleSubmitManual} className="space-y-4">
              <div className="grid gap-2">
                <Label htmlFor="name">Nome da Credencial</Label>
                <Input
                  id="name"
                  placeholder="Ex: Minha Chave OpenAI"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  required
                />
              </div>
              <div className="grid gap-2">
                <Label htmlFor="type">Tipo / Serviço</Label>
                <select
                  id="type"
                  value={type}
                  onChange={(e) => setType(e.target.value)}
                  className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50"
                >
                  <option value="OPENAI">OpenAI API Key</option>
                  <option value="BEARER">Bearer Token</option>
                  <option value="BASIC">Basic Authentication</option>
                  <option value="API_KEY">API Key Genérica</option>
                </select>
              </div>
              <div className="grid gap-2">
                <Label htmlFor="value">Segredo / Valor</Label>
                <Input
                  id="value"
                  type="password"
                  placeholder="sk-..."
                  value={value}
                  onChange={(e) => setValue(e.target.value)}
                  required
                />
              </div>
              <DialogFooter className="pt-2">
                <Button type="button" variant="outline" onClick={() => setOpen(false)}>
                  Cancelar
                </Button>
                <Button type="submit" disabled={isPending}>
                  {isPending ? "A encriptar..." : "Guardar Credencial"}
                </Button>
              </DialogFooter>
            </form>
          </TabsContent>

          {/* TAB 2: Dynamic OAuth2 Apps */}
          <TabsContent value="oauth2" className="mt-4 space-y-4">
            {!showRegisterApp ? (
              <div className="space-y-4">
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-1.5 text-xs text-muted-foreground font-medium">
                    <ShieldCheck className="w-4 h-4 text-emerald-500" />
                    Integrações Dinâmicas OAuth2
                  </div>
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    onClick={() => {
                      resetOAuthForm();
                      setShowRegisterApp(true);
                    }}
                    className="gap-1 text-xs"
                  >
                    <Plus className="w-3.5 h-3.5" />
                    Cadastrar Integração OAuth
                  </Button>
                </div>

                {oauthApps.length === 0 ? (
                  <div className="rounded-lg border border-dashed p-6 text-center space-y-2 bg-muted/10">
                    <Globe className="w-8 h-8 text-muted-foreground mx-auto" />
                    <div className="text-sm font-semibold">Nenhuma Integração OAuth2 cadastrada</div>
                    <p className="text-xs text-muted-foreground max-w-xs mx-auto">
                      Cadastre a sua primeira integração (ex: Google, GitHub, Notion, Slack, Discord) para conectar via OAuth2.
                    </p>
                    <Button
                      type="button"
                      size="sm"
                      onClick={() => {
                        resetOAuthForm();
                        setShowRegisterApp(true);
                      }}
                      className="mt-2 text-xs"
                    >
                      Cadastrar Integração OAuth
                    </Button>
                  </div>
                ) : (
                  <div className="grid gap-2.5">
                    {oauthApps.map((app) => {
                      const preset = getOAuthPresetByApp(app.name, app.auth_url);
                      return (
                        <div
                          key={app.id}
                          className="flex items-center justify-between p-3 rounded-lg border border-border bg-card hover:bg-muted/20 transition-all gap-2"
                        >
                          <div className="flex items-center gap-3 min-w-0 flex-1">
                            <div className="p-2 rounded-md bg-muted/50 border border-border shrink-0">
                              {preset.logo("w-5 h-5")}
                            </div>
                            <div className="space-y-0.5 min-w-0 flex-1">
                              <div className="font-semibold text-sm flex items-center gap-2 truncate">
                                {app.name}
                              </div>
                              <div className="text-[11px] text-muted-foreground font-mono truncate max-w-[200px]">
                                {app.auth_url}
                              </div>
                            </div>
                          </div>

                          <div className="flex items-center gap-1.5 shrink-0">
                            <Button
                              type="button"
                              size="icon"
                              variant="ghost"
                              onClick={() => handleStartEdit(app)}
                              className="h-8 w-8 text-muted-foreground hover:text-foreground"
                              title="Editar Aplicação"
                            >
                              <Pencil className="w-3.5 h-3.5" />
                            </Button>
                            <Button
                              type="button"
                              size="icon"
                              variant="ghost"
                              onClick={() => handleDeleteApp(app.id, app.name)}
                              disabled={isPending}
                              className="h-8 w-8 text-muted-foreground hover:text-red-500"
                              title="Eliminar Aplicação"
                            >
                              <Trash2 className="w-3.5 h-3.5" />
                            </Button>
                            <Button
                              type="button"
                              size="sm"
                              onClick={() => handleConnectApp(app.id, app.name)}
                              disabled={isPending}
                              className="gap-1 font-medium text-xs ml-1"
                            >
                              Conectar
                              <ExternalLink className="w-3.5 h-3.5" />
                            </Button>
                          </div>
                        </div>
                      );
                    })}
                  </div>
                )}

                <DialogFooter className="pt-2">
                  <Button type="button" variant="outline" onClick={() => setOpen(false)}>
                    Fechar
                  </Button>
                </DialogFooter>
              </div>
            ) : (
              /* Sub-form: Register or Edit OAuth2 Integration */
              <form onSubmit={handleSaveOAuthApp} className="space-y-3.5">
                <div className="flex items-center justify-between border-b pb-2">
                  <span className="font-bold text-sm flex items-center gap-2">
                    {currentPreset.logo("w-4 h-4")}
                    {editingAppId ? `Editar '${appName}'` : "Nova Integração OAuth2"}
                  </span>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onClick={() => {
                      setShowRegisterApp(false);
                      resetOAuthForm();
                    }}
                    className="gap-1 text-xs"
                  >
                    <ArrowLeft className="w-3.5 h-3.5" />
                    Voltar
                  </Button>
                </div>

                {/* Preset Dropdown Selector */}
                <div className="grid gap-1.5">
                  <Label htmlFor="presetSelect" className="text-xs font-semibold">
                    Selecionar Serviço / Aplicação Popular
                  </Label>
                  <div className="relative">
                    <select
                      id="presetSelect"
                      value={selectedPresetId}
                      onChange={(e) => handleSelectPresetChange(e.target.value)}
                      className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring font-medium"
                    >
                      {OAUTH_PRESETS.map((p) => (
                        <option key={p.id} value={p.id}>
                          {p.name}
                        </option>
                      ))}
                    </select>
                  </div>
                </div>

                {/* Redirect URI helper alert box */}
                <div className="p-2.5 rounded-md bg-muted/40 border border-border space-y-1">
                  <div className="text-[11px] font-semibold text-muted-foreground flex items-center gap-1.5">
                    <ShieldCheck className="w-3.5 h-3.5 text-blue-500 shrink-0" />
                    Redirect URI Autorizada (Copie para cadastrar no provedor):
                  </div>
                  <div className="flex items-center justify-between bg-background px-2.5 py-1.5 rounded border border-border">
                    <code className="text-[11px] font-mono text-foreground select-all">
                      http://localhost:8080/api/oauth/callback
                    </code>
                    <Button
                      type="button"
                      size="sm"
                      variant="ghost"
                      className="h-6 px-2 text-[10px] font-semibold"
                      onClick={() => {
                        navigator.clipboard.writeText("http://localhost:8080/api/oauth/callback");
                        toast.success("Redirect URI copiada para a área de transferência!");
                      }}
                    >
                      Copiar
                    </Button>
                  </div>
                </div>

                <div className="grid gap-2">
                  <Label htmlFor="appName" className="text-xs">Nome da Aplicação</Label>
                  <Input
                    id="appName"
                    placeholder="Ex: Google Drive, Notion App, Slack"
                    value={appName}
                    onChange={(e) => setAppName(e.target.value)}
                    required
                  />
                </div>

                <div className="grid grid-cols-2 gap-2">
                  <div className="grid gap-1">
                    <Label htmlFor="clientId" className="text-xs">Client ID</Label>
                    <Input
                      id="clientId"
                      placeholder="Client ID da App"
                      value={clientId}
                      onChange={(e) => setClientId(e.target.value)}
                      required
                    />
                  </div>
                  <div className="grid gap-1">
                    <Label htmlFor="clientSecret" className="text-xs">
                      Client Secret {editingAppId && "(opcional ao editar)"}
                    </Label>
                    <Input
                      id="clientSecret"
                      type="password"
                      placeholder={editingAppId ? "Manter atual" : "Client Secret"}
                      value={clientSecret}
                      onChange={(e) => setClientSecret(e.target.value)}
                      required={!editingAppId}
                    />
                  </div>
                </div>

                <div className="grid gap-2">
                  <Label htmlFor="scopes" className="text-xs">
                    Scopes / Permissões (opcional)
                  </Label>
                  <Input
                    id="scopes"
                    placeholder="Separados por espaço (ex: email profile)"
                    value={scopes}
                    onChange={(e) => setScopes(e.target.value)}
                  />
                </div>

                {/* Advanced URLs Toggle */}
                <div className="pt-1">
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onClick={() => setShowAdvancedUrls(!showAdvancedUrls)}
                    className="text-xs text-muted-foreground p-0 h-auto gap-1 hover:text-foreground"
                  >
                    {showAdvancedUrls ? <ChevronUp className="w-3.5 h-3.5" /> : <ChevronDown className="w-3.5 h-3.5" />}
                    {showAdvancedUrls ? "Ocultar URLs de Autenticação Técnicas" : "Configurações Avançadas de URL (Auth & Token URL)"}
                  </Button>

                  {showAdvancedUrls && (
                    <div className="mt-2.5 p-3 rounded-md border border-border bg-muted/20 space-y-2.5">
                      <div className="grid gap-1">
                        <Label htmlFor="authUrl" className="text-[11px]">Authorization URL (Auth URL)</Label>
                        <Input
                          id="authUrl"
                          placeholder="https://provider.com/oauth/authorize"
                          value={authUrl}
                          onChange={(e) => setAuthUrl(e.target.value)}
                          required
                          className="h-8 text-xs font-mono"
                        />
                      </div>
                      <div className="grid gap-1">
                        <Label htmlFor="tokenUrl" className="text-[11px]">Access Token URL (Token URL)</Label>
                        <Input
                          id="tokenUrl"
                          placeholder="https://provider.com/oauth/token"
                          value={tokenUrl}
                          onChange={(e) => setTokenUrl(e.target.value)}
                          required
                          className="h-8 text-xs font-mono"
                        />
                      </div>
                    </div>
                  )}
                </div>

                <DialogFooter className="pt-2">
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => {
                      setShowRegisterApp(false);
                      resetOAuthForm();
                    }}
                  >
                    Cancelar
                  </Button>
                  <Button type="submit" disabled={isPending}>
                    {isPending
                      ? "A guardar..."
                      : editingAppId
                      ? "Atualizar Integração"
                      : "Cadastrar Aplicação"}
                  </Button>
                </DialogFooter>
              </form>
            )}
          </TabsContent>
        </Tabs>
      </DialogContent>
      <AlertDialog open={!!appToDelete} onOpenChange={(open) => !open && setAppToDelete(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Eliminar Aplicação</AlertDialogTitle>
            <AlertDialogDescription>
              Tem a certeza que deseja eliminar a aplicação '{appToDelete?.name}'? Esta ação não pode ser desfeita e pode quebrar conexões ativas.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction onClick={confirmDeleteApp} disabled={isPending} className="bg-destructive hover:bg-destructive/90 text-destructive-foreground">
              Eliminar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </Dialog>
  );
}
```

---

## `frontend/src/features/credentials/components/credentials-table.tsx`

```tsx
import { useState, useTransition } from "react";
import { toast } from "sonner";
import { KeyRound, Trash2, Eye, EyeOff, ArchiveRestore } from "lucide-react";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Button } from "@/components/ui/button";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { deleteCredentialAction, getDecryptedCredentialAction, restoreCredentialAction } from "../actions/credential.actions";
import { getOAuthPresetByApp } from "../config/oauth-presets";
import { Credential, CredentialListResponse } from "../types/credential.types";
import { CreateCredentialModal } from "./create-credential-modal";
import { useQueryClient } from "@tanstack/react-query";

interface CredentialsTableProps {
  data: CredentialListResponse | null;
  isArchived?: boolean;
}

export function CredentialsTable({ data, isArchived }: CredentialsTableProps) {
  const [isPending, startTransition] = useTransition();
  const [credToDelete, setCredToDelete] = useState<string | null>(null);
  const [credToRestore, setCredToRestore] = useState<string | null>(null);
  const [revealedCreds, setRevealedCreds] = useState<Record<string, string>>({});
  const [loadingReveals, setLoadingReveals] = useState<Record<string, boolean>>({});
  const queryClient = useQueryClient();

  const handleDelete = (id: string) => {
    startTransition(async () => {
      const res = await deleteCredentialAction(id);
      if (res.success) {
        toast.success(res.message || "Credencial eliminada com sucesso");
        queryClient.invalidateQueries({ queryKey: ["credentials"] });
      } else {
        toast.error(res.error || "Erro ao eliminar credencial");
      }
    });
  };

  const handleRestore = (id: string) => {
    startTransition(async () => {
      const res = await restoreCredentialAction(id);
      if (res.success) {
        toast.success(res.message || "Credencial restaurada com sucesso");
        queryClient.invalidateQueries({ queryKey: ["credentials"] });
      } else {
        toast.error(res.error || "Erro ao restaurar credencial");
      }
    });
  };

  const toggleReveal = async (id: string) => {
    if (revealedCreds[id]) {
      const copy = { ...revealedCreds };
      delete copy[id];
      setRevealedCreds(copy);
      return;
    }

    setLoadingReveals((prev) => ({ ...prev, [id]: true }));
    const res = await getDecryptedCredentialAction(id);
    setLoadingReveals((prev) => ({ ...prev, [id]: false }));

    if (res.success && res.data?.value) {
      setRevealedCreds((prev) => ({ ...prev, [id]: res.data.value }));
    } else {
      toast.error(res.error || "Não foi possível desencriptar a credencial");
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-center gap-4">
        <div />
        {!isArchived && <CreateCredentialModal />}
      </div>

      <div className="border rounded-xl bg-card shadow-xs overflow-hidden">
        <Table>
          <TableHeader>
            <TableRow className="hover:bg-transparent">
              <TableHead className="py-4 px-6">Nome</TableHead>
              <TableHead className="py-4 px-6">Tipo</TableHead>
              <TableHead className="py-4 px-6">Segredo / Valor</TableHead>
              <TableHead className="py-4 px-6">Data de Criação</TableHead>
              <TableHead className="text-right py-4 px-6">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(!data || !data.credentials || data.credentials.length === 0) ? (
              <TableRow>
                <TableCell colSpan={5} className="text-center h-32 text-muted-foreground">
                  Nenhuma credencial guardada. Clique em "Nova Credencial" para adicionar.
                </TableCell>
              </TableRow>
            ) : (
              data.credentials.map((cred: Credential) => (
                <TableRow key={cred.id} className="hover:bg-muted/50 transition-colors">
                  <TableCell className="font-medium py-4 px-6 flex items-center gap-2.5">
                    {cred.type === "oauth2" ? (
                      <div className="shrink-0">
                        {getOAuthPresetByApp(cred.provider || cred.name).logo("w-4 h-4")}
                      </div>
                    ) : (
                      <KeyRound className="w-4 h-4 text-primary shrink-0" />
                    )}
                    {cred.name}
                  </TableCell>
                  <TableCell className="py-4 px-6">
                    <span className="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-semibold bg-muted text-muted-foreground border uppercase">
                      {cred.type === "oauth2" && cred.provider
                        ? `OAuth2 (${cred.provider})`
                        : cred.type}
                    </span>
                  </TableCell>
                  <TableCell className="py-4 px-6 font-mono text-xs">
                    {cred.type === "oauth2" ? (
                      <span className="text-emerald-500 font-semibold bg-emerald-500/10 px-2 py-0.5 rounded border border-emerald-500/20">
                        Conectado (Token Activo)
                      </span>
                    ) : revealedCreds[cred.id] ? (
                      <span className="text-foreground font-semibold bg-muted/80 px-2 py-1 rounded">
                        {revealedCreds[cred.id]}
                      </span>
                    ) : (
                      <span className="text-muted-foreground font-bold tracking-widest">
                        ***
                      </span>
                    )}
                  </TableCell>
                  <TableCell className="py-4 px-6 text-sm text-muted-foreground">
                    {new Date(cred.created_at).toLocaleDateString("pt-PT")}
                  </TableCell>
                  <TableCell className="text-right py-4 px-6">
                    <div className="flex justify-end gap-1">
                      {cred.type === "oauth2" ? (
                        <TooltipProvider>
                          <Tooltip>
                            <TooltipTrigger render={<span className="inline-block cursor-not-allowed" />}>
                              <Button
                                variant="ghost"
                                size="icon"
                                disabled
                                className="h-8 w-8 rounded-lg text-muted-foreground/40 pointer-events-none"
                              >
                                <Eye className="w-4 h-4" />
                                <span className="sr-only">Revelar</span>
                              </Button>
                            </TooltipTrigger>
                            <TooltipContent side="top">
                              Credenciais OAuth2 não podem ser descriptografadas.
                            </TooltipContent>
                          </Tooltip>
                        </TooltipProvider>
                      ) : (
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => toggleReveal(cred.id)}
                          disabled={loadingReveals[cred.id]}
                          className="h-8 w-8 rounded-lg text-muted-foreground hover:text-foreground"
                        >
                          {revealedCreds[cred.id] ? (
                            <EyeOff className="w-4 h-4" />
                          ) : (
                            <Eye className="w-4 h-4" />
                          )}
                          <span className="sr-only">Revelar</span>
                        </Button>
                      )}
                      {!isArchived ? (
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => setCredToDelete(cred.id)}
                          disabled={isPending}
                          className="h-8 w-8 rounded-lg text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                        >
                          <Trash2 className="w-4 h-4" />
                          <span className="sr-only">Eliminar</span>
                        </Button>
                      ) : (
                        <>
                          <Button
                            variant="ghost"
                            size="icon"
                            onClick={() => setCredToRestore(cred.id)}
                            disabled={isPending}
                            className="h-8 w-8 rounded-lg text-muted-foreground hover:bg-emerald-500/10 hover:text-emerald-600"
                            title="Restaurar"
                          >
                            <ArchiveRestore className="w-4 h-4" />
                            <span className="sr-only">Restaurar</span>
                          </Button>

                          {cred.usage_count && cred.usage_count > 0 ? (
                            <TooltipProvider>
                              <Tooltip>
                                <TooltipTrigger render={<span className="inline-block cursor-not-allowed" />}>
                                  <Button
                                      variant="ghost"
                                      size="icon"
                                      disabled
                                      className="h-8 w-8 rounded-lg text-muted-foreground/40 pointer-events-none"
                                    >
                                      <Trash2 className="w-4 h-4" />
                                      <span className="sr-only">Eliminar Permanentemente</span>
                                    </Button>
                                </TooltipTrigger>
                                <TooltipContent side="top">
                                  Está a ser utilizada em {cred.usage_count} versão(ões) de workflows.
                                </TooltipContent>
                              </Tooltip>
                            </TooltipProvider>
                          ) : (
                            <Button
                              variant="ghost"
                              size="icon"
                              onClick={() => setCredToDelete(cred.id)}
                              disabled={isPending}
                              className="h-8 w-8 rounded-lg text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                              title="Eliminar Permanentemente"
                            >
                              <Trash2 className="w-4 h-4" />
                              <span className="sr-only">Eliminar Permanentemente</span>
                            </Button>
                          )}
                        </>
                      )}
                    </div>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>

      <AlertDialog open={credToDelete !== null} onOpenChange={(open) => !open && setCredToDelete(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{isArchived ? "Eliminar Permanentemente?" : "Eliminar Credencial?"}</AlertDialogTitle>
            <AlertDialogDescription>
              {isArchived
                ? "Esta ação tentará eliminar a credencial permanentemente da base de dados. Se ela ainda estiver a ser usada em alguma versão de workflow, a eliminação será bloqueada."
                : "Se a credencial estiver a ser utilizada por alguma automação ou versão de workflow, será arquivada em segurança. Caso contrário, será eliminada permanentemente."}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              onClick={() => {
                if (credToDelete !== null) {
                  handleDelete(credToDelete);
                  setCredToDelete(null);
                }
              }}
            >
              Confirmar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      <AlertDialog open={credToRestore !== null} onOpenChange={(open) => !open && setCredToRestore(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Restaurar Credencial?</AlertDialogTitle>
            <AlertDialogDescription>
              A credencial deixará de estar arquivada e voltará a estar disponível para ser usada em novos workflows.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                if (credToRestore !== null) {
                  handleRestore(credToRestore);
                  setCredToRestore(null);
                }
              }}
            >
              Restaurar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
```

---

## `frontend/src/features/credentials/config/oauth-presets.tsx`

```tsx
import React from "react";
import { Globe } from "lucide-react";

export interface OAuthPreset {
  id: string;
  name: string;
  auth_url: string;
  token_url: string;
  default_scopes: string;
  logo: (className?: string) => React.ReactNode;
}

export const OAUTH_PRESETS: OAuthPreset[] = [
  {
    id: "google",
    name: "Google Workspace / Drive / Gmail",
    auth_url: "https://accounts.google.com/o/oauth2/v2/auth",
    token_url: "https://oauth2.googleapis.com/token",
    default_scopes: "https://www.googleapis.com/auth/gmail.readonly https://www.googleapis.com/auth/drive.readonly email profile",
    logo: (className = "w-4 h-4") => (
      <svg className={className} viewBox="0 0 24 24">
        <path
          fill="#4285F4"
          d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"
        />
        <path
          fill="#34A853"
          d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"
        />
        <path
          fill="#FBBC05"
          d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.06H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.94l2.85-2.22.81-.63z"
        />
        <path
          fill="#EA4335"
          d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.06l3.66 2.84c.87-2.6 3.3-4.52 6.16-4.52z"
        />
      </svg>
    ),
  },
  {
    id: "github",
    name: "GitHub",
    auth_url: "https://github.com/login/oauth/authorize",
    token_url: "https://github.com/login/oauth/access_token",
    default_scopes: "repo user",
    logo: (className = "w-4 h-4") => (
      <svg className={className} fill="currentColor" viewBox="0 0 24 24">
        <path
          fillRule="evenodd"
          clipRule="evenodd"
          d="M12 2C6.477 2 2 6.484 2 12.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.53 1.032 1.53 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0112 6.844c.85.004 1.705.115 2.504.337 1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.202 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.943.359.309.678.92.678 1.855 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.019 10.019 0 0022 12.017C22 6.484 17.522 2 12 2z"
        />
      </svg>
    ),
  },
  {
    id: "notion",
    name: "Notion",
    auth_url: "https://api.notion.com/v1/oauth/authorize",
    token_url: "https://api.notion.com/v1/oauth/token",
    default_scopes: "",
    logo: (className = "w-4 h-4") => (
      <svg className={className} fill="currentColor" viewBox="0 0 24 24">
        <path d="M4.459 4.208c.746.606 1.026.56 2.428.466l11.413-.746c.326 0 .093-.326-.047-.42L16.2.853c-.513-.373-.746-.466-1.96-.373L2.873 1.366c-.373.047-.466.233-.28.466l1.866 2.376zm.56 3.127v14.498c0 .84.42 1.167 1.353 1.12l12.723-.746c.933-.047 1.167-.56 1.167-1.353V6.262c0-.746-.28-1.026-.98-1.026l-13.283.84c-.7.047-.98.373-.98.98l.001.28zm11.834 1.587c.14 0 .28.093.28.326v10.593c0 .28-.233.42-.42.42-.14 0-.233-.047-.326-.14l-4.527-6.067v5.553c.326.047.56.14.56.466 0 .28-.28.42-.56.42l-2.427.14c-.14 0-.28-.093-.28-.326 0-.233.14-.373.42-.42v-8.493c-.326-.047-.56-.14-.56-.466 0-.28.28-.42.56-.42l2.613-.14 4.574 6.253V9.387c-.326-.047-.56-.14-.56-.466 0-.28.28-.42.56-.42l2.333-.14h.142z" />
      </svg>
    ),
  },
  {
    id: "slack",
    name: "Slack",
    auth_url: "https://slack.com/oauth/v2/authorize",
    token_url: "https://slack.com/api/oauth.v2.access",
    default_scopes: "channels:read chat:write",
    logo: (className = "w-4 h-4") => (
      <svg className={className} viewBox="0 0 24 24">
        <path
          fill="#E01E5A"
          d="M6 15a2.5 2.5 0 1 0-2.5-2.5A2.5 2.5 0 0 0 6 15zm0 1.5a2.5 2.5 0 1 0 2.5 2.5A2.5 2.5 0 0 0 6 16.5z"
        />
        <path
          fill="#36C5F0"
          d="M9 6a2.5 2.5 0 1 0 2.5-2.5A2.5 2.5 0 0 0 9 6zm-1.5 0a2.5 2.5 0 1 0-2.5 2.5A2.5 2.5 0 0 0 7.5 6z"
        />
        <path
          fill="#2EB67D"
          d="M18 9a2.5 2.5 0 1 0 2.5 2.5A2.5 2.5 0 0 0 18 9zm0-1.5a2.5 2.5 0 1 0-2.5-2.5A2.5 2.5 0 0 0 18 7.5z"
        />
        <path
          fill="#ECB22E"
          d="M15 18a2.5 2.5 0 1 0-2.5 2.5A2.5 2.5 0 0 0 15 18zm1.5 0a2.5 2.5 0 1 0 2.5-2.5 2.5 2.5 0 0 0-2.5 2.5z"
        />
      </svg>
    ),
  },
  {
    id: "discord",
    name: "Discord",
    auth_url: "https://discord.com/api/oauth2/authorize",
    token_url: "https://discord.com/api/oauth2/token",
    default_scopes: "identify email guilds",
    logo: (className = "w-4 h-4") => (
      <svg className={className} fill="#5865F2" viewBox="0 0 24 24">
        <path d="M20.317 4.37a19.791 19.791 0 0 0-4.885-1.515.074.074 0 0 0-.079.037c-.21.375-.444.864-.608 1.25a18.27 18.27 0 0 0-5.487 0 12.64 12.64 0 0 0-.617-1.25.077.077 0 0 0-.079-.037A19.736 19.736 0 0 0 3.677 4.37a.07.07 0 0 0-.032.027C.533 9.046-.32 13.58.099 18.057a.082.082 0 0 0 .031.057 19.9 19.9 0 0 0 5.993 3.03.078.078 0 0 0 .084-.028c.462-.63.874-1.295 1.226-1.994.021-.041.001-.09-.041-.106a13.107 13.107 0 0 1-1.872-.892.077.077 0 0 1-.008-.128c.126-.093.252-.19.372-.287a.075.075 0 0 1 .078-.01 14.28 14.28 0 0 0 12.28 0 .075.075 0 0 1 .079.009c.12.098.245.195.372.288a.077.077 0 0 1-.006.127 12.299 12.299 0 0 1-1.873.893.077.077 0 0 0-.041.107c.36.698.772 1.362 1.225 1.993a.076.076 0 0 0 .084.028 19.839 19.839 0 0 0 6.002-3.03.077.077 0 0 0 .032-.054c.5-5.177-.838-9.674-3.549-13.66a.061.061 0 0 0-.031-.028zM8.02 15.33c-1.183 0-2.157-1.085-2.157-2.419 0-1.333.956-2.419 2.157-2.419 1.21 0 2.176 1.096 2.157 2.42 0 1.333-.956 2.418-2.157 2.418zm7.975 0c-1.183 0-2.157-1.085-2.157-2.419 0-1.333.955-2.419 2.157-2.419 1.21 0 2.176 1.096 2.157 2.42 0 1.333-.946 2.418-2.157 2.418z" />
      </svg>
    ),
  },
  {
    id: "microsoft",
    name: "Microsoft / Azure AD",
    auth_url: "https://login.microsoftonline.com/common/oauth2/v2.0/authorize",
    token_url: "https://login.microsoftonline.com/common/oauth2/v2.0/token",
    default_scopes: "User.Read Files.Read",
    logo: (className = "w-4 h-4") => (
      <svg className={className} viewBox="0 0 24 24">
        <path fill="#F25022" d="M1 1h10v10H1z" />
        <path fill="#7FBA00" d="M13 1h10v10H13z" />
        <path fill="#00A4EF" d="M1 13h10v10H1z" />
        <path fill="#FFB900" d="M13 13h10v10H13z" />
      </svg>
    ),
  },
  {
    id: "custom",
    name: "Custom OAuth2 (Manual)",
    auth_url: "",
    token_url: "",
    default_scopes: "",
    logo: (className = "w-4 h-4") => (
      <Globe className={`${className} text-primary`} />
    ),
  },
];

export function getOAuthPresetByApp(appName: string, authUrl?: string): OAuthPreset {
  const normalizedName = appName.toLowerCase();
  const normalizedUrl = (authUrl || "").toLowerCase();

  for (const preset of OAUTH_PRESETS) {
    if (preset.id === "custom") continue;
    if (
      normalizedName.includes(preset.id) ||
      (normalizedUrl && normalizedUrl.includes(preset.id))
    ) {
      return preset;
    }
  }

  // Fallback to custom/generic globe
  return OAUTH_PRESETS.find((p) => p.id === "custom")!;
}
```

---

## `frontend/src/features/credentials/types/credential.types.ts`

```typescript
export interface OAuthApp {
  id: string;
  user_id: number;
  name: string;
  client_id: string;
  auth_url: string;
  token_url: string;
  scopes?: string;
  created_at: string;
  updated_at: string;
}

export interface Credential {
  id: string;
  name: string;
  value?: string;
  type: string;
  provider?: string;
  oauth_app_id?: string;
  oauth_app?: OAuthApp;
  token_expiry?: string;
  user_id: number;
  usage_count?: number;
  created_at: string;
  updated_at: string;
}

export interface CredentialListResponse {
  credentials: Credential[];
}
```

---

## `frontend/src/features/credentials/views/credentials-view.tsx`

```tsx
import { fetchApi } from "@/lib/api";
import { CredentialsTable } from "@/features/credentials/components/credentials-table";
import { CredentialListResponse } from "@/features/credentials/types/credential.types";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import { Link, useSearch } from "@tanstack/react-router";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { useQuery } from "@tanstack/react-query";
import { useDocumentTitle } from "@/hooks/use-document-title";

export function CredentialsView() {
  useDocumentTitle("Credenciais");
  const searchParams = (useSearch({ strict: false }) as Record<string, any>) || {};
  const isArchived = searchParams.archived === "true";

  const { data, isLoading } = useQuery<CredentialListResponse | null>({
    queryKey: ["credentials", isArchived],
    queryFn: () => fetchApi(isArchived ? "/credentials?archived=true" : "/credentials"),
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
            <BreadcrumbPage>Credenciais</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <div className="flex flex-col space-y-4">
        <div className="flex justify-between items-center gap-4">
          <div>
            <h2 className="text-xl font-bold tracking-tight">As Minhas Credenciais</h2>
            <p className="text-sm text-muted-foreground">
              Gerencie chaves de API e segredos encriptados com segurança via AES-256-GCM.
            </p>
          </div>
        </div>

        <Tabs value={isArchived ? "archived" : "active"} className="w-full">
          <TabsList className="mb-4">
            <Link to="/credentials">
              <TabsTrigger value="active" data-state={!isArchived ? "active" : "inactive"}>
                Ativas
              </TabsTrigger>
            </Link>
            <Link to="/credentials" search={{ archived: "true" }}>
              <TabsTrigger value="archived" data-state={isArchived ? "active" : "inactive"}>
                Arquivadas
              </TabsTrigger>
            </Link>
          </TabsList>

          {isLoading ? (
            <div className="h-64 flex items-center justify-center border rounded-xl animate-pulse bg-muted/20">
              A carregar credenciais...
            </div>
          ) : (
            <CredentialsTable data={data || null} isArchived={isArchived} />
          )}
        </Tabs>
      </div>
    </div>
  );
}
```

---

## `frontend/src/features/custom-nodes/actions/custom-node.actions.ts`

```typescript
import { CustomNode } from "../types/custom-node.types";
import { clientFetchApi } from "@/lib/client-api";

export const getCustomNodes = async (): Promise<CustomNode[]> => {
  const response = await clientFetchApi("/custom-nodes");
  if (response?.error) throw new Error(response.error);
  return response as CustomNode[];
};

export const getCustomNode = async (id: string): Promise<CustomNode> => {
  const response = await clientFetchApi(`/custom-nodes/${id}`);
  if (response?.error) throw new Error(response.error);
  return response as CustomNode;
};

export const createCustomNode = async (data: Partial<CustomNode>): Promise<CustomNode> => {
  const response = await clientFetchApi("/custom-nodes", {
    method: "POST",
    body: JSON.stringify(data),
  });
  if (response?.error) throw new Error(response.error);
  return response as CustomNode;
};

export const updateCustomNode = async (id: string, data: Partial<CustomNode>): Promise<CustomNode> => {
  const response = await clientFetchApi(`/custom-nodes/${id}`, {
    method: "PUT",
    body: JSON.stringify(data),
  });
  if (response?.error) throw new Error(response.error);
  return response as CustomNode;
};

export const deleteCustomNode = async (id: string): Promise<void> => {
  const response = await clientFetchApi(`/custom-nodes/${id}`, {
    method: "DELETE",
  });
  if (response?.error) throw new Error(response.error);
};

export const getCustomNodeVersions = async (id: string) => {
  const response = await clientFetchApi(`/custom-nodes/${id}/versions`);
  if (response?.error) throw new Error(response.error);
  return response;
};

export const publishCustomNodeVersion = async (id: string) => {
  const response = await clientFetchApi(`/custom-nodes/${id}/publish`, {
    method: "POST",
  });
  if (response?.error) throw new Error(response.error);
  return response;
};

export const restoreCustomNodeVersion = async (id: string, version: number) => {
  const response = await clientFetchApi(`/custom-nodes/${id}/versions/${version}/restore`, {
    method: "POST",
  });
  if (response?.error) throw new Error(response.error);
  return response;
};

export const setPublishedCustomNodeVersion = async (id: string, version: number) => {
  const response = await clientFetchApi(`/custom-nodes/${id}/versions/${version}/publish`, {
    method: "POST",
  });
  if (response?.error) throw new Error(response.error);
  return response;
};

export const getPublishedVersionDescriptors = async (type: string) => {
  const response = await clientFetchApi(`/custom-nodes/by-type/${type}/published-versions`);
  if (response?.error) throw new Error(response.error);
  return response;
};
```

---

## `frontend/src/features/custom-nodes/components/custom-node-editor.tsx`

```tsx
import { useState } from "react";
import { useNavigate } from "@tanstack/react-router";
import { CustomNode, CustomNodeType } from "../types/custom-node.types";
import {
  useCreateCustomNode,
  useUpdateCustomNode,
} from "../hooks/use-custom-nodes";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { toast } from "sonner";
import {
  ArrowLeftIcon,
  SaveIcon,
  SparklesIcon,
  Code2Icon,
  SlidersIcon,
  LayersIcon,
  Maximize2,
  Minimize2,
  History,
  Send,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { usePublishCustomNodeVersion } from "../hooks/use-custom-nodes";
import { VersionHistoryDialog } from "./version-history-dialog";
import {
  NodeDescriptor,
  NodeProperty,
} from "@/features/editor/types/node-descriptor.types";
import Editor from "@monaco-editor/react";
import { setupAutoyetuMonaco, AUTOYETU_LIGHT_THEME_NAME, COMMON_MONACO_OPTIONS } from "@/lib/monaco-theme";
import { useAppTheme } from "@/lib/theme-store";
import { NODE_DESCRIPTOR_SCHEMA } from "../utils/descriptor-schema";
import { VisualPropertyBuilder } from "./visual-property-builder";
import { CustomNodePreview } from "./custom-node-preview";

interface CustomNodeEditorProps {
  initialData?: CustomNode;
  isNew?: boolean;
}

const DEFAULT_DESCRIPTOR: NodeDescriptor = {
  type: "CUSTOM_MY_NODE",
  displayName: "Minha Integração Custom",
  description: "Descrição da nova integração customizada",
  icon: "globe",
  category: "action",
  rootCategoryId: "custom",
  integrationId: "custom_integration",
  groupId: "custom_actions",
  version: 1,
  isCustom: true,
  inputs: [{ name: "main", type: "main" }],
  outputs: [{ name: "main", type: "main" }],
  credentials: [],
  properties: [],
  defaults: {},
};

export const CustomNodeEditor = ({
  initialData,
  isNew = false,
}: CustomNodeEditorProps) => {
  const navigate = useNavigate();
  const createMutation = useCreateCustomNode();
  const updateMutation = useUpdateCustomNode();
  const publishMutation = usePublishCustomNodeVersion();
  const { monacoThemeName } = useAppTheme();
  const [maximizedEditor, setMaximizedEditor] = useState<"descriptor" | "config" | null>(null);
  const [showHistory, setShowHistory] = useState(false);

  const [name, setName] = useState(initialData?.name || "");
  const [integrationName, setIntegrationName] = useState(
    initialData?.descriptor?.integrationId?.replace(/^custom_/, "") || "",
  );
  const [groupName, setGroupName] = useState(
    initialData?.descriptor?.groupId?.split("_").pop() || "",
  );
  const [type, setType] = useState<CustomNodeType>(initialData?.type || "HTTP");
  const [activeTab, setActiveTab] = useState<
    "visual" | "json_descriptor" | "config"
  >("visual");

  const [descriptorObj, setDescriptorObj] = useState<NodeDescriptor>(
    initialData?.descriptor || DEFAULT_DESCRIPTOR,
  );

  const [descriptorJson, setDescriptorJson] = useState(
    JSON.stringify(initialData?.descriptor || DEFAULT_DESCRIPTOR, null, 2),
  );

  const [configJson, setConfigJson] = useState(
    JSON.stringify(
      initialData?.execution_config ||
        (type === "HTTP"
          ? {
              url: "https://api.example.com/data",
              method: "GET",
              headers: { "Content-Type": "application/json" },
            }
          : { script: 'output := {"result": $json.input * 2}' }),
      null,
      2,
    ),
  );

  // Sync Descriptor Object -> Descriptor JSON
  const handleUpdateDescriptorObj = (patch: Partial<NodeDescriptor>) => {
    const updated = { ...descriptorObj, ...patch };
    setDescriptorObj(updated);
    setDescriptorJson(JSON.stringify(updated, null, 2));
  };

  // Sync Visual Properties -> Descriptor Object & JSON
  const handlePropertiesChange = (properties: NodeProperty[]) => {
    handleUpdateDescriptorObj({ properties });
  };

  // Sync Descriptor JSON -> Descriptor Object
  const handleDescriptorJsonChange = (jsonStr: string) => {
    setDescriptorJson(jsonStr);
    try {
      const parsed = JSON.parse(jsonStr);
      if (typeof parsed === "object" && parsed !== null) {
        setDescriptorObj(parsed);
      }
    } catch (e) {
      // Invalid JSON typing in progress, don't crash
    }
  };

  const handleSave = () => {
    if (!name.trim()) {
      toast.error("O nome da ação é obrigatório");
      return;
    }

    let parsedDescriptor: NodeDescriptor;
    let parsedConfig: Record<string, any>;

    const slugInteg = integrationName.trim()
      ? "custom_" +
        integrationName
          .trim()
          .toLowerCase()
          .replace(/[^a-z0-9]/g, "_")
      : "custom_" +
        name
          .trim()
          .toLowerCase()
          .replace(/[^a-z0-9]/g, "_");

    const slugGroup = groupName.trim()
      ? slugInteg +
        "_" +
        groupName
          .trim()
          .toLowerCase()
          .replace(/[^a-z0-9]/g, "_")
      : slugInteg + "_actions";

    try {
      parsedDescriptor = JSON.parse(descriptorJson);
      let rawSlug = parsedDescriptor.type || name;
      if (isNew || !rawSlug || rawSlug === "CUSTOM_MY_NODE" || rawSlug === "CUSTOM_NODE") {
        const slug = name.trim().toUpperCase().replace(/[^A-Z0-9]/g, "_");
        const uniqueId = Math.random().toString(36).substring(2, 7).toUpperCase();
        rawSlug = `CUSTOM_${slug}_${uniqueId}`;
      } else if (!rawSlug.startsWith("CUSTOM_")) {
        rawSlug = `CUSTOM_${rawSlug.toUpperCase().replace(/[^A-Z0-9]/g, "_")}`;
      }
      parsedDescriptor.type = rawSlug;
      parsedDescriptor.isCustom = true;
      parsedDescriptor.rootCategoryId = "custom";
      parsedDescriptor.displayName = name;
      parsedDescriptor.integrationId = slugInteg;
      parsedDescriptor.groupId = slugGroup;
    } catch (e) {
      toast.error("JSON do Node Descriptor inválido");
      return;
    }

    try {
      parsedConfig = JSON.parse(configJson);
    } catch (e) {
      toast.error("JSON da Configuração de Execução inválido");
      return;
    }

    const payload = {
      name,
      type,
      descriptor: parsedDescriptor,
      execution_config: parsedConfig,
      integration_id: slugInteg,
      group_id: slugGroup,
    };

    if (isNew) {
      createMutation.mutate(payload, {
        onSuccess: () => {
          toast.success("Custom node criado com sucesso!");
          navigate({ to: "/custom-nodes" });
        },
        onError: (err) => toast.error(`Erro ao criar node: ${err.message}`),
      });
    } else {
      updateMutation.mutate(
        { id: initialData!.id, data: payload },
        {
          onSuccess: () => {
            toast.success("Custom node guardado com sucesso!");
            navigate({ to: "/custom-nodes" });
          },
          onError: (err) =>
            toast.error(`Erro ao atualizar node: ${err.message}`),
        },
      );
    }
  };

  const handlePublish = async () => {
    if (isNew || !initialData?.id) {
      toast.error("Guarde primeiro o nó antes de publicar uma versão.");
      return;
    }
    try {
      await publishMutation.mutateAsync(initialData.id);
      toast.success("Nova versão publicada com sucesso!");
    } catch (err: any) {
      toast.error(err?.message || "Erro ao publicar versão");
    }
  };

  return (
    <div className="flex flex-col h-full overflow-hidden bg-background">
      {/* Header Bar */}
      <div className="flex items-center justify-between p-4 border-b shrink-0 bg-card shadow-2xs">
        <div className="flex items-center gap-3">
          <Button
            variant="ghost"
            size="icon"
            onClick={() => navigate({ to: "/custom-nodes" })}
            className="size-8"
          >
            <ArrowLeftIcon className="size-4" />
          </Button>
          <div>
            <div className="flex items-center gap-2">
              <h1 className="text-base font-bold flex items-center gap-2">
                {isNew
                  ? "Criar Novo Custom Node"
                  : `Editar: ${initialData?.name}`}
                <SparklesIcon className="size-4 text-primary" />
              </h1>
              {!isNew && initialData && (
                <div className="flex items-center gap-1.5 ml-2">
                  <Badge variant="secondary" className="text-[10px] font-mono">
                    Rascunho v{initialData.draft_version || 1}
                  </Badge>
                  {initialData.active_version && initialData.active_version > 0 ? (
                    <Badge className="bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border-emerald-500/30 text-[10px] font-mono">
                      Publicada v{initialData.active_version}
                    </Badge>
                  ) : (
                    <Badge variant="outline" className="text-amber-600 dark:text-amber-400 border-amber-500/30 text-[10px]">
                      Sem Versão Publicada
                    </Badge>
                  )}
                </div>
              )}
            </div>
            <p className="text-xs text-muted-foreground">
              Configure metadados, formulário visual e regras de execução.
            </p>
          </div>
        </div>

        <div className="flex items-center gap-3">
          {!isNew && initialData?.id && (
            <>
              <Button
                variant="outline"
                size="sm"
                onClick={() => setShowHistory(true)}
                className="gap-1.5 text-xs h-9"
              >
                <History className="size-3.5 text-muted-foreground" />
                Histórico
              </Button>

              <Button
                variant="secondary"
                size="sm"
                onClick={handlePublish}
                disabled={publishMutation.isPending}
                className="gap-1.5 text-xs h-9 text-emerald-600 dark:text-emerald-400 bg-emerald-500/10 hover:bg-emerald-500/20 border-emerald-500/20"
              >
                <Send className="size-3.5" />
                Publicar Versão
              </Button>
            </>
          )}

          <Button
            onClick={handleSave}
            disabled={createMutation.isPending || updateMutation.isPending}
            className="gap-2 text-xs h-9"
          >
            <SaveIcon className="size-4" />
            Guardar Rascunho
          </Button>
        </div>
      </div>

      {/* Main Split-Screen Content */}
      <div className="flex-1 overflow-hidden grid grid-cols-1 lg:grid-cols-12 gap-0">
        {/* Left Column: Form Builder & Editors */}
        <div className="lg:col-span-7 border-r overflow-y-auto p-5 space-y-5">
          {/* Metadata Card */}
          <Card className="border shadow-xs">
            <CardHeader className="p-4 border-b bg-muted/20">
              <CardTitle className="text-xs font-semibold uppercase tracking-wider text-muted-foreground flex items-center gap-2">
                <LayersIcon className="size-3.5 text-primary" />
                Configuração Básica & Categorização
              </CardTitle>
            </CardHeader>
            <CardContent className="p-4 space-y-4">
              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1">
                  <Label className="text-xs font-medium">
                    Nome da Ação / Nó
                  </Label>
                  <Input
                    value={name}
                    onChange={(e) => {
                      setName(e.target.value);
                      handleUpdateDescriptorObj({
                        displayName: e.target.value,
                      });
                    }}
                    placeholder="Ex: Obter Repositório"
                    className="h-8 text-xs font-sans"
                  />
                </div>

                <div className="space-y-1">
                  <Label className="text-xs font-medium">
                    Ícone (Lucide ou SVG)
                  </Label>
                  <Input
                    value={descriptorObj.icon || "globe"}
                    onChange={(e) =>
                      handleUpdateDescriptorObj({ icon: e.target.value })
                    }
                    placeholder="Ex: globe, bot, zap ou /logos/gemini.svg"
                    className="h-8 text-xs font-sans"
                  />
                </div>
              </div>

              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1">
                  <Label className="text-xs font-medium">
                    Aplicação / Integração (Nível 1)
                  </Label>
                  <Input
                    value={integrationName}
                    onChange={(e) => setIntegrationName(e.target.value)}
                    placeholder="Ex: GitHub Custom (ou deixe vazio para nó direto)"
                    className="h-8 text-xs font-sans"
                  />
                  <p className="text-[10px] text-muted-foreground">
                    Nós com o mesmo nome ficam agrupados na mesma app.
                  </p>
                </div>

                <div className="space-y-1">
                  <Label className="text-xs font-medium">
                    Subcategoria / Grupo de Ações (Nível 2)
                  </Label>
                  <Input
                    value={groupName}
                    onChange={(e) => setGroupName(e.target.value)}
                    placeholder="Ex: Repositórios, Utilizadores, etc."
                    className="h-8 text-xs font-sans"
                  />
                  <p className="text-[10px] text-muted-foreground">
                    Agrupa ações dentro da integração no Nível 2.
                  </p>
                </div>
              </div>

              <div className="space-y-1">
                <Label className="text-xs font-medium">Descrição</Label>
                <Input
                  value={descriptorObj.description || ""}
                  onChange={(e) =>
                    handleUpdateDescriptorObj({ description: e.target.value })
                  }
                  placeholder="Ex: Obtém detalhes de um repositório público do GitHub"
                  className="h-8 text-xs font-sans"
                />
              </div>

              {/* Execution Engine Selector */}
              <div className="space-y-1 pt-1">
                <Label className="text-xs font-medium">
                  Tipo de Execução Backend
                </Label>
                <div className="grid grid-cols-2 gap-3">
                  <div
                    className={`border rounded-lg p-3 cursor-pointer transition-all flex flex-col gap-1 ${
                      type === "HTTP"
                        ? "border-primary bg-primary/5 ring-1 ring-primary/20"
                        : "hover:border-border/80 bg-card"
                    }`}
                    onClick={() => setType("HTTP")}
                  >
                    <div className="font-semibold text-xs text-foreground">
                      HTTP Request
                    </div>
                    <div className="text-[11px] text-muted-foreground">
                      Mapeia parâmetros do formulário para chamadas REST / API.
                    </div>
                  </div>
                  <div
                    className={`border rounded-lg p-3 cursor-pointer transition-all flex flex-col gap-1 ${
                      type === "EXPR"
                        ? "border-primary bg-primary/5 ring-1 ring-primary/20"
                        : "hover:border-border/80 bg-card"
                    }`}
                    onClick={() => setType("EXPR")}
                  >
                    <div className="font-semibold text-xs text-foreground">
                      Expressão Go (expr)
                    </div>
                    <div className="text-[11px] text-muted-foreground">
                      Executa um script de expressão Go em memória.
                    </div>
                  </div>
                </div>
              </div>
            </CardContent>
          </Card>

          {/* Form Builder & Code Tabs */}
          <Tabs
            value={activeTab}
            onValueChange={(val: any) => setActiveTab(val)}
            className="w-full"
          >
            <TabsList className="grid w-full grid-cols-3 h-9">
              <TabsTrigger value="visual" className="text-xs gap-1.5">
                <SlidersIcon className="size-3.5" />
                Visual Builder
              </TabsTrigger>
              <TabsTrigger value="json_descriptor" className="text-xs gap-1.5">
                <Code2Icon className="size-3.5" />
                Node Descriptor JSON
              </TabsTrigger>
              <TabsTrigger value="config" className="text-xs gap-1.5">
                <Code2Icon className="size-3.5" />
                Execution Config
              </TabsTrigger>
            </TabsList>

            <TabsContent value="visual" className="mt-4">
              <VisualPropertyBuilder
                properties={descriptorObj.properties || []}
                onChange={handlePropertiesChange}
              />
            </TabsContent>

            <TabsContent value="json_descriptor" className="mt-4">
              <Card
                className={
                  maximizedEditor === "descriptor"
                    ? "fixed inset-4 z-50 bg-background border shadow-2xl flex flex-col p-0 rounded-xl overflow-hidden"
                    : "border shadow-xs"
                }
              >
                <CardHeader className="p-3 border-b bg-muted/20 flex flex-row items-center justify-between">
                  <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">
                    Edição Direta do Node Descriptor (JSON)
                  </CardTitle>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    onClick={() =>
                      setMaximizedEditor((prev) =>
                        prev === "descriptor" ? null : "descriptor",
                      )
                    }
                    className="h-7 w-7"
                    title={
                      maximizedEditor === "descriptor"
                        ? "Minimizar Editor"
                        : "Maximizar Editor"
                    }
                  >
                    {maximizedEditor === "descriptor" ? (
                      <Minimize2 className="h-4 w-4" />
                    ) : (
                      <Maximize2 className="h-4 w-4" />
                    )}
                  </Button>
                </CardHeader>
                <CardContent className="p-0 flex-1 min-h-0">
                  <div
                    className={
                      maximizedEditor === "descriptor"
                        ? "h-full w-full"
                        : "h-[420px] overflow-hidden"
                    }
                  >
                    <Editor
                      height="100%"
                      defaultLanguage="json"
                      value={descriptorJson}
                      onChange={(value) =>
                        handleDescriptorJsonChange(value || "")
                      }
                      theme={monacoThemeName}
                      beforeMount={setupAutoyetuMonaco}
                      onMount={(editor, monaco) => {
                        monaco.languages.json.jsonDefaults.setDiagnosticsOptions(
                          {
                            validate: true,
                            schemas: [
                              {
                                uri: "http://autoyetu/node-descriptor-schema.json",
                                fileMatch: ["*"],
                                schema: NODE_DESCRIPTOR_SCHEMA,
                              },
                            ],
                          },
                        );
                      }}
                      options={{
                        ...COMMON_MONACO_OPTIONS,
                        minimap: { enabled: false },
                        formatOnPaste: true,
                      }}
                    />
                  </div>
                </CardContent>
              </Card>
            </TabsContent>

            <TabsContent value="config" className="mt-4">
              <Card
                className={
                  maximizedEditor === "config"
                    ? "fixed inset-4 z-50 bg-background border shadow-2xl flex flex-col p-0 rounded-xl overflow-hidden"
                    : "border shadow-xs"
                }
              >
                <CardHeader className="p-3 border-b bg-muted/20 flex flex-row items-center justify-between">
                  <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">
                    Configuração de Execução Backend ({type})
                  </CardTitle>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    onClick={() =>
                      setMaximizedEditor((prev) =>
                        prev === "config" ? null : "config",
                      )
                    }
                    className="h-7 w-7"
                    title={
                      maximizedEditor === "config"
                        ? "Minimizar Editor"
                        : "Maximizar Editor"
                    }
                  >
                    {maximizedEditor === "config" ? (
                      <Minimize2 className="h-4 w-4" />
                    ) : (
                      <Maximize2 className="h-4 w-4" />
                    )}
                  </Button>
                </CardHeader>
                <CardContent className="p-0 flex-1 min-h-0">
                  <div
                    className={
                      maximizedEditor === "config"
                        ? "h-full w-full"
                        : "h-[420px] overflow-hidden"
                    }
                  >
                    <Editor
                      height="100%"
                      defaultLanguage={type === "EXPR" ? "expr" : "json"}
                      value={configJson}
                      onChange={(value) => setConfigJson(value || "")}
                      theme={monacoThemeName}
                      beforeMount={setupAutoyetuMonaco}
                      options={{
                        ...COMMON_MONACO_OPTIONS,
                        minimap: { enabled: false },
                        formatOnPaste: true,
                      }}
                    />
                  </div>
                </CardContent>
              </Card>
            </TabsContent>
          </Tabs>
        </div>

        {/* Right Column: Live Interactive Preview */}
        <div className="lg:col-span-5 bg-muted/10 p-5 border-l overflow-y-auto">
          <CustomNodePreview descriptor={descriptorObj} />
        </div>
      </div>

      {!isNew && initialData?.id && (
        <VersionHistoryDialog
          customNodeId={initialData.id}
          activeVersion={initialData.active_version}
          open={showHistory}
          onOpenChange={setShowHistory}
        />
      )}
    </div>
  );
};
```

---

## `frontend/src/features/custom-nodes/components/custom-node-preview.tsx`

```tsx
import { NodeDescriptor } from "@/features/editor/types/node-descriptor.types";
import { DynamicNodeForm } from "@/features/editor/components/dynamic-node-form";
import { NodeIcon } from "@/features/editor/components/node-icon-helper";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { EyeIcon } from "lucide-react";

interface CustomNodePreviewProps {
  descriptor: NodeDescriptor;
}

export function CustomNodePreview({ descriptor }: CustomNodePreviewProps) {
  return (
    <div className="space-y-4 h-full flex flex-col">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-2">
          <EyeIcon className="size-4 text-primary" />
          <h3 className="text-sm font-semibold text-foreground">Pré-visualização em Tempo Real</h3>
        </div>
        <Badge variant="outline" className="text-[10px] uppercase font-mono">
          Live Preview
        </Badge>
      </div>

      <div className="space-y-4 flex-1 overflow-y-auto pr-1">
        {/* 1. Canvas Card Mockup */}
        <Card className="border shadow-xs bg-card overflow-hidden">
          <CardHeader className="p-3 bg-muted/20 border-b flex flex-row items-center justify-between space-y-0">
            <span className="text-xs font-semibold text-muted-foreground uppercase tracking-wider">
              No Canvas de Workflow
            </span>
            <span className="text-[11px] text-muted-foreground font-mono">
              v{descriptor.version || 1}
            </span>
          </CardHeader>
          <CardContent className="p-4 flex items-center gap-3">
            <div className="p-2.5 rounded-lg bg-primary/10 border border-primary/20 shrink-0">
              <NodeIcon icon={descriptor.icon || "globe"} className="size-5 text-primary" />
            </div>
            <div className="min-w-0 flex-1">
              <h4 className="font-semibold text-sm text-foreground truncate">
                {descriptor.displayName || "Custom Node"}
              </h4>
              <p className="text-xs text-muted-foreground line-clamp-1">
                {descriptor.description || "Sem descrição..."}
              </p>
            </div>
          </CardContent>
        </Card>

        {/* 2. Interactive Form Preview */}
        <Card className="border shadow-xs bg-card flex-1">
          <CardHeader className="p-3 bg-muted/20 border-b">
            <CardTitle className="text-xs font-semibold text-muted-foreground uppercase tracking-wider">
              Painel de Propriedades (Formulário)
            </CardTitle>
          </CardHeader>
          <CardContent className="p-4">
            {descriptor.properties && descriptor.properties.length > 0 ? (
              <DynamicNodeForm
                descriptor={descriptor}
                values={descriptor.defaults || {}}
                onChange={() => {}}
              />
            ) : (
              <div className="p-6 text-center text-xs text-muted-foreground border border-dashed rounded-lg">
                Adicione propriedades visualmente ou via JSON para ver o formulário a ser gerado.
              </div>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
```

---

## `frontend/src/features/custom-nodes/components/version-history-dialog.tsx`

```tsx
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import {
  useCustomNodeVersions,
  useRestoreCustomNodeVersion,
  useSetPublishedCustomNodeVersion,
} from "../hooks/use-custom-nodes";
import { History, CheckCircle2, RotateCcw, ArrowUpCircle } from "lucide-react";
import { toast } from "sonner";

interface VersionHistoryDialogProps {
  customNodeId: string;
  activeVersion?: number;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function VersionHistoryDialog({
  customNodeId,
  activeVersion = 0,
  open,
  onOpenChange,
}: VersionHistoryDialogProps) {
  const { data: versions, isLoading } = useCustomNodeVersions(customNodeId);
  const restoreMutation = useRestoreCustomNodeVersion();
  const setPublishedMutation = useSetPublishedCustomNodeVersion();

  const handleRestore = async (version: number) => {
    try {
      await restoreMutation.mutateAsync({ id: customNodeId, version });
      toast.success(`Versão ${version} restaurada para o Rascunho!`);
      onOpenChange(false);
    } catch (err: any) {
      toast.error(err?.message || "Erro ao restaurar versão");
    }
  };

  const handleSetPublished = async (version: number) => {
    try {
      await setPublishedMutation.mutateAsync({ id: customNodeId, version });
      toast.success(`Versão ${version} definida como a Versão Publicada ativa!`);
      onOpenChange(false);
    } catch (err: any) {
      toast.error(err?.message || "Erro ao definir versão publicada");
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2 text-base">
            <History className="h-4 w-4 text-primary" />
            Histórico de Versões do Custom Node
          </DialogTitle>
          <DialogDescription className="text-xs">
            Visualize o histórico de snapshots, restaure edições anteriores no Rascunho ou altere a versão publicada ativa.
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-3 my-2 max-h-[400px] overflow-y-auto pr-1">
          {isLoading ? (
            <div className="py-8 text-center text-xs text-muted-foreground">
              A carregar versões...
            </div>
          ) : !versions || versions.length === 0 ? (
            <div className="py-8 text-center text-xs text-muted-foreground">
              Nenhuma versão encontrada.
            </div>
          ) : (
            versions.map((ver) => {
              const isPublished = ver.status === "PUBLISHED";
              const isActive = isPublished && ver.version === activeVersion;

              return (
                <div
                  key={ver.id || ver.version}
                  className={`p-3 border rounded-lg flex items-center justify-between transition-colors ${
                    isActive ? "bg-primary/5 border-primary/40" : "bg-card hover:bg-accent/40"
                  }`}
                >
                  <div className="flex flex-col gap-1">
                    <div className="flex items-center gap-2">
                      <span className="font-semibold text-sm">Versão {ver.version}</span>
                      {isActive ? (
                        <Badge className="bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border-emerald-500/30 gap-1 text-[10px]">
                          <CheckCircle2 className="h-3 w-3" /> Publicada (Ativa)
                        </Badge>
                      ) : isPublished ? (
                        <Badge variant="outline" className="text-sky-600 dark:text-sky-400 border-sky-500/30 text-[10px]">
                          Publicada
                        </Badge>
                      ) : (
                        <Badge variant="secondary" className="text-[10px]">
                          Rascunho
                        </Badge>
                      )}
                    </div>
                    <span className="text-[11px] text-muted-foreground">
                      {ver.created_at ? new Date(ver.created_at).toLocaleString("pt-PT") : "Snapshot da versão"}
                    </span>
                  </div>

                  <div className="flex items-center gap-1.5">
                    {isPublished && !isActive && (
                      <Button
                        size="sm"
                        variant="outline"
                        onClick={() => handleSetPublished(ver.version)}
                        disabled={setPublishedMutation.isPending}
                        className="h-7 text-xs gap-1"
                        title="Tornar esta versão a ativa para os workflows"
                      >
                        <ArrowUpCircle className="h-3.5 w-3.5" />
                        Ativar
                      </Button>
                    )}
                    <Button
                      size="sm"
                      variant="ghost"
                      onClick={() => handleRestore(ver.version)}
                      disabled={restoreMutation.isPending}
                      className="h-7 text-xs gap-1"
                      title="Copiar snapshot desta versão para o Rascunho atual"
                    >
                      <RotateCcw className="h-3.5 w-3.5" />
                      Restaurar
                    </Button>
                  </div>
                </div>
              );
            })
          )}
        </div>
      </DialogContent>
    </Dialog>
  );
}
```

---

## `frontend/src/features/custom-nodes/components/visual-property-builder.tsx`

```tsx
import { useState } from "react";
import { NodeProperty, OptionValue } from "@/features/editor/types/node-descriptor.types";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Card, CardContent } from "@/components/ui/card";
import { PlusIcon, Trash2Icon, GripVerticalIcon, Settings2Icon } from "lucide-react";

interface VisualPropertyBuilderProps {
  properties: NodeProperty[];
  onChange: (properties: NodeProperty[]) => void;
}

export function VisualPropertyBuilder({ properties, onChange }: VisualPropertyBuilderProps) {
  const [editingIdx, setEditingIdx] = useState<number | null>(null);

  const handleAddProperty = () => {
    const newProp: NodeProperty = {
      displayName: `Campo ${properties.length + 1}`,
      name: `field_${properties.length + 1}`,
      type: "string",
      required: false,
      placeholder: "",
      description: "",
      group: "parameter",
    };
    const updated = [...properties, newProp];
    onChange(updated);
    setEditingIdx(updated.length - 1);
  };

  const handleRemoveProperty = (idx: number) => {
    const updated = properties.filter((_, i) => i !== idx);
    onChange(updated);
    if (editingIdx === idx) setEditingIdx(null);
    else if (editingIdx !== null && editingIdx > idx) setEditingIdx(editingIdx - 1);
  };

  const handleUpdateProperty = (idx: number, patch: Partial<NodeProperty>) => {
    const updated = properties.map((p, i) => (i === idx ? { ...p, ...patch } : p));
    onChange(updated);
  };

  const handleAddOption = (propIdx: number) => {
    const currentOptions = properties[propIdx].options || [];
    const newOption: OptionValue = {
      name: `Opção ${currentOptions.length + 1}`,
      value: `option_${currentOptions.length + 1}`,
    };
    handleUpdateProperty(propIdx, { options: [...currentOptions, newOption] });
  };

  const handleUpdateOption = (propIdx: number, optIdx: number, patch: Partial<OptionValue>) => {
    const currentOptions = [...(properties[propIdx].options || [])];
    currentOptions[optIdx] = { ...currentOptions[optIdx], ...patch };
    handleUpdateProperty(propIdx, { options: currentOptions });
  };

  const handleRemoveOption = (propIdx: number, optIdx: number) => {
    const currentOptions = (properties[propIdx].options || []).filter((_, i) => i !== optIdx);
    handleUpdateProperty(propIdx, { options: currentOptions });
  };

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h3 className="text-sm font-semibold text-foreground">Campos & Parâmetros do Nó</h3>
          <p className="text-xs text-muted-foreground">Configure os campos visuais que serão exibidos no formulário do nó.</p>
        </div>
        <Button onClick={handleAddProperty} size="sm" className="gap-1.5 text-xs">
          <PlusIcon className="size-3.5" />
          Adicionar Campo
        </Button>
      </div>

      {properties.length === 0 ? (
        <div className="p-8 border rounded-lg text-center space-y-2 bg-muted/10">
          <p className="text-sm text-muted-foreground">Nenhum campo configurado ainda.</p>
          <Button onClick={handleAddProperty} variant="outline" size="sm" className="gap-1 text-xs">
            <PlusIcon className="size-3.5" />
            Adicionar o primeiro campo
          </Button>
        </div>
      ) : (
        <div className="space-y-3">
          {properties.map((prop, idx) => {
            const isEditing = editingIdx === idx;
            return (
              <Card key={idx} className={`border transition-all ${isEditing ? "border-primary ring-1 ring-primary/20" : "hover:border-border/80"}`}>
                <CardContent className="p-3 space-y-3">
                  <div className="flex items-center justify-between gap-2">
                    <div className="flex items-center gap-2 min-w-0 flex-1">
                      <GripVerticalIcon className="size-4 text-muted-foreground shrink-0 cursor-grab" />
                      <span className="font-semibold text-sm truncate">{prop.displayName || "Campo sem nome"}</span>
                      <code className="text-[11px] bg-muted px-1.5 py-0.5 rounded text-muted-foreground font-mono truncate">
                        {prop.name}
                      </code>
                      <span className="text-[10px] uppercase font-mono px-2 py-0.5 rounded bg-primary/10 text-primary shrink-0">
                        {prop.type}
                      </span>
                    </div>

                    <div className="flex items-center gap-1 shrink-0">
                      <Button
                        variant={isEditing ? "secondary" : "ghost"}
                        size="icon"
                        className="size-8"
                        onClick={() => setEditingIdx(isEditing ? null : idx)}
                      >
                        <Settings2Icon className="size-4" />
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon"
                        className="size-8 text-destructive hover:text-destructive hover:bg-destructive/10"
                        onClick={() => handleRemoveProperty(idx)}
                      >
                        <Trash2Icon className="size-4" />
                      </Button>
                    </div>
                  </div>

                  {/* Expanded Property Detail Editor */}
                  {isEditing && (
                    <div className="pt-3 border-t space-y-3 animate-in fade-in duration-200">
                      <div className="grid grid-cols-2 gap-3">
                        <div className="space-y-1">
                          <Label className="text-xs">Rótulo Visual (displayName)</Label>
                          <Input
                            className="h-8 text-xs font-sans"
                            value={prop.displayName}
                            onChange={(e) => handleUpdateProperty(idx, { displayName: e.target.value })}
                            placeholder="Ex: Token de Acesso"
                          />
                        </div>
                        <div className="space-y-1">
                          <Label className="text-xs">Chave do Parâmetro (name)</Label>
                          <Input
                            className="h-8 text-xs font-mono"
                            value={prop.name}
                            onChange={(e) => handleUpdateProperty(idx, { name: e.target.value })}
                            placeholder="Ex: accessToken"
                          />
                        </div>
                      </div>

                      <div className="grid grid-cols-2 gap-3">
                        <div className="space-y-1">
                          <Label className="text-xs">Tipo de Dados</Label>
                          <Select
                            value={prop.type}
                            onValueChange={(val: any) => handleUpdateProperty(idx, { type: val })}
                          >
                            <SelectTrigger className="h-8 text-xs">
                              <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                              <SelectItem value="string">Texto (string)</SelectItem>
                              <SelectItem value="number">Número (number)</SelectItem>
                              <SelectItem value="boolean">Boleano (boolean)</SelectItem>
                              <SelectItem value="options">Lista de Opções (options)</SelectItem>
                              <SelectItem value="json">Objeto JSON (json)</SelectItem>
                              <SelectItem value="keyValuePairs">Chave/Valor (keyValuePairs)</SelectItem>
                              <SelectItem value="collection">Coleção (collection)</SelectItem>
                            </SelectContent>
                          </Select>
                        </div>

                        <div className="space-y-1">
                          <Label className="text-xs">Aba / Grupo</Label>
                          <Select
                            value={prop.group || "parameter"}
                            onValueChange={(val: any) => handleUpdateProperty(idx, { group: val })}
                          >
                            <SelectTrigger className="h-8 text-xs">
                              <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                              <SelectItem value="parameter">Parâmetro Principal</SelectItem>
                              <SelectItem value="setting">Definições / Config</SelectItem>
                            </SelectContent>
                          </Select>
                        </div>
                      </div>

                      <div className="space-y-1">
                        <Label className="text-xs">Texto de Ajuda (description)</Label>
                        <Input
                          className="h-8 text-xs font-sans"
                          value={prop.description || ""}
                          onChange={(e) => handleUpdateProperty(idx, { description: e.target.value })}
                          placeholder="Ex: Introduza o token fornecido pela API"
                        />
                      </div>

                      <div className="flex items-center gap-6 pt-1">
                        <div className="flex items-center gap-2">
                          <Switch
                            id={`req-${idx}`}
                            checked={!!prop.required}
                            onCheckedChange={(checked) => handleUpdateProperty(idx, { required: checked })}
                          />
                          <Label htmlFor={`req-${idx}`} className="text-xs cursor-pointer">Campo Obrigatório</Label>
                        </div>
                      </div>

                      {/* Options Editor for type="options" */}
                      {prop.type === "options" && (
                        <div className="pt-2 border-t space-y-2">
                          <div className="flex items-center justify-between">
                            <Label className="text-xs font-semibold">Opções do Dropdown</Label>
                            <Button
                              type="button"
                              variant="outline"
                              size="sm"
                              className="h-7 text-[11px] gap-1"
                              onClick={() => handleAddOption(idx)}
                            >
                              <PlusIcon className="size-3" />
                              Nova Opção
                            </Button>
                          </div>

                          <div className="space-y-1.5">
                            {(prop.options || []).map((opt, optIdx) => (
                              <div key={optIdx} className="flex items-center gap-2">
                                <Input
                                  className="h-7 text-xs font-sans flex-1"
                                  placeholder="Nome visual"
                                  value={opt.name}
                                  onChange={(e) => handleUpdateOption(idx, optIdx, { name: e.target.value })}
                                />
                                <Input
                                  className="h-7 text-xs font-mono flex-1"
                                  placeholder="Valor"
                                  value={String(opt.value)}
                                  onChange={(e) => handleUpdateOption(idx, optIdx, { value: e.target.value })}
                                />
                                <Button
                                  type="button"
                                  variant="ghost"
                                  size="icon"
                                  className="size-7 text-destructive"
                                  onClick={() => handleRemoveOption(idx, optIdx)}
                                >
                                  <Trash2Icon className="size-3.5" />
                                </Button>
                              </div>
                            ))}
                          </div>
                        </div>
                      )}
                    </div>
                  )}
                </CardContent>
              </Card>
            );
          })}
        </div>
      )}
    </div>
  );
}
```

---

## `frontend/src/features/custom-nodes/hooks/use-custom-nodes.ts`

```typescript
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  getCustomNodes,
  getCustomNode,
  createCustomNode,
  updateCustomNode,
  deleteCustomNode,
  getCustomNodeVersions,
  publishCustomNodeVersion,
  restoreCustomNodeVersion,
  setPublishedCustomNodeVersion,
  getPublishedVersionDescriptors,
} from "../actions/custom-node.actions";
import { CustomNode, CustomNodeVersion, PublishedVersionDescriptor } from "../types/custom-node.types";

export const useCustomNodes = () => {
  return useQuery({
    queryKey: ["custom-nodes"],
    queryFn: () => getCustomNodes(),
  });
};

export const useCustomNode = (id: string) => {
  return useQuery({
    queryKey: ["custom-nodes", id],
    queryFn: () => getCustomNode(id),
    enabled: !!id,
  });
};

export const useCustomNodeVersions = (id: string) => {
  return useQuery<CustomNodeVersion[]>({
    queryKey: ["custom-nodes", id, "versions"],
    queryFn: () => getCustomNodeVersions(id),
    enabled: !!id,
  });
};

export const useCustomNodePublishedVersions = (type: string, enabled: boolean = true) => {
  return useQuery<PublishedVersionDescriptor[]>({
    queryKey: ["custom-nodes", "by-type", type, "published-versions"],
    queryFn: () => getPublishedVersionDescriptors(type),
    enabled: !!type && enabled,
  });
};

export const useCreateCustomNode = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: Partial<CustomNode>) => createCustomNode(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["custom-nodes"] });
      queryClient.invalidateQueries({ queryKey: ["node-types"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-grouped"] });
    },
  });
};

export const useUpdateCustomNode = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: Partial<CustomNode> }) => updateCustomNode(id, data),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ["custom-nodes"] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", variables.id] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", variables.id, "versions"] });
      queryClient.invalidateQueries({ queryKey: ["node-types"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-grouped"] });
    },
  });
};

export const usePublishCustomNodeVersion = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => publishCustomNodeVersion(id),
    onSuccess: (_, id) => {
      queryClient.invalidateQueries({ queryKey: ["custom-nodes"] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", id] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", id, "versions"] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", "by-type"] });
      queryClient.invalidateQueries({ queryKey: ["node-types"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-grouped"] });
    },
  });
};

export const useRestoreCustomNodeVersion = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, version }: { id: string; version: number }) => restoreCustomNodeVersion(id, version),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ["custom-nodes"] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", variables.id] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", variables.id, "versions"] });
      queryClient.invalidateQueries({ queryKey: ["node-types"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-grouped"] });
    },
  });
};

export const useSetPublishedCustomNodeVersion = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, version }: { id: string; version: number }) => setPublishedCustomNodeVersion(id, version),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ["custom-nodes"] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", variables.id] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", variables.id, "versions"] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", "by-type"] });
      queryClient.invalidateQueries({ queryKey: ["node-types"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-grouped"] });
    },
  });
};

export const useDeleteCustomNode = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => deleteCustomNode(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["custom-nodes"] });
      queryClient.invalidateQueries({ queryKey: ["node-types"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-grouped"] });
    },
  });
};
```

---

## `frontend/src/features/custom-nodes/types/custom-node.types.ts`

```typescript
import { NodeDescriptor } from "@/features/editor/types/node-descriptor.types";

export type CustomNodeType = "HTTP" | "EXPR";

export interface CustomNode {
  id: string;
  user_id: number;
  name: string;
  type: CustomNodeType;
  descriptor: NodeDescriptor;
  execution_config: Record<string, any>;
  active_version?: number;
  draft_version?: number;
  integration_id?: string;
  group_id?: string;
  created_at: string;
  updated_at: string;
}

export type CustomNodeVersionStatus = "DRAFT" | "PUBLISHED";

export interface CustomNodeVersion {
  id: string;
  custom_node_id: string;
  version: number;
  status: CustomNodeVersionStatus;
  name: string;
  description?: string;
  descriptor: NodeDescriptor;
  execution_config: Record<string, any>;
  author_id?: number;
  created_at: string;
}

export interface PublishedVersionDescriptor {
  version: number;
  is_active: boolean;
  descriptor: NodeDescriptor;
}
```

---

## `frontend/src/features/custom-nodes/utils/descriptor-schema.ts`

```typescript
export const NODE_DESCRIPTOR_SCHEMA = {
  $schema: "http://json-schema.org/draft-07/schema#",
  title: "NodeDescriptor",
  type: "object",
  required: ["type", "displayName", "category", "properties"],
  properties: {
    type: {
      type: "string",
      description: "Unique string identifier for the node type (e.g. CUSTOM_GITHUB_GET_REPO)",
    },
    displayName: {
      type: "string",
      description: "User-facing title shown in the node selector and canvas card",
    },
    description: {
      type: "string",
      description: "Brief summary of what this node accomplishes",
    },
    icon: {
      type: "string",
      description: "Lucide icon name (e.g. globe, bot, zap, box, code) or image path starting with /",
    },
    category: {
      type: "string",
      enum: ["action", "trigger", "transform", "flow"],
      description: "Primary category type",
    },
    rootCategoryId: {
      type: "string",
      enum: ["action", "triggers", "core", "data_transformation", "human_review"],
      description: "Root sidebar category ID",
    },
    integrationId: {
      type: "string",
      description: "Integration ID (e.g. google_gemini, http_request, data_transform_items)",
    },
    groupId: {
      type: "string",
      description: "Action group ID (e.g. items_actions, gemini_text_actions)",
    },
    version: {
      type: "number",
      default: 1,
      description: "Version number of the node definition",
    },
    inputs: {
      type: "array",
      items: {
        type: "object",
        required: ["name", "type"],
        properties: {
          name: { type: "string" },
          type: { type: "string", default: "main" },
        },
      },
      default: [{ name: "main", type: "main" }],
    },
    outputs: {
      type: "array",
      items: {
        type: "object",
        required: ["name", "type"],
        properties: {
          name: { type: "string" },
          type: { type: "string", default: "main" },
        },
      },
      default: [{ name: "main", type: "main" }],
    },
    credentials: {
      type: "array",
      items: {
        type: "object",
        required: ["name"],
        properties: {
          name: { type: "string" },
          required: { type: "boolean", default: true },
        },
      },
    },
    properties: {
      type: "array",
      items: {
        type: "object",
        required: ["displayName", "name", "type"],
        properties: {
          displayName: { type: "string", description: "Label rendered above the form field" },
          name: { type: "string", description: "Property key used in payload & execution context" },
          type: {
            type: "string",
            enum: ["string", "number", "boolean", "options", "json", "keyValuePairs", "collection"],
            description: "Data type of the field",
          },
          default: { description: "Default value for the field" },
          required: { type: "boolean", default: false },
          description: { type: "string", description: "Help text rendered below the field" },
          placeholder: { type: "string", description: "Placeholder text for inputs" },
          group: { type: "string", enum: ["parameter", "setting"], default: "parameter" },
          options: {
            type: "array",
            items: {
              type: "object",
              required: ["name", "value"],
              properties: {
                name: { type: "string" },
                value: { description: "Option value" },
                description: { type: "string" },
              },
            },
          },
        },
      },
    },
  },
};
```

---

## `frontend/src/features/custom-nodes/views/custom-nodes-view.tsx`

```tsx
import { useCustomNodes } from "@/features/custom-nodes/hooks/use-custom-nodes";
import { Link } from "@tanstack/react-router";
import { Button } from "@/components/ui/button";
import { Plus, Code2 } from "lucide-react";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { useDocumentTitle } from "@/hooks/use-document-title";

export function CustomNodesView() {
  useDocumentTitle("Nós Personalizados");
  const { data: customNodes = [], isLoading } = useCustomNodes();

  return (
    <div className="p-4 md:p-8 max-w-6xl mx-auto w-full overflow-y-auto flex-1 space-y-6">
      <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight flex items-center gap-2">
            <Code2 className="w-6 h-6 text-primary" />
            Nós Personalizados
          </h1>
          <p className="text-sm text-muted-foreground">
            Crie e gerencie nós com código JavaScript/TypeScript para estender os seus workflows.
          </p>
        </div>

        <Link to="/custom-nodes/new">
          <Button className="gap-2">
            <Plus className="w-4 h-4" />
            Novo Nó Personalizado
          </Button>
        </Link>
      </div>

      {isLoading ? (
        <div className="h-64 flex items-center justify-center border rounded-xl animate-pulse bg-muted/20">
          A carregar nós personalizados...
        </div>
      ) : customNodes.length === 0 ? (
        <div className="border rounded-xl p-12 text-center flex flex-col items-center justify-center space-y-4">
          <Code2 className="w-12 h-12 text-muted-foreground" />
          <h3 className="font-semibold text-lg">Nenhum nó personalizado encontrado</h3>
          <p className="text-sm text-muted-foreground max-w-sm">
            Crie o seu primeiro nó personalizado para reutilizar lógica em múltiplos workflows.
          </p>
          <Link to="/custom-nodes/new">
            <Button className="gap-2">
              <Plus className="w-4 h-4" />
              Criar Nó
            </Button>
          </Link>
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {customNodes.map((node) => (
            <Card key={node.id} className="border shadow-xs hover:border-primary transition-colors">
              <CardHeader>
                <CardTitle className="text-lg">{node.name}</CardTitle>
                <CardDescription className="line-clamp-2">
                  {node.descriptor?.description || "Sem descrição"}
                </CardDescription>
              </CardHeader>
              <CardContent className="flex justify-between items-center">
                <span className="text-xs font-mono text-muted-foreground bg-muted px-2 py-1 rounded">
                  {node.type}
                </span>
                <Link to="/custom-nodes/$id" params={{ id: node.id }}>
                  <Button variant="outline" size="sm">
                    Editar
                  </Button>
                </Link>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
```

---

## `frontend/src/features/custom-nodes/views/edit-custom-node-view.tsx`

```tsx
import { useCustomNode } from "@/features/custom-nodes/hooks/use-custom-nodes";
import { CustomNodeEditor } from "@/features/custom-nodes/components/custom-node-editor";
import { useDocumentTitle } from "@/hooks/use-document-title";

export function EditCustomNodeView({ id }: { id: string }) {
  const { data, isLoading } = useCustomNode(id);
  useDocumentTitle(data?.name ? `Editar ${data.name}` : "Editar Nó Personalizado");

  if (isLoading) {
    return (
      <div className="flex h-full items-center justify-center">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
      </div>
    );
  }

  if (!data) {
    return (
      <div className="flex h-full items-center justify-center text-muted-foreground">
        Custom Node não encontrado.
      </div>
    );
  }

  return <CustomNodeEditor initialData={data} isNew={false} />;
}
```

---

## `frontend/src/features/custom-nodes/views/new-custom-node-view.tsx`

```tsx
import { CustomNodeEditor } from "@/features/custom-nodes/components/custom-node-editor";
import { useDocumentTitle } from "@/hooks/use-document-title";

export function NewCustomNodeView() {
  useDocumentTitle("Novo Nó Personalizado");
  return <CustomNodeEditor isNew={true} />;
}
```

---

## `frontend/src/features/dashboard/views/dashboard-view.tsx`

```tsx
import { fetchApi } from "@/lib/api";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import { Link } from "@tanstack/react-router";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Users, Workflow, PlayCircle, Cpu, CheckCircle2, XCircle, KeyRound, Plus, CalendarClock } from "lucide-react";
import { useQuery } from "@tanstack/react-query";
import { useDocumentTitle } from "@/hooks/use-document-title";

export function DashboardView() {
  useDocumentTitle("Visão Geral");
  const { data: metrics } = useQuery({
    queryKey: ["metrics"],
    queryFn: () => fetchApi("/metrics"),
    retry: 1,
  });

  const isAdmin = metrics?.role === "admin";

  return (
    <div className="p-4 md:p-8 max-w-6xl mx-auto w-full overflow-y-auto flex-1 space-y-6">
      <Breadcrumb className="mb-2">
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink render={<Link to="/dashboard" />}>Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbPage>Visão Geral</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Painel de Controlo</h1>
          <p className="text-sm text-muted-foreground">
            {isAdmin 
              ? "Visão geral e métricas do sistema em tempo real (Administrador)."
              : "Visão geral dos seus workflows, execuções e credenciais salvas."}
          </p>
        </div>

        {!isAdmin && (
          <div className="flex gap-2">
            <Link to="/workflows">
              <Button className="gap-2">
                <Plus className="w-4 h-4" />
                Novo Workflow
              </Button>
            </Link>
            <Link to="/credentials">
              <Button variant="outline" className="gap-2">
                <KeyRound className="w-4 h-4" />
                Credenciais
              </Button>
            </Link>
          </div>
        )}
      </div>

      {/* Cards Grid */}
      {isAdmin ? (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          <Card className="border shadow-xs">
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">Utilizadores</CardTitle>
              <Users className="w-4 h-4 text-primary" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">{metrics?.total_users ?? 0}</div>
              <p className="text-xs text-muted-foreground mt-1">Registados na plataforma</p>
            </CardContent>
          </Card>

          <Card className="border shadow-xs">
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">Workflows Totais</CardTitle>
              <Workflow className="w-4 h-4 text-primary" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">{metrics?.total_workflows ?? 0}</div>
              <p className="text-xs text-muted-foreground mt-1">Criados pelos utilizadores</p>
            </CardContent>
          </Card>

          <Card className="border shadow-xs">
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">Execuções Realizadas</CardTitle>
              <PlayCircle className="w-4 h-4 text-primary" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">{metrics?.total_executions ?? 0}</div>
              <p className="text-xs text-muted-foreground mt-1">Total acumulado no sistema</p>
            </CardContent>
          </Card>

          <Card className="border shadow-xs">
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">Worker Pool Status</CardTitle>
              <Cpu className="w-4 h-4 text-primary" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">{metrics?.workers ?? 0} Workers</div>
              <p className="text-xs text-muted-foreground mt-1">
                Fila: {metrics?.queue_used ?? 0}/{metrics?.queue_size ?? 0} ({metrics?.load_percentage?.toFixed(1) ?? 0}%)
              </p>
            </CardContent>
          </Card>
        </div>
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          <Card className="border shadow-xs">
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">Meus Workflows</CardTitle>
              <Workflow className="w-4 h-4 text-primary" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">{metrics?.user_workflows ?? 0}</div>
              <p className="text-xs text-muted-foreground mt-1">Pipelines de automação</p>
            </CardContent>
          </Card>

          <Card className="border shadow-xs">
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">Minhas Execuções</CardTitle>
              <PlayCircle className="w-4 h-4 text-primary" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">{metrics?.user_executions ?? 0}</div>
              <p className="text-xs text-muted-foreground mt-1">Disparadas ou agendadas</p>
            </CardContent>
          </Card>

          <Card className="border shadow-xs">
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">Sucesso</CardTitle>
              <CheckCircle2 className="w-4 h-4 text-emerald-500" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold text-emerald-500">{metrics?.success_executions ?? 0}</div>
              <p className="text-xs text-muted-foreground mt-1">Concluídas com êxito</p>
            </CardContent>
          </Card>

          <Card className="border shadow-xs">
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">Falhas</CardTitle>
              <XCircle className="w-4 h-4 text-destructive" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold text-destructive">{metrics?.failed_executions ?? 0}</div>
              <p className="text-xs text-muted-foreground mt-1">Execuções com erro</p>
            </CardContent>
          </Card>
        </div>
      )}

      {/* Seção de Atalhos Rápidos */}
      <div className="border rounded-xl p-6 bg-card shadow-xs space-y-4">
        <h3 className="font-bold text-lg">Acesso Rápido a Funcionalidades</h3>
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          <Link to="/workflows" className="p-4 border rounded-lg hover:border-primary transition-colors flex flex-col justify-between space-y-2">
            <Workflow className="w-6 h-6 text-primary" />
            <div>
              <span className="font-semibold block text-sm">Editor de Workflows</span>
              <span className="text-xs text-muted-foreground">Crie e configure automações visuais</span>
            </div>
          </Link>

          <Link to="/credentials" className="p-4 border rounded-lg hover:border-primary transition-colors flex flex-col justify-between space-y-2">
            <KeyRound className="w-6 h-6 text-primary" />
            <div>
              <span className="font-semibold block text-sm">Cofre de Credenciais</span>
              <span className="text-xs text-muted-foreground">Armazene chaves encriptadas com AES-256</span>
            </div>
          </Link>

          <Link to="/executions" className="p-4 border rounded-lg hover:border-primary transition-colors flex flex-col justify-between space-y-2">
            <PlayCircle className="w-6 h-6 text-primary" />
            <div>
              <span className="font-semibold block text-sm">Histórico de Execuções</span>
              <span className="text-xs text-muted-foreground">Acompanhe logs detalhados e estados</span>
            </div>
          </Link>

          <Link to="/schedules" className="p-4 border rounded-lg hover:border-primary transition-colors flex flex-col justify-between space-y-2">
            <CalendarClock className="w-6 h-6 text-primary" />
            <div>
              <span className="font-semibold block text-sm">Meus Agendamentos</span>
              <span className="text-xs text-muted-foreground">Gira workflows que rodam via Cron</span>
            </div>
          </Link>
        </div>
      </div>
    </div>
  );
}
```

---

## `frontend/src/features/editor/components/add-new-node.tsx`

```tsx
"use client";

import { PlusIcon } from "lucide-react";
import { memo, useState } from "react";
import { Button } from "@/components/ui/button";
import { NodeSelector } from "./node-selector";

export const AddNodeButton = memo(() => {
  const [open, setOpen] = useState(false);
  return (
    <NodeSelector open={open} onOpenChange={setOpen}>
      <Button
        size="icon"
        variant="outline"
        className="bg-background cursor-pointer"
      >
        <PlusIcon />
      </Button>
    </NodeSelector>
  );
});

AddNodeButton.displayName = "AddNodeButton";
```

---

## `frontend/src/features/editor/components/code-node-editor.tsx`

```tsx
import { useEffect, useRef, useMemo, useState } from "react";
import Editor, { useMonaco } from "@monaco-editor/react";
import { useReactFlow, type Node, type Edge } from "@xyflow/react";
import { Maximize2, Minimize2, Play, Code, ArrowRight, PinIcon, ChevronDownIcon, PlaySquareIcon, StepForwardIcon, Loader2, CheckCircle2 } from "lucide-react";
import { Button, buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { useAppTheme } from "@/lib/theme-store";
import { setupAutoyetuMonaco, COMMON_MONACO_OPTIONS } from "@/lib/monaco-theme";
import { JsonView, SchemaView, TableView } from "@/features/executions/components/data-view-panels";
import { useAtomValue } from "jotai";
import { nodeIODataAtom } from "../store/atoms";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";

interface CodeNodeEditorProps {
  value: string;
  onChange: (value: string) => void;
  height?: string;
  className?: string;
  isFullscreen?: boolean;
  onToggleFullscreen?: () => void;
  inputData?: any;
  outputData?: any;
  nodeName?: string;
  nodeId?: string;
  onExecuteStep?: (mode: "single" | "upto") => void;
  onPinData?: () => void;
  isExecuting?: boolean;
  isSuccess?: boolean;
}

const STATIC_TYPES = `
/** The data of the current item when run in "Each Item" mode. */
declare const $input: {
    /** Returns all items received as input */
    all(): any[];
    /** Returns the first item received as input */
    first(): any;
    /** Returns the last item received as input */
    last(): any;
    /** The current item being processed (only valid in Each Item mode) */
    item: any;
    /** Total number of items received */
    length: number;
};

/** Makes an HTTP request via the backend sandbox proxy */
declare const $http: {
    /** Perform an HTTP request */
    request(config: {
        method?: string;
        url: string;
        headers?: Record<string, string>;
        body?: any;
        timeout?: number;
    }): any;
};

/** Returns the current ISO timestamp */
declare function $now(): string;

/** Returns a generated UUID v4 */
declare function $uuid(): string;

/** Workflow metadata */
declare const $workflow: {
    id: string;
};

/** Execution metadata */
declare const $execution: {
    id: string;
};
`;

function sanitizeVarName(name: string): string {
  if (!name) return "";
  if (/^[a-zA-Z_$][a-zA-Z0-9_$]*$/.test(name)) {
    return name;
  }
  const sanitized = name.replace(/[^a-zA-Z0-9_$]/g, "_").replace(/^[^a-zA-Z_$]/, "_$&");
  return /^[a-zA-Z_$][a-zA-Z0-9_$]*$/.test(sanitized) ? sanitized : "";
}

function jsonToTsType(val: any, depth = 0): string {
  if (depth > 3) return "any";
  if (val === null || val === undefined) return "any";
  if (typeof val === "boolean") return "boolean";
  if (typeof val === "number") return "number";
  if (typeof val === "string") return "string";
  if (Array.isArray(val)) {
    if (val.length === 0) return "any[]";
    const elemType = jsonToTsType(val[0], depth + 1);
    return `${elemType}[]`;
  }
  if (typeof val === "object") {
    const keys = Object.keys(val).slice(0, 20);
    if (keys.length === 0) return "Record<string, any>";
    const fields = keys.map((k) => {
      const safeKey = /^[a-zA-Z_$][a-zA-Z0-9_$]*$/.test(k) ? k : JSON.stringify(k);
      return `${safeKey}?: ${jsonToTsType(val[k], depth + 1)}`;
    });
    return `{ ${fields.join("; ")} }`;
  }
  return "any";
}

function generateNodeTypes(nodes: Node[], nodeIOData: Record<string, { input: any; output: any }>): string {
  let declarations = "";
  const validVarNames: string[] = [];

  for (const node of nodes) {
    const rawVarName = node.data?.variableName as string;
    const varName = sanitizeVarName(rawVarName);
    if (!varName) continue;

    validVarNames.push(varName);

    const io = nodeIOData[node.id];
    const output = io?.output;

    if (output) {
      const tsType = jsonToTsType(output);
      declarations += `\n/** Output of node ${node.data.label || node.data.name || node.type} (${node.id}) */\ndeclare const ${varName}: ${tsType};\n`;
    } else if (node.type === "HTTP_REQUEST") {
      declarations += `\n/** Output of node ${node.data.label || node.data.name || node.type} */\ndeclare const ${varName}: {\n    httpResponse?: {\n        statusCode: number;\n        statusText: string;\n        headers: Record<string, string>;\n        data: any;\n    };\n    error?: boolean;\n};\n`;
    } else {
      declarations += `\n/** Output of node ${node.data.label || node.data.name || node.type} */\ndeclare const ${varName}: any;\n`;
    }
  }

  declarations += `\n/** Access outputs of any node by its variable name or ID */\ndeclare const $node: {\n  [key: string]: any;\n${validVarNames.map((vn) => `  ${vn}?: typeof ${vn};`).join("\n")}\n};\n`;
  declarations += `\ndeclare const $context: Record<string, any>;\n`;

  return declarations;
}

export function CodeNodeEditor({
  value,
  onChange,
  height = "300px",
  className,
  isFullscreen,
  onToggleFullscreen,
  inputData,
  outputData,
  nodeName,
  nodeId,
  onExecuteStep,
  onPinData,
  isExecuting,
  isSuccess,
}: CodeNodeEditorProps) {
  const monaco = useMonaco();
  const editorRef = useRef<any>(null);
  const { monacoThemeName } = useAppTheme();
  const { getNodes } = useReactFlow();
  const libUri = "ts:filename/sandbox-context.d.ts";
  const disposableRef = useRef<any>(null);

  const [leftTab, setLeftTab] = useState<"schema" | "table" | "json">("json");
  const [rightTab, setRightTab] = useState<"schema" | "table" | "json">("json");

  // Re-generate types ONLY when node names or graph structure actually change,
  // preventing addExtraLib from firing on every keystroke which resets the cursor position.
  const nodeIOData = useAtomValue(nodeIODataAtom);
  const nodes = getNodes();
  const nodeSignature = useMemo(() => {
    const nodesSig = nodes.map((n) => `${n.id}:${n.type}:${n.data?.variableName || ""}`).join("|");
    const ioKeys = Object.keys(nodeIOData).join("|");
    return `${nodesSig}#${ioKeys}`;
  }, [nodes, nodeIOData]);

  const dynamicTypes = useMemo(() => {
    return generateNodeTypes(nodes, nodeIOData);
  }, [nodeSignature]);

  // Handle external value changes safely (e.g. node switching or reset),
  // avoiding calling setValue when the change originated from local typing.
  useEffect(() => {
    if (editorRef.current) {
      const currentValue = editorRef.current.getValue();
      if (value !== currentValue) {
        editorRef.current.setValue(value);
      }
    }
  }, [value]);

  useEffect(() => {
    if (monaco) {
      setupAutoyetuMonaco(monaco);

      const ts = (monaco.languages as any).typescript;
      if (ts) {
        // Configurar o compilador TypeScript/JavaScript do Monaco
        ts.javascriptDefaults.setDiagnosticsOptions({
          noSemanticValidation: false,
          noSyntaxValidation: false,
        });

        ts.javascriptDefaults.setCompilerOptions({
          target: ts.ScriptTarget?.ES2020 || 7,
          allowNonTsExtensions: true,
          allowJs: true,
        });

        // Limpar typings antigos antes de injetar os novos
        if (disposableRef.current) {
          disposableRef.current.dispose();
        }

        const fullDeclarations = STATIC_TYPES + "\n" + dynamicTypes;
        
        disposableRef.current = ts.javascriptDefaults.addExtraLib(
          fullDeclarations,
          libUri
        );
      }
    }

    return () => {
      if (disposableRef.current) {
        disposableRef.current.dispose();
      }
    };
  }, [monaco, dynamicTypes]);

  const handleEditorMount = (editor: any) => {
    editorRef.current = editor;
  };

  // Fullscreen IDE Mode Layout
  if (isFullscreen) {
    return (
      <div className="fixed inset-0 z-50 bg-background flex flex-col overflow-hidden text-foreground">
        {/* Top Header / IDE Toolbar */}
        <header className="h-14 border-b border-border bg-card px-4 flex items-center justify-between shrink-0">
          <div className="flex items-center gap-3">
            <div className="w-8 h-8 rounded bg-primary/20 flex items-center justify-center text-primary">
              <Code className="w-4 h-4" />
            </div>
            <div>
              <div className="flex items-center gap-2">
                <span className="font-semibold text-sm">{nodeName || "Code in JavaScript"}</span>
                <span className="text-[10px] bg-primary/15 text-primary px-2 py-0.5 rounded font-mono font-semibold">
                  IDE Mode
                </span>
              </div>
              {nodeId && <span className="text-[11px] text-muted-foreground font-mono">Node ID: {nodeId}</span>}
            </div>
          </div>

          {/* Center: Play Button / Execute Step */}
          <div className="flex items-center gap-2">
            <Button
              variant="outline"
              size="sm"
              onClick={onPinData}
              className="flex items-center gap-2 border-emerald-600/30 text-emerald-600 hover:bg-emerald-600/10 hover:text-emerald-700 bg-emerald-600/5"
              type="button"
              title="Pin Data for this node"
            >
              <PinIcon className="w-4 h-4" />
              Pin Data
            </Button>
            <div className="flex items-center">
              <Button
                type="button"
                onClick={() => !isExecuting && onExecuteStep?.("single")}
                disabled={isExecuting}
                className={cn(
                  "font-bold gap-2 text-xs px-4 h-9 shadow-sm rounded-r-none transition-colors",
                  isSuccess && !isExecuting ? "bg-emerald-600 hover:bg-emerald-700 text-white" : "bg-emerald-600 hover:bg-emerald-700 text-white"
                )}
              >
                {isExecuting ? (
                  <Loader2 className="w-4 h-4 animate-spin text-white" />
                ) : isSuccess ? (
                  <CheckCircle2 className="w-4 h-4 text-white" />
                ) : (
                  <Play className="w-4 h-4 fill-white" />
                )}
                Execute Step
              </Button>
              <DropdownMenu>
                <DropdownMenuTrigger
                  disabled={isExecuting}
                  className={cn(
                    buttonVariants({ size: "sm" }),
                    "bg-emerald-600 hover:bg-emerald-700 text-white px-2 h-9 rounded-l-none border-l border-emerald-500"
                  )}
                >
                  <ChevronDownIcon className="w-4 h-4" />
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem onClick={() => onExecuteStep?.("single")}>
                    <PlaySquareIcon className="w-4 h-4 mr-2" />
                    Execute this node
                  </DropdownMenuItem>
                  <DropdownMenuItem onClick={() => onExecuteStep?.("upto")}>
                    <StepForwardIcon className="w-4 h-4 mr-2" />
                    Execute up to here
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </div>

          {/* Right: Exit IDE View */}
          <div className="flex items-center gap-2">
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={onToggleFullscreen}
              className="gap-1 text-xs"
            >
              <Minimize2 className="w-3.5 h-3.5" />
              Sair do Modo IDE
            </Button>
          </div>
        </header>

        {/* 3-Column IDE Layout */}
        <div className="flex-1 flex overflow-hidden min-h-0">
          {/* Left Column: Input (24%) */}
          <aside className="w-[24%] shrink-0 border-r border-border flex flex-col bg-muted/10">
            <div className="p-3 border-b border-border flex items-center justify-between bg-muted/20">
              <span className="text-[11px] font-bold text-muted-foreground uppercase tracking-widest flex items-center gap-1.5">
                Input <ArrowRight className="w-3 h-3 text-muted-foreground" />
              </span>
              <div className="flex gap-1">
                {["schema", "table", "json"].map((tab) => (
                  <button
                    key={tab}
                    type="button"
                    onClick={() => setLeftTab(tab as any)}
                    className={`text-[10px] uppercase font-bold px-2 py-0.5 rounded transition-all ${
                      leftTab === tab ? "bg-primary/20 text-primary" : "text-muted-foreground hover:text-foreground"
                    }`}
                  >
                    {tab}
                  </button>
                ))}
              </div>
            </div>
            <div className="flex-1 relative overflow-hidden bg-background">
              {leftTab === "json" && <JsonView data={inputData} emptyMessage="No input data" />}
              {leftTab === "schema" && (
                <div className="p-3 overflow-y-auto h-full">
                  <SchemaView data={inputData} emptyMessage="No input data" />
                </div>
              )}
              {leftTab === "table" && (
                <div className="p-3 overflow-y-auto h-full">
                  <TableView data={inputData} emptyMessage="No input data" />
                </div>
              )}
            </div>
          </aside>

          {/* Center Column: Monaco Editor (Main Workspace) */}
          <main className="flex-1 flex flex-col min-w-0 bg-background relative">
            <div className="flex-1 w-full h-full min-h-0">
              <Editor
                height="100%"
                width="100%"
                defaultLanguage="javascript"
                theme={monacoThemeName}
                defaultValue={value}
                onChange={(v) => onChange(v || "")}
                onMount={handleEditorMount}
                options={{
                  ...COMMON_MONACO_OPTIONS,
                  minimap: { enabled: false },
                  fontSize: 13.5,
                  lineNumbers: "on",
                  scrollBeyondLastLine: false,
                  wordWrap: "on",
                  automaticLayout: true,
                  padding: { top: 16, bottom: 16 },
                  suggestOnTriggerCharacters: true,
                  quickSuggestions: { other: true, comments: true, strings: true },
                  acceptSuggestionOnCommitCharacter: true,
                  acceptSuggestionOnEnter: "on",
                  tabCompletion: "on",
                  formatOnPaste: false,
                }}
              />
            </div>
            <div className="p-2.5 border-t border-border bg-muted/20 text-[11px] text-muted-foreground font-mono flex items-center justify-between shrink-0">
              <span>Dica: Digite <code className="text-primary font-bold">$</code> para autocompletar variáveis especiais ($input, $http, $now, etc).</span>
              <span>JavaScript (ES2020)</span>
            </div>
          </main>

          {/* Right Column: Output (24%) */}
          <section className="w-[24%] shrink-0 border-l border-border flex flex-col bg-muted/10">
            <div className="p-3 border-b border-border flex items-center justify-between bg-muted/20">
              <span className="text-[11px] font-bold text-muted-foreground uppercase tracking-widest flex items-center gap-1.5">
                Output <ArrowRight className="w-3 h-3 text-muted-foreground rotate-180" />
              </span>
              <div className="flex gap-1">
                {["schema", "table", "json"].map((tab) => (
                  <button
                    key={tab}
                    type="button"
                    onClick={() => setRightTab(tab as any)}
                    className={`text-[10px] uppercase font-bold px-2 py-0.5 rounded transition-all ${
                      rightTab === tab ? "bg-primary/20 text-primary" : "text-muted-foreground hover:text-foreground"
                    }`}
                  >
                    {tab}
                  </button>
                ))}
              </div>
            </div>
            <div className="flex-1 relative overflow-hidden bg-background">
              {rightTab === "json" && <JsonView data={outputData} emptyMessage="No output data yet" />}
              {rightTab === "schema" && (
                <div className="p-3 overflow-y-auto h-full">
                  <SchemaView data={outputData} emptyMessage="No output data yet" />
                </div>
              )}
              {rightTab === "table" && (
                <div className="p-3 overflow-y-auto h-full">
                  <TableView data={outputData} emptyMessage="No output data yet" />
                </div>
              )}
            </div>
          </section>
        </div>
      </div>
    );
  }

  // Normal Inline Form Mode
  return (
    <div className={`relative border rounded-md overflow-hidden ${className || ""}`}>
      {onToggleFullscreen && (
        <div className="absolute top-2 right-4 z-10 flex gap-2">
          <Button
            variant="ghost"
            size="icon"
            className="h-6 w-6 text-muted-foreground hover:text-foreground bg-background/50 hover:bg-background/80 backdrop-blur-sm"
            onClick={onToggleFullscreen}
            type="button"
            title="Expandir para o Modo IDE"
          >
            <Maximize2 size={14} />
          </Button>
        </div>
      )}
      <Editor
        height={height}
        defaultLanguage="javascript"
        theme={monacoThemeName}
        defaultValue={value}
        onChange={(v) => onChange(v || "")}
        onMount={handleEditorMount}
        options={{
          ...COMMON_MONACO_OPTIONS,
          minimap: { enabled: false },
          fontSize: 13,
          lineNumbers: "on",
          scrollBeyondLastLine: false,
          wordWrap: "on",
          automaticLayout: true,
          padding: { top: 12, bottom: 12 },
          suggestOnTriggerCharacters: true,
          quickSuggestions: { other: true, comments: true, strings: true },
          acceptSuggestionOnCommitCharacter: true,
          acceptSuggestionOnEnter: "on",
          tabCompletion: "on",
          formatOnPaste: false,
        }}
      />
    </div>
  );
}
```

---

## `frontend/src/features/editor/components/dynamic-node-form.tsx`

```tsx
"use client";

import { useCallback, useEffect, useState } from "react";
import type {
  NodeProperty,
  DisplayRule,
  NodeDescriptor,
} from "../types/node-descriptor.types";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Field, FieldDescription, FieldLabel } from "@/components/ui/field";
import { PlusIcon, TrashIcon, ChevronDownIcon, BracesIcon } from "lucide-react";
import { Separator } from "@/components/ui/separator";
import { Credential } from "@/features/credentials/types/credential.types";
import { listCredentialsAction } from "@/features/credentials/actions/credential.actions";
import { CreateCredentialModal } from "@/features/credentials/components/create-credential-modal";
import { getOAuthPresetByApp } from "@/features/credentials/config/oauth-presets";
import { ExpressionEditorModal } from "./expression-editor-modal";
import { CodeNodeEditor } from "./code-node-editor";
import { useWorkflows } from "@/features/workflows/hooks/use-workflows";
import { Workflow } from "@/features/workflows/types/workflow.types";
import { toast } from "sonner";

interface DynamicNodeFormProps {
  descriptor: NodeDescriptor;
  values: Record<string, any>;
  onChange: (values: Record<string, any>) => void;
  onSubmit?: () => void;
  formId?: string;
  hideSubmitButton?: boolean;
  filterGroup?: "parameter" | "setting"; // Only render properties matching this group. If omitted, renders all.
  inputData?: any;
  outputData?: any;
  nodeName?: string;
  nodeId?: string;
  onExecuteStep?: (mode: "single" | "upto") => void;
  isExecuting?: boolean;
  isSuccess?: boolean;
}

/**
 * DynamicNodeForm renders a form from a NodeDescriptor's properties.
 * Each property type maps to a specific UI component. Supports conditional
 * visibility via displayOptions, nested collections, and key-value pair editors.
 */
export function DynamicNodeForm({
  descriptor,
  values,
  onChange,
  onSubmit,
  formId,
  hideSubmitButton,
  filterGroup,
  inputData,
  outputData,
  nodeName,
  nodeId,
  onExecuteStep,
  isExecuting,
  isSuccess,
}: DynamicNodeFormProps) {
  const [credentials, setCredentials] = useState<Credential[]>([]);

  // Load credentials if any property needs them
  const hasCredentialField = descriptor.properties.some(
    (p) => p.name === "credentialId",
  );

  useEffect(() => {
    if (hasCredentialField) {
      listCredentialsAction().then((result) => {
        if (result.success) setCredentials(result.credentials);
      });
    }
  }, [hasCredentialField]);

  const handleChange = useCallback(
    (name: string, value: any) => {
      onChange({ ...values, [name]: value });
    },
    [values, onChange],
  );

  return (
    <form
      id={formId}
      onSubmit={(e) => {
        e.preventDefault();
        onSubmit?.();
      }}
      onKeyDown={(e) => {
        if (e.key === " " || e.code === "Space") {
          e.stopPropagation();
        }
      }}
      className="space-y-4"
    >
      {descriptor.properties
        .filter((prop) => {
          if (!filterGroup) return true; // No filter — render all
          const propGroup = prop.group || "parameter"; // Default to "parameter"
          return propGroup === filterGroup;
        })
        .map((prop) => (
          <PropertyField
            key={prop.name}
            property={prop}
            value={values[prop.name]}
            allValues={values}
            onChange={(val) => handleChange(prop.name, val)}
            credentials={credentials}
            inputData={inputData}
            outputData={outputData}
            nodeName={nodeName || descriptor.displayName}
            nodeId={nodeId}
            onExecuteStep={onExecuteStep}
            isExecuting={isExecuting}
            isSuccess={isSuccess}
          />
        ))}
      {onSubmit && !hideSubmitButton && (
        <div className="flex justify-end pt-2">
          <Button type="submit" size="sm">
            Save
          </Button>
        </div>
      )}
    </form>
  );
}

// ── Property Field Router ──────────────────────────────────────

interface PropertyFieldProps {
  property: NodeProperty;
  value: any;
  allValues: Record<string, any>;
  onChange: (value: any) => void;
  credentials?: Credential[];
  inputData?: any;
  outputData?: any;
  nodeName?: string;
  nodeId?: string;
  onExecuteStep?: (mode: "single" | "upto") => void;
  isExecuting?: boolean;
  isSuccess?: boolean;
}

function PropertyField({
  property,
  value,
  allValues,
  onChange,
  credentials,
  inputData,
  outputData,
  nodeName,
  nodeId,
  onExecuteStep,
  isExecuting,
  isSuccess,
}: PropertyFieldProps) {
  // Check displayOptions visibility
  if (!isPropertyVisible(property.displayOptions, allValues)) {
    return null;
  }

  // Special case: credentialId renders a credential selector
  if (property.name === "credentialId") {
    return (
      <CredentialField
        property={property}
        value={value}
        onChange={onChange}
        credentials={credentials ?? []}
      />
    );
  }

  // Special case: workflowId renders a workflow selector
  if (property.name === "workflowId") {
    return (
      <WorkflowSelectField
        property={property}
        value={value}
        onChange={onChange}
      />
    );
  }

  switch (property.type) {
    case "string":
      return (
        <StringField property={property} value={value} onChange={onChange} />
      );
    case "number":
      return (
        <NumberField property={property} value={value} onChange={onChange} />
      );
    case "boolean":
      return (
        <BooleanField property={property} value={value} onChange={onChange} />
      );
    case "options":
      return (
        <OptionsField property={property} value={value} onChange={onChange} />
      );
    case "javascript":
      return (
        <JavascriptField
          property={property}
          value={value}
          onChange={onChange}
          inputData={inputData}
          outputData={outputData}
          nodeName={nodeName}
          nodeId={nodeId}
          onExecuteStep={onExecuteStep}
          isExecuting={isExecuting}
          isSuccess={isSuccess}
        />
      );
    case "json":
      return (
        <JsonField property={property} value={value} onChange={onChange} />
      );
    case "keyValuePairs":
      return (
        <KeyValueField property={property} value={value} onChange={onChange} />
      );
    case "collection":
      return (
        <CollectionField
          property={property}
          value={value}
          allValues={allValues}
          onChange={onChange}
          credentials={credentials}
        />
      );
    default:
      return (
        <StringField property={property} value={value} onChange={onChange} />
      );
  }
}

// ── Field Components ───────────────────────────────────────────

function StringField({
  property,
  value,
  onChange,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
}) {
  const [editorOpen, setEditorOpen] = useState(false);

  return (
    <Field>
      <div className="flex justify-between items-center mb-1">
        <FieldLabel className="mb-0">{property.displayName}</FieldLabel>
        <Button
          variant="ghost"
          size="sm"
          className="h-6 px-2 text-xs gap-1 text-muted-foreground hover:text-primary"
          onClick={() => setEditorOpen(true)}
        >
          <BracesIcon size={12} />
          Expr
        </Button>
      </div>
      {property.typeOptions?.rows ? (
        <Textarea
          value={value ?? property.default ?? ""}
          onChange={(e) => {
            if (property.name === "variableName" && /^__/.test(e.target.value)) {
              toast.error("Variáveis não podem começar com '__'");
              return;
            }
            onChange(e.target.value);
          }}
          placeholder={property.placeholder}
          rows={property.typeOptions.rows as number}
          className={`font-mono text-xs resize-y ${property.name === "variableName" && /^__/.test(value ?? "") ? "border-red-500 focus-visible:ring-red-500" : ""}`}
        />
      ) : (
        <Input
          value={value ?? property.default ?? ""}
          onChange={(e) => {
            if (property.name === "variableName" && /^__/.test(e.target.value)) {
              toast.error("Variáveis não podem começar com '__'");
              return;
            }
            onChange(e.target.value.replace(/[\r\n]+/g, ""));
          }}
          placeholder={property.placeholder}
          className={property.name === "variableName" && /^__/.test(value ?? "") ? "border-red-500 focus-visible:ring-red-500" : ""}
        />
      )}
      {property.description && (
        <FieldDescription>{property.description}</FieldDescription>
      )}
      <ExpressionEditorModal
        open={editorOpen}
        onOpenChange={setEditorOpen}
        value={value ?? property.default ?? ""}
        onChange={onChange}
        title={`Expression for ${property.displayName}`}
      />
    </Field>
  );
}

function NumberField({
  property,
  value,
  onChange,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
}) {
  return (
    <Field>
      <FieldLabel>{property.displayName}</FieldLabel>
      <Input
        type="number"
        value={value ?? property.default ?? 0}
        onChange={(e) => onChange(Number(e.target.value))}
        placeholder={property.placeholder}
      />
      {property.description && (
        <FieldDescription>{property.description}</FieldDescription>
      )}
    </Field>
  );
}

function BooleanField({
  property,
  value,
  onChange,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
}) {
  const defaultValue =
    property.default !== undefined
      ? property.default
      : (property as any).Default !== undefined
        ? (property as any).Default
        : property.name === "cleanedOutput"
          ? true
          : false;

  const checked = value !== undefined ? Boolean(value) : Boolean(defaultValue);

  return (
    <Field>
      <div className="flex items-center justify-between py-1">
        <div>
          <FieldLabel className="mb-0">{property.displayName}</FieldLabel>
          {property.description && (
            <p className="text-xs text-muted-foreground mt-0.5">
              {property.description}
            </p>
          )}
        </div>
        <Switch checked={checked} onCheckedChange={onChange} />
      </div>
    </Field>
  );
}

function OptionsField({
  property,
  value,
  onChange,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
}) {
  const currentValue = String(value ?? property.default ?? "");
  return (
    <Field>
      <FieldLabel>{property.displayName}</FieldLabel>
      <Select value={currentValue} onValueChange={onChange}>
        <SelectTrigger className="w-full">
          <SelectValue placeholder={`Select ${property.displayName}`} />
        </SelectTrigger>
        <SelectContent>
          {property.options?.map((opt) => (
            <SelectItem key={String(opt.value)} value={String(opt.value)}>
              {opt.name}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {property.description && (
        <FieldDescription>{property.description}</FieldDescription>
      )}
    </Field>
  );
}

function WorkflowSelectField({
  property,
  value,
  onChange,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
}) {
  const { data } = useWorkflows({ page: 1, limit: 100, all: true });
  const currentValue = String(value ?? property.default ?? "");
  const workflows = data?.workflows ?? [];
  const folderPaths = data?.folder_paths ?? {};

  return (
    <Field>
      <FieldLabel>{property.displayName}</FieldLabel>
      <Select value={currentValue} onValueChange={onChange}>
        <SelectTrigger className="w-full">
          <SelectValue
            placeholder={property.placeholder ?? "Select a workflow"}
          />
        </SelectTrigger>
        <SelectContent>
          {workflows.map((wf: Workflow) => {
            const isPublished = wf.active_version > 0;
            const folderPath = wf.folder_id ? folderPaths[wf.folder_id] : null;
            return (
              <SelectItem key={wf.id} value={wf.id} disabled={!isPublished}>
                {wf.name}
                {folderPath ? ` (${folderPath})` : ""}
                {` (v${isPublished ? wf.active_version : wf.draft_version})`}
                {!isPublished && " - Not published"}
              </SelectItem>
            );
          })}
        </SelectContent>
      </Select>
      {property.description && (
        <FieldDescription>{property.description}</FieldDescription>
      )}
    </Field>
  );
}

function JsonField({
  property,
  value,
  onChange,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
}) {
  const [editorOpen, setEditorOpen] = useState(false);

  return (
    <Field>
      <div className="flex justify-between items-center mb-1">
        <FieldLabel className="mb-0">{property.displayName}</FieldLabel>
        <Button
          variant="ghost"
          size="sm"
          className="h-6 px-2 text-xs gap-1 text-muted-foreground hover:text-primary"
          onClick={() => setEditorOpen(true)}
        >
          <BracesIcon size={12} />
          Expr
        </Button>
      </div>
      <Textarea
        value={value ?? property.default ?? ""}
        onChange={(e) => onChange(e.target.value)}
        placeholder={property.placeholder}
        className="font-mono text-sm resize-y"
        rows={6}
      />
      {property.description && (
        <FieldDescription>{property.description}</FieldDescription>
      )}
      <ExpressionEditorModal
        open={editorOpen}
        onOpenChange={setEditorOpen}
        value={value ?? property.default ?? ""}
        onChange={onChange}
        title={`Expression for ${property.displayName}`}
      />
    </Field>
  );
}

function JavascriptField({
  property,
  value,
  onChange,
  inputData,
  outputData,
  nodeName,
  nodeId,
  onExecuteStep,
  isExecuting,
  isSuccess,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
  inputData?: any;
  outputData?: any;
  nodeName?: string;
  nodeId?: string;
  onExecuteStep?: (mode: "single" | "upto") => void;
  isExecuting?: boolean;
  isSuccess?: boolean;
}) {
  const [isFullscreen, setIsFullscreen] = useState(false);

  return (
    <Field>
      <div className="flex justify-between items-center mb-1">
        <FieldLabel className="mb-0">{property.displayName}</FieldLabel>
      </div>
      <CodeNodeEditor
        value={value || ""}
        onChange={onChange}
        height="300px"
        isFullscreen={isFullscreen}
        onToggleFullscreen={() => setIsFullscreen(!isFullscreen)}
        inputData={inputData}
        outputData={outputData}
        nodeName={nodeName}
        nodeId={nodeId}
        onExecuteStep={onExecuteStep}
        isExecuting={isExecuting}
        isSuccess={isSuccess}
      />
      {property.description && !isFullscreen && (
        <FieldDescription>{property.description}</FieldDescription>
      )}
    </Field>
  );
}

// ── Key-Value Pairs ────────────────────────────────────────────

interface KVPair {
  key: string;
  value: string;
}

function KeyValueField({
  property,
  value,
  onChange,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
}) {
  const pairs: KVPair[] = Array.isArray(value) ? value : [];

  const addPair = () => onChange([...pairs, { key: "", value: "" }]);
  const removePair = (index: number) =>
    onChange(pairs.filter((_, i) => i !== index));
  const updatePair = (index: number, field: "key" | "value", val: string) => {
    const updated = pairs.map((p, i) =>
      i === index ? { ...p, [field]: val } : p,
    );
    onChange(updated);
  };

  return (
    <Field>
      <FieldLabel>{property.displayName}</FieldLabel>
      <div className="space-y-2">
        {pairs.map((pair, i) => (
          <div key={i} className="flex gap-2 items-center">
            <Input
              value={pair.key}
              onChange={(e) => updatePair(i, "key", e.target.value)}
              placeholder="Key"
              className="flex-1"
            />
            <Input
              value={pair.value}
              onChange={(e) => updatePair(i, "value", e.target.value)}
              placeholder="Value"
              className="flex-1"
            />
            <Button
              type="button"
              variant="ghost"
              size="icon"
              onClick={() => removePair(i)}
              className="shrink-0 h-9 w-9"
            >
              <TrashIcon className="h-3.5 w-3.5 text-muted-foreground" />
            </Button>
          </div>
        ))}
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={addPair}
          className="w-full"
        >
          <PlusIcon className="h-3.5 w-3.5 mr-1" />
          Add {property.displayName}
        </Button>
      </div>
      {property.description && (
        <FieldDescription>{property.description}</FieldDescription>
      )}
    </Field>
  );
}

// ── Collection (Nested / Accordion) ────────────────────────────

function CollectionField({
  property,
  value,
  allValues,
  onChange,
  credentials,
}: {
  property: NodeProperty;
  value: any;
  allValues: Record<string, any>;
  onChange: (v: any) => void;
  credentials?: Credential[];
}) {
  const [isOpen, setIsOpen] = useState(false);
  const isMultiple = property.typeOptions?.multipleValues === true;

  // Handle multiple values
  if (isMultiple) {
    const items = Array.isArray(value)
      ? value
      : Array.isArray(property.default)
        ? property.default
        : [];

    const handleItemChange = (index: number, name: string, val: any) => {
      const newItems = [...items];
      newItems[index] = { ...newItems[index], [name]: val };
      onChange(newItems);
    };

    const handleAddItem = () => {
      onChange([...items, {}]);
      setIsOpen(true);
    };

    const handleRemoveItem = (index: number) => {
      const newItems = [...items];
      newItems.splice(index, 1);
      onChange(newItems);
    };

    const singularName = property.displayName.endsWith("s")
      ? property.displayName.slice(0, -1)
      : property.displayName;

    return (
      <div className="border rounded-lg overflow-hidden">
        <button
          type="button"
          onClick={() => setIsOpen(!isOpen)}
          className="flex items-center justify-between w-full px-3 py-2.5 text-sm font-medium hover:bg-accent/50 transition-colors cursor-pointer bg-muted/30"
        >
          <span className="font-semibold">{property.displayName}</span>
          <div className="flex items-center gap-2">
            <span className="text-xs bg-muted px-2 py-0.5 rounded-full text-muted-foreground">
              {items.length} item{items.length !== 1 ? "s" : ""}
            </span>
            <ChevronDownIcon
              className={`h-4 w-4 transition-transform ${isOpen ? "rotate-180" : ""}`}
            />
          </div>
        </button>
        {isOpen && (
          <div className="p-3 space-y-4 bg-background">
            {items.map((item, index) => {
              const mergedValues = { ...allValues, ...item };
              return (
                <div key={index} className="p-3 border rounded-md relative bg-accent/10">
                  <div className="flex items-center justify-between mb-2 pb-1 border-b border-border/40">
                    <span className="text-xs font-semibold text-primary uppercase tracking-wider">
                      {singularName} #{index}
                    </span>
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon"
                      className="h-6 w-6 text-muted-foreground hover:text-destructive"
                      onClick={() => handleRemoveItem(index)}
                    >
                      <TrashIcon className="h-4 w-4" />
                    </Button>
                  </div>
                  <div className="space-y-3 mt-1">
                    {property.properties?.map((subProp) => (
                      <PropertyField
                        key={subProp.name}
                        property={subProp}
                        value={item[subProp.name]}
                        allValues={mergedValues}
                        onChange={(val) => handleItemChange(index, subProp.name, val)}
                        credentials={credentials}
                      />
                    ))}
                  </div>
                </div>
              );
            })}
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={handleAddItem}
              className="w-full border-dashed"
            >
              <PlusIcon className="h-4 w-4 mr-2" />
              Add {singularName}
            </Button>
          </div>
        )}
      </div>
    );
  }

  // Handle single value (original logic)
  const collectionValues = (value ?? {}) as Record<string, any>;

  const handleSubChange = (name: string, val: any) => {
    onChange({ ...collectionValues, [name]: val });
  };

  // Merge collection values into allValues for displayOptions evaluation
  const mergedValues = { ...allValues, ...collectionValues };

  return (
    <div className="border rounded-lg">
      <button
        type="button"
        onClick={() => setIsOpen(!isOpen)}
        className="flex items-center justify-between w-full px-3 py-2.5 text-sm font-medium hover:bg-accent/50 transition-colors rounded-lg cursor-pointer"
      >
        <span>{property.displayName}</span>
        <ChevronDownIcon
          className={`h-4 w-4 transition-transform ${isOpen ? "rotate-180" : ""}`}
        />
      </button>
      {isOpen && (
        <div className="px-3 pb-3 space-y-3">
          <Separator />
          {property.properties?.map((subProp) => (
            <PropertyField
              key={subProp.name}
              property={subProp}
              value={collectionValues[subProp.name]}
              allValues={mergedValues}
              onChange={(val) => handleSubChange(subProp.name, val)}
              credentials={credentials}
            />
          ))}
        </div>
      )}
    </div>
  );
}

// ── Credential Selector ────────────────────────────────────────

function CredentialField({
  property,
  value,
  onChange,
  credentials,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
  credentials: Credential[];
}) {
  return (
    <Field>
      <div className="flex items-center justify-between">
        <FieldLabel>{property.displayName}</FieldLabel>
        <CreateCredentialModal />
      </div>
      <Select
        value={value || ""}
        onValueChange={(v) => onChange(v === "none" ? "" : v)}
      >
        <SelectTrigger className="w-full">
          <SelectValue placeholder="Select a credential" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="none">None (No Auth)</SelectItem>
          {credentials.map((cred) => {
            const preset = cred.type === "oauth2" ? getOAuthPresetByApp(cred.provider || cred.name) : null;
            return (
              <SelectItem key={cred.id} value={cred.id}>
                <div className="flex items-center gap-2">
                  {preset && <div className="shrink-0">{preset.logo("w-3.5 h-3.5")}</div>}
                  <span>{cred.name}</span>
                  <span className="text-muted-foreground text-xs">
                    ({cred.type === "oauth2" && cred.provider ? `OAuth2: ${cred.provider}` : cred.type})
                  </span>
                </div>
              </SelectItem>
            );
          })}
        </SelectContent>
      </Select>
      {property.description && (
        <FieldDescription>{property.description}</FieldDescription>
      )}
    </Field>
  );
}

// ── Display Options Evaluator ──────────────────────────────────

function isPropertyVisible(
  rule: DisplayRule | undefined | null,
  values: Record<string, any>,
): boolean {
  if (!rule) return true;

  if (rule.show) {
    for (const [key, allowedValues] of Object.entries(rule.show)) {
      const currentValue = values[key];
      const matches = allowedValues.some(
        (allowed) => String(allowed) === String(currentValue),
      );
      if (!matches) return false;
    }
  }

  if (rule.hide) {
    for (const [key, hiddenValues] of Object.entries(rule.hide)) {
      const currentValue = values[key];
      const matches = hiddenValues.some(
        (hidden) => String(hidden) === String(currentValue),
      );
      if (matches) return false;
    }
  }

  return true;
}
```

---

## `frontend/src/features/editor/components/editor-context-menu.tsx`

```tsx
"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useReactFlow, type Node } from "@xyflow/react";
import { NodeType } from "@/features/workflows/types/workflow.types";
import {
  GlobeIcon,
  WebhookIcon,
  MousePointerIcon,
  PencilIcon,
  TrashIcon,
  CopyIcon,
  ClipboardIcon,
  GitBranchIcon,
  GitCommitIcon,
  RepeatIcon,
  GitMergeIcon,
  GitPullRequestIcon,
  Workflow,
  type LucideIcon,
} from "lucide-react";
import { toast } from "sonner";
import { useNodeDescriptors } from "../hooks/use-node-descriptors";
import type { NodeDescriptor } from "../types/node-descriptor.types";
import { generateUniqueVariableName } from "../utils/naming";

type MenuType = "canvas" | "node" | "edge" | null;

const ICON_MAP: Record<string, LucideIcon> = {
  globe: GlobeIcon,
  "mouse-pointer": MousePointerIcon,
  webhook: WebhookIcon,
  "git-branch": GitBranchIcon,
  "git-commit": GitCommitIcon,
  repeat: RepeatIcon,
  "git-merge": GitMergeIcon,
  "git-pull-request": GitPullRequestIcon,
  workflow: Workflow,
};

export const EditorContextMenu = () => {
  const [menuType, setMenuType] = useState<MenuType>(null);
  const [position, setPosition] = useState({ x: 0, y: 0 });
  const [selectedNode, setSelectedNode] = useState<Node | null>(null);
  const [edgeData, setEdgeData] = useState<any>(null);
  const [isRenaming, setIsRenaming] = useState(false);
  const [newName, setNewName] = useState("");
  const menuRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const { getNodes, setNodes, addNodes, deleteElements, setEdges, screenToFlowPosition, flowToScreenPosition } =
    useReactFlow();
  const { data: descriptors } = useNodeDescriptors();

  // Only show non-comingSoon nodes in context menu
  const availableDescriptors = useMemo(
    () => (descriptors ?? []).filter((d) => !d.comingSoon),
    [descriptors],
  );

  const handleClose = useCallback(() => {
    setMenuType(null);
    setSelectedNode(null);
    setEdgeData(null);
    setIsRenaming(false);
  }, []);

  const handleCanvasContextMenu = useCallback(
    (event: MouseEvent | React.MouseEvent) => {
      event.preventDefault();
      setPosition({ x: event.clientX, y: event.clientY });
      setSelectedNode(null);
      setMenuType("canvas");
    },
    []
  );

  const handleNodeContextMenu = useCallback(
    (event: MouseEvent | React.MouseEvent, node: Node) => {
      event.preventDefault();
      event.stopPropagation();
      setPosition({ x: event.clientX, y: event.clientY });
      setSelectedNode(node);
      setMenuType("node");
    },
    []
  );

  const handleEdgeContextMenu = useCallback(
    (edgeInfo: any) => {
      const screenPos = flowToScreenPosition(edgeInfo.position);
      setPosition({ x: screenPos.x, y: screenPos.y });
      setEdgeData(edgeInfo);
      setMenuType("edge");
    },
    [flowToScreenPosition]
  );

  useEffect(() => {
    (window as any).__editorContextMenu = {
      handleCanvasContextMenu,
      handleNodeContextMenu,
    };
    (window as any).__editorAddNodeAtEdge = handleEdgeContextMenu;
    return () => {
      delete (window as any).__editorContextMenu;
      delete (window as any).__editorAddNodeAtEdge;
    };
  }, [handleCanvasContextMenu, handleNodeContextMenu, handleEdgeContextMenu]);

  useEffect(() => {
    const handleClickOutside = (e: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Element)) {
        handleClose();
      }
    };

    if (menuType) {
      document.addEventListener("mousedown", handleClickOutside);
      return () => document.removeEventListener("mousedown", handleClickOutside);
    }
  }, [menuType, handleClose]);

  useEffect(() => {
    const handleEscape = (e: KeyboardEvent) => {
      if (e.key === "Escape") handleClose();
    };

    if (menuType) {
      document.addEventListener("keydown", handleEscape);
      return () => document.removeEventListener("keydown", handleEscape);
    }
  }, [menuType, handleClose]);

  useEffect(() => {
    if (isRenaming && inputRef.current) {
      inputRef.current.focus();
      inputRef.current.select();
    }
  }, [isRenaming]);

  const addNodeToCanvas = useCallback(
    (descriptor: NodeDescriptor) => {
      const flowPosition = screenToFlowPosition({
        x: position.x,
        y: position.y,
      });

      if (descriptor.category === "trigger") {
        const triggerTypes = (descriptors ?? [])
          .filter((d) => d.category === "trigger")
          .map((d) => d.type);
        const hasTrigger = getNodes().some((n) =>
          triggerTypes.includes(n.type as string),
        );
        if (hasTrigger) {
          toast.error("Já existe um trigger neste workflow");
          handleClose();
          return;
        }
      }

      const hasVariableName = descriptor.properties?.some((p) => p.name === "variableName");
      
      const nodeData: Record<string, any> = { name: descriptor.displayName };
      if (hasVariableName) {
        nodeData.variableName = generateUniqueVariableName(descriptor.type, getNodes());
      }

      addNodes({
        id: crypto.randomUUID(),
        type: descriptor.type,
        position: flowPosition,
        data: nodeData,
      });

      handleClose();
    },
    [position, screenToFlowPosition, addNodes, getNodes, descriptors, handleClose]
  );

  const handleAddNodeFromEdge = useCallback(
    (descriptor: NodeDescriptor) => {
      if (!edgeData) return;
      
      const newNodeId = crypto.randomUUID();
      let variableName;
      if (descriptor.properties?.some((p) => p.name === "variableName")) {
        const allNodes = getNodes();
        variableName = generateUniqueVariableName(descriptor.type, allNodes);
      }

      const newNode: Node = {
        id: newNodeId,
        type: descriptor.type,
        position: edgeData.position,
        data: {
          name: descriptor.displayName,
          status: "initial",
          ...(variableName ? { variableName } : {}),
        },
      };

      setEdges((edges) => {
        const filtered = edges.filter((e) => e.id !== edgeData.edgeId);
        return [
          ...filtered,
          {
            id: `edge-${edgeData.source}-${newNodeId}`,
            source: edgeData.source,
            sourceHandle: edgeData.sourceHandle,
            target: newNodeId,
            targetHandle: "target",
            type: "smart",
          },
          {
            id: `edge-${newNodeId}-${edgeData.target}`,
            source: newNodeId,
            sourceHandle: "source",
            target: edgeData.target,
            targetHandle: edgeData.targetHandle,
            type: "smart",
          },
        ];
      });

      addNodes(newNode);
      handleClose();
    },
    [edgeData, getNodes, addNodes, setEdges, handleClose]
  );

  // Node actions
  const handleRename = useCallback(() => {
    if (!selectedNode) return;
    const currentName =
      (selectedNode.data?.name as string) ||
      (selectedNode.data?.label as string) ||
      selectedNode.type ||
      "";
    setNewName(currentName);
    setIsRenaming(true);
  }, [selectedNode]);

  const confirmRename = useCallback(() => {
    if (newName.trim() && selectedNode) {
      setNodes((nodes) =>
        nodes.map((n) => {
          if (n.id === selectedNode.id) {
            return { ...n, data: { ...n.data, name: newName.trim() } };
          }
          return n;
        })
      );
      toast.success("Node renomeado");
    }
    handleClose();
  }, [newName, selectedNode, setNodes, handleClose]);

  const handleDelete = useCallback(() => {
    if (!selectedNode) return;
    deleteElements({ nodes: [selectedNode] });
    toast.success("Node removido");
    handleClose();
  }, [selectedNode, deleteElements, handleClose]);

  const handleDuplicate = useCallback(() => {
    if (!selectedNode) return;
    const nodeData = { ...selectedNode.data };
    if (nodeData.variableName && selectedNode.type) {
      nodeData.variableName = generateUniqueVariableName(
        selectedNode.type,
        getNodes(),
      );
    }
    const newNode = {
      ...selectedNode,
      id: crypto.randomUUID(),
      position: {
        x: selectedNode.position.x + 50,
        y: selectedNode.position.y + 50,
      },
      data: nodeData,
      selected: false,
    };
    addNodes(newNode);
    toast.success("Node duplicado");
    handleClose();
  }, [selectedNode, addNodes, getNodes, handleClose]);

  const handleCopy = useCallback(() => {
    if (!selectedNode) return;
    navigator.clipboard.writeText(JSON.stringify(selectedNode));
    toast.success("Node copiado");
    handleClose();
  }, [selectedNode, handleClose]);

  if (!menuType) return null;

  return (
    <div
      ref={menuRef}
      className="fixed z-50 min-w-[180px] bg-popover border border-border rounded-lg shadow-lg py-1"
      style={{ left: position.x, top: position.y }}
    >
      {(menuType === "canvas" || menuType === "edge") && (
        <>
          <div className="px-3 py-1.5 text-xs font-medium text-muted-foreground">
            Adicionar node
          </div>
          {availableDescriptors.map((desc) => {
            const IconComp = ICON_MAP[desc.icon] || GlobeIcon;
            const isImgIcon = desc.icon.startsWith("/");
            return (
              <button
                key={desc.type}
                onClick={() => menuType === "canvas" ? addNodeToCanvas(desc) : handleAddNodeFromEdge(desc)}
                className="w-full flex items-center gap-2 px-3 py-2 text-sm hover:bg-accent transition-colors cursor-pointer"
              >
                {isImgIcon ? (
                  <img src={desc.icon} alt={desc.displayName} className="size-4" />
                ) : (
                  <IconComp className="size-4" />
                )}
                {desc.displayName}
              </button>
            );
          })}
        </>
      )}

      {menuType === "node" && selectedNode && (
        <>
          {isRenaming ? (
            <div className="px-3 py-2">
              <input
                ref={inputRef}
                type="text"
                value={newName}
                onChange={(e) => setNewName(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === "Enter") confirmRename();
                  if (e.key === "Escape") handleClose();
                }}
                onBlur={confirmRename}
                className="w-full px-2 py-1 text-sm border rounded bg-background focus:outline-none focus:ring-2 focus:ring-primary/50"
              />
            </div>
          ) : (
            <>
              <button
                onClick={handleRename}
                className="w-full flex items-center gap-2 px-3 py-2 text-sm hover:bg-accent transition-colors cursor-pointer"
              >
                <PencilIcon className="size-4" />
                Renomear
              </button>
              <button
                onClick={handleDuplicate}
                className="w-full flex items-center gap-2 px-3 py-2 text-sm hover:bg-accent transition-colors cursor-pointer"
              >
                <ClipboardIcon className="size-4" />
                Duplicar
              </button>
              <button
                onClick={handleCopy}
                className="w-full flex items-center gap-2 px-3 py-2 text-sm hover:bg-accent transition-colors cursor-pointer"
              >
                <CopyIcon className="size-4" />
                Copiar
              </button>
              <div className="my-1 border-t border-border" />
              <button
                onClick={handleDelete}
                className="w-full flex items-center gap-2 px-3 py-2 text-sm text-destructive hover:bg-destructive/10 transition-colors cursor-pointer"
              >
                <TrashIcon className="size-4" />
                Remover
              </button>
            </>
          )}
        </>
      )}
    </div>
  );
};
```

---

## `frontend/src/features/editor/components/editor-header.tsx`

```tsx
"use client";

import { Button } from "@/components/ui/button";
import { 
  DropdownMenu, 
  DropdownMenuContent, 
  DropdownMenuItem, 
  DropdownMenuTrigger 
} from "@/components/ui/dropdown-menu";
import { 
  SaveIcon, 
  Loader2Icon, 
  UploadCloud, 
  MoreVertical, 
  CalendarClock, 
  Webhook 
} from "lucide-react";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import { Input } from "@/components/ui/input";
import { useEffect, useMemo, useRef, useState } from "react";
import Link from "next/link";
import {
  useSuspenseWorkflow,
  useUpdateWorkflow,
  useUpdateWorkflowName,
  usePublishWorkflow
} from "@/features/workflows/hooks/use-workflows";
import { useAtomValue } from "jotai";
import { editorAtom, nodesAtom, edgesAtom } from "../store/atoms";
import { Workflow, NodeType } from "@/features/workflows/types/workflow.types";
import { ExecuteWorkflowButton } from "./execute-workflow-button";
import { ScheduleDialog } from "@/features/schedules/components/schedule-dialog";
import { WebhookInfoDialog } from "./webhook-info-dialog";
import { VersionHistoryDialog } from "./version-history-dialog";
import { History } from "lucide-react";

export const EditorActions = ({ workflowId, initialData }: { workflowId: string, initialData?: Workflow }) => {
  const { data: workflow } = useSuspenseWorkflow(workflowId, initialData);
  const editor = useAtomValue(editorAtom);
  const nodes = useAtomValue(nodesAtom);
  const edges = useAtomValue(edgesAtom);
  const saveWorkflow = useUpdateWorkflow();
  const publishWorkflow = usePublishWorkflow();

  const [isScheduleOpen, setIsScheduleOpen] = useState(false);
  const [isWebhookOpen, setIsWebhookOpen] = useState(false);
  const [isHistoryOpen, setIsHistoryOpen] = useState(false);

  const hasTrigger = useMemo(() => {
    return nodes.some(
      (node) =>
        node.type === NodeType.MANUAL_TRIGGER ||
        node.type === NodeType.WEBHOOK_TRIGGER ||
        node.type === NodeType.POLLING_TRIGGER ||
        node.type === NodeType.CRON_TRIGGER ||
        (node.type && node.type.includes("TRIGGER")),
    );
  }, [nodes]);

  const isTriggerConnected = useMemo(() => {
    const triggerNodes = nodes.filter(
      (node) =>
        node.type === NodeType.MANUAL_TRIGGER ||
        node.type === NodeType.WEBHOOK_TRIGGER ||
        node.type === NodeType.POLLING_TRIGGER ||
        node.type === NodeType.CRON_TRIGGER ||
        (node.type && node.type.includes("TRIGGER")),
    );
    if (triggerNodes.length === 0) return false;
    return triggerNodes.some((tn) => edges.some((edge) => edge.source === tn.id));
  }, [nodes, edges]);

  const handleSave = () => {
    const currentNodes = editor?.getNodes() || nodes;
    const currentEdges = editor?.getEdges() || edges;

    saveWorkflow.mutate({
      id: workflowId,
      nodes: currentNodes,
      edges: currentEdges,
    });
  };

  const handlePublish = () => {
    // Ideally we should save first, but for now just call publish
    publishWorkflow.mutate({ id: workflowId });
  };

  const getDisabledReason = () => {
    if (!hasTrigger) {
      return "Adicione pelo menos 1 Trigger (Polling, Webhook, Schedule ou Manual) para executar.";
    }
    if (!isTriggerConnected) {
      return "Conecte o Trigger a um node para testar a execução.";
    }
    return undefined;
  };

  const isDisabled = !hasTrigger || !isTriggerConnected;

  return (
    <div className="ml-auto flex items-center gap-2">
      {workflow.draft_version > workflow.active_version && workflow.active_version > 0 ? (
        <span className="text-xs font-semibold text-amber-600 bg-amber-500/10 px-2 py-1 rounded-md border border-amber-500/20 mr-2">
          Editando Rascunho (v{workflow.draft_version}) | Publicado: v{workflow.active_version}
        </span>
      ) : workflow.active_version > 0 ? (
        <span className="text-xs font-semibold text-emerald-600 bg-emerald-500/10 px-2 py-1 rounded-md border border-emerald-500/20 mr-2">
          Publicado v{workflow.active_version}
        </span>
      ) : (
        <span className="text-xs font-semibold text-amber-600 bg-amber-500/10 px-2 py-1 rounded-md border border-amber-500/20 mr-2">
          Rascunho v{workflow.draft_version}
        </span>
      )}

      <ExecuteWorkflowButton
        workflowId={workflowId}
        disabled={isDisabled}
        disabledReason={getDisabledReason()}
      />
      <Button
        size="sm"
        onClick={handleSave}
        disabled={saveWorkflow.isPending}
        className="cursor-pointer"
        variant="outline"
      >
        {saveWorkflow.isPending ? (
          <Loader2Icon className="size-4 animate-spin" />
        ) : (
          <SaveIcon className="size-4" />
        )}
        Guardar
      </Button>
      <Button
        size="sm"
        onClick={handlePublish}
        disabled={publishWorkflow.isPending}
        className="cursor-pointer"
      >
        {publishWorkflow.isPending ? (
          <Loader2Icon className="size-4 animate-spin" />
        ) : (
          <UploadCloud className="size-4" />
        )}
        Publicar
      </Button>

      <DropdownMenu>
        <DropdownMenuTrigger className="inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-md text-sm font-medium transition-colors focus-visible:outline-hidden focus-visible:ring-1 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:size-4 [&_svg]:shrink-0 border border-input bg-background shadow-xs hover:bg-accent hover:text-accent-foreground h-9 w-9">
          <MoreVertical className="h-4 w-4" />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuItem className="gap-2 cursor-pointer" onClick={() => setIsHistoryOpen(true)}>
            <History className="h-4 w-4" />
            <span>Histórico de Versões</span>
          </DropdownMenuItem>
          <DropdownMenuItem className="gap-2 cursor-pointer" onClick={() => setIsScheduleOpen(true)}>
            <CalendarClock className="h-4 w-4" />
            <span>Agendar</span>
          </DropdownMenuItem>
          <DropdownMenuItem className="gap-2 cursor-pointer" onClick={() => setIsWebhookOpen(true)}>
            <Webhook className="h-4 w-4" />
            <span>Webhook Info</span>
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>

      <ScheduleDialog
        workflowId={workflowId}
        open={isScheduleOpen}
        onOpenChange={setIsScheduleOpen}
      />
      
      <WebhookInfoDialog
        workflow={workflow}
        open={isWebhookOpen}
        onOpenChange={setIsWebhookOpen}
      />
      
      <VersionHistoryDialog
        workflowId={workflowId}
        open={isHistoryOpen}
        onOpenChange={setIsHistoryOpen}
      />
    </div>
  );
};

export const EditorNameInput = ({
  workflowId,
  initialData,
}: {
  workflowId: string;
  initialData?: Workflow;
}) => {
  const { data: workflow } = useSuspenseWorkflow(workflowId, initialData);
  const updateWorkflow = useUpdateWorkflowName();

  const [isEditing, setIsEditing] = useState(false);
  const [name, setName] = useState(workflow.name);

  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (workflow?.name) {
      setName(workflow.name);
    }
  }, [workflow?.name]);

  useEffect(() => {
    if (isEditing && inputRef.current) {
      inputRef.current.focus();
      inputRef.current.select();
    }
  }, [isEditing]);

  const handleSave = async () => {
    if (name === workflow.name) {
      setIsEditing(false);
      return;
    }

    try {
      await updateWorkflow.mutateAsync({
        id: workflowId,
        name,
      });
    } catch {
      setName(workflow.name);
    } finally {
      setIsEditing(false);
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === "Enter") {
      handleSave();
    } else if (e.key === "Escape") {
      setName(workflow.name);
      setIsEditing(false);
    }
  };

  if (isEditing) {
    return (
      <Input
        disabled={updateWorkflow.isPending}
        ref={inputRef}
        value={name}
        onChange={(e) => setName(e.target.value)}
        onBlur={handleSave}
        onKeyDown={handleKeyDown}
        className="h-7 w-auto min-w-[100px] px-2"
      />
    );
  }

  return (
    <BreadcrumbItem
      onClick={() => setIsEditing(true)}
      className="cursor-pointer hover:text-foreground transition-colors"
    >
      {workflow.name}
    </BreadcrumbItem>
  );
};

export const EditorBreadcrumbs = ({
  workflowId,
  initialData,
}: {
  workflowId: string;
  initialData?: Workflow;
}) => {
  return (
    <Breadcrumb>
      <BreadcrumbList>
        <BreadcrumbItem>
          <BreadcrumbLink render={<Link href="/workflows" />}>
            Workflows
          </BreadcrumbLink>
        </BreadcrumbItem>
        <BreadcrumbSeparator />
        <EditorNameInput workflowId={workflowId} initialData={initialData} />
      </BreadcrumbList>
    </Breadcrumb>
  );
};

export const EditorHeader = ({
  workflowId,
  initialData,
}: {
  workflowId: string;
  initialData?: Workflow;
}) => {
  return (
    <header className="flex h-14 shrink-0 items-center gap-2 border-b px-4 bg-background">
      <div className="flex flex-row items-center justify-between gap-x-4 w-full">
        <EditorBreadcrumbs workflowId={workflowId} initialData={initialData} />
        <EditorActions workflowId={workflowId} initialData={initialData} />
      </div>
    </header>
  );
};
```

---

## `frontend/src/features/editor/components/editor-provider.tsx`

```tsx
"use client";

import { ReactFlowProvider } from "@xyflow/react";

export function EditorProvider({ children }: { children: React.ReactNode }) {
  return <ReactFlowProvider>{children}</ReactFlowProvider>;
}
```

---

## `frontend/src/features/editor/components/editor.tsx`

```tsx
"use client";

import "@xyflow/react/dist/style.css";
import { useSuspenseWorkflow } from "@/features/workflows/hooks/use-workflows";
import { Loader2Icon, AlertCircleIcon } from "lucide-react";
import { useCallback, useEffect, useMemo, useRef } from "react";
import { useAtom, useAtomValue, useSetAtom } from "jotai";
import { editorAtom, nodesAtom, edgesAtom, editorModeAtom } from "../store/atoms";
import {
  type Node,
  type NodeChange,
  type EdgeChange,
  type Connection,
  applyNodeChanges,
  applyEdgeChanges,
  addEdge,
  ReactFlow,
  Background,
  Controls,
  BackgroundVariant,
  MiniMap,
  Panel,
} from "@xyflow/react";
import {
  buildNodeTypes,
  defaultNodeTypes,
  mapWorkflowNodesToReactFlowNodes,
  mapWorkflowConnectionsToReactFlowEdges,
  getEdgeLabelConfig,
} from "@/features/editor/config/node-types";
import { AddNodeButton } from "./add-new-node";
import { NodeType } from "@/features/workflows/types/workflow.types";
import { ExecuteWorkflowButton } from "./execute-workflow-button";
import { useWorkflowWebSocket } from "../hooks/use-workflow-websocket";
import { useKeyboardShortcuts } from "../hooks/use-keyboard-shortcuts";
import { WorkflowImportExport } from "./workflow-import-export";
import { EditorContextMenu } from "./editor-context-menu";
import { useNodeDescriptors, findDescriptor } from "../hooks/use-node-descriptors";
import { generateUniqueVariableName } from "../utils/naming";
import { toast } from "sonner";
import SmartEdge from "./smart-edge";

export const EditorLoading = () => {
  return (
    <div className="flex flex-col items-center justify-center h-full min-h-[300px] w-full gap-2 text-muted-foreground">
      <Loader2Icon className="w-6 h-6 animate-spin" />
      <p className="text-sm">Loading editor...</p>
    </div>
  );
};

export const EditorError = () => {
  return (
    <div className="flex flex-col items-center justify-center h-full min-h-[300px] w-full gap-2 text-destructive">
      <AlertCircleIcon className="w-6 h-6" />
      <p className="text-sm font-medium">Error loading editor</p>
    </div>
  );
};

export const Editor = ({ workflowId }: { workflowId: string }) => {
  const { data: workflow } = useSuspenseWorkflow(workflowId);
  const { data: descriptors } = useNodeDescriptors();
  const setEditor = useSetAtom(editorAtom);
  const editor = useAtomValue(editorAtom);
  const [nodes, setNodes] = useAtom(nodesAtom);
  const [edges, setEdges] = useAtom(edgesAtom);
  const editorMode = useAtomValue(editorModeAtom);
  const isEditingAllowed = editorMode === "EDIT_MODE";

  useWorkflowWebSocket();
  useKeyboardShortcuts(workflowId);

  // Build nodeTypes dynamically from descriptors
  const nodeTypes = useMemo(() => {
    if (!descriptors || descriptors.length === 0) return defaultNodeTypes;
    return buildNodeTypes(descriptors);
  }, [descriptors]);

  const loadedWorkflowIdRef = useRef<string | null>(null);

  useEffect(() => {
    if (!workflow) return;

    // Apenas carrega os nós do backend se mudarmos de workflow (ou primeira carga)
    if (loadedWorkflowIdRef.current !== workflow.id) {
      loadedWorkflowIdRef.current = workflow.id;
      setNodes(mapWorkflowNodesToReactFlowNodes(workflow.nodes));
      setEdges(mapWorkflowConnectionsToReactFlowEdges(workflow.connections));
    }
  }, [workflow, setNodes, setEdges]);

  const onInit = useCallback(
    (instance: any) => {
      setEditor(instance);
    },
    [setEditor],
  );

  const onNodesChange = useCallback(
    (changes: NodeChange[]) => {
      if (!isEditingAllowed) return;
      setNodes((nodesSnapshot) => applyNodeChanges(changes, nodesSnapshot));
    },
    [setNodes, isEditingAllowed],
  );
  const onEdgesChange = useCallback(
    (changes: EdgeChange[]) => {
      if (!isEditingAllowed) return;
      setEdges((edgesSnapshot) => applyEdgeChanges(changes, edgesSnapshot));
    },
    [setEdges, isEditingAllowed],
  );
  const onConnect = useCallback(
    (params: Connection) => {
      if (!isEditingAllowed) return;
      setEdges((edgesSnapshot) => {
        const edgeStyleConfig = getEdgeLabelConfig(params.sourceHandle);
        const edgeParam = {
          ...params,
          type: "smart",
          ...edgeStyleConfig,
        };
        return addEdge(edgeParam, edgesSnapshot);
      });
    },
    [setEdges, isEditingAllowed],
  );

  const onDragOver = useCallback((event: React.DragEvent) => {
    event.preventDefault();
    event.dataTransfer.dropEffect = "move";
  }, []);

  const onDrop = useCallback(
    (event: React.DragEvent) => {
      event.preventDefault();
      if (!isEditingAllowed) return;
      const type = event.dataTransfer.getData("application/reactflow");
      if (!type || !descriptors) return;

      const descriptor = findDescriptor(descriptors, type);
      if (!descriptor || descriptor.comingSoon) return;

      if (descriptor.type === NodeType.MANUAL_TRIGGER) {
        if (nodes.some((n: Node) => n.type === NodeType.MANUAL_TRIGGER)) {
          toast.error("Apenas 1 Manual Trigger é permitido por workflow");
          return;
        }
      }

      const position = editor?.screenToFlowPosition
        ? editor.screenToFlowPosition({ x: event.clientX, y: event.clientY })
        : { x: event.clientX, y: event.clientY };

      const hasVariableName = descriptor.properties?.some(
        (p) => p.name === "variableName",
      );

      const nodeData: Record<string, any> = { name: descriptor.displayName };
      if (hasVariableName) {
        const hasInitialTrigger = nodes.some(
          (node: Node) => node.type === NodeType.INITIAL,
        );
        const effectiveNodes = hasInitialTrigger
          ? nodes.filter((n: Node) => n.type !== NodeType.INITIAL)
          : nodes;
        nodeData.variableName = generateUniqueVariableName(
          descriptor.type,
          effectiveNodes,
        );
      }

      const newNode = {
        id: crypto.randomUUID(),
        data: nodeData,
        position,
        type: descriptor.type,
      };

      setNodes((prevNodes: Node[]) => {
        const hasInitialTrigger = prevNodes.some(
          (node: Node) => node.type === NodeType.INITIAL,
        );
        if (hasInitialTrigger) return [newNode];
        return [...prevNodes, newNode];
      });
    },
    [descriptors, isEditingAllowed, nodes, editor, setNodes],
  );
  const hasTrigger = useMemo(() => {
    return nodes.some(
      (node) =>
        node.type === NodeType.MANUAL_TRIGGER ||
        node.type === NodeType.WEBHOOK_TRIGGER ||
        node.type === NodeType.POLLING_TRIGGER ||
        node.type === NodeType.CRON_TRIGGER ||
        (node.type && node.type.includes("TRIGGER")),
    );
  }, [nodes]);

  const onPaneContextMenu = useCallback(
    (event: MouseEvent | React.MouseEvent) => {
      if (!isEditingAllowed) return;
      const ctxMenu = (window as any).__editorContextMenu;
      if (ctxMenu) {
        ctxMenu.handleCanvasContextMenu(event);
      }
    },
    [isEditingAllowed],
  );

  const onNodeContextMenu = useCallback(
    (event: MouseEvent | React.MouseEvent, node: Node) => {
      if (!isEditingAllowed) return;
      const ctxMenu = (window as any).__editorContextMenu;
      if (ctxMenu) {
        ctxMenu.handleNodeContextMenu(event, node);
      }
    },
    [isEditingAllowed],
  );

  const edgeTypes = useMemo(() => ({ smart: SmartEdge }), []);

  const nodesWithWarnings = useMemo(() => {
    const nameCounts = new Map<string, number>();
    nodes.forEach(n => {
      const varName = n.data?.variableName as string;
      if (varName && varName.trim()) {
        nameCounts.set(varName, (nameCounts.get(varName) || 0) + 1);
      }
    });

    return nodes.map(n => {
      const varName = n.data?.variableName as string;
      const hasWarning = varName ? nameCounts.get(varName)! > 1 : false;
      
      // Only create a new object if hasWarning actually changed compared to what's already in data
      if (n.data?.hasWarning !== hasWarning) {
        return {
          ...n,
          data: {
            ...n.data,
            hasWarning
          }
        };
      }
      return n;
    });
  }, [nodes]);

  return (
    <div className="w-full h-full flex-1 relative bg-slate-50/80 dark:bg-slate-950/80">
      <ReactFlow
        nodes={nodesWithWarnings}
        edges={edges}
        nodeTypes={nodeTypes}
        edgeTypes={edgeTypes}
        defaultEdgeOptions={{ type: "smart" }}
        onInit={onInit}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        onConnect={onConnect}
        onDragOver={onDragOver}
        onDrop={onDrop}
        onPaneContextMenu={onPaneContextMenu}
        onNodeContextMenu={onNodeContextMenu}
        nodesDraggable={isEditingAllowed}
        nodesConnectable={isEditingAllowed}
        elementsSelectable={isEditingAllowed}
        fitView
        snapGrid={[10, 10]}
        snapToGrid
        panOnDrag={[0]}
        panOnScroll
        selectionOnDrag={false}
        selectionKeyCode="Shift"
        multiSelectionKeyCode="Shift"
        deleteKeyCode="Delete"
        proOptions={{ hideAttribution: true }}
      >
        <Background variant={BackgroundVariant.Dots} gap={16} size={1} />
        <Controls />
        <MiniMap />
        <Panel position="top-right">
          <div className="flex items-center gap-2">
            <WorkflowImportExport workflowId={workflowId} />
            <AddNodeButton />
          </div>
        </Panel>
        {hasTrigger && (
          <Panel position="bottom-center">
            <ExecuteWorkflowButton workflowId={workflowId} />
          </Panel>
        )}
      </ReactFlow>
      <EditorContextMenu />
    </div>
  );
};
```

---

## `frontend/src/features/editor/components/execute-workflow-button.tsx`

```tsx
"use client";

import { Button } from "@/components/ui/button";
import { Play, Loader2, RefreshCw, Webhook, Clock } from "lucide-react";
import {
  useExecuteWorkflow,
  useUpdateWorkflow,
  useTestWebhook,
} from "@/features/workflows/hooks/use-workflows";
import { useAtomValue, useSetAtom } from "jotai";
import { editorAtom, nodesAtom, edgesAtom, activeExecutionIdAtom, editorModeAtom } from "../store/atoms";
import { useState, useMemo } from "react";

interface ExecuteWorkflowButtonProps {
  workflowId: string;
  disabled?: boolean;
  disabledReason?: string;
}

export const ExecuteWorkflowButton = ({
  workflowId,
  disabled = false,
  disabledReason,
}: ExecuteWorkflowButtonProps) => {
  const editor = useAtomValue(editorAtom);
  const nodes = useAtomValue(nodesAtom);
  const edges = useAtomValue(edgesAtom);
  const setActiveExecutionId = useSetAtom(activeExecutionIdAtom);
  const setEditorMode = useSetAtom(editorModeAtom);

  const executeWorkflow = useExecuteWorkflow();
  const testWebhook = useTestWebhook();
  const saveWorkflow = useUpdateWorkflow();
  const [showTooltip, setShowTooltip] = useState(false);

  // Identifica o tipo de trigger conectado no workflow
  const triggerType = useMemo(() => {
    const triggerNode = nodes.find(
      (node) =>
        node.type === "MANUAL_TRIGGER" ||
        node.type === "WEBHOOK_TRIGGER" ||
        node.type === "POLLING_TRIGGER" ||
        node.type === "CRON_TRIGGER" ||
        (node.type && node.type.includes("TRIGGER")),
    );
    return triggerNode?.type || "MANUAL_TRIGGER";
  }, [nodes]);

  const buttonConfig = useMemo(() => {
    switch (triggerType) {
      case "POLLING_TRIGGER":
        return {
          label: "Buscar Dados Agora",
          icon: RefreshCw,
          isTest: true,
          mode: "polling",
        };
      case "WEBHOOK_TRIGGER":
        return {
          label: "Escutar Webhook",
          icon: Webhook,
          isTest: true,
          mode: "webhook",
        };
      case "CRON_TRIGGER":
        return {
          label: "Executar Uma Vez",
          icon: Clock,
          isTest: true,
          mode: "cron",
        };
      default:
        return {
          label: "Executar Workflow",
          icon: Play,
          isTest: false,
          mode: "manual",
        };
    }
  }, [triggerType]);

  const handleExecute = async () => {
    if (disabled) return;

    const currentNodes = editor?.getNodes() || nodes;
    const currentEdges = editor?.getEdges() || edges;

    // Auto-save antes de executar
    try {
      await saveWorkflow.mutateAsync({
        id: workflowId,
        nodes: currentNodes,
        edges: currentEdges,
      });
    } catch {
      return;
    }

    try {
      let res: any;
      if (buttonConfig.mode === "webhook") {
        res = await testWebhook.mutateAsync({ id: workflowId });
      } else {
        res = await executeWorkflow.mutateAsync({
          id: workflowId,
          options: { test: buttonConfig.isTest },
        });
      }

      if (res?.execution_id) {
        setActiveExecutionId(res.execution_id);
        setEditorMode("EXECUTION_MODE");
      }
    } catch (err) {
      console.error("Falha ao iniciar teste:", err);
    }
  };

  const isPending =
    executeWorkflow.isPending || testWebhook.isPending || saveWorkflow.isPending;
  const IconComponent = buttonConfig.icon;

  return (
    <div className="relative">
      <Button
        size="sm"
        variant="outline"
        onClick={handleExecute}
        onMouseEnter={() => disabled && setShowTooltip(true)}
        onMouseLeave={() => setShowTooltip(false)}
        disabled={disabled || isPending}
        className="cursor-pointer border-emerald-500/30 text-emerald-600 hover:bg-emerald-500/10 hover:text-emerald-700 disabled:opacity-50 disabled:cursor-not-allowed disabled:border-muted-foreground/30 disabled:text-muted-foreground disabled:hover:bg-transparent"
      >
        {isPending ? (
          <Loader2 className="size-4 animate-spin" />
        ) : (
          <IconComponent className="size-4 fill-emerald-600/20 text-emerald-600 disabled:fill-muted-foreground" />
        )}
        {buttonConfig.label}
      </Button>
      {disabled && showTooltip && disabledReason && (
        <div className="absolute top-full mt-2 left-1/2 -translate-x-1/2 px-3 py-2 bg-popover border border-border rounded-lg shadow-lg text-xs text-muted-foreground whitespace-nowrap z-50">
          {disabledReason}
          <div className="absolute -top-1 left-1/2 -translate-x-1/2 w-2 h-2 bg-popover border-l border-t border-border rotate-45" />
        </div>
      )}
    </div>
  );
};
```

---

## `frontend/src/features/editor/components/expression-editor-modal.tsx`

```tsx
"use client";

import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { useAtomValue } from "jotai";
import { nodeIODataAtom, nodesAtom } from "../store/atoms";
import { Badge } from "@/components/ui/badge";
import { ScrollArea } from "@/components/ui/scroll-area";
import { ChevronRight, ChevronDown } from "lucide-react";
import { useState, useRef, useEffect, useMemo } from "react";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import Editor from "@monaco-editor/react";
import { setupAutoyetuMonaco, COMMON_MONACO_OPTIONS } from "@/lib/monaco-theme";
import { useAppTheme } from "@/lib/theme-store";

interface ExpressionEditorModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  value: string;
  onChange: (value: string) => void;
  title?: string;
}

// Client-side evaluator to render live Result Preview
function evaluatePreview(templateStr: any, nodes: any[], ioData: Record<string, any>): string {
  if (!templateStr) return "";

  let str = templateStr;
  if (typeof str !== "string") {
    if (typeof str === "object" && str !== null) {
      try {
        str = JSON.stringify(str, null, 2);
      } catch {
        str = String(str);
      }
    } else {
      str = String(str);
    }
  }

  if (!str.includes("{{")) return str;

  // Build context object map from current canvas nodes
  const context: Record<string, any> = {};
  nodes.forEach((n) => {
    const varName = (n.data?.variableName as string) || n.data?.name || n.type;
    const rawOutput = ioData[n.id]?.output;
    let nodeOutput = rawOutput && varName && rawOutput[varName] ? rawOutput[varName] : rawOutput;
    
    if (!nodeOutput) {
      // Mock data fallback for preview if workflow hasn't executed yet
      nodeOutput = {
        httpResponse: { statusCode: 200, data: { id: 1, title: "Sample Item" } },
        body: { id: 1, status: "success" },
        statusCode: 200,
        status: "success",
        data: { example: "value" },
      };
    }
    context[varName] = nodeOutput;
  });

  const getByPath = (obj: any, pathStr: string) => {
    const parts = pathStr.trim().split(".").filter(Boolean);
    let curr = obj;
    for (const p of parts) {
      if (curr && typeof curr === "object" && p in curr) {
        curr = curr[p];
      } else {
        return undefined;
      }
    }
    return curr;
  };

  try {
    return str.replace(/\{\{\s*([\s\S]*?)\s*\}\}/g, (_: string, rawExpr: string) => {
      const expr = rawExpr.trim();
      if (!expr) return "";

      if (expr.startsWith("add ") || expr.startsWith("sub ") || expr.startsWith("mul ") || expr.startsWith("div ")) {
        const parts = expr.split(/\s+/);
        const op = parts[0];
        const arg1Str = parts[1] || "";
        const arg2Str = parts[2] || "";

        const val1 = !isNaN(Number(arg1Str)) ? Number(arg1Str) : Number(getByPath(context, arg1Str) ?? 0);
        const val2 = !isNaN(Number(arg2Str)) ? Number(arg2Str) : Number(getByPath(context, arg2Str) ?? 0);

        let res = 0;
        if (op === "add") res = val1 + val2;
        else if (op === "sub") res = val1 - val2;
        else if (op === "mul") res = val1 * val2;
        else if (op === "div") res = val2 !== 0 ? val1 / val2 : 0;

        return String(res);
      }

      if (expr.startsWith("json ")) {
        const targetPath = expr.slice(5).trim();
        const val = getByPath(context, targetPath);
        return val !== undefined ? JSON.stringify(val, null, 2) : `[undefined: ${targetPath}]`;
      }
      if (expr.startsWith("toUpper ") || expr.startsWith("upper ")) {
        const targetPath = expr.replace(/^(toUpper|upper)\s+/, "").trim();
        const val = getByPath(context, targetPath);
        return val !== undefined ? String(val).toUpperCase() : "";
      }
      if (expr.startsWith("toLower ") || expr.startsWith("lower ")) {
        const targetPath = expr.replace(/^(toLower|lower)\s+/, "").trim();
        const val = getByPath(context, targetPath);
        return val !== undefined ? String(val).toLowerCase() : "";
      }

      const val = getByPath(context, expr);
      if (val === undefined) {
        return `{{${expr}}}`;
      }
      if (typeof val === "object" && val !== null) {
        return JSON.stringify(val);
      }
      return String(val);
    });
  } catch (err) {
    return "[Error evaluating expression]";
  }
}

// Helper to extract nested properties from node output or default fallback schema
function getNodeProperties(targetNode: any, subpath: string[], ioDataRecord: any) {
  const props: { key: string; type?: string }[] = [];
  const added = new Set<string>();

  const addProp = (key: string, type?: string) => {
    if (!added.has(key)) {
      added.add(key);
      props.push({ key, type });
    }
  };

  // 1. Check if ioData has output for this node
  let output = ioDataRecord[targetNode.id]?.output;
  const varName = targetNode.data?.variableName as string;

  // Unwrap outer variableName object wrapper if present
  if (output && typeof output === "object" && varName && output[varName]) {
    output = output[varName];
  }

  if (output && typeof output === "object") {
    let current: any = output;
    for (const p of subpath) {
      if (current && typeof current === "object" && p in current) {
        current = current[p];
      } else {
        current = null;
        break;
      }
    }
    if (current && typeof current === "object" && !Array.isArray(current)) {
      Object.keys(current).forEach((k) => {
        const val = current[k];
        const valType = Array.isArray(val) ? "array" : typeof val;
        addProp(k, valType);
      });
    }
  }

  // 2. Default fallback schema properties if no props added from live output
  if (props.length === 0) {
    const nodeType = targetNode.type;
    const subpathStr = subpath.join(".");

    if (nodeType === "HTTP_REQUEST") {
      if (subpathStr === "" || subpathStr === "httpResponse") {
        addProp("data", "object");
        addProp("statusCode", "number");
        addProp("headers", "object");
        addProp("body", "object");
        addProp("error", "boolean");
        addProp("errorMessage", "string");
        if (subpathStr === "") addProp("httpResponse", "object");
      }
    } else if (nodeType === "WEBHOOK_TRIGGER") {
      if (subpathStr === "") {
        addProp("body", "object");
        addProp("headers", "object");
        addProp("query", "object");
        addProp("method", "string");
      }
    } else if (nodeType === "POLLING_TRIGGER" || nodeType === "CRON_TRIGGER") {
      if (subpathStr === "") {
        addProp("timestamp", "string");
        addProp("data", "object");
      }
    } else {
      if (subpathStr === "") {
        addProp("data", "object");
        addProp("status", "string");
        addProp("error", "boolean");
      }
    }
  }

  return props;
}

// Recursive component to render a tree of variables
const VariableNode = ({
  label,
  value,
  onSelect,
  depth = 0,
}: {
  label: string;
  value: any;
  onSelect: (path: string) => void;
  depth?: number;
}) => {
  const [expanded, setExpanded] = useState(false);
  const isObject =
    value !== null && typeof value === "object" && !Array.isArray(value);
  const isArray = Array.isArray(value);
  const isExpandable = isObject || isArray;

  const handleSelect = (e: React.MouseEvent) => {
    e.stopPropagation();
    onSelect(label);
  };

  return (
    <div
      className="flex flex-col w-full text-sm font-mono"
      style={{ paddingLeft: `${depth * 12}px` }}
    >
      <div
        className="flex items-center group py-1 px-2 hover:bg-muted/50 rounded-md cursor-pointer"
        onClick={() => isExpandable && setExpanded(!expanded)}
      >
        <span className="w-4 h-4 mr-1 flex items-center justify-center text-muted-foreground">
          {isExpandable &&
            (expanded ? <ChevronDown size={14} /> : <ChevronRight size={14} />)}
        </span>
        <span className="text-primary truncate flex-1">{label.split(".").pop()}</span>
        <Button
          variant="ghost"
          size="sm"
          className="h-6 px-2 text-xs opacity-0 group-hover:opacity-100 transition-opacity"
          onClick={handleSelect}
        >
          Add
        </Button>
      </div>

      {expanded && isObject && (
        <div className="flex flex-col mt-1">
          {Object.entries(value).map(([k, v]) => (
            <VariableNode
              key={k}
              label={`${label}.${k}`}
              value={v}
              onSelect={onSelect}
              depth={depth + 1}
            />
          ))}
        </div>
      )}

      {expanded && isArray && value.length > 0 && (
        <div className="flex flex-col mt-1">
          <VariableNode
            label={`${label}[0]`}
            value={value[0]}
            onSelect={onSelect}
            depth={depth + 1}
          />
          {value.length > 1 && (
            <div className="px-2 py-1 text-xs text-muted-foreground ml-4">
              ... and {value.length - 1} more items
            </div>
          )}
        </div>
      )}
    </div>
  );
};

export const ExpressionEditorModal = ({
  open,
  onOpenChange,
  value,
  onChange,
  title = "Expression Editor",
}: ExpressionEditorModalProps) => {
  const ioData = useAtomValue(nodeIODataAtom);
  const nodes = useAtomValue(nodesAtom);
  const { monacoThemeName } = useAppTheme();

  const editorRef = useRef<any>(null);
  const providerRef = useRef<any>(null);
  const nodesRef = useRef(nodes);
  const ioDataRef = useRef(ioData);

  const formattedValue = useMemo(() => {
    if (typeof value === "string") return value;
    if (typeof value === "object" && value !== null) {
      try {
        return JSON.stringify(value, null, 2);
      } catch {
        return String(value);
      }
    }
    return value ? String(value) : "";
  }, [value]);

  useEffect(() => {
    nodesRef.current = nodes;
  }, [nodes]);

  useEffect(() => {
    ioDataRef.current = ioData;
  }, [ioData]);

  useEffect(() => {
    return () => {
      if (providerRef.current) {
        providerRef.current.dispose();
      }
    };
  }, []);

  const previewResult = useMemo(
    () => evaluatePreview(formattedValue, nodes, ioData),
    [formattedValue, nodes, ioData]
  );

  const handleAddVariable = (path: string) => {
    const expr = `{{ ${path} }}`;
    if (editorRef.current) {
      const selection = editorRef.current.getSelection();
      const id = { major: 1, minor: 1 };
      const op = { identifier: id, range: selection, text: expr, forceMoveMarkers: true };
      editorRef.current.executeEdits("my-source", [op]);
      editorRef.current.focus();
    } else {
      const newValue = formattedValue ? `${formattedValue} ${expr}` : expr;
      onChange(newValue);
    }
  };

  const handleEditorDidMount = (editor: any, monaco: any) => {
    editorRef.current = editor;

    if (!providerRef.current) {
      const completionProvider = {
        triggerCharacters: ["{", ".", "$", " ", "(", "["],
        provideCompletionItems: async function (model: any, position: any) {
          const textUntilPosition = model.getValueInRange({
            startLineNumber: position.lineNumber,
            startColumn: 1,
            endLineNumber: position.lineNumber,
            endColumn: position.column,
          });

          const currentLang = model.getLanguageId();
          const inTemplateMatch = textUntilPosition.match(/\{\{([^{}]*)$/);
          
          // In expr mode, allow completions anywhere; in go mode, allow inside {{ ... }}
          if (currentLang !== "expr" && !inTemplateMatch) {
            return { suggestions: [] };
          }

          const word = model.getWordUntilPosition(position);
          const range = {
            startLineNumber: position.lineNumber,
            endLineNumber: position.lineNumber,
            startColumn: word.startColumn,
            endColumn: word.endColumn,
          };

          const suggestions: any[] = [];

          // Add top-level variables and nested fields dynamically
          const currentNodes = nodesRef.current;
          const currentIOData = ioDataRef.current;

          currentNodes.forEach((n) => {
            const varName: string = String(
              (n.data?.variableName as string) || (n.data?.name as string) || n.type,
            );

            suggestions.push({
              label: varName,
              kind: monaco.languages.CompletionItemKind.Variable,
              insertText: varName,
              detail: `Node output variable (${n.type})`,
              documentation: `Access output of node ${n.data?.name || n.type}`,
              range,
            });
          });

          // Standard functions autocomplete
          const helperFuncs = [
            { name: "json", sig: "json .data", desc: "Converts data to JSON string" },
            { name: "toUpper", sig: "toUpper .str", desc: "Converts string to uppercase" },
            { name: "toLower", sig: "toLower .str", desc: "Converts string to lowercase" },
            { name: "add", sig: "add a b", desc: "Adds two numbers" },
            { name: "sub", sig: "sub a b", desc: "Subtracts b from a" },
            { name: "mul", sig: "mul a b", desc: "Multiplies two numbers" },
            { name: "div", sig: "div a b", desc: "Divides a by b" },
          ];

          helperFuncs.forEach((fn) => {
            suggestions.push({
              label: fn.name,
              kind: monaco.languages.CompletionItemKind.Function,
              insertText: fn.name,
              detail: fn.sig,
              documentation: fn.desc,
              range,
            });
          });

          return { suggestions };
        },
      };

      const p1 = monaco.languages.registerCompletionItemProvider("expr", completionProvider);
      const p2 = monaco.languages.registerCompletionItemProvider("go", completionProvider);
      providerRef.current = {
        dispose: () => {
          p1.dispose();
          p2.dispose();
        },
      };
    }
  };

  // Only stop propagation for Space key to prevent canvas panning while preserving Enter/Backspace Monaco actions
  const handleStopSpaceOnly = (e: React.KeyboardEvent) => {
    if (e.key === " " || e.code === "Space") {
      e.stopPropagation();
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        className="w-[95vw] md:max-w-4xl h-[90vh] md:h-[80vh] flex flex-col p-0 overflow-hidden gap-0"
        onKeyDown={handleStopSpaceOnly}
      >
        <DialogHeader className="p-4 border-b shrink-0">
          <DialogTitle className="flex items-center gap-2">
            {title}
            <Badge variant="secondary">Go Template</Badge>
          </DialogTitle>
        </DialogHeader>

        <div className="flex flex-col md:flex-row flex-1 overflow-hidden">
          {/* Left Sidebar: Variable Tree Grouped by Node */}
          <div className="w-full md:w-1/3 border-b md:border-b-0 md:border-r bg-muted/20 flex flex-col h-[35%] md:h-full shrink-0">
            <div className="p-3 border-b text-xs font-semibold text-muted-foreground uppercase tracking-wider">
              Available Node Variables
            </div>
            <ScrollArea className="flex-1">
              <div className="p-2 flex flex-col gap-3">
                {nodes.length === 0 ? (
                  <div className="text-sm text-muted-foreground p-4 text-center">
                    No nodes available in workflow.
                  </div>
                ) : (
                  nodes.map((n) => {
                    const varName: string = String(
                      (n.data?.variableName as string) || (n.data?.name as string) || n.type,
                    );
                    const rawOutput = (ioData as Record<string, any>)[n.id]?.output;
                    const nodeOutput =
                      rawOutput && typeof rawOutput === "object" && varName in rawOutput
                        ? (rawOutput as Record<string, any>)[varName]
                        : rawOutput || {
                            httpResponse: { data: {}, statusCode: 200 },
                          };

                    return (
                      <div
                        key={n.id}
                        className="border rounded-md p-2 bg-background/50 space-y-1"
                      >
                        <div className="flex items-center justify-between text-xs font-semibold text-primary px-1">
                          <span>{varName}</span>
                          <span className="font-mono text-[10px] text-muted-foreground">
                            {n.id.slice(0, 8)}...
                          </span>
                        </div>
                        <VariableNode
                          label={varName}
                          value={nodeOutput}
                          onSelect={handleAddVariable}
                        />
                      </div>
                    );
                  })
                )}
              </div>
            </ScrollArea>
          </div>

          {/* Right Area: Code Editor */}
          <div className="w-full md:w-2/3 flex flex-col p-4 bg-background flex-1 md:h-full min-h-0 overflow-y-auto">
            <div className="flex-1 flex flex-col gap-2">
              <label className="text-sm font-medium">Expression Code</label>
              <div
                className="flex-1 border rounded-md overflow-hidden"
                onKeyDown={handleStopSpaceOnly}
              >
                <Editor
                  height="100%"
                  defaultLanguage="expr"
                  value={formattedValue}
                  onChange={(val) => onChange(val || "")}
                  beforeMount={setupAutoyetuMonaco}
                  onMount={handleEditorDidMount}
                  theme={monacoThemeName}
                  options={{
                    ...COMMON_MONACO_OPTIONS,
                    minimap: { enabled: false },
                    wordWrap: "on",
                    formatOnPaste: true,
                    suggestOnTriggerCharacters: true,
                    quickSuggestions: { other: true, comments: true, strings: true },
                    acceptSuggestionOnEnter: "on",
                    tabCompletion: "on",
                  }}
                />
              </div>
            </div>

            {/* Live Result Preview */}
            <div className="mt-4 shrink-0 bg-muted/30 p-4 rounded-lg border">
              <label className="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-2 flex items-center justify-between">
                <span>Result Preview</span>
                <Badge variant="outline" className="text-[10px] bg-emerald-500/10 text-emerald-500 border-emerald-500/20">
                  Live
                </Badge>
              </label>
              <div className="font-mono text-sm min-h-12.5 max-h-30 overflow-y-auto p-3 bg-background/80 rounded border text-foreground whitespace-pre-wrap break-all">
                {typeof previewResult === "string"
                  ? previewResult
                  : JSON.stringify(previewResult, null, 2) || (
                  <span className="text-muted-foreground italic text-xs">
                    Insira uma expressão (ex: {"{{ httpRequest1.httpResponse.statusCode }}"}) para ver o resultado em tempo real.
                  </span>
                )}
              </div>
            </div>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  );
};
```

---

## `frontend/src/features/editor/components/node-icon-helper.tsx`

```tsx
import React from "react";
import {
  Zap,
  Box,
  Webhook,
  Globe,
  MousePointer,
  Sparkles,
  MessageCircle,
  Hash,
  FileText,
  GitBranch,
  GitCommit,
  Repeat,
  GitMerge,
  GitPullRequest,
  Workflow,
  Bot,
  Code,
  Database,
  Mail,
  Clock,
  Calendar,
  Layers,
  Filter,
  Shield,
  User,
  Users,
  HelpCircle,
  Settings,
  CheckCircle,
  Play,
  Cpu,
  Terminal,
  type LucideIcon,
} from "lucide-react";

const LUCIDE_ICON_MAP: Record<string, LucideIcon> = {
  zap: Zap,
  box: Box,
  webhook: Webhook,
  globe: Globe,
  "mouse-pointer": MousePointer,
  sparkles: Sparkles,
  "message-circle": MessageCircle,
  hash: Hash,
  "file-text": FileText,
  "git-branch": GitBranch,
  "git-commit": GitCommit,
  repeat: Repeat,
  "git-merge": GitMerge,
  "git-pull-request": GitPullRequest,
  workflow: Workflow,
  bot: Bot,
  code: Code,
  database: Database,
  mail: Mail,
  clock: Clock,
  calendar: Calendar,
  layers: Layers,
  filter: Filter,
  shield: Shield,
  user: User,
  users: Users,
  "help-circle": HelpCircle,
  settings: Settings,
  "check-circle": CheckCircle,
  play: Play,
  cpu: Cpu,
  terminal: Terminal,
};

interface NodeIconProps {
  icon?: string;
  className?: string;
  alt?: string;
  fallbackIcon?: LucideIcon;
}

export function NodeIcon({
  icon,
  className = "size-4",
  alt = "icon",
  fallbackIcon = Box,
}: NodeIconProps) {
  if (!icon) {
    const Fallback = fallbackIcon;
    return <Fallback className={className} />;
  }

  // Render <img src={icon} /> if it starts with "/" or "http"
  if (icon.startsWith("/") || icon.startsWith("http")) {
    return (
      <img
        src={icon}
        alt={alt}
        className={`${className} object-contain rounded-xs shrink-0`}
      />
    );
  }

  // Otherwise assume Lucide icon
  const IconComponent = LUCIDE_ICON_MAP[icon.toLowerCase()] || fallbackIcon;
  return <IconComponent className={`${className} shrink-0`} />;
}
```

---

## `frontend/src/features/editor/components/node-io-panel.tsx`

```tsx
import { useState } from "react";
import { CopyIcon, CheckIcon, Maximize2, Minimize2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import Editor from "@monaco-editor/react";
import { setupAutoyetuMonaco, COMMON_MONACO_OPTIONS } from "@/lib/monaco-theme";
import { useAppTheme } from "@/lib/theme-store";

interface NodeIOPanelProps {
  data: any;
  emptyMessage?: string;
}

type ViewMode = "json" | "table";

/**
 * NodeIOPanel — Displays node input or output data with JSON and Table views.
 * Used inside NodeSettingsPanel tabs.
 */
export function NodeIOPanel({ data, emptyMessage }: NodeIOPanelProps) {
  const { monacoThemeName } = useAppTheme();
  const [viewMode, setViewMode] = useState<ViewMode>("json");
  const [copied, setCopied] = useState(false);
  const [isMaximized, setIsMaximized] = useState(false);

  if (!data) {
    return (
      <div className="flex flex-col items-center justify-center py-12 text-muted-foreground">
        <p className="text-sm text-center px-4">
          {emptyMessage || "No data available."}
        </p>
      </div>
    );
  }

  const jsonString = JSON.stringify(data, null, 2);

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(jsonString);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // Fallback ignored
    }
  };

  return (
    <div className="space-y-3">
      {/* View Mode Toggle + Copy */}
      <div className="flex items-center justify-between">
        <div className="flex rounded-md border text-xs">
          <button
            type="button"
            onClick={() => setViewMode("json")}
            className={`px-3 py-1.5 cursor-pointer transition-colors ${
              viewMode === "json"
                ? "bg-primary text-primary-foreground"
                : "hover:bg-accent"
            }`}
          >
            JSON
          </button>
          <button
            type="button"
            onClick={() => setViewMode("table")}
            className={`px-3 py-1.5 cursor-pointer transition-colors ${
              viewMode === "table"
                ? "bg-primary text-primary-foreground"
                : "hover:bg-accent"
            }`}
          >
            Table
          </button>
        </div>
        <div className="flex items-center gap-1">
          {viewMode === "json" && (
            <Button
              variant="ghost"
              size="icon"
              onClick={() => setIsMaximized((prev) => !prev)}
              className="h-8 w-8"
              title={isMaximized ? "Minimizar Editor" : "Maximizar Editor"}
            >
              {isMaximized ? (
                <Minimize2 className="h-3.5 w-3.5" />
              ) : (
                <Maximize2 className="h-3.5 w-3.5" />
              )}
            </Button>
          )}
          <Button variant="ghost" size="icon" onClick={handleCopy} className="h-8 w-8">
            {copied ? (
              <CheckIcon className="h-3.5 w-3.5 text-emerald-500" />
            ) : (
              <CopyIcon className="h-3.5 w-3.5" />
            )}
          </Button>
        </div>
      </div>

      {/* JSON View */}
      {viewMode === "json" && (
        <div
          className={cn(
            "border rounded-lg overflow-hidden bg-muted/20 transition-all duration-200",
            isMaximized
              ? "fixed inset-4 z-50 bg-background shadow-2xl flex flex-col p-2"
              : "h-[320px]",
          )}
        >
          <Editor
            height="100%"
            defaultLanguage="json"
            value={jsonString}
            theme={monacoThemeName}
            beforeMount={setupAutoyetuMonaco}
            options={{
              ...COMMON_MONACO_OPTIONS,
              readOnly: true,
              minimap: { enabled: false },
              wordWrap: "on",
              folding: true,
              lineNumbersMinChars: 3,
              scrollBeyondLastLine: false,
              domReadOnly: true,
            }}
          />
        </div>
      )}

      {/* Table View */}
      {viewMode === "table" && <TableView data={data} />}
    </div>
  );
}

// ── Table View ─────────────────────────────────────────────────

function TableView({ data }: { data: any }) {
  // If data is an array of objects
  if (Array.isArray(data) && data.length > 0 && typeof data[0] === "object") {
    const keys = Array.from(
      new Set(data.flatMap((item: any) => Object.keys(item))),
    );
    return (
      <div className="overflow-auto max-h-[60vh] rounded-lg border">
        <table className="w-full text-xs">
          <thead className="bg-muted">
            <tr>
              {keys.map((key) => (
                <th
                  key={key}
                  className="px-3 py-2 text-left font-medium text-muted-foreground whitespace-nowrap"
                >
                  {key}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {data.map((item: any, i: number) => (
              <tr key={i} className="border-t">
                {keys.map((key) => (
                  <td key={key} className="px-3 py-2 whitespace-nowrap">
                    {formatCellValue(item[key])}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    );
  }

  // If data is a flat object, show key-value table
  if (typeof data === "object" && data !== null && !Array.isArray(data)) {
    return (
      <div className="overflow-auto max-h-[60vh] rounded-lg border">
        <table className="w-full text-xs">
          <thead className="bg-muted">
            <tr>
              <th className="px-3 py-2 text-left font-medium text-muted-foreground">
                Key
              </th>
              <th className="px-3 py-2 text-left font-medium text-muted-foreground">
                Value
              </th>
            </tr>
          </thead>
          <tbody>
            {Object.entries(data).map(([key, value]) => (
              <tr key={key} className="border-t">
                <td className="px-3 py-2 font-mono font-medium whitespace-nowrap">
                  {key}
                </td>
                <td className="px-3 py-2 break-all">
                  {formatCellValue(value)}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    );
  }

  // Fallback: just show as JSON
  return (
    <pre className="p-3 bg-muted rounded-lg text-xs font-mono overflow-auto max-h-[60vh]">
      {JSON.stringify(data, null, 2)}
    </pre>
  );
}

function formatCellValue(value: any): string {
  if (value === null || value === undefined) return "—";
  if (typeof value === "object") return JSON.stringify(value);
  return String(value);
}
```

---

## `frontend/src/features/editor/components/node-selector.tsx`

```tsx
"use client";

import { useReactFlow } from "@xyflow/react";
import { useCallback, useState } from "react";
import { toast } from "sonner";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet";
import { Input } from "@/components/ui/input";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { NodeType } from "@/features/workflows/types/workflow.types";
import {
  useNodeDescriptors,
  useNodeHierarchy,
  useSearchNodeTypes,
} from "../hooks/use-node-descriptors";
import type {
  NodeDescriptor,
  GroupWithNodes,
  IntegrationWithGroups,
  RootCategoryWithIntegrations,
} from "../types/node-descriptor.types";
import { generateUniqueVariableName } from "../utils/naming";
import { useNavigate } from "@tanstack/react-router";
import { NodeIcon } from "./node-icon-helper";
import {
  Search,
  X,
  ChevronRight,
  ArrowLeft,
  Layers,
  Plus,
} from "lucide-react";

interface NodeSelectorProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  children: React.ReactNode;
}

export function NodeSelector({
  open,
  onOpenChange,
  children,
}: NodeSelectorProps) {
  const navigate = useNavigate();
  const { setNodes, getNodes, screenToFlowPosition } = useReactFlow();
  const { data: descriptors } = useNodeDescriptors();
  const { data: hierarchyData, isLoading: isLoadingHierarchy } = useNodeHierarchy();

  const [searchQuery, setSearchQuery] = useState("");
  const { data: searchResults, isLoading: isLoadingSearch } = useSearchNodeTypes(searchQuery);

  // Drill-down navigation stack with animation direction
  const [selectedRootCategory, setSelectedRootCategory] = useState<RootCategoryWithIntegrations | null>(null);
  const [selectedIntegration, setSelectedIntegration] = useState<IntegrationWithGroups | null>(null);
  const [navDirection, setNavDirection] = useState<"forward" | "backward">("forward");

  const rootCategories = hierarchyData?.hierarchy?.rootCategories ?? [];

  const handleOpenChange = (isOpen: boolean) => {
    if (!isOpen) {
      // Reset stack on close
      setSearchQuery("");
      setSelectedRootCategory(null);
      setSelectedIntegration(null);
      setNavDirection("forward");
    }
    onOpenChange(isOpen);
  };

  const handleSelectRootCategory = (rootCat: RootCategoryWithIntegrations) => {
    setNavDirection("forward");
    setSelectedRootCategory(rootCat);
  };

  const handleSelectIntegration = (integ: IntegrationWithGroups) => {
    const allNodes = integ.groups?.flatMap((g) => g.nodes) ?? [];

    if (allNodes.length === 1 && !integ.isComingSoon) {
      handleNodeSelect(allNodes[0]);
      return;
    }

    setNavDirection("forward");
    setSelectedIntegration(integ);
  };

  const handleBack = () => {
    setNavDirection("backward");
    if (selectedIntegration) {
      setSelectedIntegration(null);
    } else if (selectedRootCategory) {
      setSelectedRootCategory(null);
    }
  };

  const handleNodeSelect = useCallback(
    (descriptor: NodeDescriptor) => {
      if (descriptor.comingSoon) {
        toast.info(`O nó "${descriptor.displayName}" estará disponível em breve!`);
        return;
      }

      // Restrict to max 1 MANUAL_TRIGGER per workflow
      if (descriptor.type === NodeType.MANUAL_TRIGGER) {
        const nodes = getNodes();
        const hasManualTrigger = nodes.some(
          (node) => node.type === NodeType.MANUAL_TRIGGER,
        );
        if (hasManualTrigger) {
          toast.error("Apenas 1 Manual Trigger é permitido por workflow");
          return;
        }
      }

      setNodes((nodes) => {
        const hasInitialTrigger = nodes.some(
          (node) => node.type === NodeType.INITIAL,
        );

        const centerX = window.innerWidth / 2;
        const centerY = window.innerHeight / 2;

        const flowPosition = screenToFlowPosition({
          x: centerX + (Math.random() - 0.5) * 200,
          y: centerY + (Math.random() - 0.5) * 200,
        });

        const hasVariableName = descriptor.properties?.some(
          (p) => p.name === "variableName",
        );

        const nodeData: Record<string, any> = { name: descriptor.displayName };
        if (hasVariableName) {
          const effectiveNodes = hasInitialTrigger
            ? nodes.filter((n) => n.type !== NodeType.INITIAL)
            : nodes;
          nodeData.variableName = generateUniqueVariableName(
            descriptor.type,
            effectiveNodes,
          );
        }

        const newNode = {
          id: crypto.randomUUID(),
          data: nodeData,
          position: flowPosition,
          type: descriptor.type,
        };

        if (hasInitialTrigger) {
          return [newNode];
        }

        return [...nodes, newNode];
      });

      handleOpenChange(false);
    },
    [setNodes, getNodes, screenToFlowPosition],
  );

  const isSearching = searchQuery.trim().length > 0;

  // Header Title & Subtitle based on drill-down level
  let headerTitle = "Adicionar Nó";
  let headerSubTitle = "Explore os nós disponíveis por categoria ou pesquise diretamente.";

  if (selectedIntegration) {
    headerTitle = formatDisplayName(selectedIntegration.displayName);
    headerSubTitle = "Selecione uma ação para adicionar ao fluxo.";
  } else if (selectedRootCategory) {
    headerTitle = formatDisplayName(selectedRootCategory.displayName);
    headerSubTitle = "Selecione uma integração ou grupo.";
  }

  return (
    <Sheet open={open} onOpenChange={handleOpenChange}>
      <SheetTrigger render={children as React.ReactElement} />
      <SheetContent side="right" className="w-full sm:max-w-md p-0 flex flex-col h-full bg-background border-l shadow-2xl">
        {/* Submenu Header with Back Button */}
        <SheetHeader className="p-4 border-b shrink-0 space-y-3 bg-muted/20">
          <div className="flex items-center gap-2">
            {(selectedRootCategory || selectedIntegration) && !isSearching && (
              <Button
                variant="ghost"
                size="icon"
                onClick={handleBack}
                className="size-8 hover:bg-muted shrink-0 text-foreground"
              >
                <ArrowLeft className="size-4" />
              </Button>
            )}

            <div className="min-w-0 flex-1">
              <SheetTitle className="text-base font-bold truncate">
                {headerTitle}
              </SheetTitle>
              <SheetDescription className="text-xs text-muted-foreground truncate">
                {headerSubTitle}
              </SheetDescription>
            </div>
          </div>

          <div className="relative">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 size-4 text-muted-foreground" />
            <Input
              placeholder="Pesquisar nós ou integrações..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="pl-9 pr-8 h-9 text-sm font-sans"
            />
            {searchQuery && (
              <button
                type="button"
                onClick={() => setSearchQuery("")}
                className="absolute right-2.5 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
              >
                <X className="size-4" />
              </button>
            )}
          </div>
        </SheetHeader>

        {/* Submenu Content Area */}
        <div className="flex-1 overflow-y-auto p-3">
          {isSearching ? (
            /* Search Results (Flat List) */
            <div className="space-y-2 animate-in fade-in duration-200">
              <div className="text-xs font-semibold text-muted-foreground uppercase tracking-wider px-2 py-1 flex items-center justify-between">
                <span>Resultados da Pesquisa</span>
                <Badge variant="outline" className="text-[10px]">
                  {searchResults?.length ?? 0}
                </Badge>
              </div>

              {isLoadingSearch ? (
                <div className="p-8 text-center text-sm text-muted-foreground animate-pulse">
                  A pesquisar nós...
                </div>
              ) : searchResults && searchResults.length > 0 ? (
                <div className="space-y-1">
                  {searchResults.map((node) => (
                    <NodeItem
                      key={node.type}
                      node={node}
                      onClick={() => handleNodeSelect(node)}
                    />
                  ))}
                </div>
              ) : (
                <div className="p-8 text-center space-y-2">
                  <p className="text-sm text-muted-foreground">
                    Nenhum nó encontrado para "{searchQuery}".
                  </p>
                </div>
              )}
            </div>
          ) : isLoadingHierarchy ? (
            <div className="p-8 text-center text-sm text-muted-foreground animate-pulse">
              A carregar categorias...
            </div>
          ) : selectedIntegration ? (
            /* Level 2 View: Action Groups and Nodes for Selected Integration */
            <div
              key={selectedIntegration.id}
              className={`space-y-4 animate-in fade-in ${
                navDirection === "forward"
                  ? "slide-in-from-right-6"
                  : "slide-in-from-left-6"
              } duration-200 ease-out`}
            >
              {selectedIntegration.groups.map((group) => (
                <ActionGroupList
                  key={group.id}
                  group={group}
                  hideHeader={selectedIntegration.groups.length === 1}
                  onNodeSelect={handleNodeSelect}
                />
              ))}
            </div>
          ) : selectedRootCategory ? (
            /* Level 1 View: Integrations list inside selected Root Category */
            <div
              key={selectedRootCategory.id}
              className={`space-y-1.5 animate-in fade-in ${
                navDirection === "forward"
                  ? "slide-in-from-right-6"
                  : "slide-in-from-left-6"
              } duration-200 ease-out`}
            >
              {selectedRootCategory.integrations.length > 0 ? (
                selectedRootCategory.integrations.map((integration) => (
                  <IntegrationSubmenuItem
                    key={integration.id}
                    integration={integration}
                    onClick={() => handleSelectIntegration(integration)}
                  />
                ))
              ) : (
                <div className="p-6 text-center space-y-3 border border-dashed rounded-lg bg-card/40 my-4">
                  <p className="text-xs text-muted-foreground">
                    Nenhum nó customizado criado nesta organização.
                  </p>
                  <Button
                    size="sm"
                    variant="outline"
                    className="text-xs gap-1.5"
                    onClick={() => {
                      onOpenChange(false);
                      navigate({ to: "/custom-nodes/new" });
                    }}
                  >
                    <Plus className="size-3.5" />
                    Criar Custom Node
                  </Button>
                </div>
              )}
            </div>
          ) : rootCategories.length > 0 ? (
            /* Level 0 View: Root Categories List */
            <div
              key="root-view"
              className={`space-y-1.5 animate-in fade-in ${
                navDirection === "backward"
                  ? "slide-in-from-left-6"
                  : "slide-in-from-right-6"
              } duration-200 ease-out`}
            >
              {rootCategories.map((rootCat) => (
                <RootCategorySubmenuItem
                  key={rootCat.id}
                  rootCategory={rootCat}
                  onClick={() => handleSelectRootCategory(rootCat)}
                />
              ))}
            </div>
          ) : (
            /* Fallback if hierarchy API returns empty */
            <FallbackFlatList
              descriptors={descriptors ?? []}
              onNodeSelect={handleNodeSelect}
            />
          )}
        </div>
      </SheetContent>
    </Sheet>
  );
}

function formatDisplayName(str: string): string {
  if (!str) return "";
  if (!str.includes("_")) return str;
  return str
    .split("_")
    .map((w) => w.charAt(0).toUpperCase() + w.slice(1).toLowerCase())
    .join(" ");
}

// ── Submenu Level 0: Root Category Item ─────────────────────────────

function RootCategorySubmenuItem({
  rootCategory,
  onClick,
}: {
  rootCategory: RootCategoryWithIntegrations;
  onClick: () => void;
}) {
  return (
    <div
      onClick={onClick}
      className="w-full flex items-center justify-between p-3 rounded-lg border border-border/70 bg-card hover:bg-accent/60 hover:border-primary/50 cursor-pointer transition-all group text-left"
    >
      <div className="flex items-center gap-3">
        <div className="p-2 rounded-md bg-muted/60 group-hover:bg-primary/10 transition-colors">
          <NodeIcon icon={rootCategory.icon} className="size-4 text-foreground group-hover:text-primary" />
        </div>
        <div>
          <span className="font-semibold text-sm text-foreground group-hover:text-primary transition-colors block">
            {formatDisplayName(rootCategory.displayName)}
          </span>
        </div>
      </div>

      <ChevronRight className="size-4 text-muted-foreground group-hover:text-primary transition-transform group-hover:translate-x-0.5" />
    </div>
  );
}

// ── Submenu Level 1: Integration Item ──────────────────────────────

function IntegrationSubmenuItem({
  integration,
  onClick,
}: {
  integration: IntegrationWithGroups;
  onClick: () => void;
}) {
  const isComingSoon = integration.isComingSoon;
  const allNodes = integration.groups?.flatMap((g) => g.nodes) ?? [];
  const singleNode = allNodes.length === 1 ? allNodes[0] : null;

  const handleDragStart = (e: React.DragEvent) => {
    if (isComingSoon || !singleNode) return;
    e.dataTransfer.setData("application/reactflow", singleNode.type);
    e.dataTransfer.effectAllowed = "move";
  };

  const handleClick = () => {
    if (isComingSoon) {
      toast.info(`A integração "${integration.displayName}" estará disponível em breve!`);
      return;
    }
    onClick();
  };

  return (
    <div
      draggable={!isComingSoon && !!singleNode}
      onDragStart={handleDragStart}
      onClick={handleClick}
      className={`w-full flex items-center justify-between p-3 rounded-lg border border-border/70 bg-card hover:bg-accent/60 hover:border-primary/50 transition-all group text-left ${
        isComingSoon
          ? "opacity-60 cursor-not-allowed bg-muted/20"
          : singleNode
            ? "cursor-grab active:cursor-grabbing hover:shadow-xs"
            : "cursor-pointer"
      }`}
    >
      <div className="flex items-center gap-3 min-w-0">
        <div className="p-2 rounded-md bg-muted/60 group-hover:bg-primary/10 transition-colors shrink-0">
          <NodeIcon icon={integration.icon} className="size-4" alt={integration.displayName} />
        </div>
        <div className="min-w-0">
          <div className="flex items-center gap-2">
            <span className="font-semibold text-sm text-foreground group-hover:text-primary transition-colors truncate">
              {formatDisplayName(singleNode ? singleNode.displayName : integration.displayName)}
            </span>
            {singleNode && formatDisplayName(singleNode.displayName) !== formatDisplayName(integration.displayName) && (
              <Badge variant="outline" className="text-[9px] px-1.5 py-0 uppercase font-semibold text-muted-foreground border-border/80">
                {formatDisplayName(integration.displayName)}
              </Badge>
            )}
            {isComingSoon && (
              <Badge variant="secondary" className="text-[9px] px-1.5 py-0 uppercase font-semibold">
                Em breve
              </Badge>
            )}
          </div>
          <span className="text-xs text-muted-foreground line-clamp-1 block">
            {singleNode?.description || integration.description || "Clique para ver as ações disponíveis"}
          </span>
        </div>
      </div>

      {singleNode && !isComingSoon ? (
        <span className="text-xs font-semibold text-primary opacity-0 group-hover:opacity-100 transition-opacity shrink-0 ml-2">
          + Adicionar
        </span>
      ) : (
        <ChevronRight className="size-4 text-muted-foreground group-hover:text-primary transition-transform group-hover:translate-x-0.5 shrink-0" />
      )}
    </div>
  );
}

// ── Submenu Level 2: Action Group & Nodes ───────────────────────────

function ActionGroupList({
  group,
  hideHeader = false,
  onNodeSelect,
}: {
  group: GroupWithNodes;
  hideHeader?: boolean;
  onNodeSelect: (node: NodeDescriptor) => void;
}) {
  return (
    <div className="space-y-2">
      {!hideHeader && (
        <div className="flex items-center gap-1.5 px-1 text-xs font-semibold text-muted-foreground uppercase tracking-wider">
          <Layers className="size-3" />
          <span>{formatDisplayName(group.displayName)}</span>
        </div>
      )}

      <div className="space-y-1">
        {group.nodes.map((node) => (
          <NodeItem
            key={node.type}
            node={node}
            onClick={() => onNodeSelect(node)}
          />
        ))}
      </div>
    </div>
  );
}

// ── Level 3 / Search Item Component ────────────────────────────────

function NodeItem({
  node,
  onClick,
}: {
  node: NodeDescriptor;
  onClick: () => void;
}) {
  const isComingSoon = node.comingSoon;

  const handleDragStart = (e: React.DragEvent) => {
    if (isComingSoon) {
      e.preventDefault();
      return;
    }
    e.dataTransfer.setData("application/reactflow", node.type);
    e.dataTransfer.effectAllowed = "move";
  };

  return (
    <div
      draggable={!isComingSoon}
      onDragStart={handleDragStart}
      onClick={isComingSoon ? undefined : onClick}
      className={`group w-full p-2.5 rounded-lg border border-border/60 bg-card hover:bg-accent/50 hover:border-primary/50 transition-all flex items-start gap-3 text-left ${
        isComingSoon
          ? "opacity-60 cursor-not-allowed bg-muted/20"
          : "cursor-grab active:cursor-grabbing hover:shadow-xs"
      }`}
    >
      <div className="p-1.5 rounded-md bg-muted/60 group-hover:bg-primary/10 transition-colors shrink-0 mt-0.5">
        <NodeIcon icon={node.icon} className="size-4 text-foreground group-hover:text-primary" alt={node.displayName} />
      </div>

      <div className="flex-1 min-w-0">
        <div className="flex items-center justify-between gap-2">
          <span className="font-medium text-xs text-foreground group-hover:text-primary transition-colors truncate">
            {node.displayName}
          </span>
          {isComingSoon ? (
            <Badge variant="outline" className="text-[9px] px-1.5 py-0 uppercase font-semibold text-amber-500 border-amber-500/30 bg-amber-500/10">
              Em breve
            </Badge>
          ) : (node.isCustom || node.type.startsWith("CUSTOM_")) ? (
            <Badge variant="outline" className="text-[9px] px-1.5 py-0 uppercase font-semibold text-purple-600 border-purple-500/30 bg-purple-500/10">
              Custom
            </Badge>
          ) : null}
        </div>
        {node.description && (
          <p className="text-[11px] text-muted-foreground line-clamp-2 mt-0.5 leading-snug">
            {node.description}
          </p>
        )}
      </div>
    </div>
  );
}

// ── Fallback Flat List (If hierarchy API returns empty) ────────────

function FallbackFlatList({
  descriptors,
  onNodeSelect,
}: {
  descriptors: NodeDescriptor[];
  onNodeSelect: (node: NodeDescriptor) => void;
}) {
  return (
    <div className="space-y-1">
      {descriptors.map((desc) => (
        <NodeItem
          key={desc.type}
          node={desc}
          onClick={() => onNodeSelect(desc)}
        />
      ))}
    </div>
  );
}
```

---

## `frontend/src/features/editor/components/node-settings-panel.tsx`

```tsx
"use client";

import { useCallback, useMemo, useEffect, useState } from "react";
import { useReactFlow } from "@xyflow/react";
import { useAtomValue } from "jotai";
import { DynamicNodeForm } from "./dynamic-node-form";
import type { NodeDescriptor, NodeProperty } from "../types/node-descriptor.types";
import { nodeIODataAtom, activeExecutionIdAtom, editorModeAtom, nodesAtom, edgesAtom } from "../store/atoms";
import { ExecutionNodeDialog } from "@/features/executions/components/execution-node-dialog";
import { useParams } from "@tanstack/react-router";
import { useExecuteWorkflow, useUpdateWorkflow } from "@/features/workflows/hooks/use-workflows";
import { useSetAtom } from "jotai";
import { PinDataModal } from "./pin-data-modal";
import {
  GlobeIcon,
  MousePointerIcon,
  WebhookIcon,
  SparklesIcon,
  MessageCircleIcon,
  HashIcon,
  CopyIcon,
  ClipboardIcon,
  GitBranchIcon,
  GitCommitIcon,
  RepeatIcon,
  GitMergeIcon,
  GitPullRequestIcon,
  Workflow,
  type LucideIcon,
  FileTextIcon,
} from "lucide-react";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { useCustomNodePublishedVersions } from "@/features/custom-nodes/hooks/use-custom-nodes";
import { toast } from "sonner";

// Helper to extract the actual payload from the full context, to make visualization cleaner like n8n
function extractPayload(
  contextData: any,
  variableName: string,
  nodeType: string,
) {
  if (!contextData || typeof contextData !== "object") return contextData;

  // Resolve target variable key, checking variableName or "httpRequest" fallback
  let targetKey = variableName;
  if (contextData[targetKey] === undefined && contextData["httpRequest"] !== undefined) {
    targetKey = "httpRequest";
  }

  // If the output contains targetKey, inspect it
  if (contextData[targetKey] !== undefined) {
    const nodeOutput = contextData[targetKey];
    if (!nodeOutput || typeof nodeOutput !== "object") return nodeOutput;

    // Unpack HTTP response structure (.httpResponse.data)
    if ((nodeOutput as any).httpResponse) {
      return (nodeOutput as any).httpResponse?.data !== undefined
        ? (nodeOutput as any).httpResponse.data
        : (nodeOutput as any).httpResponse;
    }

    return nodeOutput;
  }

  // Unpack HTTP response structure from top-level context
  if (contextData.httpResponse) {
    return contextData.httpResponse?.data !== undefined
      ? contextData.httpResponse.data
      : contextData.httpResponse;
  }

  // Unpack EXPR_TRANSFORM result structure
  if (nodeType === "EXPR_TRANSFORM" && contextData.result !== undefined) {
    return contextData.result;
  }

  // For CODE nodes, show items directly if present, stripping internal metadata
  if ("items" in contextData || "count" in contextData) {
    const { __activePorts, logs, count, items, ...rest } = contextData as any;
    if (items !== undefined) return items;
    if (Object.keys(rest).length > 0) return rest;
  }

  // Strip internal metadata keys and return the rest
  const {
    __activePorts,
    __parallel,
    __pause,
    __byNode,
    $isTest,
    $runIndex,
    $executionID,
    $resumeApproved,
    $childExecutionID,
    __callStack,
    ...clean
  } = contextData as any;
  return Object.keys(clean).length > 0 ? clean : contextData;
}

// Map descriptor icon names to Lucide icon components
const ICON_MAP: Record<string, LucideIcon> = {
  globe: GlobeIcon,
  "mouse-pointer": MousePointerIcon,
  webhook: WebhookIcon,
  sparkles: SparklesIcon,
  "message-circle": MessageCircleIcon,
  hash: HashIcon,
  "file-text": FileTextIcon,
  "git-branch": GitBranchIcon,
  "git-commit": GitCommitIcon,
  repeat: RepeatIcon,
  "git-merge": GitMergeIcon,
  "git-pull-request": GitPullRequestIcon,
  workflow: Workflow,
};

function resolveIcon(iconName: string): React.ReactNode {
  if (iconName.startsWith("/")) {
    return <img src={iconName} alt="icon" className="w-5 h-5" />;
  }
  const Icon = ICON_MAP[iconName] || GlobeIcon;
  return <Icon className="w-5 h-5" />;
}

interface NodeSettingsPanelProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  nodeId: string;
  descriptor: NodeDescriptor;
}

export function NodeSettingsPanel({
  open,
  onOpenChange,
  nodeId,
  descriptor,
}: NodeSettingsPanelProps) {
  const { id: workflowId } = useParams({ strict: false }) as { id?: string };
  const executeWorkflow = useExecuteWorkflow();
  const saveWorkflow = useUpdateWorkflow();
  const setActiveExecutionId = useSetAtom(activeExecutionIdAtom);
  const setEditorMode = useSetAtom(editorModeAtom);
  const { setNodes, getNode, getEdges } = useReactFlow();
  const nodeIOData = useAtomValue(nodeIODataAtom);
  const nodeData = (getNode(nodeId)?.data as Record<string, any>) || {};
  const nodes = useAtomValue(nodesAtom);
  const edges = useAtomValue(edgesAtom);

  const [isPinDataModalOpen, setIsPinDataModalOpen] = useState(false);
  const [draftValues, setDraftValues] = useState<Record<string, any>>(() => ({
    cleanedOutput: true,
    ...nodeData,
  }));

  useEffect(() => {
    if (open) {
      setDraftValues({ cleanedOutput: true, ...nodeData });
    }
  }, [open, nodeId, nodeData]);

  const handleValuesChange = useCallback(
    (newValues: Record<string, any>) => {
      setDraftValues((prev) => {
        const updated = { ...prev, ...newValues };
        setNodes((nodes) =>
          nodes.map((n) =>
            n.id === nodeId ? { ...n, data: { ...n.data, ...updated } } : n,
          ),
        );
        return updated;
      });
    },
    [nodeId, setNodes],
  );

  const handleDiscard = useCallback(() => {
    setDraftValues(nodeData);
    onOpenChange(false);
  }, [nodeData, onOpenChange]);

  const handleSubmit = useCallback(() => {
    const oldName = nodeData.variableName as string;
    const newName = draftValues.variableName as string;

    setNodes((nodes) => {
      let updatedNodes = nodes.map((n) => {
        if (n.id === nodeId) {
          return {
            ...n,
            data: { ...n.data, ...draftValues },
          };
        }
        return n;
      });

      // Check if variableName changed to propagate rename
      if (oldName && newName && oldName !== newName && newName.trim() !== "") {
        let replacedCount = 0;
        const replaceInString = (str: string) => {
          if (!str || typeof str !== "string" || !str.includes(oldName)) {
            return str;
          }
          return str.replace(
            /\{\{([\s\S]*?)\}\}/g,
            (match, templateContent) => {
              const wordRegex = new RegExp(`\\b${oldName}\\b`);
              if (wordRegex.test(templateContent)) {
                replacedCount++;
                const updatedContent = templateContent.replace(
                  new RegExp(`\\b${oldName}\\b`, "g"),
                  newName,
                );
                return `{{${updatedContent}}}`;
              }
              return match;
            },
          );
        };

        const traverse = (obj: any): any => {
          if (typeof obj === "string") return replaceInString(obj);
          if (Array.isArray(obj)) return obj.map(traverse);
          if (obj !== null && typeof obj === "object") {
            const newObj: any = {};
            for (const key in obj) {
              if (key === "variableName") {
                newObj[key] = obj[key];
              } else {
                newObj[key] = traverse(obj[key]);
              }
            }
            return newObj;
          }
          return obj;
        };

        updatedNodes = updatedNodes.map((n) => {
          if (n.id === nodeId) return n;
          return { ...n, data: traverse(n.data) };
        });

        if (replacedCount > 0) {
          toast.success(
            `${replacedCount} referências de '${oldName}' atualizadas para '${newName}'.`,
          );
        }
      }

      return updatedNodes;
    });

    onOpenChange(false);
  }, [nodeId, nodeData, draftValues, setNodes, onOpenChange]);

  const ioData = nodeIOData[nodeId];

  // Process Output & Input Data based on Cleaned Output toggle (ON by default)
  const isCleaned = draftValues.cleanedOutput !== false;
  const nodeType = descriptor.type;
  const isCustomOrHttp = nodeType === "HTTP_REQUEST" || nodeType.startsWith("CUSTOM_") || descriptor.isCustom;
  const variableName =
    (nodeData?.variableName as string) ||
    (isCustomOrHttp ? "httpRequest" : nodeType);

  const visualOutputData = isCleaned
    ? extractPayload(ioData?.output, variableName, nodeType)
    : ioData?.output;

  let visualInputData = ioData?.input;
  if (Array.isArray(ioData?.input) && ioData.input.length > 0) {
    const edges = getEdges();
    const incomingEdges = edges.filter((e) => e.target === nodeId);

    visualInputData = incomingEdges.map((edge, index) => {
      const sourceNode = getNode(edge.source);
      if (!sourceNode) return ioData.input[index];

      const isSourceHttp = sourceNode.type === "HTTP_REQUEST" || sourceNode.type?.startsWith("CUSTOM_");
      const sourceVarName =
        (sourceNode.data?.variableName as string) ||
        (isSourceHttp ? "httpRequest" : sourceNode.type);
      const sourceContext = ioData.input[index] || ioData.input[0];
      return isCleaned
        ? extractPayload(
            sourceContext,
            sourceVarName as string,
            sourceNode.type as string,
          )
        : sourceContext;
    });

    if (visualInputData.length === 1) {
      visualInputData = visualInputData[0];
    }
  }

  const isCustomNode =
    descriptor.isCustom || descriptor.type.startsWith("CUSTOM_");
  const { data: publishedVersions } = useCustomNodePublishedVersions(
    descriptor.type,
    isCustomNode,
  );

  const activeDescriptor = useMemo(() => {
    const selectedVersion = draftValues.version || descriptor.version;
    let desc = descriptor;
    if (publishedVersions && publishedVersions.length > 0 && selectedVersion) {
      const match = publishedVersions.find(
        (pv) => pv.version === Number(selectedVersion),
      );
      if (match) desc = match.descriptor;
    }

    const hasCleaned = desc.properties?.some((p) => p.name === "cleanedOutput");
    if (!hasCleaned) {
      const cleanedProp: NodeProperty = {
        displayName: "Cleaned Output",
        name: "cleanedOutput",
        type: "boolean",
        default: true,
        description:
          "Simplify output visualization by stripping internal system keys and unpacking responses. Turn off for debugging.",
        group: "setting",
      };
      return {
        ...desc,
        properties: [...(desc.properties || []), cleanedProp],
      };
    }

    return desc;
  }, [descriptor, draftValues.version, publishedVersions]);

  const hasSettings = activeDescriptor.properties.some(
    (p) => (p.group || "parameter") === "setting",
  );

  const versionSelectorElement =
    publishedVersions && publishedVersions.length > 1 ? (
      <div className="mb-4 p-2.5 bg-primary/5 rounded-md border border-primary/20 flex items-center justify-between">
        <div className="flex flex-col">
          <span className="text-xs font-semibold text-foreground uppercase tracking-wider">
            Versão do Nó
          </span>
          <span className="text-[11px] text-muted-foreground">
            Escolha a versão específica para este nó no workflow
          </span>
        </div>
        <Select
          value={String(
            draftValues.version ||
              descriptor.version ||
              publishedVersions[0].version,
          )}
          onValueChange={(val) => handleValuesChange({ version: Number(val) })}
        >
          <SelectTrigger className="w-[160px] h-8 text-xs bg-background border-primary/30">
            <SelectValue placeholder="Selecione versão" />
          </SelectTrigger>
          <SelectContent>
            {publishedVersions.map((pv) => (
              <SelectItem
                key={pv.version}
                value={String(pv.version)}
                className="text-xs"
              >
                Versão {pv.version} {pv.is_active ? "(Ativa Default)" : ""}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
    ) : null;

  return (
    <ExecutionNodeDialog
      open={open}
      onOpenChange={onOpenChange}
      nodeName={activeDescriptor.displayName}
      nodeIcon={resolveIcon(activeDescriptor.icon)}
      nodeId={nodeId}
      nodeVersion={String(activeDescriptor.version || 1)}
      formId={`form-${nodeId}`}
      inputData={visualInputData}
      outputData={visualOutputData}
      hasError={nodeData?.status === "error"}
      isExecuting={nodeData?.status === "running"}
      isSuccess={nodeData?.status === "success"}
      errorData={nodeData?.error}
      onExecuteStep={async (mode) => {
        if (!workflowId) {
          toast.error("Erro: Workflow ID não encontrado.");
          return;
        }
        try {
          const toastId = toast.loading("A iniciar execução...");
          // Auto-save antes de executar
          await saveWorkflow.mutateAsync({
            id: workflowId,
            nodes,
            edges,
          });
          const res = await executeWorkflow.mutateAsync({
            id: workflowId,
            options: { mode, nodeId },
          });
          if (res?.execution_id) {
            setActiveExecutionId(res.execution_id);
            setEditorMode("EXECUTION_MODE");
            // onOpenChange(false); // Mantemos o modal aberto para ver os resultados
            toast.success("Execução iniciada", { id: toastId });
          } else {
            toast.dismiss(toastId);
          }
        } catch (err: any) {
          console.error("Execute step failed", err);
          toast.error(err.message || "Falha ao iniciar a execução");
        }
      }}
      onPinData={() => setIsPinDataModalOpen(true)}
      onDiscard={handleDiscard}
      settingsContent={
        <div className="space-y-4">
          {versionSelectorElement}
          {hasSettings ? (
            <DynamicNodeForm
              descriptor={activeDescriptor}
              values={draftValues}
              onChange={handleValuesChange}
              onSubmit={handleSubmit}
              formId={`form-settings-${nodeId}`}
              hideSubmitButton={true}
              filterGroup="setting"
            />
          ) : !versionSelectorElement ? (
            <div className="text-sm text-muted-foreground flex items-center justify-center h-20">
              No settings available for this node.
            </div>
          ) : null}
        </div>
      }
    >
      <PinDataModal
        open={isPinDataModalOpen}
        onOpenChange={setIsPinDataModalOpen}
        nodeId={nodeId}
        initialData={nodeData.pinnedData}
        onSave={(data) => handleValuesChange({ pinnedData: data })}
      />

      <div className="mb-4 p-2 bg-muted/30 rounded-md border flex items-center justify-between">
        <div className="flex flex-col">
          <span className="text-xs text-muted-foreground uppercase font-semibold">
            Node ID
          </span>
          <span className="font-mono text-xs">{nodeId}</span>
        </div>
        <button
          type="button"
          className="p-1.5 hover:bg-muted rounded-md text-muted-foreground hover:text-foreground transition-colors"
          onClick={() => {
            navigator.clipboard.writeText(nodeId);
            toast.success("Node ID copiado");
          }}
        >
          <CopyIcon className="w-4 h-4" />
        </button>
      </div>

      {/* Parameters form — only shows properties with group="parameter" (or no group) */}
      <div className="space-y-4">
        <DynamicNodeForm
          descriptor={activeDescriptor}
          values={draftValues}
          onChange={handleValuesChange}
          onSubmit={handleSubmit}
          formId={`form-${nodeId}`}
          hideSubmitButton={true}
          filterGroup="parameter"
          inputData={visualInputData}
          outputData={visualOutputData}
          nodeName={activeDescriptor.displayName}
          nodeId={nodeId}
          onExecuteStep={() => {
            console.log("Execute Step");
          }}
        />
      </div>
    </ExecutionNodeDialog>
  );
}
```

---

## `frontend/src/features/editor/components/nodes/generic-node.tsx`

```tsx
"use client";

import { type NodeProps } from "@xyflow/react";
import { memo, useState, useMemo } from "react";
import { BaseExecutionNode } from "@/features/executions/components/base-execution-node";
import { BaseTriggerNode } from "@/features/triggers/components/base-trigger-node";
import { NodeStatus } from "@/components/node-status-indicator";
import { NodeSettingsPanel } from "../node-settings-panel";
import type { NodeDescriptor, PortDef } from "../../types/node-descriptor.types";
import { WebhookTriggerDialog } from "@/features/triggers/components/webhook-trigger/dialog";
import {
  GlobeIcon,
  MousePointerIcon,
  WebhookIcon,
  SparklesIcon,
  MessageCircleIcon,
  HashIcon,
  FileTextIcon,
  GitBranchIcon,
  GitCommitIcon,
  RepeatIcon,
  GitMergeIcon,
  GitPullRequestIcon,
  Workflow,
  type LucideIcon,
} from "lucide-react";

// Map descriptor icon names to Lucide icon components
const ICON_MAP: Record<string, LucideIcon> = {
  globe: GlobeIcon,
  "mouse-pointer": MousePointerIcon,
  webhook: WebhookIcon,
  sparkles: SparklesIcon,
  "message-circle": MessageCircleIcon,
  hash: HashIcon,
  "file-text": FileTextIcon,
  "git-branch": GitBranchIcon,
  "git-commit": GitCommitIcon,
  repeat: RepeatIcon,
  "git-merge": GitMergeIcon,
  "git-pull-request": GitPullRequestIcon,
  workflow: Workflow,
};

/**
 * Resolves an icon from a descriptor to a LucideIcon component or a string path.
 * If the icon starts with "/", it's a path to an image (e.g. "/logos/gemini.svg").
 * Otherwise, look it up in the ICON_MAP; fallback to GlobeIcon.
 */
function resolveIcon(iconName: string): LucideIcon | string {
  if (iconName.startsWith("/")) return iconName;
  return ICON_MAP[iconName] || GlobeIcon;
}

interface GenericNodeProps extends NodeProps {
  descriptor: NodeDescriptor;
}

/**
 * GenericNode — A single component that renders any node type based on its descriptor.
 * Uses BaseTriggerNode for triggers, BaseExecutionNode for actions.
 * Opens NodeSettingsPanel (dynamic form) on settings/double-click.
 * Special-cases WEBHOOK_TRIGGER to also show its custom dialog.
 */
const GenericNodeInner = memo(
  ({ descriptor, ...props }: GenericNodeProps) => {
    const [settingsOpen, setSettingsOpen] = useState(false);
    const [webhookDialogOpen, setWebhookDialogOpen] = useState(false);

    const nodeData = props.data as Record<string, any>;
    const nodeName = nodeData?.name || descriptor.displayName;
    const nodeStatus = (nodeData?.status as NodeStatus) || "initial";
    const hasWarning = nodeData?.hasWarning === true;
    const icon = resolveIcon(descriptor.icon);

    // Build description from node data
    const description = useMemo(() => {
      if (descriptor.type === "HTTP_REQUEST") {
        const url = nodeData?.url || nodeData?.endpoint;
        const method = nodeData?.method || "GET";
        return url ? `${method}: ${url}` : "Not configured";
      }
      if (descriptor.type === "WEBHOOK_TRIGGER") {
        return "POST webhook";
      }
      return descriptor.description;
    }, [descriptor, nodeData]);

    const handleOpenSettings = () => {
      if (descriptor.type === "WEBHOOK_TRIGGER") {
        setWebhookDialogOpen(true);
      }
      setSettingsOpen(true);
    };

    const isTrigger = descriptor.category === "trigger";
    const isComingSoon = descriptor.comingSoon;

    const BaseComponent = isTrigger ? BaseTriggerNode : BaseExecutionNode;

    const outputs = useMemo(() => {
      if (descriptor.defaults?.hasDynamicOutputs || descriptor.type === "SWITCH") {
        const rawCases = nodeData?.cases;
        let casesArray: any[] = [];
        if (Array.isArray(rawCases)) {
          casesArray = rawCases;
        } else if (typeof rawCases === "string") {
          try {
            const parsed = JSON.parse(rawCases);
            if (Array.isArray(parsed)) casesArray = parsed;
          } catch {}
        }
        if (casesArray.length === 0) {
          const casesProp = descriptor.properties?.find((p) => p.name === "cases");
          if (Array.isArray(casesProp?.default)) {
            casesArray = casesProp.default;
          }
        }

        const dynamicOutputs: PortDef[] = casesArray.map((_: any, index: number) => ({
          name: `case_${index}`,
          type: "main",
        }));
        dynamicOutputs.push({ name: "default", type: "main" });
        return dynamicOutputs;
      }
      return descriptor.outputs;
    }, [descriptor, nodeData?.cases]);

    return (
      <>
        <NodeSettingsPanel
          open={settingsOpen}
          onOpenChange={setSettingsOpen}
          nodeId={props.id}
          descriptor={descriptor}
        />
        {descriptor.type === "WEBHOOK_TRIGGER" && (
          <WebhookTriggerDialog
            open={webhookDialogOpen}
            onOpenChange={setWebhookDialogOpen}
            nodeData={nodeData}
          />
        )}
        <BaseComponent
          {...props}
          id={props.id}
          icon={icon}
          name={isComingSoon ? `${nodeName} (Soon)` : nodeName}
          status={isComingSoon ? "initial" : nodeStatus}
          description={description}
          inputs={descriptor.inputs}
          outputs={outputs}
          onSettings={handleOpenSettings}
          onDoubleClick={handleOpenSettings}
          hasWarning={hasWarning}
        />
      </>
    );
  },
);

GenericNodeInner.displayName = "GenericNode";

/**
 * createGenericNode — Factory that creates a React component for a given descriptor.
 * Called once per descriptor at registration time.
 */
export function createGenericNode(
  descriptor: NodeDescriptor,
): React.ComponentType<NodeProps> {
  const Component = memo((props: NodeProps) => (
    <GenericNodeInner {...props} descriptor={descriptor} />
  ));
  Component.displayName = `GenericNode_${descriptor.type}`;
  return Component;
}
```

---

## `frontend/src/features/editor/components/nodes/initial-node.tsx`

```tsx
import { memo } from "react";
import { NodeProps } from "@xyflow/react";
import { PlaceholderNode } from "@/components/placeholder-node";
import { PlusIcon } from "lucide-react";
import { WorkflowNode } from "./node_wrapper";
import { NodeSelector } from "../node-selector";
import { useState } from "react";

export const InitialNode = memo((props: NodeProps) => {
  const [open, setOpen] = useState(false);
  return (
    <NodeSelector open={open} onOpenChange={setOpen}>
      <WorkflowNode showToolBar={false}>
        <PlaceholderNode {...props} onClick={() => setOpen(true)}>
          <div className="cursor-pointer flex items-center justify-center">
            <PlusIcon className="size-4" />
          </div>
        </PlaceholderNode>
      </WorkflowNode>
    </NodeSelector>
  );
});

InitialNode.displayName = "InitialNode";
```

---

## `frontend/src/features/editor/components/nodes/node_wrapper.tsx`

```tsx
import { Button } from "@/components/ui/button";
import { NodeToolbar, Position } from "@xyflow/react";
import { SettingsIcon, TrashIcon } from "lucide-react";
import { ReactNode } from "react";

interface WorkflowNodeProps {
  children: ReactNode;
  showToolBar?: boolean;
  onDelete?: () => void;
  onSettings?: () => void;
  name?: string;
  description?: string;
}

export function WorkflowNode({
  children,
  showToolBar = true,
  name,
  description,
  onDelete,
  onSettings,
}: WorkflowNodeProps) {
  return (
    <>
      {showToolBar && (
        <NodeToolbar>
          <Button size="sm" variant={"ghost"} onClick={onSettings}>
            <SettingsIcon />
          </Button>
          <Button size="sm" variant={"ghost"} onClick={onDelete}>
            <TrashIcon className="size-4" />
          </Button>
        </NodeToolbar>
      )}
      {children}
      {name && (
        <NodeToolbar
          position={Position.Bottom}
          isVisible
          className="max-w-50 text-center"
        >
          <p className="font-medium">{name}</p>
          <p className="text-muted-foreground truncate text-sm">
            {description}
          </p>
        </NodeToolbar>
      )}
    </>
  );
}
```

---

## `frontend/src/features/editor/components/pin-data-modal.tsx`

```tsx
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter, DialogDescription } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { useState, useEffect } from "react";
import Editor from "@monaco-editor/react";
import { useAppTheme } from "@/lib/theme-store";
import { COMMON_MONACO_OPTIONS } from "@/lib/monaco-theme";

interface PinDataModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  nodeId?: string;
  initialData?: any;
  onSave: (data: any) => void;
}

export function PinDataModal({ open, onOpenChange, nodeId, initialData, onSave }: PinDataModalProps) {
  const [value, setValue] = useState("{}");
  const { theme } = useAppTheme();
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (open) {
      if (initialData) {
        setValue(JSON.stringify(initialData, null, 2));
      } else {
        setValue("");
      }
      setError(null);
    }
  }, [open, initialData]);

  const handleSave = () => {
    try {
      if (!value.trim()) {
        onSave(undefined);
        onOpenChange(false);
        return;
      }
      const parsed = JSON.parse(value);
      onSave(parsed);
      onOpenChange(false);
    } catch (err: any) {
      setError(err.message || "Invalid JSON");
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-3xl h-[70vh] flex flex-col bg-background z-[100]">
        <DialogHeader>
          <DialogTitle>Pin Data for Node {nodeId}</DialogTitle>
          <DialogDescription>
            Enter a valid JSON object or array. This data will be used as the output for this node in future executions. Leave empty to clear.
          </DialogDescription>
        </DialogHeader>

        <div className="flex-grow flex flex-col min-h-0 border rounded-md overflow-hidden relative">
          <Editor
            height="100%"
            language="json"
            theme={theme === "dark" ? "autoyetu-dark" : "light"}
            value={value}
            onChange={(val) => setValue(val || "")}
            options={{
              ...COMMON_MONACO_OPTIONS,
              minimap: { enabled: false },
              formatOnPaste: true,
            }}
          />
          {error && (
            <div className="absolute bottom-0 left-0 right-0 bg-destructive/90 text-destructive-foreground p-2 text-xs z-[10]">
              {error}
            </div>
          )}
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Cancel
          </Button>
          <Button onClick={handleSave}>
            Save Pinned Data
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
```

---

## `frontend/src/features/editor/components/smart-edge.tsx`

```tsx
import React, { useState, useCallback } from "react";
import {
  BaseEdge,
  EdgeProps,
  EdgeLabelRenderer,
  getBezierPath,
  getSmoothStepPath,
  useReactFlow,
} from "@xyflow/react";
import { useSetAtom } from "jotai";
import { edgesAtom } from "../store/atoms";

export default function SmartEdge({
  id,
  source,
  target,
  sourceHandleId,
  targetHandleId,
  sourceX,
  sourceY,
  targetX,
  targetY,
  sourcePosition,
  targetPosition,
  style,
  markerEnd,
  label,
  labelStyle,
  labelBgStyle,
  labelBgPadding,
  labelBgBorderRadius,
  selected,
  animated,
}: EdgeProps) {
  const setEdges = useSetAtom(edgesAtom);
  const { getNode } = useReactFlow();
  const [hovered, setHovered] = useState(false);

  const isBackward = sourceX > targetX - 40;

  let edgePath = "";
  let labelX = 0;
  let labelY = 0;

  if (isBackward) {
    const [path, lx, ly] = getSmoothStepPath({
      sourceX,
      sourceY,
      sourcePosition,
      targetX,
      targetY,
      targetPosition,
      borderRadius: 20,
      offset: 40,
    });
    edgePath = path;
    labelX = lx;
    labelY = ly;
  } else {
    const [path, lx, ly] = getBezierPath({
      sourceX,
      sourceY,
      sourcePosition,
      targetX,
      targetY,
      targetPosition,
      curvature: 0.35,
    });
    edgePath = path;
    labelX = lx;
    labelY = ly;
  }

  const isActive = hovered || selected;
  const baseColor = (style as any)?.stroke || "#b1b1b7";
  const activeColor = "#555555";
  const strokeWidth = isActive
    ? ((style?.strokeWidth as number) || 2) + 1
    : (style?.strokeWidth as number) || 2;

  const handleMouseEnter = useCallback(() => setHovered(true), []);
  const handleMouseLeave = useCallback(() => setHovered(false), []);

  const handleDelete = useCallback(
    (e: React.MouseEvent) => {
      e.stopPropagation();
      setEdges((eds) => eds.filter((edge) => edge.id !== id));
    },
    [id, setEdges],
  );

  const handleAddNode = useCallback(
    (e: React.MouseEvent) => {
      e.stopPropagation();
      const sourceNode = getNode(source as string);
      const targetNode = getNode(target as string);

      const midX =
        sourceNode && targetNode
          ? (sourceNode.position.x +
              (sourceNode.width ?? 0) / 2 +
              (targetNode.position.x + (targetNode.width ?? 0) / 2)) /
            2
          : labelX;
      const midY =
        sourceNode && targetNode
          ? (sourceNode.position.y +
              (sourceNode.height ?? 0) / 2 +
              (targetNode.position.y + (targetNode.height ?? 0) / 2)) /
            2
          : labelY;

      const addNodeAtEdge = (window as any).__editorAddNodeAtEdge;
      if (addNodeAtEdge) {
        addNodeAtEdge({
          edgeId: id,
          source,
          target,
          sourceHandle: sourceHandleId,
          targetHandle: targetHandleId,
          position: { x: midX, y: midY },
        });
      }
    },
    [
      id,
      source,
      target,
      sourceHandleId,
      targetHandleId,
      getNode,
      labelX,
      labelY,
    ],
  );

  return (
    <>
      <style>
        {`
          @keyframes smartEdgeDash {
            from { stroke-dashoffset: 12; }
            to { stroke-dashoffset: 0; }
          }
        `}
      </style>
      <BaseEdge
        id={id}
        path={edgePath}
        markerEnd={markerEnd}
        style={{
          ...style,
          stroke: isActive ? activeColor : baseColor,
          strokeWidth,
          strokeDasharray: animated ? "6 6" : (style as any)?.strokeDasharray,
          animation: animated
            ? "smartEdgeDash 0.6s linear infinite"
            : (style as any)?.animation,
          transition: "stroke 0.15s ease, stroke-width 0.15s ease",
        }}
      />

      {/* área de hover ampliada, igual n8n */}
      <path
        d={edgePath}
        fill="none"
        stroke="transparent"
        strokeWidth={20}
        style={{ cursor: "pointer" }}
        onMouseEnter={handleMouseEnter}
        onMouseLeave={handleMouseLeave}
      />

      <EdgeLabelRenderer>
        {label && (
          <div
            style={{
              position: "absolute",
              transform: `translate(-50%, -50%) translate(${labelX}px, ${labelY}px)`,
              background: (labelBgStyle as any)?.fill || "#fff",
              padding: labelBgPadding
                ? `${(labelBgPadding as any)[1]}px ${(labelBgPadding as any)[0]}px`
                : "4px 6px",
              borderRadius: labelBgBorderRadius || 4,
              color: (labelStyle as any)?.fill || "#000",
              fontSize: (labelStyle as any)?.fontSize || 10,
              fontWeight: (labelStyle as any)?.fontWeight || 500,
              pointerEvents: "all",
            }}
            className="nodrag nopan"
          >
            {label}
          </div>
        )}

        {isActive && (
          <div
            onMouseEnter={handleMouseEnter}
            onMouseLeave={handleMouseLeave}
            style={{
              position: "absolute",
              transform: `translate(-50%, -50%) translate(${labelX}px, ${labelY}px)`,
              display: "flex",
              gap: 4,
              pointerEvents: "all",
            }}
            className="nodrag nopan"
          >
            <button
              onClick={handleAddNode}
              title="Adicionar nó"
              style={{
                width: 20,
                height: 20,
                borderRadius: "50%",
                border: "1px solid #d1d5db",
                background: "#fff",
                color: "#555",
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                cursor: "pointer",
                boxShadow: "0 1px 3px rgba(0,0,0,0.15)",
                fontSize: 13,
                lineHeight: 1,
                padding: 0,
              }}
            >
              +
            </button>
            <button
              onClick={handleDelete}
              title="Remover conexão"
              style={{
                width: 20,
                height: 20,
                borderRadius: "50%",
                border: "1px solid #d1d5db",
                background: "#fff",
                color: "#555",
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                cursor: "pointer",
                boxShadow: "0 1px 3px rgba(0,0,0,0.15)",
                fontSize: 11,
                lineHeight: 1,
                padding: 0,
              }}
            >
              ✕
            </button>
          </div>
        )}
      </EdgeLabelRenderer>
    </>
  );
}
```

---

## `frontend/src/features/editor/components/version-history-dialog.tsx`

```tsx
"use client";

import { useWorkflowVersions, useRestoreWorkflowVersion, useSuspenseWorkflow, usePublishWorkflow } from "@/features/workflows/hooks/use-workflows";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Loader2Icon, Clock, RotateCcw, Share } from "lucide-react";
import { useState } from "react";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { format } from "date-fns";
import { ptBR } from "date-fns/locale";

interface VersionHistoryDialogProps {
  workflowId: string;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function VersionHistoryDialog({ workflowId, open, onOpenChange }: VersionHistoryDialogProps) {
  const { data: workflow } = useSuspenseWorkflow(workflowId);
  const { data, isLoading } = useWorkflowVersions(workflowId);
  const restoreMutation = useRestoreWorkflowVersion();
  const publishMutation = usePublishWorkflow();

  const [versionToRestore, setVersionToRestore] = useState<string | null>(null);
  const [versionToPublish, setVersionToPublish] = useState<number | null>(null);

  const confirmRestore = () => {
    if (versionToRestore) {
      restoreMutation.mutate(
        { id: workflowId, versionId: versionToRestore },
        {
          onSuccess: () => {
            setVersionToRestore(null);
            onOpenChange(false);
          },
          onError: () => {
            setVersionToRestore(null);
          }
        }
      );
    }
  };

  const confirmPublish = () => {
    if (versionToPublish !== null) {
      publishMutation.mutate(
        { id: workflowId, version: versionToPublish },
        {
          onSuccess: () => {
            setVersionToPublish(null);
            onOpenChange(false);
          },
          onError: () => {
            setVersionToPublish(null);
          }
        }
      );
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-xl">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Clock className="w-5 h-5" />
            Histórico de Versões
          </DialogTitle>
          <DialogDescription>
            Veja as versões anteriores deste workflow e restaure-as se necessário.
          </DialogDescription>
        </DialogHeader>

        <div className="flex flex-col gap-3 mt-4 max-h-[60vh] overflow-y-auto pr-2">
          {isLoading ? (
            <div className="flex justify-center p-8">
              <Loader2Icon className="w-6 h-6 animate-spin text-muted-foreground" />
            </div>
          ) : data?.versions?.length === 0 ? (
            <p className="text-center text-muted-foreground py-8">Nenhuma versão encontrada.</p>
          ) : (
            data?.versions?.map((v) => {
              const isCurrentActive = v.version === workflow?.active_version;
              const isCurrentDraft = v.version === workflow?.draft_version;
              
              return (
                <div key={v.id} className="flex flex-col sm:flex-row gap-4 justify-between items-start sm:items-center p-4 border rounded-lg bg-card">
                  <div className="flex flex-col">
                    <div className="flex items-center gap-2">
                      <span className="font-semibold">Versão {v.version}</span>
                      {isCurrentActive && (
                        <span className="text-[10px] uppercase font-bold text-emerald-600 bg-emerald-500/10 px-2 py-0.5 rounded-full">
                          Publicada
                        </span>
                      )}
                      {isCurrentDraft && (
                        <span className="text-[10px] uppercase font-bold text-amber-600 bg-amber-500/10 px-2 py-0.5 rounded-full">
                          Rascunho Atual
                        </span>
                      )}
                    </div>
                    <p className="text-sm text-muted-foreground mt-1">{v.message || "Sem descrição"}</p>
                    <p className="text-xs text-muted-foreground mt-2">
                      {format(new Date(v.created_at), "dd 'de' MMMM 'de' yyyy, HH:mm", { locale: ptBR })}
                    </p>
                  </div>

                    <div className="flex gap-2">
                      {!isCurrentDraft && (
                        <Button
                          variant="outline"
                          size="sm"
                          onClick={() => setVersionToRestore(v.id)}
                          disabled={restoreMutation.isPending || publishMutation.isPending}
                          className="shrink-0 gap-2"
                        >
                          {restoreMutation.isPending && versionToRestore === v.id ? (
                            <Loader2Icon className="w-4 h-4 animate-spin" />
                          ) : (
                            <RotateCcw className="w-4 h-4" />
                          )}
                          Restaurar
                        </Button>
                      )}
                      
                      {!isCurrentActive && (
                        <Button
                          variant="secondary"
                          size="sm"
                          onClick={() => setVersionToPublish(v.version)}
                          disabled={restoreMutation.isPending || publishMutation.isPending}
                          className="shrink-0 gap-2"
                        >
                          {publishMutation.isPending && versionToPublish === v.version ? (
                            <Loader2Icon className="w-4 h-4 animate-spin" />
                          ) : (
                            <Share className="w-4 h-4" />
                          )}
                          Publicar
                        </Button>
                      )}
                    </div>
                </div>
              );
            })
          )}
        </div>
      </DialogContent>
      <AlertDialog open={!!versionToRestore} onOpenChange={(open) => !open && setVersionToRestore(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Restaurar Versão</AlertDialogTitle>
            <AlertDialogDescription>
              Tem a certeza que deseja restaurar esta versão? O seu rascunho atual será substituído por esta versão.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction onClick={confirmRestore} disabled={restoreMutation.isPending}>
              {restoreMutation.isPending ? <Loader2Icon className="w-4 h-4 animate-spin mr-2" /> : null}
              Restaurar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      <AlertDialog open={!!versionToPublish} onOpenChange={(open) => !open && setVersionToPublish(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Tornar Publicada</AlertDialogTitle>
            <AlertDialogDescription>
              Tem a certeza que deseja definir a Versão {versionToPublish} como a versão de produção?
              Esta será a versão executada por Triggers e Webhooks.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction onClick={confirmPublish} disabled={publishMutation.isPending}>
              {publishMutation.isPending ? <Loader2Icon className="w-4 h-4 animate-spin mr-2" /> : null}
              Publicar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </Dialog>
  );
}
```

---

## `frontend/src/features/editor/components/webhook-info-dialog.tsx`

```tsx
"use client";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { Webhook, Copy, Check, Eye, EyeOff, KeyRound, Loader2, RefreshCw, Play } from "lucide-react";
import { useState, useTransition, useMemo } from "react";
import { toast } from "sonner";
import { useAtomValue, useSetAtom } from "jotai";
import { nodesAtom, activeExecutionIdAtom, editorModeAtom } from "../store/atoms";
import { Workflow } from "../../workflows/types/workflow.types";
import { regenerateWebhookSecretAction } from "../../workflows/actions/webhook.actions";
import { testWebhookAction } from "../../workflows/actions/workflow.actions";

interface WebhookInfoDialogProps {
  workflow: Workflow;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function WebhookInfoDialog({
  workflow,
  open,
  onOpenChange,
}: WebhookInfoDialogProps) {
  const [copiedUrl, setCopiedUrl] = useState<string | null>(null);
  const [copiedCurl, setCopiedCurl] = useState(false);
  const [copiedSecret, setCopiedSecret] = useState(false);
  const [showSecret, setShowSecret] = useState(false);
  const [showRegenerateAlert, setShowRegenerateAlert] = useState(false);
  const [isPending, startTransition] = useTransition();
  const [testPayload, setTestPayload] = useState('{\n  "event": "test_webhook",\n  "data": { "sample": true }\n}');
  const [isTesting, startTestTransition] = useTransition();

  const nodes = useAtomValue(nodesAtom);
  const setActiveExecutionId = useSetAtom(activeExecutionIdAtom);
  const setEditorMode = useSetAtom(editorModeAtom);

  const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";
  const defaultWebhookUrl = `${API_BASE}/api/webhooks/${workflow.id}`;

  const webhookSecret = (workflow as any).webhook_secret || workflow.webhook_secret || "N/A";

  const webhookNodes = useMemo(() => {
    return nodes.filter((n) => n.type === "WEBHOOK_TRIGGER");
  }, [nodes]);

  const customWebhookUrls = useMemo(() => {
    return webhookNodes.map((n) => {
      const path = n.data?.webhookPath ? String(n.data.webhookPath).replace(/^\//, "") : "";
      return {
        id: n.id,
        name: (n.data?.name as string) || "Webhook Trigger",
        path,
        url: path ? `${API_BASE}/api/webhooks/${workflow.id}/${path}` : defaultWebhookUrl,
        requireSignature: n.data?.requireSignature !== false,
      };
    });
  }, [webhookNodes, workflow.id, API_BASE, defaultWebhookUrl]);

  const curlExample = `curl -X POST ${defaultWebhookUrl} \\
  -H "Content-Type: application/json" \\
  -H "X-Autoyetu-Signature: <hmac-sha256-signature>" \\
  -d '${testPayload.replace(/\n/g, "")}'`;

  const handleCopy = (text: string, type: "curl" | "secret" | string) => {
    navigator.clipboard.writeText(text);
    if (type === "secret") {
      setCopiedSecret(true);
      setTimeout(() => setCopiedSecret(false), 2000);
      toast.success("Segredo copiado!");
    } else if (type === "curl") {
      setCopiedCurl(true);
      setTimeout(() => setCopiedCurl(false), 2000);
      toast.success("Comando cURL copiado!");
    } else {
      setCopiedUrl(type);
      setTimeout(() => setCopiedUrl(null), 2000);
      toast.success("URL copiada!");
    }
  };

  const handleRegenerate = () => {
    setShowRegenerateAlert(true);
  };

  const confirmRegenerate = () => {
    startTransition(async () => {
      const res = await regenerateWebhookSecretAction(workflow.id);
      if (res.success) {
        toast.success("Segredo de Webhook regenerado com sucesso.");
        setShowRegenerateAlert(false);
      } else {
        toast.error(res.error || "Erro ao regenerar o segredo.");
        setShowRegenerateAlert(false);
      }
    });
  };

  const handleTestWebhook = () => {
    let parsedBody: any = { test: true };
    try {
      if (testPayload.trim()) {
        parsedBody = JSON.parse(testPayload);
      }
    } catch {
      toast.error("Payload JSON inválido. Por favor corrija a sintaxe.");
      return;
    }

    startTestTransition(async () => {
      const res = await testWebhookAction(workflow.id, parsedBody);
      if (res.success && res.data) {
        toast.success("Webhook de teste disparado com sucesso!");
        if (res.data.execution_id) {
          setActiveExecutionId(res.data.execution_id);
          setEditorMode("EXECUTION_MODE");
          onOpenChange(false);
        }
      } else {
        toast.error(res.error || "Erro ao disparar webhook de teste");
      }
    });
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[650px] max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Webhook className="w-5 h-5 text-primary" />
            Endpoints & Segurança de Webhook
          </DialogTitle>
          <DialogDescription>
            Utilize as URLs e o segredo de assinatura para acionar a execução deste workflow a partir de sistemas externos com total segurança.
          </DialogDescription>
        </DialogHeader>

        <div className="grid gap-6 py-4">
          <div className="space-y-3">
            <Label className="font-bold text-sm">Default Webhook URL</Label>
            <div className="flex gap-2">
              <Input readOnly value={defaultWebhookUrl} className="font-mono text-xs bg-muted/50" />
              <Button
                variant="outline"
                size="icon"
                onClick={() => handleCopy(defaultWebhookUrl, defaultWebhookUrl)}
                className="shrink-0"
              >
                {copiedUrl === defaultWebhookUrl ? <Check className="w-4 h-4 text-emerald-500" /> : <Copy className="w-4 h-4" />}
              </Button>
            </div>
          </div>

          {customWebhookUrls.length > 0 && (
            <div className="space-y-3 p-4 border rounded-lg bg-muted/30">
              <Label className="font-bold text-xs">Endpoints de Webhook no Workflow ({customWebhookUrls.length})</Label>
              <div className="space-y-2">
                {customWebhookUrls.map((item) => (
                  <div key={item.id} className="space-y-1 bg-card p-2.5 rounded border">
                    <div className="flex items-center justify-between text-xs">
                      <span className="font-semibold">{item.name}</span>
                      <span className="font-mono text-[10px] text-muted-foreground">
                        {item.path ? `Path: /${item.path}` : "Default Path"}
                      </span>
                    </div>
                    <div className="flex gap-2 mt-1">
                      <Input readOnly value={item.url} className="font-mono text-xs h-7 bg-muted/50" />
                      <Button
                        variant="outline"
                        size="icon"
                        onClick={() => handleCopy(item.url, item.url)}
                        className="shrink-0 h-7 w-7"
                      >
                        {copiedUrl === item.url ? <Check className="w-3.5 h-3.5 text-emerald-500" /> : <Copy className="w-3.5 h-3.5" />}
                      </Button>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}

          <div className="p-4 border rounded-lg bg-amber-500/5 space-y-4">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <KeyRound className="w-4 h-4 text-amber-600" />
                <Label className="text-amber-700 font-bold">Segredo de Assinatura (HMAC)</Label>
              </div>
              <Button 
                variant="outline" 
                size="sm" 
                onClick={handleRegenerate}
                disabled={isPending}
                className="h-7 text-xs border-amber-200 hover:bg-amber-100 text-amber-700"
              >
                {isPending ? <Loader2 className="w-3 h-3 mr-1 animate-spin" /> : <RefreshCw className="w-3 h-3 mr-1" />}
                Regenerar
              </Button>
            </div>
            
            <div className="flex gap-2">
              <div className="relative flex-1">
                <Input 
                  readOnly 
                  type={showSecret ? "text" : "password"}
                  value={webhookSecret} 
                  className="font-mono text-xs pr-10" 
                />
                <Button
                  variant="ghost"
                  size="icon"
                  className="absolute right-1 top-1 h-7 w-7 text-muted-foreground"
                  onClick={() => setShowSecret(!showSecret)}
                >
                  {showSecret ? <EyeOff className="w-3 h-3" /> : <Eye className="w-3 h-3" />}
                </Button>
              </div>
              <Button
                variant="outline"
                size="icon"
                onClick={() => handleCopy(webhookSecret, "secret")}
                className="shrink-0"
              >
                {copiedSecret ? <Check className="w-4 h-4 text-emerald-500" /> : <Copy className="w-4 h-4" />}
              </Button>
            </div>
            
            <div className="text-xs text-amber-700/80 space-y-2">
              <p>
                <strong>Assinatura Obrigatória:</strong> Os pedidos que exigem validação devem incluir o cabeçalho <code>X-Autoyetu-Signature</code> contendo o hash <strong>HMAC-SHA256</strong> (hex) do raw body.
              </p>
            </div>
          </div>

          {/* Test Trigger Section */}
          <div className="p-4 border border-blue-500/20 bg-blue-500/5 rounded-lg space-y-3">
            <div className="flex items-center justify-between">
              <span className="text-xs font-bold text-blue-600">Testar Webhook no Editor</span>
              <Button
                type="button"
                size="sm"
                onClick={handleTestWebhook}
                disabled={isTesting}
                className="bg-blue-600 hover:bg-blue-700 text-white text-xs h-8"
              >
                {isTesting ? (
                  <Loader2 className="w-3.5 h-3.5 mr-1.5 animate-spin" />
                ) : (
                  <Play className="w-3.5 h-3.5 mr-1.5" />
                )}
                Enviar Payload de Teste
              </Button>
            </div>
            <p className="text-xs text-muted-foreground">
              Dispare um evento de teste direto do editor para validar a execução do workflow e inspecionar a resposta em tempo real.
            </p>
            <Textarea
              value={testPayload}
              onChange={(e) => setTestPayload(e.target.value)}
              className="font-mono text-xs h-24 bg-card"
              placeholder="Digite o payload JSON de teste..."
            />
          </div>

          <div className="space-y-2">
            <Label>Exemplo (cURL)</Label>
            <div className="relative">
              <pre className="bg-muted p-4 rounded-lg font-mono text-xs overflow-x-auto text-muted-foreground border">
                {curlExample}
              </pre>
              <Button
                variant="ghost"
                size="icon"
                onClick={() => handleCopy(curlExample, "curl")}
                className="absolute top-2 right-2 h-7 w-7 bg-background/50 hover:bg-background shadow-xs"
              >
                {copiedCurl ? <Check className="w-3.5 h-3.5 text-emerald-500" /> : <Copy className="w-3.5 h-3.5" />}
              </Button>
            </div>
          </div>
        </div>
      </DialogContent>
      <AlertDialog open={showRegenerateAlert} onOpenChange={setShowRegenerateAlert}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Regenerar Segredo</AlertDialogTitle>
            <AlertDialogDescription>
              Tem a certeza que deseja regenerar o segredo? Todos os sistemas externos que enviam webhooks atualmente irão falhar com erro 401 até serem atualizados com o novo segredo.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction onClick={confirmRegenerate} disabled={isPending} className="bg-destructive hover:bg-destructive/90 text-destructive-foreground">
              {isPending ? <Loader2 className="w-4 h-4 animate-spin mr-2" /> : null}
              Regenerar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </Dialog>
  );
}
```

---

## `frontend/src/features/editor/components/workflow-import-export.tsx`

```tsx
"use client";

import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { DownloadIcon, UploadIcon, ChevronDownIcon } from "lucide-react";
import { useReactFlow } from "@xyflow/react";
import { useSuspenseWorkflow } from "@/features/workflows/hooks/use-workflows";
import { useCallback, useRef } from "react";
import { toast } from "sonner";

interface WorkflowImportExportProps {
  workflowId: string;
}

export const WorkflowImportExport = ({
  workflowId,
}: WorkflowImportExportProps) => {
  const { getNodes, getEdges, addNodes, addEdges } = useReactFlow();
  const { data: workflow } = useSuspenseWorkflow(workflowId);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const exportAsJSON = useCallback(() => {
    const currentNodes = getNodes();
    const currentEdges = getEdges();

    const exportData = {
      version: "1.0",
      name: workflow?.name || "Workflow",
      exportedAt: new Date().toISOString(),
      nodes: currentNodes.map((n) => ({
        id: n.id,
        type: n.type,
        position: n.position,
        data: n.data,
      })),
      edges: currentEdges.map((e) => ({
        id: e.id,
        source: e.source,
        target: e.target,
        sourceHandle: e.sourceHandle,
        targetHandle: e.targetHandle,
      })),
    };

    const blob = new Blob([JSON.stringify(exportData, null, 2)], {
      type: "application/json",
    });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `${workflow?.name || "workflow"}.json`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);

    toast.success("Workflow exportado como JSON");
  }, [getNodes, getEdges, workflow]);

  const exportAsYAML = useCallback(() => {
    const currentNodes = getNodes();
    const currentEdges = getEdges();

    const exportData = {
      version: "1.0",
      name: workflow?.name || "Workflow",
      exportedAt: new Date().toISOString(),
      nodes: currentNodes.map((n) => ({
        id: n.id,
        type: n.type,
        position: { x: n.position.x, y: n.position.y },
        data: n.data,
      })),
      edges: currentEdges.map((e) => ({
        id: e.id,
        source: e.source,
        target: e.target,
        sourceHandle: e.sourceHandle,
        targetHandle: e.targetHandle,
      })),
    };

    const yaml = jsonToYaml(exportData);
    const blob = new Blob([yaml], { type: "text/yaml" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `${workflow?.name || "workflow"}.yaml`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);

    toast.success("Workflow exportado como YAML");
  }, [getNodes, getEdges, workflow]);

  const importFromFile = useCallback(() => {
    fileInputRef.current?.click();
  }, []);

  const handleFileImport = useCallback(
    async (e: React.ChangeEvent<HTMLInputElement>) => {
      const file = e.target.files?.[0];
      if (!file) return;

      try {
        const text = await file.text();
        let importData: any;

        if (file.name.endsWith(".json")) {
          importData = JSON.parse(text);
        } else if (file.name.endsWith(".yaml") || file.name.endsWith(".yml")) {
          importData = jsonFromYaml(text);
        } else {
          toast.error("Formato não suportado. Use JSON ou YAML.");
          return;
        }

        if (!importData.nodes || !Array.isArray(importData.nodes)) {
          toast.error("Arquivo inválido: nodes não encontrados");
          return;
        }

        const newNodes = importData.nodes.map((n: any) => ({
          id: n.id || crypto.randomUUID(),
          type: n.type,
          position: n.position || { x: 0, y: 0 },
          data: n.data || {},
        }));

        const newEdges = (importData.edges || []).map((e: any) => ({
          id: e.id || crypto.randomUUID(),
          source: e.source,
          target: e.target,
          sourceHandle: e.sourceHandle,
          targetHandle: e.targetHandle,
        }));

        addNodes(newNodes);
        if (newEdges.length > 0) {
          addEdges(newEdges);
        }

        toast.success(`${newNodes.length} node(s) importado(s)`);
      } catch {
        toast.error("Erro ao importar arquivo");
      }

      if (fileInputRef.current) {
        fileInputRef.current.value = "";
      }
    },
    [addNodes, addEdges]
  );

  return (
    <>
      <input
        type="file"
        ref={fileInputRef}
        onChange={handleFileImport}
        accept=".json,.yaml,.yml"
        className="hidden"
      />
      <DropdownMenu>
        <DropdownMenuTrigger
          render={
            <Button size="sm" variant="outline" className="cursor-pointer" />
          }
        >
          <DownloadIcon className="size-4 mr-1" />
          Exportar
          <ChevronDownIcon className="size-3 ml-1" />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuItem onClick={exportAsJSON} className="cursor-pointer">
            <DownloadIcon className="size-4 mr-2" />
            Exportar como JSON
          </DropdownMenuItem>
          <DropdownMenuItem onClick={exportAsYAML} className="cursor-pointer">
            <DownloadIcon className="size-4 mr-2" />
            Exportar como YAML
          </DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem onClick={importFromFile} className="cursor-pointer">
            <UploadIcon className="size-4 mr-2" />
            Importar arquivo
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </>
  );
};

// Simple YAML helpers
function jsonToYaml(obj: any, indent = 0): string {
  const spaces = "  ".repeat(indent);
  let yaml = "";

  if (typeof obj === "object" && obj !== null) {
    if (Array.isArray(obj)) {
      if (obj.length === 0) return "[]";
      for (const item of obj) {
        if (typeof item === "object" && item !== null) {
          yaml += `${spaces}-\n${jsonToYaml(item, indent + 1)}`;
        } else {
          yaml += `${spaces}- ${JSON.stringify(item)}\n`;
        }
      }
    } else {
      for (const [key, value] of Object.entries(obj)) {
        if (typeof value === "object" && value !== null) {
          yaml += `${spaces}${key}:\n${jsonToYaml(value, indent + 1)}`;
        } else {
          yaml += `${spaces}${key}: ${JSON.stringify(value)}\n`;
        }
      }
    }
  } else {
    yaml = `${spaces}${JSON.stringify(obj)}\n`;
  }

  return yaml;
}

function jsonFromYaml(yaml: string): any {
  const lines = yaml.split("\n");
  const result: any = {};
  let currentObj = result;

  for (const line of lines) {
    const trimmed = line.trim();
    if (!trimmed || trimmed.startsWith("#")) continue;

    const match = trimmed.match(/^(\w[\w\s]*):\s*(.*)$/);

    if (match) {
      const [, key, value] = match;
      const cleanKey = key.trim();

      if (value === "" || value === undefined) {
        currentObj[cleanKey] = {};
        currentObj = currentObj[cleanKey];
      } else {
        try {
          currentObj[cleanKey] = JSON.parse(value);
        } catch {
          currentObj[cleanKey] = value.replace(/^["']|["']$/g, "");
        }
      }
    }
  }

  return result;
}
```

---

## `frontend/src/features/editor/config/node-types.tsx`

```tsx
import { Node, Edge, NodeTypes } from "@xyflow/react";
import {
  WorkflowNode,
  WorkflowConnection,
  NodeType,
} from "@/features/workflows/types/workflow.types";
import { InitialNode } from "../components/nodes/initial-node";
import { createGenericNode } from "../components/nodes/generic-node";
import type { NodeDescriptor } from "../types/node-descriptor.types";

/**
 * buildNodeTypes — Dynamically builds the React Flow nodeTypes map from descriptors.
 * INITIAL node is always included (it's the placeholder for empty workflows).
 * All other nodes are created via createGenericNode from their descriptor.
 */
const genericNodeComponentCache = new Map<string, React.ComponentType<any>>();

export function buildNodeTypes(descriptors: NodeDescriptor[]): NodeTypes {
  const types: Record<string, React.ComponentType<any>> = {
    INITIAL: InitialNode,
  };
  for (const desc of descriptors) {
    if (!genericNodeComponentCache.has(desc.type)) {
      genericNodeComponentCache.set(desc.type, createGenericNode(desc));
    }
    types[desc.type] = genericNodeComponentCache.get(desc.type)!;
  }
  return types;
}

/**
 * Default nodeTypes — used as fallback before descriptors are loaded.
 * Only contains the INITIAL placeholder node.
 */
export const defaultNodeTypes: NodeTypes = {
  INITIAL: InitialNode,
};

const UUID_REGEX =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

function ensureUUID(id?: string): string {
  if (id && UUID_REGEX.test(id)) {
    return id;
  }
  return crypto.randomUUID();
}

/**
 * Converts a DB WorkflowNode into a React Flow Node object.
 */
export function mapWorkflowNodeToReactFlowNode(n: WorkflowNode): Node {
  const nodeType = n.type || "INITIAL";
  const posX = n.position_x ?? n.position?.x ?? 0;
  const posY = n.position_y ?? n.position?.y ?? 0;
  return {
    id: n.id,
    position: { x: posX, y: posY },
    data: { label: n.name || n.type, ...n.data, status: "initial" },
    type: nodeType,
  };
}

/**
 * Converts an array of DB WorkflowNodes into React Flow Nodes.
 */
export function mapWorkflowNodesToReactFlowNodes(
  nodes?: WorkflowNode[],
): Node[] {
  if (!nodes || nodes.length === 0) {
    return [
      {
        id: crypto.randomUUID(),
        position: { x: 0, y: 0 },
        data: { label: "Initial Node" },
        type: "INITIAL",
      },
    ];
  }
  return nodes.map(mapWorkflowNodeToReactFlowNode);
}

/**
 * Generates custom EdgeText label configuration with distinct color themes:
 * - Green (#16a34a) for TRUE and DONE
 * - Red (#dc2626) for FALSE and LOOP
 * - Slate/Indigo (#6366f1) for other branches
 */
export function getEdgeLabelConfig(sourceHandle?: string | null) {
  if (!sourceHandle || sourceHandle === "main") return {};

  const name = sourceHandle.toLowerCase();
  let bgColor = "#6366f1"; // Default indigo/slate for other branches

  if (name === "true" || name === "done") {
    bgColor = "#16a34a"; // Green
  } else if (name === "false" || name === "loop") {
    bgColor = "#dc2626"; // Red
  }

  return {
    label: sourceHandle.toUpperCase(),
    labelShowBg: true,
    labelStyle: {
      fill: "#ffffff",
      fontWeight: 600,
      fontSize: 9,
      fontFamily: "Inter, system-ui, sans-serif",
      letterSpacing: "0.04em",
    },
    labelBgStyle: {
      fill: bgColor,
      fillOpacity: 0.9,
      rx: 3,
      ry: 3,
    },
    labelBgPadding: [4, 2] as [number, number],
    labelBgBorderRadius: 3,
  };
}

/**
 * Converts an array of DB WorkflowConnections into React Flow Edges.
 */
export function mapWorkflowConnectionsToReactFlowEdges(
  connections?: WorkflowConnection[],
): Edge[] {
  if (!connections || connections.length === 0) return [];
  return connections.map((c) => {
    const edgeStyleConfig = getEdgeLabelConfig(c.from_output);
    return {
      id: c.id,
      source: c.from_node_id,
      target: c.to_node_id,
      sourceHandle: c.from_output,
      targetHandle: c.to_input,
      type: "smart",
      ...edgeStyleConfig,
    };
  });
}

/**
 * Converts React Flow Nodes back into DB WorkflowNodes for saving to backend.
 */
export function mapReactFlowNodesToDBNodes(
  nodes: Node[],
  workflowId: string,
): WorkflowNode[] {
  return nodes.map((n) => ({
    id: ensureUUID(n.id),
    workflow_id: workflowId,
    name:
      (n.data?.label as string) ||
      (n.data?.name as string) ||
      (n.type as string) ||
      "Node",
    type: (n.type as NodeType) || "INITIAL",
    position_x: n.position.x,
    position_y: n.position.y,
    position: { x: n.position.x, y: n.position.y },
    data: n.data || {},
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
  }));
}

/**
 * Converts React Flow Edges back into DB WorkflowConnections for saving to backend.
 */
export function mapReactFlowEdgesToDBConnections(
  edges: Edge[],
  workflowId: string,
): WorkflowConnection[] {
  return edges.map((e) => ({
    id: ensureUUID(e.id),
    workflow_id: workflowId,
    from_node_id: e.source,
    to_node_id: e.target,
    from_output: e.sourceHandle || "main",
    to_input: e.targetHandle || "main",
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
  }));
}
```

---

## `frontend/src/features/editor/hooks/use-keyboard-shortcuts.ts`

```typescript
"use client";

import { useEffect, useCallback } from "react";
import { useAtomValue } from "jotai";
import { useReactFlow } from "@xyflow/react";
import { nodesAtom, edgesAtom } from "../store/atoms";
import { useUpdateWorkflow } from "@/features/workflows/hooks/use-workflows";
import { toast } from "sonner";
import { generateUniqueVariableName } from "../utils/naming";

export function useKeyboardShortcuts(workflowId: string) {
  const { getNodes, getEdges, setNodes, addNodes, addEdges, deleteElements } =
    useReactFlow();
  const nodes = useAtomValue(nodesAtom);
  const edges = useAtomValue(edgesAtom);
  const saveWorkflow = useUpdateWorkflow();

  // Ctrl+S - Save
  const handleSave = useCallback(async () => {
    const currentNodes = getNodes();
    const currentEdges = getEdges();

    try {
      await saveWorkflow.mutateAsync({
        id: workflowId,
        nodes: currentNodes,
        edges: currentEdges,
      });
      toast.success("Workflow salvo!");
    } catch {
      toast.error("Erro ao salvar workflow");
    }
  }, [getNodes, getEdges, workflowId, saveWorkflow]);

  // Ctrl+C - Copy selected nodes
  const handleCopy = useCallback(() => {
    const selectedNodes = getNodes().filter((n) => n.selected);
    const selectedEdges = getEdges().filter((e) => e.selected);

    if (selectedNodes.length === 0) {
      toast.info("Nenhum node selecionado");
      return;
    }

    const clipboardData = {
      nodes: selectedNodes,
      edges: selectedEdges,
    };

    navigator.clipboard.writeText(JSON.stringify(clipboardData));
    toast.success(`${selectedNodes.length} node(s) copiado(s)`);
  }, [getNodes, getEdges]);

  // Ctrl+V - Paste nodes
  const handlePaste = useCallback(async () => {
    try {
      const text = await navigator.clipboard.readText();
      const clipboardData = JSON.parse(text);

      if (!clipboardData.nodes || !Array.isArray(clipboardData.nodes)) {
        return;
      }

      const currentNodes = getNodes();
      const accumNodes = [...currentNodes];

      const newNodes = clipboardData.nodes.map((node: any) => {
        const nodeData = { ...(node.data || {}) };
        if (nodeData.variableName && node.type) {
          nodeData.variableName = generateUniqueVariableName(node.type, accumNodes);
        }
        const createdNode = {
          ...node,
          id: crypto.randomUUID(),
          position: {
            x: node.position.x + 50,
            y: node.position.y + 50,
          },
          data: nodeData,
          selected: false,
        };
        accumNodes.push(createdNode);
        return createdNode;
      });

      const newEdges = (clipboardData.edges || []).map((edge: any) => ({
        ...edge,
        id: crypto.randomUUID(),
      }));

      addNodes(newNodes);
      if (newEdges.length > 0) {
        addEdges(newEdges);
      }

      toast.success(`${newNodes.length} node(s) colado(s)`);
    } catch {
      // Clipboard doesn't contain valid JSON or not accessible
    }
  }, [addNodes, addEdges, getNodes]);

  // Ctrl+A - Select all
  const handleSelectAll = useCallback(() => {
    const allNodes = getNodes();
    setNodes(allNodes.map((n) => ({ ...n, selected: true })));
  }, [getNodes, setNodes]);

  // Delete - Delete selected
  const handleDelete = useCallback(() => {
    const selectedNodes = getNodes().filter((n) => n.selected);
    const selectedEdges = getEdges().filter((e) => e.selected);

    if (selectedNodes.length === 0 && selectedEdges.length === 0) return;

    deleteElements({
      nodes: selectedNodes,
      edges: selectedEdges,
    });

    toast.success(`${selectedNodes.length} node(s) removido(s)`);
  }, [getNodes, getEdges, deleteElements]);

  useEffect(() => {
    const shouldIgnoreCanvasShortcut = (e: KeyboardEvent): boolean => {
      const target = e.target as HTMLElement | null;
      if (!target) return false;

      const tagName = target.tagName;
      const isInputOrTextArea =
        tagName === "INPUT" ||
        tagName === "TEXTAREA" ||
        tagName === "SELECT" ||
        target.isContentEditable ||
        target.getAttribute("contenteditable") === "true";

      if (isInputOrTextArea) return true;

      // Ignorar se o foco estiver dentro do Editor Monaco, Modais/Dialogs do Radix, Formulários ou Sidebars
      const isInsideInteractiveOverlay =
        target.closest(".monaco-editor") !== null ||
        target.closest("[role='dialog']") !== null ||
        target.closest("[data-radix-portal]") !== null ||
        target.closest("form") !== null ||
        target.closest("aside") !== null;

      if (isInsideInteractiveOverlay) return true;

      // Se houver texto selecionado no ecrã (ex: copiando Node ID ou um texto qualquer)
      const selection = window.getSelection();
      if (selection && selection.toString().length > 0) {
        const isCtrl = e.ctrlKey || e.metaKey;
        const key = e.key.toLowerCase();
        if (isCtrl && (key === "c" || key === "x")) {
          return true; // Deixa o browser copiar/cortar o texto nativamente!
        }
      }

      return false;
    };

    const handleKeyDown = (e: KeyboardEvent) => {
      const isCtrl = e.ctrlKey || e.metaKey;

      // Ctrl+S (Salvar) funciona sempre, independentemente do foco
      if (isCtrl && e.key.toLowerCase() === "s") {
        e.preventDefault();
        handleSave();
        return;
      }

      // Para todos os outros atalhos do canvas (Copiar, Colar, Selecionar Tudo, Apagar), ignora se estiver em inputs/modais
      if (shouldIgnoreCanvasShortcut(e)) {
        return;
      }

      if (isCtrl && e.key.toLowerCase() === "c") {
        e.preventDefault();
        handleCopy();
      } else if (isCtrl && e.key.toLowerCase() === "v") {
        e.preventDefault();
        handlePaste();
      } else if (isCtrl && e.key.toLowerCase() === "a") {
        e.preventDefault();
        handleSelectAll();
      } else if (e.key === "Delete" || e.key === "Backspace") {
        e.preventDefault();
        handleDelete();
      }
    };

    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [handleSave, handleCopy, handlePaste, handleSelectAll, handleDelete]);
}
```

---

## `frontend/src/features/editor/hooks/use-node-descriptors.ts`

```typescript
"use client";

import { useQuery, useSuspenseQuery } from "@tanstack/react-query";
import { clientFetchApi } from "@/lib/client-api";
import type {
  HierarchyTree,
  NodeDescriptor,
  NodeTypesResponse,
} from "../types/node-descriptor.types";

/**
 * Fetches all node type descriptors from the backend.
 * Uses React Query with a staleTime since descriptors rarely change at runtime.
 */
export function useNodeDescriptors() {
  return useSuspenseQuery<NodeDescriptor[]>({
    queryKey: ["node-types"],
    queryFn: async () => {
      const res = (await clientFetchApi("/node-types")) as NodeTypesResponse;
      return res.nodeTypes ?? [];
    },
    staleTime: 5 * 60 * 1000,
  });
}

/**
 * Fetches the 4-level node hierarchy tree from the backend.
 */
export function useNodeHierarchy() {
  return useQuery<{ hierarchy?: HierarchyTree; nodeTypes: NodeDescriptor[] }>({
    queryKey: ["node-types-hierarchy"],
    queryFn: async () => {
      const res = (await clientFetchApi("/node-types")) as NodeTypesResponse;
      return {
        hierarchy: res.hierarchy,
        nodeTypes: res.nodeTypes ?? [],
      };
    },
    staleTime: 5 * 60 * 1000,
  });
}

/**
 * Searches node types via GET /api/node-types?search=...
 */
export function useSearchNodeTypes(searchQuery: string) {
  const trimmed = searchQuery.trim();
  return useQuery<NodeDescriptor[]>({
    queryKey: ["node-types-search", trimmed],
    queryFn: async () => {
      if (!trimmed) return [];
      const res = (await clientFetchApi(
        `/node-types?search=${encodeURIComponent(trimmed)}`,
      )) as NodeTypesResponse;
      return res.nodeTypes ?? [];
    },
    enabled: trimmed.length > 0,
    staleTime: 60 * 1000,
  });
}

/**
 * Helper to find a descriptor by node type from a list.
 */
export function findDescriptor(
  descriptors: NodeDescriptor[],
  nodeType: string,
): NodeDescriptor | undefined {
  return descriptors.find((d) => d.type === nodeType);
}
```

---

## `frontend/src/features/editor/hooks/use-workflow-websocket.ts`

```typescript
"use client";

import { useEffect, useRef, useCallback } from "react";
import { useAtom, useAtomValue, useSetAtom } from "jotai";
import { toast } from "sonner";
import {
  nodesAtom,
  edgesAtom,
  nodeIODataAtom,
  activeExecutionIdAtom,
  editorModeAtom,
} from "../store/atoms";
import { NodeStatus } from "@/components/node-status-indicator";
import { fetchApi } from "@/lib/api";

interface WsEvent {
  type: string;
  executionId?: string;
  nodeId?: string;
  status?: string;
  step?: string;
  retry?: number;
  message?: string;
  output?: unknown;
  data?: unknown;
}

export function useWorkflowWebSocket() {
  const [, setNodes] = useAtom(nodesAtom);
  const [, setEdges] = useAtom(edgesAtom);
  const [, setNodeIOData] = useAtom(nodeIODataAtom);
  const activeExecutionId = useAtomValue(activeExecutionIdAtom);
  const activeExecutionIdRef = useRef(activeExecutionId);
  const _setActiveExecutionId = useSetAtom(activeExecutionIdAtom);
  const setEditorMode = useSetAtom(editorModeAtom);

  // Wrapper que actualiza o ref imediatamente (síncrono) E o atom (assíncrono via re-render).
  // Resolve a race condition: eventos WS podem chegar antes do useEffect sincronizar o ref.
  const setActiveExecutionId = useCallback((id: string | null) => {
    activeExecutionIdRef.current = id; // imediato — sem esperar re-render
    _setActiveExecutionId(id);
  }, [_setActiveExecutionId]);

  // useEffect como backup para manter o ref sincronizado com mudanças externas ao hook
  useEffect(() => {
    activeExecutionIdRef.current = activeExecutionId;
  }, [activeExecutionId]);

  const wsRef = useRef<WebSocket | null>(null);
  const reconnectTimeoutRef = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const reconnectAttempts = useRef(0);
  const maxReconnectAttempts = 10;
  const executionStartedRef = useRef(false);


  const resetNodesToInitial = useCallback(() => {
    setNodes((prev) =>
      prev.map((node) => ({
        ...node,
        data: { ...node.data, status: "initial" as NodeStatus },
      })),
    );
    setEdges((prev) =>
      prev.map((edge) => ({
        ...edge,
        animated: false,
        style: {},
      })),
    );
    setNodeIOData({});
  }, [setNodes, setEdges, setNodeIOData]);

  const handleMessage = useCallback(
    (data: WsEvent) => {
      console.log("[Editor WebSocket Event]", data);

      // Filtro estrito por executionId para eventos de nodes.
      // Só processa eventos onde executionId === activeExecutionId exactamente.
      // Isto protege o editor de execuções de produção (scheduler, webhooks em prod, etc.)
      // mesmo que o backend envie algum evento inesperadamente.
      if (
        data.type === "node-status" ||
        data.type === "node-input" ||
        data.type === "node-output"
      ) {
        const activeId = activeExecutionIdRef.current;
        // Sem execução de teste activa no editor → ignora qualquer evento de node
        if (!activeId) return;
        // executionId do evento não coincide com a execução activa → ignora
        if (data.executionId && data.executionId !== activeId) return;
      }

      switch (data.type) {
        case "node-status": {
          if (!data.nodeId || !data.status) return;
          const status = data.status as NodeStatus;
          const nodeId = data.nodeId;

          console.log(`[WS Node Status] Node: ${nodeId} -> ${status}`);

          if (!executionStartedRef.current && status === "loading") {
            executionStartedRef.current = true;
            resetNodesToInitial();
          }

          if (status === "loading") {
            setNodes((prev) =>
              prev.map((node) =>
                node.id === nodeId ? { ...node, data: { ...node.data, status: "loading" } } : node
              )
            );
            setEdges((prev) =>
              prev.map((edge) =>
                edge.target === nodeId
                  ? { ...edge, animated: true, style: { ...edge.style, stroke: "#3b82f6", strokeWidth: 2 } }
                  : edge
              )
            );
          } else {
            // Garantir que a animação de "loading" fica visível por pelo menos 300ms
            setTimeout(() => {
              setNodes((prev) =>
                prev.map((node) =>
                  node.id === nodeId ? { ...node, data: { ...node.data, status } } : node
                )
              );
              setEdges((prev) =>
                prev.map((edge) => {
                  if (edge.target === nodeId) {
                    if (status === "success") {
                      return { ...edge, animated: false, style: { ...edge.style, stroke: "#16a34a", strokeWidth: 2 } };
                    }
                    if (status === "error") {
                      return { ...edge, animated: false, style: { ...edge.style, stroke: "#dc2626", strokeWidth: 2 } };
                    }
                    if (status === "paused") {
                      return { ...edge, animated: false, style: { ...edge.style, stroke: "#f59e0b", strokeWidth: 2 } };
                    }
                  }
                  return edge;
                })
              );
            }, 300);
          }
          break;
        }

        case "node-input": {
          if (!data.nodeId || !data.data) return;
          console.log(`[WS Node Input] Node: ${data.nodeId}`, data.data);
          setNodeIOData((prev) => ({
            ...prev,
            [data.nodeId!]: {
              ...prev[data.nodeId!],
              input: data.data,
            },
          }));
          break;
        }

        case "node-output": {
          if (!data.nodeId) return;
          const outputData = data.data ?? data.output;
          if (!outputData) return;
          console.log(`[WS Node Output] Node: ${data.nodeId}`, outputData);
          setNodeIOData((prev) => ({
            ...prev,
            [data.nodeId!]: {
              ...prev[data.nodeId!],
              output: outputData,
            },
          }));
          break;
        }

        case "execution-completed": {
          console.log(`[WS Execution Completed] Status: ${data.status}`, data.message);
          const activeId = activeExecutionIdRef.current;
          if (!data.executionId || !activeId || data.executionId === activeId) {
            setTimeout(() => {
              executionStartedRef.current = false;
              setEdges((prev) =>
                prev.map((edge) => ({
                  ...edge,
                  animated: false,
                })),
              );
              setActiveExecutionId(null);
              setEditorMode("EDIT_MODE");
            }, 700);
          }
          break;
        }

        case "oauth-success": {
          console.log("[WS OAuth Success]", data.message, data.data);
          toast.success(data.message || "Conexão OAuth2 estabelecida com sucesso!");
          break;
        }
      }
    },
    [setNodes, setEdges, setNodeIOData, resetNodesToInitial, setActiveExecutionId, setEditorMode],
  );

  const connect = useCallback(async () => {
    // Não abrir uma segunda conexão se já há uma activa
    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) return;

    let token = "";
    try {
      const res = await fetchApi("/auth/ws-token");
      token = res.token;
    } catch {
      return;
    }
    if (!token) return;

    // Usar window.location para passar pelo proxy Vite (ws: true em vite.config.ts → localhost:8080)
    const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    const url = `${protocol}//${window.location.host}/api/ws?token=${encodeURIComponent(token)}`;

    console.log("[WS] Connecting to:", url);
    const ws = new WebSocket(url);
    wsRef.current = ws;

    ws.onopen = () => {
      console.log("[WS] Editor WebSocket connected successfully!");
      reconnectAttempts.current = 0;
      executionStartedRef.current = false;
    };

    ws.onmessage = (event) => {
      try {
        const data: WsEvent = JSON.parse(event.data);
        handleMessage(data);
      } catch (err) {
        console.warn("[WS] Error parsing JSON message:", err, event.data);
      }
    };

    ws.onclose = (event) => {
      console.log("[WS] Editor WebSocket closed:", event.code, event.reason || "Connection lost");
      wsRef.current = null;
      if (reconnectAttempts.current < maxReconnectAttempts) {
        const delay = Math.min(1000 * 2 ** reconnectAttempts.current, 30000);
        reconnectAttempts.current++;
        console.log(`[WS] Reconnecting in ${delay}ms (attempt ${reconnectAttempts.current}/${maxReconnectAttempts})`);
        reconnectTimeoutRef.current = setTimeout(() => connect(), delay);
      }
    };

    ws.onerror = (err) => {
      console.error("[WS] WebSocket error:", err);
      ws.close();
    };
  }, [handleMessage]);

  useEffect(() => {
    connect();
    return () => {
      if (reconnectTimeoutRef.current) {
        clearTimeout(reconnectTimeoutRef.current);
      }
      if (wsRef.current) {
        wsRef.current.close();
        wsRef.current = null;
      }
    };
  }, [connect]);
}
```

---

## `frontend/src/features/editor/store/atoms.ts`

```typescript
import { atom } from "jotai";
import { Node, Edge } from "@xyflow/react";

export interface EditorInstance {
  getNodes: () => Node[];
  getEdges: () => Edge[];
  screenToFlowPosition?: (position: { x: number; y: number }) => { x: number; y: number };
  [key: string]: any;
}

export const editorAtom = atom<EditorInstance | null>(null);
export const nodesAtom = atom<Node[]>([]);
export const edgesAtom = atom<Edge[]>([]);

export type EditorMode = "EDIT_MODE" | "EXECUTION_MODE" | "READ_ONLY_MODE";

export const editorModeAtom = atom<EditorMode>("EDIT_MODE");
export const activeExecutionIdAtom = atom<string | null>(null);

/** Per-node I/O data from the last execution, keyed by nodeId */
export const nodeIODataAtom = atom<
  Record<string, { input: any; output: any }>
>({});
```

---

## `frontend/src/features/editor/types/node-descriptor.types.ts`

```typescript
// Node Descriptor types — mirrors the backend Go types exactly.
// These are fetched from GET /api/node-types and used to dynamically render node UIs.

export interface RootCategory {
  id: string;
  displayName: string;
  icon: string;
  order: number;
}

export interface RootCategoryWithIntegrations extends RootCategory {
  integrations: IntegrationWithGroups[];
}

export interface Integration {
  id: string;
  rootCategoryId: string;
  displayName: string;
  description?: string;
  icon: string;
  color?: string;
  order: number;
  isComingSoon?: boolean;
}

export interface IntegrationWithGroups extends Integration {
  groups: GroupWithNodes[];
}

export interface ActionGroup {
  id: string;
  integrationId: string;
  displayName: string;
  icon?: string;
  order: number;
}

export interface GroupWithNodes extends ActionGroup {
  nodes: NodeDescriptor[];
}

export interface HierarchyTree {
  rootCategories: RootCategoryWithIntegrations[];
}

export interface NodeDescriptor {
  type: string;
  displayName: string;
  description: string;
  icon: string;
  category: "trigger" | "action" | "transform" | "flow";
  version: number;
  rootCategoryId?: string;
  integrationId?: string;
  groupId?: string;
  tags?: string[];
  inputs: PortDef[];
  outputs: PortDef[];
  credentials?: CredentialRef[];
  properties: NodeProperty[];
  defaults?: Record<string, any>;
  comingSoon?: boolean;
  isCustom?: boolean;
}

export interface PortDef {
  name: string;
  type: string;
}

export interface CredentialRef {
  name: string;
  required: boolean;
}

export interface NodeProperty {
  displayName: string;
  name: string;
  type:
    | "string"
    | "number"
    | "boolean"
    | "options"
    | "json"
    | "javascript"
    | "keyValuePairs"
    | "collection";
  default?: any;
  required?: boolean;
  description?: string;
  placeholder?: string;
  options?: OptionValue[];
  displayOptions?: DisplayRule;
  typeOptions?: Record<string, any>;
  properties?: NodeProperty[]; // For collection (nested)
  group?: "parameter" | "setting"; // Controls which tab renders this field. Default is "parameter".
}

export interface OptionValue {
  name: string;
  value: any;
  description?: string;
}

export interface DisplayRule {
  show?: Record<string, any[]>;
  hide?: Record<string, any[]>;
}

export interface NodeTypesResponse {
  hierarchy?: HierarchyTree;
  nodeTypes: NodeDescriptor[];
  totalNodes?: number;
  total?: number;
  grouped?: Record<string, NodeDescriptor[]>;
}
```

---

## `frontend/src/features/editor/utils/naming.ts`

```typescript
import type { Node } from "@xyflow/react";

/**
 * Converts a string to camelCase.
 * Example: HTTP_REQUEST -> httpRequest
 */
function toCamelCase(str: string): string {
  if (!str) return "";
  
  // Convert from SCREAMING_SNAKE_CASE or snake_case or kebab-case
  const words = str.split(/[-_]+/).filter(Boolean);
  if (words.length === 0) return "";
  
  const firstWord = words[0].toLowerCase();
  const restWords = words.slice(1).map(
    (word) => word.charAt(0).toUpperCase() + word.slice(1).toLowerCase()
  );
  
  return [firstWord, ...restWords].join("");
}

/**
 * Generates a unique variable name based on the base type and existing nodes.
 * E.g., HTTP_REQUEST -> httpRequest1, httpRequest2
 */
export function generateUniqueVariableName(baseType: string, existingNodes: Node[]): string {
  const baseName = toCamelCase(baseType);
  if (!baseName) return "var1";

  // Collect all existing variable names from the current nodes
  const existingNames = new Set<string>();
  for (const node of existingNodes) {
    if (node.data?.variableName && typeof node.data.variableName === "string") {
      existingNames.add(node.data.variableName);
    }
  }

  // Find the next available suffix
  let suffix = 1;
  let newName = `${baseName}${suffix}`;
  
  while (existingNames.has(newName)) {
    suffix++;
    newName = `${baseName}${suffix}`;
  }

  return newName;
}
```

---

## `frontend/src/features/executions/actions/execution.actions.ts`

```typescript
import { fetchApi } from "@/lib/api";

export async function getExecutionAction(id: string) {
  try {
    const res = await fetchApi(`/executions/${id}`);
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function getExecutionLogsAction(id: string) {
  try {
    const res = await fetchApi(`/executions/${id}/logs`);
    return { success: true, logs: res?.logs || [] };
  } catch (error: any) {
    return { success: false, error: error.message, logs: [] };
  }
}

export async function updateNodeNameAction(
  executionId: string,
  nodeId: string,
  nodeName: string
) {
  try {
    const res = await fetchApi(`/executions/${executionId}/logs/${nodeId}`, {
      method: "PATCH",
      body: JSON.stringify({ node_name: nodeName }),
    });
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function resumeExecutionAction(id: string) {
  try {
    const res = await fetchApi(`/executions/${id}/resume`, {
      method: "POST",
    });
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}
```

---

## `frontend/src/features/executions/components/base-execution-node.tsx`

```tsx
import { NodeProps, Position, useReactFlow } from "@xyflow/react";
import { LucideIcon } from "lucide-react";
import { memo, ReactNode, useCallback } from "react";
import { WorkflowNode } from "@/features/editor/components/nodes/node_wrapper";
import { BaseNode, BaseNodeContent } from "@/components/base-node";
import { BaseHandle } from "@/components/base-handle";
import {
  NodeStatus,
  NodeStatusIndicator,
} from "@/components/node-status-indicator";
import type { PortDef } from "@/features/editor/types/node-descriptor.types";

interface BaseExecutionNodeProps extends NodeProps {
  icon: LucideIcon | string;
  name: string;
  description?: string;
  children?: ReactNode;
  status?: NodeStatus;
  inputs?: PortDef[];
  outputs?: PortDef[];
  onSettings?: () => void;
  onDoubleClick?: () => void;
  hasWarning?: boolean;
}

export const BaseExecutionNode = memo(
  ({
    id,
    icon: Icon,
    name,
    description,
    children,
    status = "initial",
    inputs = [],
    outputs = [],
    onSettings,
    onDoubleClick,
    hasWarning,
  }: BaseExecutionNodeProps) => {
    const { setNodes, setEdges } = useReactFlow();

    const handleDelete = useCallback(() => {
      setNodes((nodes) => nodes.filter((node) => node.id !== id));
      setEdges((edges) =>
        edges.filter((edge) => edge.source !== id && edge.target !== id),
      );
    }, [id, setNodes, setEdges]);

    const safeInputs = inputs ?? [];
    const safeOutputs = outputs ?? [];
    const maxPorts = Math.max(safeInputs.length, safeOutputs.length);
    const minHeight = maxPorts > 4 ? `${52 + (maxPorts - 4) * 18}px` : undefined;

    return (
      <WorkflowNode
        name={name}
        description={description}
        onDelete={handleDelete}
        onSettings={onSettings}
      >
        <NodeStatusIndicator status={status} variant="border">
          <BaseNode
            status={status}
            hasWarning={hasWarning}
            onDoubleClick={onDoubleClick}
            className="relative group transition-[height,min-height] duration-200"
            style={{ minHeight }}
          >
            <BaseNodeContent className="h-full min-h-[inherit] justify-center items-center">
              {typeof Icon === "string" ? (
                <img src={Icon} alt={name} className="w-4 h-4 object-contain" />
              ) : (
                <Icon className="size-4 text-muted-foreground" />
              )}
              {children}
              {safeInputs.map((input, index) => (
                <BaseHandle
                  key={`input-${input.name}`}
                  id={input.name}
                  type="target"
                  position={Position.Left}
                  title={input.name}
                  style={{
                    top:
                      safeInputs.length === 1
                        ? "50%"
                        : `${((index + 1) / (safeInputs.length + 1)) * 100}%`,
                  }}
                />
              ))}

              {safeOutputs.map((output, index) => {
                const isError = output.name.toLowerCase() === "error";
                return (
                  <BaseHandle
                    key={`output-${output.name}`}
                    id={output.name}
                    type="source"
                    position={Position.Right}
                    title={output.name}
                    className={isError ? "!bg-destructive border-destructive" : ""}
                    style={{
                      top:
                        safeOutputs.length === 1
                          ? "50%"
                          : `${((index + 1) / (safeOutputs.length + 1)) * 100}%`,
                    }}
                  />
                );
              })}
            </BaseNodeContent>
          </BaseNode>
        </NodeStatusIndicator>
      </WorkflowNode>
    );
  },
);

BaseExecutionNode.displayName = "BaseExecutionNode";
```

---

## `frontend/src/features/executions/components/data-view-panels.tsx`

```tsx
import { useState } from "react";
import { ChevronRightIcon, Maximize2, Minimize2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import Editor from "@monaco-editor/react";
import { setupAutoyetuMonaco, COMMON_MONACO_OPTIONS } from "@/lib/monaco-theme";
import { useAppTheme } from "@/lib/theme-store";

// ── Shared Types ──────────────────────────────────────────────

interface DataViewProps {
  data: any;
  emptyMessage?: string;
}

// ── Helpers ───────────────────────────────────────────────────

function parseData(data: any): any {
  if (!data) return null;
  if (typeof data === "string") {
    try {
      return JSON.parse(data);
    } catch {
      return data;
    }
  }
  return data;
}

// Reorders object properties so Array lists appear FIRST, Objects SECOND, Primitives LAST
function reorderObjectKeys(val: any): any {
  if (!val || typeof val !== "object") return val;

  if (Array.isArray(val)) {
    return val.map(reorderObjectKeys);
  }

  const keys = Object.keys(val);
  const arrayKeys: string[] = [];
  const objectKeys: string[] = [];
  const primitiveKeys: string[] = [];

  for (const k of keys) {
    const v = val[k];
    if (Array.isArray(v)) {
      arrayKeys.push(k);
    } else if (v !== null && typeof v === "object") {
      objectKeys.push(k);
    } else {
      primitiveKeys.push(k);
    }
  }

  const sortedKeys = [...arrayKeys, ...objectKeys, ...primitiveKeys];
  const reordered: Record<string, any> = {};

  for (const k of sortedKeys) {
    reordered[k] = reorderObjectKeys(val[k]);
  }

  return reordered;
}

function getType(value: any): string {
  if (value === null) return "null";
  if (value === undefined) return "undefined";
  if (Array.isArray(value)) return "array";
  return typeof value;
}

function getTypeColor(type: string): string {
  switch (type) {
    case "string":
      return "text-emerald-500";
    case "number":
      return "text-blue-500";
    case "boolean":
      return "text-amber-500";
    case "null":
    case "undefined":
      return "text-gray-400";
    case "array":
      return "text-purple-500";
    case "object":
      return "text-orange-500";
    default:
      return "text-muted-foreground";
  }
}

// ── JSON View ─────────────────────────────────────────────────

export function JsonView({ data, emptyMessage }: DataViewProps) {
  const { monacoThemeName } = useAppTheme();
  const [isMaximized, setIsMaximized] = useState(false);
  const formatted = data ? formatData(data) : null;

  if (!formatted) {
    return (
      <div className="flex items-center justify-center h-full text-muted-foreground text-sm p-4">
        {emptyMessage || "No data available"}
      </div>
    );
  }

  return (
    <div
      className={cn(
        "relative flex-1 w-full h-full min-h-0 overflow-hidden flex flex-col",
        isMaximized && "fixed inset-4 z-50 bg-background shadow-2xl border rounded-lg p-2"
      )}
    >
      <Button
        type="button"
        variant="ghost"
        size="icon"
        onClick={() => setIsMaximized((prev) => !prev)}
        className="absolute top-2 right-4 z-10 h-6 w-6 text-muted-foreground hover:text-foreground bg-background/50 hover:bg-background/80 backdrop-blur-sm"
        title={isMaximized ? "Minimizar Visualizador" : "Maximizar Visualizador"}
      >
        {isMaximized ? <Minimize2 className="h-3.5 w-3.5" /> : <Maximize2 className="h-3.5 w-3.5" />}
      </Button>
      <div className="flex-1 w-full h-full min-h-0">
        <Editor
          height="100%"
          width="100%"
          defaultLanguage="json"
          value={formatted}
          theme={monacoThemeName}
          beforeMount={setupAutoyetuMonaco}
          options={{
            ...COMMON_MONACO_OPTIONS,
            readOnly: true,
            minimap: { enabled: false },
            wordWrap: "on",
            folding: true,
            lineNumbersMinChars: 3,
            scrollBeyondLastLine: false,
            domReadOnly: true,
          }}
        />
      </div>
    </div>
  );
}

function formatData(data: any): string | null {
  if (!data) return null;
  let parsed: any = data;
  if (typeof data === "string") {
    try {
      parsed = JSON.parse(data);
    } catch {
      return data;
    }
  }
  const reordered = reorderObjectKeys(parsed);
  return JSON.stringify(reordered, null, 2);
}

// ── Schema View ───────────────────────────────────────────────

export function SchemaView({ data, emptyMessage }: DataViewProps) {
  const parsed = parseData(data);

  if (parsed === null || parsed === undefined) {
    return (
      <div className="flex items-center justify-center h-full text-muted-foreground text-sm">
        {emptyMessage || "No data available"}
      </div>
    );
  }

  const reordered = reorderObjectKeys(parsed);

  return (
    <div className="font-mono text-xs">
      <SchemaNode value={reordered} depth={0} />
    </div>
  );
}

function getArrayItemSchema(arr: any[]): any {
  if (arr.length === 0) return null;

  const sample = arr.slice(0, 20);
  const firstObj = sample.find((item) => item !== null && typeof item === "object" && !Array.isArray(item));

  if (firstObj) {
    const merged: Record<string, any> = {};
    for (const item of sample) {
      if (item && typeof item === "object" && !Array.isArray(item)) {
        for (const k of Object.keys(item)) {
          if (merged[k] === undefined || (merged[k] === null && item[k] !== null)) {
            merged[k] = item[k];
          }
        }
      }
    }
    return merged;
  }

  return arr[0];
}

function SchemaNode({
  name,
  value,
  depth,
}: {
  name?: string;
  value: any;
  depth: number;
}) {
  const [isOpen, setIsOpen] = useState(depth < 3);
  const type = getType(value);
  const isExpandable = type === "object" || type === "array";

  if (isExpandable) {
    let entries: { key: string; val: any }[] = [];
    let badgeText = "";

    if (type === "array") {
      const arr = value as any[];
      const count = arr.length;
      badgeText = `array[${count}]`;

      const itemSchema = getArrayItemSchema(arr);
      if (itemSchema !== null) {
        entries = [{ key: "[item]", val: itemSchema }];
      } else {
        entries = [];
      }
    } else {
      const obj = value as Record<string, any>;
      const keys = Object.keys(obj);
      badgeText = `object{${keys.length}}`;

      // Sort entries: arrays first, objects second, primitives last
      const arrayKeys: string[] = [];
      const objectKeys: string[] = [];
      const primitiveKeys: string[] = [];

      for (const k of keys) {
        const v = obj[k];
        if (Array.isArray(v)) arrayKeys.push(k);
        else if (v !== null && typeof v === "object") objectKeys.push(k);
        else primitiveKeys.push(k);
      }

      const sortedKeys = [...arrayKeys, ...objectKeys, ...primitiveKeys];
      entries = sortedKeys.map((k) => ({ key: k, val: obj[k] }));
    }

    return (
      <div style={{ paddingLeft: depth > 0 ? 16 : 0 }}>
        <button
          type="button"
          onClick={() => setIsOpen(!isOpen)}
          className="flex items-center gap-1 hover:bg-muted/50 rounded px-1 py-0.5 w-full text-left cursor-pointer"
        >
          {entries.length > 0 ? (
            <ChevronRightIcon
              className={cn(
                "w-3 h-3 transition-transform text-muted-foreground",
                isOpen && "rotate-90",
              )}
            />
          ) : (
            <span className="w-3" />
          )}
          {name && (
            <span className="text-foreground font-medium">{name}</span>
          )}
          <span className={cn("text-[10px]", getTypeColor(type))}>
            {badgeText}
          </span>
        </button>
        {isOpen && entries.length > 0 && (
          <div className="border-l border-border/50 ml-1.5">
            {entries.map(({ key, val }) => (
              <SchemaNode key={key} name={key} value={val} depth={depth + 1} />
            ))}
          </div>
        )}
      </div>
    );
  }

  // Leaf value
  return (
    <div
      style={{ paddingLeft: depth > 0 ? 16 : 0 }}
      className="flex items-center gap-2 px-1 py-0.5"
    >
      <span className="w-3" /> {/* Spacer matching chevron width */}
      {name && <span className="text-foreground font-medium">{name}</span>}
      <span className={cn("text-[10px]", getTypeColor(type))}>{type}</span>
    </div>
  );
}

// ── Table View ────────────────────────────────────────────────

export function TableView({ data, emptyMessage }: DataViewProps) {
  const parsed = parseData(data);

  if (parsed === null || parsed === undefined) {
    return (
      <div className="flex items-center justify-center h-full text-muted-foreground text-sm">
        {emptyMessage || "No data available"}
      </div>
    );
  }

  // 1. Direct array of items
  if (Array.isArray(parsed)) {
    if (parsed.length > 0 && typeof parsed[0] === "object" && parsed[0] !== null) {
      return <ArrayTable rows={parsed} />;
    }
    return <PrimitiveArrayTable items={parsed} />;
  }

  // 2. Object response: check if it contains array properties (e.g. { users: [...], total: 208, skip: 0, limit: 30 })
  if (typeof parsed === "object" && parsed !== null) {
    const arrayEntries = Object.entries(parsed).filter(
      ([_, v]) => Array.isArray(v) && v.length > 0 && typeof v[0] === "object"
    ) as [string, Record<string, any>[]][];

    const metadataEntries = Object.entries(parsed).filter(
      ([_, v]) => !Array.isArray(v) && typeof v !== "object"
    );

    if (arrayEntries.length > 0) {
      return (
        <ObjectWithArrayTable
          arrayEntries={arrayEntries}
          metadataEntries={metadataEntries}
          fullObject={parsed}
        />
      );
    }

    // Single object without array properties
    return <ObjectTable obj={parsed} />;
  }

  // 3. Primitive value
  return (
    <div className="rounded border border-border overflow-hidden">
      <table className="w-full text-xs font-mono">
        <thead>
          <tr className="bg-muted/30 border-b border-border">
            <th className="text-left px-3 py-2 text-[10px] uppercase text-muted-foreground font-bold">
              Value
            </th>
          </tr>
        </thead>
        <tbody>
          <tr>
            <td className="px-3 py-2 text-foreground">{String(parsed)}</td>
          </tr>
        </tbody>
      </table>
    </div>
  );
}

// Helper to flatten nested objects into dot-notation keys up to a max depth
function flattenObject(
  obj: Record<string, any>,
  prefix = "",
  depth = 0,
  maxDepth = 2
): Record<string, any> {
  const result: Record<string, any> = {};

  if (!obj || typeof obj !== "object" || Array.isArray(obj)) {
    return result;
  }

  for (const key of Object.keys(obj)) {
    const propName = prefix ? `${prefix}.${key}` : key;
    const val = obj[key];

    if (
      val !== null &&
      typeof val === "object" &&
      !Array.isArray(val) &&
      depth < maxDepth
    ) {
      const flattenedChild = flattenObject(val, propName, depth + 1, maxDepth);
      Object.assign(result, flattenedChild);
    } else {
      result[propName] = val;
    }
  }

  return result;
}

function ObjectWithArrayTable({
  arrayEntries,
  metadataEntries,
  fullObject,
}: {
  arrayEntries: [string, Record<string, any>[]][];
  metadataEntries: [string, any][];
  fullObject: Record<string, any>;
}) {
  const [selectedKey, setSelectedKey] = useState<string>(arrayEntries[0][0]);
  const activeArray = fullObject[selectedKey] || arrayEntries[0][1];

  return (
    <div className="space-y-3">
      {/* Metadata Bar */}
      <div className="flex flex-wrap items-center justify-between gap-2 p-2.5 rounded bg-muted/20 border border-border">
        {metadataEntries.length > 0 ? (
          <div className="flex flex-wrap items-center gap-3">
            {metadataEntries.map(([k, v]) => (
              <div key={k} className="flex items-center gap-1.5 text-xs font-mono">
                <span className="text-muted-foreground font-semibold">{k}:</span>
                <span className="text-primary font-bold">{String(v)}</span>
              </div>
            ))}
          </div>
        ) : (
          <span className="text-xs text-muted-foreground font-mono">Array View ({selectedKey})</span>
        )}

        {arrayEntries.length > 1 && (
          <div className="flex items-center gap-1 bg-background p-1 rounded border border-border">
            {arrayEntries.map(([k, arr]) => (
              <button
                key={k}
                type="button"
                onClick={() => setSelectedKey(k)}
                className={cn(
                  "px-2 py-0.5 text-[10px] uppercase font-bold rounded transition-all",
                  selectedKey === k
                    ? "bg-primary text-primary-foreground"
                    : "text-muted-foreground hover:text-foreground"
                )}
              >
                {k} ({arr.length})
              </button>
            ))}
          </div>
        )}
      </div>

      {/* Main Array Table */}
      <ArrayTable rows={activeArray} />
    </div>
  );
}

function ArrayTable({ rows }: { rows: Record<string, any>[] }) {
  // Flatten each row's nested objects into dot-notation keys
  const flattenedRows = rows.map((r) => flattenObject(r));

  // Collect all unique keys across all flattened rows
  const allKeys = Array.from(
    new Set(flattenedRows.flatMap((row) => Object.keys(row)))
  );

  return (
    <div className="rounded border border-border overflow-auto max-h-[60vh]">
      <table className="w-full text-xs font-mono">
        <thead className="sticky top-0 bg-background border-b border-border z-10">
          <tr className="bg-muted/40 border-b border-border">
            <th className="text-left px-3 py-2 text-[10px] uppercase text-muted-foreground font-bold w-8">
              #
            </th>
            {allKeys.map((key) => (
              <th
                key={key}
                className="text-left px-3 py-2 text-[10px] uppercase text-muted-foreground font-bold whitespace-nowrap"
              >
                {key}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {flattenedRows.map((row, i) => (
            <tr
              key={i}
              className="border-b border-border/50 last:border-b-0 hover:bg-muted/20"
            >
              <td className="px-3 py-2 text-muted-foreground font-semibold">{i}</td>
              {allKeys.map((key) => (
                <td key={key} className="px-3 py-2 text-foreground max-w-[250px] truncate">
                  <CellValue value={row[key]} />
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function ObjectTable({ obj }: { obj: Record<string, any> }) {
  // Flatten single object if it has nested properties
  const flattened = flattenObject(obj);
  const entries = Object.entries(flattened);

  return (
    <div className="rounded border border-border overflow-hidden">
      <table className="w-full text-xs font-mono">
        <thead>
          <tr className="bg-muted/30 border-b border-border">
            <th className="text-left px-3 py-2 text-[10px] uppercase text-muted-foreground font-bold">
              Key
            </th>
            <th className="text-left px-3 py-2 text-[10px] uppercase text-muted-foreground font-bold">
              Value
            </th>
          </tr>
        </thead>
        <tbody>
          {entries.map(([key, value]) => (
            <tr
              key={key}
              className="border-b border-border/50 last:border-b-0 hover:bg-muted/20"
            >
              <td className="px-3 py-2 text-foreground font-medium whitespace-nowrap">
                {key}
              </td>
              <td className="px-3 py-2 text-foreground">
                <CellValue value={value} />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function PrimitiveArrayTable({ items }: { items: any[] }) {
  return (
    <div className="rounded border border-border overflow-hidden">
      <table className="w-full text-xs font-mono">
        <thead>
          <tr className="bg-muted/30 border-b border-border">
            <th className="text-left px-3 py-2 text-[10px] uppercase text-muted-foreground font-bold w-8">
              #
            </th>
            <th className="text-left px-3 py-2 text-[10px] uppercase text-muted-foreground font-bold">
              Value
            </th>
          </tr>
        </thead>
        <tbody>
          {items.map((item, i) => (
            <tr
              key={i}
              className="border-b border-border/50 last:border-b-0 hover:bg-muted/20"
            >
              <td className="px-3 py-2 text-muted-foreground">{i}</td>
              <td className="px-3 py-2 text-foreground">
                <CellValue value={item} />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function CellValue({ value }: { value: any }) {
  const type = getType(value);

  if (type === "object" || type === "array") {
    return (
      <span className={cn("text-[10px]", getTypeColor(type))}>
        {type === "array"
          ? `[${(value as any[]).length} items]`
          : `{${Object.keys(value).length} keys}`}
      </span>
    );
  }

  if (type === "null" || type === "undefined") {
    return (
      <span className="text-gray-400 italic">{type}</span>
    );
  }

  if (type === "boolean") {
    return (
      <span className={getTypeColor(type)}>
        {String(value)}
      </span>
    );
  }

  if (type === "string" && (value.startsWith("http://") || value.startsWith("https://"))) {
    const isImage = /\.(jpg|jpeg|png|gif|webp|svg)($|\?)/i.test(value) || value.includes("/icon/");
    if (isImage) {
      return (
        <span className="inline-flex items-center gap-1.5">
          {/* eslint-disable-next-line @next/next/no-img-element */}
          <img src={value} alt="" className="w-4 h-4 rounded object-cover border border-border shrink-0" />
          <a href={value} target="_blank" rel="noopener noreferrer" className="text-blue-500 hover:underline text-xs truncate">
            {value}
          </a>
        </span>
      );
    }
    return (
      <a href={value} target="_blank" rel="noopener noreferrer" className="text-blue-500 hover:underline text-xs truncate">
        {value}
      </a>
    );
  }

  return <span>{String(value)}</span>;
}
```

---

## `frontend/src/features/executions/components/execution-detail-client.tsx`

```tsx
"use client";

import { Execution, ExecutionLog } from "../types/execution.types";
import { ExecutionLogsViewer } from "./execution-logs-viewer";
import { useExecutionLogs } from "../hooks/use-execution-logs";

interface ExecutionDetailClientProps {
  execution: Execution | null;
  initialLogs: ExecutionLog[];
  executionId: string;
}

export function ExecutionDetailClient({
  execution,
  initialLogs,
  executionId,
}: ExecutionDetailClientProps) {
  const { logs } = useExecutionLogs(initialLogs);

  return (
    <ExecutionLogsViewer
      execution={execution}
      logs={logs}
    />
  );
}
```

---

## `frontend/src/features/executions/components/execution-logs-viewer.tsx`

```tsx
"use client";

import { Execution, ExecutionLog } from "../types/execution.types";
import {
  CheckCircle2,
  XCircle,
  Clock,
  Terminal,
  FileCode,
  Loader2,
  SkipForward,
  ChevronDown,
  ChevronUp,
  Play,
  AlertTriangle,
  Database,
} from "lucide-react";
import Link from "next/link";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { useState, useTransition } from "react";
import { toast } from "sonner";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { resumeExecutionAction } from "../actions/execution.actions";

interface ExecutionLogsViewerProps {
  execution: Execution | null;
  logs: ExecutionLog[];
}

export function ExecutionLogsViewer({
  execution,
  logs,
}: ExecutionLogsViewerProps) {
  const [expandedErrors, setExpandedErrors] = useState<Set<string>>(new Set());
  const [isPending, startTransition] = useTransition();
  const [isResumeModalOpen, setIsResumeModalOpen] = useState(false);

  const handleResume = () => {
    if (!execution) return;
    startTransition(async () => {
      const res = await resumeExecutionAction(execution.id);
      if (res.success) {
        toast.success("Execução retomada com sucesso");
        setIsResumeModalOpen(false);
      } else {
        toast.error(res.error || "Erro ao retomar execução");
      }
    });
  };

  if (!execution) {
    return (
      <div className="p-8 text-center border rounded-xl bg-card">
        <p className="text-muted-foreground">
          Execução não encontrada ou sem permissão de acesso.
        </p>
      </div>
    );
  }

  const renderStatusIcon = (status: string) => {
    switch (status) {
      case "success":
        return <CheckCircle2 className="w-5 h-5 text-emerald-500" />;
      case "error":
        return <XCircle className="w-5 h-5 text-destructive" />;
      case "running":
        return <Loader2 className="w-5 h-5 text-blue-500 animate-spin" />;
      case "skipped":
        return <SkipForward className="w-5 h-5 text-muted-foreground" />;
      default:
        return <Clock className="w-5 h-5 text-muted-foreground" />;
    }
  };

  const renderStatusBadge = (status: string) => {
    switch (status) {
      case "SUCCESS":
        return (
          <span className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold bg-emerald-500/10 text-emerald-500 border border-emerald-500/20">
            <CheckCircle2 className="w-4 h-4" />
            Concluída com Sucesso
          </span>
        );
      case "FAILED":
        return (
          <span className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold bg-destructive/10 text-destructive border border-destructive/20">
            <XCircle className="w-4 h-4" />
            Falha na Execução
          </span>
        );
      default:
        return (
          <span className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold bg-blue-500/10 text-blue-500 border border-blue-500/20">
            <Clock className="w-4 h-4 animate-spin" />
            {status}
          </span>
        );
    }
  };

  const toggleErrorExpand = (logId: string) => {
    setExpandedErrors((prev) => {
      const next = new Set(prev);
      if (next.has(logId)) {
        next.delete(logId);
      } else {
        next.add(logId);
      }
      return next;
    });
  };

  // Ordenar por step_order
  const sortedLogs = [...logs].sort((a, b) => a.step_order - b.step_order);

  const formatDuration = (ms?: number) => {
    if (ms === undefined || ms === null || ms <= 0) return "-";
    if (ms < 1000) return `${ms}ms`;
    if (ms < 60000) return `${(ms / 1000).toFixed(1)}s`;
    const minutes = Math.floor(ms / 60000);
    const seconds = Math.floor((ms % 60000) / 1000);
    return `${minutes}m ${seconds}s`;
  };

  return (
    <div className="space-y-6">
      {/* Banner de Retomar Execução */}
      {execution.status === "PAUSED" && (
        <div className="bg-amber-500/10 border border-amber-500/20 rounded-xl p-4 flex flex-col md:flex-row gap-4 items-start md:items-center justify-between">
          <div className="flex gap-3 items-start">
            <AlertTriangle className="w-5 h-5 text-amber-600 shrink-0 mt-0.5" />
            <div>
              {execution.child_execution_id ? (
                <>
                  <h3 className="font-semibold text-amber-700">Aguardar Sub-workflow</h3>
                  <p className="text-sm text-amber-700/80 mt-1">
                    Esta execução está pausada a aguardar a conclusão do sub-workflow.
                    {execution.paused_node_id && (
                      <span className="block mt-1 font-mono text-xs opacity-75">
                        Nó em espera: {execution.paused_node_id}
                      </span>
                    )}
                  </p>
                </>
              ) : (
                <>
                  <h3 className="font-semibold text-amber-700">A Aguardar Aprovação</h3>
                  <p className="text-sm text-amber-700/80 mt-1">
                    Esta execução foi pausada e aguarda a sua aprovação manual para continuar.
                    {execution.paused_node_id && (
                      <span className="block mt-1 font-mono text-xs opacity-75">
                        Nó pausado: {execution.paused_node_id}
                      </span>
                    )}
                  </p>
                </>
              )}
            </div>
          </div>
          <div className="flex gap-2">
            {execution.child_execution_id ? (
              <Link href={`/executions/${execution.child_execution_id}`}>
                <Button variant="outline" className="border-amber-500/50 text-amber-700 hover:bg-amber-500/10">
                  Ver Sub-workflow
                </Button>
              </Link>
            ) : (
              <Button
                onClick={() => setIsResumeModalOpen(true)}
                disabled={isPending}
                className="bg-amber-600 hover:bg-amber-700 text-white shrink-0"
              >
                {isPending ? (
                  <Loader2 className="w-4 h-4 mr-2 animate-spin" />
                ) : (
                  <Play className="w-4 h-4 mr-2" />
                )}
                Aprovar e Retomar
              </Button>
            )}
          </div>
        </div>
      )}

      {/* Header Card */}
      <Card className="border shadow-xs">
        <CardHeader className="flex flex-row items-center justify-between border-b pb-4">
          <div>
            <CardTitle className="text-lg font-bold">
              Execução #{execution.id.substring(0, 8)}
            </CardTitle>
            <p className="text-sm text-muted-foreground mt-1">
              Workflow:{" "}
              <span className="font-semibold text-foreground">
                {execution.workflow?.name || "Desconhecido"}
              </span>
            </p>
          </div>
          <div>{renderStatusBadge(execution.status)}</div>
        </CardHeader>
        <CardContent className="pt-4 grid grid-cols-1 md:grid-cols-4 gap-4 text-sm">
          <div>
            <span className="text-muted-foreground block text-xs">
              Iniciado em:
            </span>
            <span className="font-medium">
              {new Date(execution.started_at).toLocaleString("pt-PT")}
            </span>
          </div>
          <div>
            <span className="text-muted-foreground block text-xs">
              Concluído em:
            </span>
            <span className="font-medium">
              {execution.completed_at
                ? new Date(execution.completed_at).toLocaleString("pt-PT")
                : "-"}
            </span>
          </div>
          <div>
            <span className="text-muted-foreground block text-xs">
              Duração:
            </span>
            <span className="font-medium font-mono">
              {formatDuration(execution.duration_ms)}
            </span>
          </div>
          <div>
            <span className="text-muted-foreground block text-xs">
              ID do Workflow:
            </span>
            <span className="font-mono text-xs">{execution.workflow_id}</span>
          </div>
        </CardContent>
      </Card>

      {/* Erro Global */}
      {execution.error && (
        <div className="p-4 border border-destructive/30 bg-destructive/10 rounded-xl text-destructive text-sm space-y-1">
          <span className="font-bold block">Mensagem de Erro:</span>
          <p className="font-mono text-xs">{execution.error}</p>
        </div>
      )}

      {/* Timeline de Nodes */}
      <Card className="border shadow-xs">
        <CardHeader className="border-b pb-3 flex flex-row items-center gap-2">
          <Terminal className="w-5 h-5 text-primary" />
          <CardTitle className="text-base font-bold">
            Timeline de Execução
          </CardTitle>
          <span className="text-xs text-muted-foreground ml-auto">
            {sortedLogs.length} passo{sortedLogs.length !== 1 ? "s" : ""}
          </span>
        </CardHeader>
        <CardContent className="p-6">
          {sortedLogs.length === 0 ? (
            <div className="p-8 text-center text-sm text-muted-foreground">
              Nenhum log capturado para esta execução.
            </div>
          ) : (
            <div className="relative">
              {/* Linha vertical da timeline */}
              <div className="absolute left-6 top-0 bottom-0 w-0.5 bg-border" />

              <div className="space-y-6">
                {sortedLogs.map((logItem) => {
                  const isExpanded = expandedErrors.has(logItem.id);
                  const isCached = logItem.message?.includes("cache idempotente") || logItem.message?.includes("recuperado do cache");

                  return (
                    <div key={logItem.id} className="relative pl-14">
                      {/* Indicador na timeline */}
                      <div className="absolute left-4 top-1 z-10">
                        {renderStatusIcon(logItem.status)}
                      </div>

                      {/* Conteudo do step */}
                      <div className="border rounded-lg p-4 bg-card hover:bg-accent/50 transition-colors">
                        {/* Header do step */}
                        <div className="flex items-center justify-between gap-2">
                          <div className="flex items-center gap-2 flex-1 min-w-0">
                            <span className="text-xs font-mono text-muted-foreground">
                              #{logItem.step_order + 1}
                            </span>
                            <span className="font-semibold text-sm truncate">
                              {logItem.node_name || logItem.node_type}
                            </span>
                          </div>

                          <div className="flex items-center gap-2 shrink-0">
                            {logItem.retry_count && logItem.retry_count > 0 ? (
                              <span className="text-xs font-semibold text-orange-500 bg-orange-500/10 px-1.5 py-0.5 rounded">
                                Retry {logItem.retry_count}
                              </span>
                            ) : null}
                            {isCached && (
                              <span className="flex items-center gap-1 text-xs font-semibold text-blue-500 bg-blue-500/10 border border-blue-500/20 px-1.5 py-0.5 rounded">
                                <Database className="w-3 h-3" />
                                Cached
                              </span>
                            )}
                            {(logItem as any).run_index !== undefined ? (
                              <span className="text-xs font-mono text-muted-foreground bg-muted px-1.5 py-0.5 rounded">
                                Loop: {(logItem as any).run_index}
                              </span>
                            ) : null}
                            {logItem.duration_ms !== undefined &&
                              logItem.duration_ms > 0 && (
                                <span className="text-xs text-muted-foreground">
                                  {logItem.duration_ms}ms
                                </span>
                              )}
                            <span
                              className={`px-2 py-0.5 rounded text-[10px] font-bold ${
                                logItem.status === "error"
                                  ? "bg-destructive text-destructive-foreground"
                                  : logItem.status === "success"
                                    ? "bg-emerald-500/20 text-emerald-600"
                                    : logItem.status === "running"
                                      ? "bg-blue-500/20 text-blue-600"
                                      : "bg-muted text-muted-foreground"
                              }`}
                            >
                              {logItem.status.toUpperCase()}
                            </span>
                          </div>
                        </div>

                        {/* Mensagem */}
                        <p className="text-sm text-muted-foreground mt-2">
                          {logItem.message}
                        </p>

                        {/* Detalhes do erro */}
                        {logItem.status === "error" && logItem.error_message && (
                          <div className="mt-3">
                            <button
                              onClick={() => toggleErrorExpand(logItem.id)}
                              className="flex items-center gap-1 text-xs text-destructive hover:text-destructive/80 transition-colors"
                            >
                              {isExpanded ? (
                                <ChevronUp className="w-3 h-3" />
                              ) : (
                                <ChevronDown className="w-3 h-3" />
                              )}
                              Ver detalhes do erro
                            </button>
                            {isExpanded && (
                              <div className="mt-2 p-3 bg-destructive/5 border border-destructive/20 rounded text-xs font-mono text-destructive overflow-x-auto whitespace-pre-wrap">
                                {logItem.error_message}
                              </div>
                            )}
                          </div>
                        )}

                        {/* Timestamp */}
                        <div className="mt-2 text-[11px] text-muted-foreground">
                          {new Date(logItem.created_at).toLocaleString("pt-PT")}
                        </div>
                      </div>
                    </div>
                  );
                })}
              </div>
            </div>
          )}
        </CardContent>
      </Card>

      {/* Output JSON */}
      {execution.output && (
        <Card className="border shadow-xs">
          <CardHeader className="border-b pb-3 flex flex-row items-center gap-2">
            <FileCode className="w-5 h-5 text-primary" />
            <CardTitle className="text-base font-bold">
              Output Resultante (JSON)
            </CardTitle>
          </CardHeader>
          <CardContent className="p-4 bg-muted/30 font-mono text-xs overflow-x-auto">
            <pre className="text-foreground">
              {JSON.stringify(execution.output, null, 2)}
            </pre>
          </CardContent>
        </Card>
      )}

      <AlertDialog open={isResumeModalOpen} onOpenChange={setIsResumeModalOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Aprovar e Retomar?</AlertDialogTitle>
            <AlertDialogDescription>
              Tem a certeza que pretende retomar esta execução? Esta acção pode desencadear efeitos colaterais reais (ex: pagamentos, envio de emails, operações em base de dados) configurados nos próximos passos do workflow.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              className="bg-amber-600 hover:bg-amber-700 text-white"
              onClick={handleResume}
            >
              Confirmar e Retomar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
```

---

## `frontend/src/features/executions/components/execution-node-dialog.tsx`

```tsx
"use client";

import { ReactNode, useState } from "react";
import { Dialog, DialogContent } from "@/components/ui/dialog";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Button, buttonVariants } from "@/components/ui/button";
import {
  PlayIcon,
  AlertCircleIcon,
  ArrowRightIcon,
  ArrowLeftIcon,
  ChevronDownIcon,
  PlaySquareIcon,
  StepForwardIcon,
  Loader2Icon,
  CheckCircle2Icon,
  PinIcon,
} from "lucide-react";
import { cn } from "@/lib/utils";
import { SchemaView, TableView, JsonView } from "./data-view-panels";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";

interface ExecutionNodeDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  nodeName: string;
  nodeIcon: ReactNode;
  nodeId?: string;
  nodeVersion?: string;
  formId: string;
  inputData?: any;
  outputData?: any;
  hasError?: boolean;
  isExecuting?: boolean;
  isSuccess?: boolean;
  errorData?: any;
  onExecuteStep?: (mode: "single" | "upto") => void;
  onPinData?: () => void;
  onDiscard?: () => void;
  children: ReactNode;
  settingsContent?: ReactNode; // Content for the Settings tab
}

type ViewTab = "schema" | "table" | "json" | "error";

export const ExecutionNodeDialog = ({
  open,
  onOpenChange,
  nodeName,
  nodeIcon,
  nodeId = "node-1",
  nodeVersion = "v1.0.0",
  formId,
  inputData,
  outputData,
  hasError,
  isExecuting,
  isSuccess,
  errorData,
  onExecuteStep,
  onPinData,
  onDiscard,
  children,
  settingsContent,
}: ExecutionNodeDialogProps) => {
  const [leftTab, setLeftTab] = useState<ViewTab>("json");
  const [rightTab, setRightTab] = useState<ViewTab>("json");

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        className="max-w-[98vw] sm:max-w-[98vw] md:max-w-[95vw] lg:max-w-[95vw] h-[90vh] p-0 flex overflow-hidden gap-0 bg-background"
        showCloseButton={false}
      >
        {/* Left Column: Input (28%) */}
        <aside className="w-[28%] shrink-0 border-r border-border flex flex-col bg-muted/20">
          <div className="p-4 border-b border-border flex justify-between items-center">
            <div className="flex items-center gap-2">
              <span className="text-[11px] font-bold text-muted-foreground uppercase tracking-widest">
                Input
              </span>
              <ArrowRightIcon className="w-4 h-4 text-muted-foreground" />
            </div>
            <div className="flex gap-1">
              {["schema", "table", "json"].map((tab) => (
                <button
                  key={tab}
                  type="button"
                  onClick={() => setLeftTab(tab as ViewTab)}
                  className={cn(
                    "text-[10px] uppercase font-bold px-2 py-0.5 rounded transition-all",
                    leftTab === tab
                      ? "bg-primary/20 text-primary"
                      : "text-muted-foreground hover:text-foreground",
                  )}
                >
                  {tab}
                </button>
              ))}
            </div>
          </div>
          <div className="flex-1 relative overflow-hidden bg-background flex flex-col min-h-0">
            {leftTab === "json" && (
              <JsonView data={inputData} emptyMessage="No input data" />
            )}
            {leftTab === "schema" && (
              <div className="p-4 overflow-y-auto h-full">
                <SchemaView data={inputData} emptyMessage="No input data" />
              </div>
            )}
            {leftTab === "table" && (
              <div className="p-4 overflow-y-auto h-full">
                <TableView data={inputData} emptyMessage="No input data" />
              </div>
            )}
          </div>
        </aside>

        {/* Center Column: Settings */}
        <main className="flex-grow flex flex-col bg-background min-w-0">
          <header className="px-6 py-4 border-b border-border flex items-center justify-between bg-muted/10">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded bg-primary/20 flex items-center justify-center text-primary">
                {nodeIcon}
              </div>
              <div>
                <h1 className="text-lg font-semibold text-foreground leading-none">
                  {nodeName}
                </h1>
                <span className="font-mono text-[11px] text-muted-foreground mt-1 block">
                  {nodeVersion} • Node ID: {nodeId}
                </span>
              </div>
            </div>
            <div className="flex items-center gap-2">
              <Button
                variant="outline"
                size="sm"
                onClick={onPinData}
                className="flex items-center gap-2"
                type="button"
                title="Pin Data for this node"
              >
                <PinIcon className="w-4 h-4" />
                Pin Data
              </Button>
              <div className="flex items-center">
                <Button
                  onClick={() => !isExecuting && onExecuteStep?.("single")}
                  className={cn(
                    "flex items-center gap-2 font-bold rounded-r-none transition-colors",
                    isSuccess && !isExecuting && "bg-emerald-600 hover:bg-emerald-700 text-white",
                    hasError && !isExecuting && "bg-destructive hover:bg-destructive/90 text-destructive-foreground"
                  )}
                  type="button"
                  size="sm"
                  disabled={isExecuting}
                >
                  {isExecuting ? (
                    <Loader2Icon className="w-4 h-4 animate-spin" />
                  ) : isSuccess ? (
                    <CheckCircle2Icon className="w-4 h-4" />
                  ) : hasError ? (
                    <AlertCircleIcon className="w-4 h-4" />
                  ) : (
                    <PlayIcon className="w-4 h-4" />
                  )}
                  Execute Step
                </Button>
                <DropdownMenu>
                  <DropdownMenuTrigger
                    className={cn(
                      buttonVariants({ size: "sm" }),
                      "px-2 rounded-l-none border-l border-primary/20",
                      isSuccess && !isExecuting && "bg-emerald-600 hover:bg-emerald-700 border-emerald-500",
                      hasError && !isExecuting && "bg-destructive hover:bg-destructive/90 border-destructive-foreground/20"
                    )}
                    disabled={isExecuting}
                  >
                    <ChevronDownIcon className="w-4 h-4" />
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end">
                    <DropdownMenuItem onClick={() => onExecuteStep?.("single")}>
                      <PlaySquareIcon className="w-4 h-4 mr-2" />
                      Execute this node
                    </DropdownMenuItem>
                    <DropdownMenuItem onClick={() => onExecuteStep?.("upto")}>
                      <StepForwardIcon className="w-4 h-4 mr-2" />
                      Execute up to here
                    </DropdownMenuItem>
                  </DropdownMenuContent>
                </DropdownMenu>
              </div>
            </div>
          </header>

          <Tabs
            defaultValue="parameters"
            className="flex-grow flex flex-col overflow-hidden"
          >
            <nav className="flex px-6 border-b border-border bg-muted/10">
              <TabsList
                className="bg-transparent h-auto p-0 gap-8 justify-start rounded-none border-b-0 w-full"
                variant="line"
              >
                <TabsTrigger
                  value="parameters"
                  className="rounded-none py-3 font-bold text-[11px] uppercase tracking-wider data-[state=active]:border-b-2 data-[state=active]:border-primary data-[state=active]:shadow-none"
                >
                  Parameters
                </TabsTrigger>
                <TabsTrigger
                  value="settings"
                  className="rounded-none py-3 font-bold text-[11px] uppercase tracking-wider data-[state=active]:border-b-2 data-[state=active]:border-primary data-[state=active]:shadow-none"
                >
                  Settings
                </TabsTrigger>
              </TabsList>
            </nav>
            <div className="flex-grow overflow-y-auto p-5 relative">
              <TabsContent
                value="parameters"
                className="h-full m-0 border-0 outline-none"
              >
                <div className="flex flex-col h-full">
                  {children}
                  <div className=" h-12 w-full flex-shrink-0" />
                </div>
              </TabsContent>
              <TabsContent
                value="settings"
                className="h-full m-0 border-0 outline-none"
              >
                {settingsContent ? (
                  <div className="flex flex-col h-full">
                    {settingsContent}
                    <div className=" h-12 w-full shrink-0" />
                  </div>
                ) : (
                  <div className="text-sm text-muted-foreground flex items-center justify-center h-32">
                    No settings available for this node.
                  </div>
                )}
              </TabsContent>
            </div>
          </Tabs>

          <footer className="p-4 border-t border-border flex justify-end gap-3 bg-muted/10">
            <Button
              variant="ghost"
              type="button"
              onClick={onDiscard || (() => onOpenChange(false))}
            >
              Discard
            </Button>
            <Button type="submit" form={formId}>
              Save Node
            </Button>
          </footer>
        </main>

        {/* Right Column: Output (28%) */}
        <section className="w-[28%] shrink-0 border-l border-border flex flex-col bg-muted/20">
          <div className="p-4 border-b border-border flex justify-between items-center">
            <div className="flex items-center gap-2">
              <span
                className={cn(
                  "text-[11px] font-bold uppercase tracking-widest",
                  hasError ? "text-destructive" : "text-muted-foreground",
                )}
              >
                {hasError ? "Output Error" : "Output"}
              </span>
              {hasError ? (
                <AlertCircleIcon className="w-4 h-4 text-destructive" />
              ) : (
                <ArrowLeftIcon className="w-4 h-4 text-muted-foreground rotate-180" />
              )}
            </div>
            <div className="flex gap-1 items-center">
              {["schema", "table", "json"].map((tab) => (
                <button
                  key={tab}
                  type="button"
                  onClick={() => setRightTab(tab as ViewTab)}
                  className={cn(
                    "text-[10px] uppercase font-bold px-2 py-0.5 rounded transition-all",
                    rightTab === tab
                      ? "bg-primary/20 text-primary"
                      : "text-muted-foreground hover:text-foreground",
                  )}
                >
                  {tab}
                </button>
              ))}
              <button
                type="button"
                onClick={() => setRightTab("error")}
                className={cn(
                  "text-[10px] uppercase font-bold px-2 py-0.5 rounded transition-all",
                  rightTab === "error"
                    ? "bg-destructive/20 text-destructive"
                    : "text-muted-foreground hover:text-destructive",
                )}
              >
                Error
              </button>
            </div>
          </div>
          <div className="flex-1 relative overflow-hidden bg-background flex flex-col min-h-0">
            {rightTab === "json" && (
              <JsonView data={outputData} emptyMessage="No output data yet" />
            )}
            {rightTab === "schema" && (
              <div className="p-4 overflow-y-auto h-full">
                <SchemaView data={outputData} emptyMessage="No output data yet" />
              </div>
            )}
            {rightTab === "table" && (
              <div className="p-4 overflow-y-auto h-full">
                <TableView data={outputData} emptyMessage="No output data yet" />
              </div>
            )}
            {rightTab === "error" && (
              <div className="p-4 overflow-y-auto h-full space-y-4">
                {hasError ? (
                  <>
                    <div className="flex items-center gap-2 text-destructive bg-destructive/10 p-3 rounded border border-destructive/20">
                      <AlertCircleIcon className="w-4 h-4" />
                      <span className="font-bold text-sm">Execution Error</span>
                    </div>
                    {errorData && (
                      <div className="space-y-3">
                        <div className="flex flex-col gap-1">
                          <span className="text-[10px] uppercase text-muted-foreground font-bold">
                            Message
                          </span>
                          <span className="text-foreground text-sm">
                            {errorData.message || "Unknown error"}
                          </span>
                        </div>
                        {errorData.stack && (
                          <div className="flex flex-col gap-1">
                            <span className="text-[10px] uppercase text-muted-foreground font-bold">
                              Stack Trace
                            </span>
                            <pre className="bg-muted p-3 rounded font-mono text-[11px] text-muted-foreground overflow-x-auto">
                              {errorData.stack}
                            </pre>
                          </div>
                        )}
                      </div>
                    )}
                  </>
                ) : (
                  <div className="flex items-center justify-center h-full text-muted-foreground text-sm">
                    No errors to display
                  </div>
                )}
              </div>
            )}
          </div>
        </section>
      </DialogContent>
    </Dialog>
  );
};
```

---

## `frontend/src/features/executions/components/executions-table.tsx`

```tsx
"use client";

import Link from "next/link";
import { useTransition, useState } from "react";
import { toast } from "sonner";
import { CheckCircle2, XCircle, Clock, PlayCircle, Eye, Play, Filter } from "lucide-react";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Button } from "@/components/ui/button";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { usePathname, useRouter, useSearchParams } from "@/lib/next-compat";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Execution, ExecutionListResponse } from "../types/execution.types";
import { PaginationControls } from "@/features/users/components/pagination-controls";
import { resumeExecutionAction } from "../actions/execution.actions";

interface ExecutionsTableProps {
  data: ExecutionListResponse | null;
}

export function ExecutionsTable({ data }: ExecutionsTableProps) {
  const [isPending, startTransition] = useTransition();
  const [executionToResume, setExecutionToResume] = useState<string | null>(null);

  const searchParams = useSearchParams();
  const pathname = usePathname();
  const router = useRouter();

  const currentStatus = searchParams.get("status") || "all";

  const handleStatusChange = (newStatus: string) => {
    const params = new URLSearchParams(searchParams.toString());
    if (newStatus && newStatus !== "all") {
      params.set("status", newStatus);
    } else {
      params.delete("status");
    }
    params.set("page", "1");
    router.push(pathname + "?" + params.toString());
  };

  const page = data?.page || 1;
  const totalPages = data?.totalPages || 1;
  const total = data?.total !== undefined ? data.total : 0;

  const handleResume = (id: string) => {
    startTransition(async () => {
      const res = await resumeExecutionAction(id);
      if (res.success) {
        toast.success("Execução retomada com sucesso");
      } else {
        toast.error(res.error || "Erro ao retomar execução");
      }
    });
  };

  const renderStatusBadge = (status: string) => {
    switch (status) {
      case "SUCCESS":
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold bg-emerald-500/10 text-emerald-500 border border-emerald-500/20">
            <CheckCircle2 className="w-3.5 h-3.5" />
            Sucesso
          </span>
        );
      case "FAILED":
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold bg-destructive/10 text-destructive border border-destructive/20">
            <XCircle className="w-3.5 h-3.5" />
            Falhou
          </span>
        );
      case "RUNNING":
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold bg-blue-500/10 text-blue-500 border border-blue-500/20 animate-pulse">
            <Clock className="w-3.5 h-3.5 animate-spin" />
            A Executar
          </span>
        );
      case "PAUSED":
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold bg-amber-500/10 text-amber-500 border border-amber-500/20">
            <Clock className="w-3.5 h-3.5" />
            Pausado
          </span>
        );
      case "RETRYING":
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold bg-orange-500/10 text-orange-500 border border-orange-500/20">
            <Clock className="w-3.5 h-3.5" />
            A Retentar
          </span>
        );
      default:
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold bg-slate-500/10 text-slate-500 border border-slate-500/20">
            <PlayCircle className="w-3.5 h-3.5" />
            {status}
          </span>
        );
    }
  };

  const formatDuration = (ms?: number) => {
    if (ms === undefined || ms === null || ms <= 0) return "-";
    if (ms < 1000) return `${ms}ms`;
    if (ms < 60000) return `${(ms / 1000).toFixed(1)}s`;
    const minutes = Math.floor(ms / 60000);
    const seconds = Math.floor((ms % 60000) / 1000);
    return `${minutes}m ${seconds}s`;
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
        <div>
          <h2 className="text-xl font-bold tracking-tight">Histórico de Execuções</h2>
          <p className="text-sm text-muted-foreground">
            Acompanhe o estado de todas as execuções manuais e agendadas dos seus workflows.
          </p>
        </div>
        <div className="flex items-center gap-2 shrink-0">
          <Filter className="w-4 h-4 text-muted-foreground" />
          <NativeSelect
            value={currentStatus}
            onChange={(e) => handleStatusChange(e.target.value)}
            size="sm"
            className="w-44"
          >
            <NativeSelectOption value="all">Todos os Estados</NativeSelectOption>
            <NativeSelectOption value="SUCCESS">Sucesso</NativeSelectOption>
            <NativeSelectOption value="FAILED">Falhou</NativeSelectOption>
            <NativeSelectOption value="RUNNING">A Executar</NativeSelectOption>
            <NativeSelectOption value="PAUSED">Pausado</NativeSelectOption>
            <NativeSelectOption value="QUEUED">Em Fila</NativeSelectOption>
            <NativeSelectOption value="RETRYING">A Retentar</NativeSelectOption>
            <NativeSelectOption value="CANCELLED">Cancelado</NativeSelectOption>
          </NativeSelect>
        </div>
      </div>

      <div className="border rounded-xl bg-card shadow-xs overflow-hidden">
        <Table>
          <TableHeader>
            <TableRow className="hover:bg-transparent">
              <TableHead className="py-4 px-6">ID da Execução</TableHead>
              <TableHead className="py-4 px-6">Workflow</TableHead>
              <TableHead className="py-4 px-6">Estado</TableHead>
              <TableHead className="py-4 px-6">Duração</TableHead>
              <TableHead className="py-4 px-6">Iniciado em</TableHead>
              <TableHead className="text-right py-4 px-6">Logs</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(!data || !data.executions || data.executions.length === 0) ? (
              <TableRow>
                <TableCell colSpan={6} className="text-center h-32 text-muted-foreground">
                  Nenhuma execução registada até ao momento.
                </TableCell>
              </TableRow>
            ) : (
              data.executions.map((exec: Execution) => (
                <TableRow key={exec.id} className="hover:bg-muted/50 transition-colors">
                  <TableCell className="font-mono text-xs py-4 px-6 font-semibold">
                    {exec.id.substring(0, 8)}...
                  </TableCell>
                  <TableCell className="font-medium py-4 px-6">
                    {exec.workflow?.name || "Workflow Removido"}
                  </TableCell>
                  <TableCell className="py-4 px-6">
                    {renderStatusBadge(exec.status)}
                  </TableCell>
                  <TableCell className="py-4 px-6 text-xs font-mono text-muted-foreground">
                    {formatDuration(exec.duration_ms)}
                  </TableCell>
                  <TableCell className="py-4 px-6 text-sm text-muted-foreground">
                    {new Date(exec.started_at).toLocaleString("pt-PT")}
                  </TableCell>
                  <TableCell className="text-right py-4 px-6">
                    <div className="flex items-center justify-end gap-2">
                      {exec.status === "PAUSED" && (
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => setExecutionToResume(exec.id)}
                          disabled={isPending}
                          className="gap-1.5 text-xs text-amber-600 hover:text-amber-700 hover:bg-amber-500/10"
                        >
                          <Play className="w-3.5 h-3.5" />
                          Retomar
                        </Button>
                      )}
                      <Link href={`/executions/${exec.id}`}>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="gap-1.5 text-xs text-primary hover:text-primary hover:bg-primary/10"
                        >
                          <Eye className="w-3.5 h-3.5" />
                          Ver Logs
                        </Button>
                      </Link>
                    </div>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>

      <div className="pt-2 border-t border-border/40 mt-4">
        <PaginationControls page={page} totalPages={totalPages} total={total} entityName="execuções" />
      </div>

      <AlertDialog
        open={executionToResume !== null}
        onOpenChange={(open) => !open && setExecutionToResume(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Retomar execução?</AlertDialogTitle>
            <AlertDialogDescription>
              Tem a certeza que pretende retomar esta execução? Esta acção pode desencadear efeitos colaterais reais, dependendo dos nós seguintes no workflow (ex: envio de emails, atualizações na base de dados).
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              className="bg-amber-600 hover:bg-amber-700 text-white"
              onClick={() => {
                if (executionToResume !== null) {
                  handleResume(executionToResume);
                  setExecutionToResume(null);
                }
              }}
            >
              Confirmar e Retomar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
```

---

## `frontend/src/features/executions/components/http-request/dialog.tsx`

```tsx
"use client";

import {
  Field,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Textarea } from "@/components/ui/textarea";
import z from "zod";
import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, useForm } from "react-hook-form";
import { useEffect, useState } from "react";
import { Credential } from "@/features/credentials/types/credential.types";
import { listCredentialsAction } from "@/features/credentials/actions/credential.actions";
import { ExecutionNodeDialog } from "../execution-node-dialog";
import { GlobeIcon } from "lucide-react";

const formSchema = z.object({
  name: z.string().optional(),
  variableName: z
    .string()
    .min(1, { message: "Variable name is required" })
    .regex(/^[A-Za-z_$][A-Za-z0-9_$]*$/, {
      message:
        "Variable name must start with a letter or underscore and container only letters, numbers, and underscores",
    }),
  endpoint: z.string().min(1, { message: "Please enter a valid URL" }),
  method: z.enum(["GET", "POST", "PUT", "PATCH", "DELETE"]),
  body: z.string().optional(),
  credentialId: z.string().optional(),
});

export type HttpRequestFormValues = z.infer<typeof formSchema>;

interface Props {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSubmit: (values: z.infer<typeof formSchema>) => void;
  defaultValues?: Partial<HttpRequestFormValues>;
}

const methodItems = [
  { label: "GET", value: "GET" },
  { label: "POST", value: "POST" },
  { label: "PUT", value: "PUT" },
  { label: "PATCH", value: "PATCH" },
  { label: "DELETE", value: "DELETE" },
];

export const HttpRequestDialog = ({
  open,
  onOpenChange,
  onSubmit,
  defaultValues = {},
}: Props) => {
  const [credentials, setCredentials] = useState<Credential[]>([]);
  const [loadingCredentials, setLoadingCredentials] = useState(false);

  const form = useForm<z.infer<typeof formSchema>>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      name: defaultValues.name || "",
      variableName: defaultValues.variableName || "",
      endpoint: defaultValues.endpoint || "",
      method: defaultValues.method || "GET",
      body: defaultValues.body || "",
      credentialId: defaultValues.credentialId || "",
    },
  });

  // Fetch credentials when dialog opens
  useEffect(() => {
    if (open) {
      setLoadingCredentials(true);
      listCredentialsAction()
        .then((result) => {
          if (result.success) {
            setCredentials(result.credentials);
          } else {
            setCredentials([]);
          }
        })
        .catch(() => {
          setCredentials([]);
        })
        .finally(() => {
          setLoadingCredentials(false);
        });

      form.reset({
        name: defaultValues.name || "",
        variableName: defaultValues.variableName || "",
        endpoint: defaultValues.endpoint || "",
        method: defaultValues.method || "GET",
        body: defaultValues.body || "",
        credentialId: defaultValues.credentialId || "",
      });
    }
  }, [open, defaultValues, form]);

  const watchVariableName = form.watch("variableName") || "myApiCall";
  const watchMethod = form.watch("method");
  const showBodyField = ["POST", "PUT", "PATCH"].includes(watchMethod);

  const handleSubmit = (values: z.infer<typeof formSchema>) => {
    onSubmit(values);
    onOpenChange(false);
  };

  return (
    <ExecutionNodeDialog
      open={open}
      onOpenChange={onOpenChange}
      nodeName={defaultValues.name || "HTTP Request"}
      nodeIcon={<GlobeIcon className="w-5 h-5" />}
      formId="http-request-form"
      inputData={undefined} // Mock input data or extract from execution state later
      outputData={undefined} // Mock output data or extract from execution state later
      onExecuteStep={() => {
        // To be implemented
        console.log("Execute Step");
      }}
    >
      <form
        id="http-request-form"
        onSubmit={form.handleSubmit(handleSubmit)}
        className="space-y-4"
      >
        <FieldGroup>
          <Controller
            name="name"
            control={form.control}
            render={({ field, fieldState }) => (
              <Field data-invalid={fieldState.invalid}>
                <FieldLabel htmlFor="name">Node Name</FieldLabel>
                <Input
                  {...field}
                  id="name"
                  placeholder="e.g. Fetch user data"
                  aria-invalid={fieldState.invalid}
                />
                <FieldDescription>
                  Custom name for this node to identify it in execution logs
                </FieldDescription>
              </Field>
            )}
          />

          <Controller
            name="variableName"
            control={form.control}
            render={({ field, fieldState }) => (
              <Field data-invalid={fieldState.invalid}>
                <FieldLabel htmlFor="variableName">Variable Name</FieldLabel>
                <Input
                  {...field}
                  id="variableName"
                  placeholder="myApiCall"
                  aria-invalid={fieldState.invalid}
                />
                <FieldDescription>
                  Use this name to reference the result in other nodes:{" "}
                  {`{{${watchVariableName}.httpResponse.data}}`}
                </FieldDescription>
                {fieldState.invalid && (
                  <FieldError errors={[fieldState.error]} />
                )}
              </Field>
            )}
          />

          <Controller
            name="method"
            control={form.control}
            render={({ field, fieldState }) => (
              <Field data-invalid={fieldState.invalid}>
                <FieldLabel htmlFor="method">Method</FieldLabel>
                <Select
                  items={methodItems}
                  name={field.name}
                  value={field.value}
                  onValueChange={field.onChange}
                >
                  <SelectTrigger
                    id="method"
                    aria-invalid={fieldState.invalid}
                    className="w-full"
                  >
                    <SelectValue placeholder="Select a method" />
                  </SelectTrigger>
                  <SelectContent>
                    {methodItems.map((item) => (
                      <SelectItem key={item.value} value={item.value}>
                        {item.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <FieldDescription>
                  The HTTP method to use for this request
                </FieldDescription>
                {fieldState.invalid && (
                  <FieldError errors={[fieldState.error]} />
                )}
              </Field>
            )}
          />

          <Controller
            name="endpoint"
            control={form.control}
            render={({ field, fieldState }) => (
              <Field data-invalid={fieldState.invalid}>
                <FieldLabel htmlFor="endpoint">Endpoint URL</FieldLabel>
                <Input
                  {...field}
                  id="endpoint"
                  placeholder="https://api.example.com/users/{{httpResponse.data.id}}"
                  aria-invalid={fieldState.invalid}
                />
                <FieldDescription>
                  Static URL or use {"{{variables}}"} for simple values or{" "}
                  {"{{json variable}}"} to stringify objects
                </FieldDescription>
                {fieldState.invalid && (
                  <FieldError errors={[fieldState.error]} />
                )}
              </Field>
            )}
          />

          {showBodyField && (
            <Controller
              name="body"
              control={form.control}
              render={({ field, fieldState }) => (
                <Field data-invalid={fieldState.invalid}>
                  <FieldLabel htmlFor="body">Request Body</FieldLabel>
                  <Textarea
                    {...field}
                    id="body"
                    placeholder={
                      '{\n  "userId": "{{httpResponse.data.id}}",\n  "name": "{{httpResponse.data.name}}",\n  "items": "{{httpResponse.data.items}}"\n}'
                    }
                    className="min-h-30 font-mono text-sm"
                    aria-invalid={fieldState.invalid}
                  />
                  <FieldDescription>
                    JSON with template variables. Use {"{{variables}}"} for
                    simple values or {"{{json variable}}"} to stringify
                    objects
                  </FieldDescription>
                  {fieldState.invalid && (
                    <FieldError errors={[fieldState.error]} />
                  )}
                </Field>
              )}
            />
          )}

          <Controller
            name="credentialId"
            control={form.control}
            render={({ field, fieldState }) => (
              <Field data-invalid={fieldState.invalid}>
                <FieldLabel htmlFor="credentialId">
                  Credential (Optional)
                </FieldLabel>
                <Select
                  name={field.name}
                  value={field.value || ""}
                  onValueChange={(value) => {
                    field.onChange(value === "none" ? "" : value);
                  }}
                >
                  <SelectTrigger
                    id="credentialId"
                    aria-invalid={fieldState.invalid}
                    className="w-full"
                  >
                    <SelectValue
                      placeholder={
                        loadingCredentials
                          ? "Loading..."
                          : "Select a credential"
                      }
                    />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">None</SelectItem>
                    {credentials.map((cred) => (
                      <SelectItem key={cred.id} value={cred.id}>
                        {cred.name} ({cred.type})
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <FieldDescription>
                  Credential to use for authentication (adds Authorization
                  header)
                </FieldDescription>
              </Field>
            )}
          />
        </FieldGroup>
      </form>
    </ExecutionNodeDialog>
  );
};
```

---

## `frontend/src/features/executions/components/http-request/node.tsx`

```tsx
"use client";

import { useReactFlow, type Node, type NodeProps } from "@xyflow/react";
import { GlobeIcon } from "lucide-react";
import { memo, useState } from "react";
import { BaseExecutionNode } from "../base-execution-node";
import { NodeStatus } from "@/components/node-status-indicator";
import { HttpRequestDialog, HttpRequestFormValues } from "./dialog";

type HttpRequestNodeData = {
  name?: string;
  variableName?: string;
  endpoint?: string;
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: string;
  credentialId?: string;
  status?: NodeStatus;
};

type HttpRequestNodeType = Node<HttpRequestNodeData>;

export const HttpRequestNode = memo((props: NodeProps<HttpRequestNodeType>) => {
  const [dialogOpen, setDialogOpen] = useState(false);
  const { setNodes } = useReactFlow();

  const handleOpenSettings = () => setDialogOpen(true);

  const handleSubmit = (values: HttpRequestFormValues) => {
    setNodes((nodes) =>
      nodes.map((node) => {
        if (node.id === props.id) {
          return {
            ...node,
            data: {
              ...node.data,
              ...values,
            },
          };
        }
        return node;
      }),
    );
  };

  const nodeData = props.data;
  const nodeName = nodeData?.name || "HTTP Request";
  const description = nodeData?.endpoint
    ? `${nodeData.method || "GET"}: ${nodeData.endpoint}`
    : "Not configured";
  const nodeStatus = nodeData?.status || "initial";

  return (
    <>
      <HttpRequestDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        onSubmit={handleSubmit}
        defaultValues={nodeData}
      />
      <BaseExecutionNode
        {...props}
        id={props.id}
        icon={GlobeIcon}
        name={nodeName}
        status={nodeStatus}
        description={description}
        onSettings={handleOpenSettings}
        onDoubleClick={handleOpenSettings}
      />
    </>
  );
});

HttpRequestNode.displayName = "HttpRequestNode";
```

---

## `frontend/src/features/executions/hooks/use-execution-logs.ts`

```typescript
"use client";

import { useEffect, useRef, useState, useCallback } from "react";
import { useRouter } from "next/navigation";
import { ExecutionLog } from "../types/execution.types";


import { fetchApi, getWsUrl } from "@/lib/api";

interface WsLogEvent {
  type: string;
  executionId?: string;
  nodeId?: string;
  status?: string;
  message?: string;
  step?: string;
}

export function useExecutionLogs(initialLogs: ExecutionLog[]) {
  const [logs, setLogs] = useState<ExecutionLog[]>(initialLogs);
  const wsRef = useRef<WebSocket | null>(null);
  const reconnectTimeoutRef = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const reconnectAttempts = useRef(0);
  const maxReconnectAttempts = 5;

  const router = useRouter();

  // Atualizar logs quando initialLogs mudar (ex: nova execucao)
  useEffect(() => {
    setLogs(initialLogs);
  }, [initialLogs]);

  const connect = useCallback(async () => {
    let token = "";
    try {
      const res = await fetchApi("/auth/ws-token");
      token = res.token;
    } catch {
      return;
    }
    if (!token) return;

    const url = getWsUrl(token);
    const ws = new WebSocket(url);
    wsRef.current = ws;

    ws.onopen = () => {
      reconnectAttempts.current = 0;
    };

    ws.onmessage = (event) => {
      try {
        const data: WsLogEvent = JSON.parse(event.data);
        
        if (data.type === "execution-completed") {
          router.refresh();
          return;
        }

        if ((data.type === "execution-log" || data.type === "node-status") && data.nodeId && data.status) {
          setLogs((prev) => {
            const existingIndex = prev.findIndex(
              (l) => l.node_id === data.nodeId && (l.status === "running" || (l.status as string) === "loading")
            );

            const normalizedStatus = (data.status === "loading" ? "running" : data.status) as ExecutionLog["status"];

            if (existingIndex >= 0) {
              // Atualizar log existente
              const updated = [...prev];
              updated[existingIndex] = {
                ...updated[existingIndex],
                status: normalizedStatus,
                message: data.message || updated[existingIndex].message,
              };
              return updated;
            }

            // Criar novo log
            const newLog: ExecutionLog = {
              id: crypto.randomUUID(),
              execution_id: data.executionId || "",
              node_id: data.nodeId || "",
              node_type: "",
              node_name: "",
              step_order: data.step ? parseInt(data.step) : prev.length,
              status: normalizedStatus,
              level: data.status === "error" ? "ERROR" : "SUCCESS",
              message: data.message || "",
              created_at: new Date().toISOString(),
            };
            return [...prev, newLog];
          });
        }
      } catch {
        // ignore malformed messages
      }
    };


    ws.onerror = () => {
      ws.close();
    };
  }, [router]);

  // Fix the "used before declaration" issue by updating the ws.onclose dynamically
  useEffect(() => {
    if (!wsRef.current) return;
    
    wsRef.current.onclose = () => {
      wsRef.current = null;
      if (reconnectAttempts.current < maxReconnectAttempts) {
        const delay = Math.min(1000 * 2 ** reconnectAttempts.current, 30000);
        reconnectAttempts.current++;
        reconnectTimeoutRef.current = setTimeout(() => connect(), delay);
      }
    };
  }, [connect]);

  useEffect(() => {
    connect();
    return () => {
      if (reconnectTimeoutRef.current) {
        clearTimeout(reconnectTimeoutRef.current);
      }
      if (wsRef.current) {
        wsRef.current.close();
        wsRef.current = null;
      }
    };
  }, [connect]);

  const updateNodeName = useCallback(async (nodeId: string, nodeName: string) => {
    try {
      const res = await fetch(`/api/executions/logs/${nodeId}`, {
        method: "PATCH",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ node_name: nodeName }),
      });

      if (res.ok) {
        setLogs((prev) =>
          prev.map((log) =>
            log.node_id === nodeId ? { ...log, node_name: nodeName } : log
          )
        );
      }
    } catch {
      // ignore
    }
  }, []);

  return { logs, updateNodeName };
}
```

---

## `frontend/src/features/executions/types/execution.types.ts`

```typescript
export interface Execution {
  id: string;
  workflow_id: string;
  user_id: number;
  status: "QUEUED" | "RUNNING" | "PAUSED" | "RETRYING" | "SUCCESS" | "FAILED" | "CANCELLED";
  error?: string | null;
  output?: any;
  started_at: string;
  completed_at?: string | null;
  duration_ms?: number;
  created_at: string;
  updated_at: string;
  
  // Human-in-the-loop fields
  paused_node_id?: string | null;
  resume_approved?: boolean;
  
  // Sub-workflow fields
  parent_execution_id?: string | null;
  parent_workflow_id?: string | null;
  parent_node_id?: string | null;
  child_execution_id?: string | null;
  
  workflow?: {
    id: string;
    name: string;
  };
}

export interface ExecutionLog {
  id: string;
  execution_id: string;
  node_id: string;
  node_type: string;
  node_name: string;
  step_order: number;
  status: "pending" | "running" | "success" | "error" | "skipped";
  level: "INFO" | "WARN" | "ERROR" | "SUCCESS";
  message: string;
  duration_ms?: number;
  details?: any;
  retry_count?: number;
  error_message?: string;
  started_at?: string;
  completed_at?: string;
  created_at: string;
}

export interface ExecutionListResponse {
  executions: Execution[];
  page?: number;
  limit?: number;
  total?: number;
  totalPages?: number;
}
```

---

## `frontend/src/features/executions/views/execution-detail-view.tsx`

```tsx
import { fetchApi } from "@/lib/api";
import { ExecutionDetailClient } from "@/features/executions/components/execution-detail-client";
import { Execution, ExecutionLog } from "@/features/executions/types/execution.types";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import { Link } from "@tanstack/react-router";
import { NotFound } from "@/components/not-found";
import { useQuery } from "@tanstack/react-query";
import { useDocumentTitle } from "@/hooks/use-document-title";

const UUID_REGEX = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export function ExecutionDetailView({ id }: { id: string }) {
  useDocumentTitle(`Execução #${id ? id.substring(0, 8) : ""}`);
  if (!UUID_REGEX.test(id)) {
    return (
      <div className="p-4 md:p-8 max-w-6xl mx-auto w-full overflow-y-auto flex-1">
        <NotFound
          title="ID inválido"
          description="O identificador da execução não é válido."
          backHref="/executions"
          backLabel="Voltar às Execuções"
        />
      </div>
    );
  }

  const { data: execution, isLoading: isLoadingExecution } = useQuery<Execution | null>({
    queryKey: ["execution", id],
    queryFn: () => fetchApi(`/executions/${id}`),
  });

  const { data: logsRes, isLoading: isLoadingLogs } = useQuery<{ logs: ExecutionLog[] } | null>({
    queryKey: ["execution-logs", id],
    queryFn: () => fetchApi(`/executions/${id}/logs`),
    enabled: !!execution,
  });

  const isLoading = isLoadingExecution || isLoadingLogs;
  const logs = logsRes?.logs || [];

  if (isLoading) {
    return (
      <div className="p-4 md:p-8 max-w-6xl mx-auto w-full flex items-center justify-center border rounded-xl animate-pulse bg-muted/20">
        A carregar detalhes da execução...
      </div>
    );
  }

  if (!execution) {
    return (
      <div className="p-4 md:p-8 max-w-6xl mx-auto w-full overflow-y-auto flex-1">
        <NotFound
          title="Execução não encontrada"
          description="A execução que procura não existe ou foi removida."
          backHref="/executions"
          backLabel="Voltar às Execuções"
        />
      </div>
    );
  }

  return (
    <div className="p-4 md:p-8 max-w-6xl mx-auto w-full overflow-y-auto flex-1 space-y-6">
      <Breadcrumb className="mb-2">
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink render={<Link to="/dashboard" />}>Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbLink render={<Link to="/executions" />}>Execuções</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbPage>Detalhes da Execução #{id.substring(0, 8)}</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <ExecutionDetailClient
        execution={execution}
        initialLogs={logs}
        executionId={id}
      />
    </div>
  );
}
```

---

## `frontend/src/features/executions/views/executions-view.tsx`

```tsx
import { fetchApi } from "@/lib/api";
import { ExecutionsTable } from "@/features/executions/components/executions-table";
import { ExecutionListResponse } from "@/features/executions/types/execution.types";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import { Link, useSearch } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { useDocumentTitle } from "@/hooks/use-document-title";

export function ExecutionsView() {
  useDocumentTitle("Execuções");
  const searchParams = (useSearch({ strict: false }) as Record<string, any>) || {};
  const page = searchParams.page || "1";
  const limit = searchParams.limit || "10";
  const status = searchParams.status || "all";

  const { data, isLoading } = useQuery<ExecutionListResponse | null>({
    queryKey: ["executions", page, limit, status],
    queryFn: () => {
      const params = new URLSearchParams({ page: String(page), limit: String(limit) });
      if (status && status !== "all") {
        params.set("status", status);
      }
      return fetchApi(`/executions?${params.toString()}`);
    },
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
            <BreadcrumbPage>Execuções</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      {isLoading ? (
        <div className="h-64 flex items-center justify-center border rounded-xl animate-pulse bg-muted/20">
          A carregar histórico de execuções...
        </div>
      ) : (
        <ExecutionsTable data={data || null} />
      )}
    </div>
  );
}
```

---

## `frontend/src/features/explorer/components/file-explorer.tsx`

```tsx
import { useTransition, useState } from "react";
import { toast } from "sonner";
import {
  Folder as FolderIcon,
  Workflow as WorkflowIcon,
  Plus,
  CheckCircle2,
  FileEdit,
  FolderPlus,
} from "lucide-react";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Button } from "@/components/ui/button";
import {
  ContextMenu,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuSeparator,
  ContextMenuTrigger,
} from "@/components/ui/context-menu";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { deleteWorkflowAction } from "@/features/workflows/actions/workflow.actions";
import { deleteFolderAction } from "@/features/folders/actions/folder.actions";
import { Workflow } from "@/features/workflows/types/workflow.types";
import { Folder } from "@/features/folders/types";
import { useNavigate } from "@tanstack/react-router";
import { WorkflowDialog } from "@/features/workflows/components/workflow-dialog";
import { FolderDialog } from "@/features/folders/components/folder-dialog";
import { MoveDialog } from "./move-dialog";
import { SearchInput } from "@/features/users/components/search-input";
import { PaginationControls } from "@/features/users/components/pagination-controls";
import { useQueryClient } from "@tanstack/react-query";

interface FileExplorerProps {
  folders: Folder[];
  workflows: Workflow[];
  currentFolderId: string | null;
  page?: number;
  totalPages?: number;
  total?: number;
  folderPaths?: Record<string, string>;
}

export function FileExplorer({
  folders,
  workflows,
  currentFolderId,
  page,
  totalPages,
  total,
  folderPaths,
}: FileExplorerProps) {
  const navigate = useNavigate();
  const [isPending, startTransition] = useTransition();
  const queryClient = useQueryClient();

  // Modals state
  const [itemToDelete, setItemToDelete] = useState<{
    type: "folder" | "workflow";
    id: string;
  } | null>(null);

  const [workflowToEdit, setWorkflowToEdit] = useState<Workflow | null>(null);
  const [isWorkflowDialogOpen, setIsWorkflowDialogOpen] = useState(false);

  const [folderToEdit, setFolderToEdit] = useState<Folder | null>(null);
  const [isFolderDialogOpen, setIsFolderDialogOpen] = useState(false);

  const [itemToMove, setItemToMove] = useState<{
    type: "folder" | "workflow";
    id: string;
    name: string;
  } | null>(null);

  const handleDelete = () => {
    if (!itemToDelete) return;

    startTransition(async () => {
      if (itemToDelete.type === "folder") {
        const res = await deleteFolderAction(itemToDelete.id);
        if (res.success) {
          toast.success("Pasta eliminada com sucesso");
          queryClient.invalidateQueries({ queryKey: ["folders"] });
          queryClient.invalidateQueries({ queryKey: ["workflows"] });
        } else toast.error(res.error || "Erro ao eliminar pasta");
      } else {
        const res = await deleteWorkflowAction(itemToDelete.id);
        if (res.success) {
          toast.success("Workflow eliminado com sucesso");
          queryClient.invalidateQueries({ queryKey: ["workflows"] });
          queryClient.invalidateQueries({ queryKey: ["metrics"] });
        } else toast.error(res.error || "Erro ao eliminar workflow");
      }
      setItemToDelete(null);
    });
  };

  const handleOpenWorkflowDialog = (workflow?: Workflow) => {
    setWorkflowToEdit(workflow || null);
    setIsWorkflowDialogOpen(true);
  };

  const handleOpenFolderDialog = (folder?: Folder) => {
    setFolderToEdit(folder || null);
    setIsFolderDialogOpen(true);
  };

  const formatDate = (dateString: string) => {
    try {
      return new Date(dateString).toLocaleDateString("pt-PT", {
        day: "2-digit",
        month: "2-digit",
        year: "numeric",
        hour: "2-digit",
        minute: "2-digit",
      });
    } catch {
      return dateString;
    }
  };

  const onRowClick = (type: "folder" | "workflow", id: string) => {
    if (type === "folder") {
      navigate({ to: "/workflows", search: { folderId: id } });
    } else {
      navigate({ to: "/workflows/$workflowId", params: { workflowId: id } });
    }
  };

  const onOpenLocation = (folderId?: string | null) => {
    if (folderId) {
      navigate({ to: "/workflows", search: { folderId } });
    } else {
      navigate({ to: "/workflows" });
    }
  };

  const hasItems = folders.length > 0 || workflows.length > 0;

  return (
    <div className="flex flex-col flex-1 min-h-0 space-y-6">
      <div className="flex flex-col sm:flex-row justify-between items-stretch sm:items-center gap-4 shrink-0">
        <SearchInput placeholder="Pesquisar..." />
        <div className="flex items-center gap-2 shrink-0">
          <Button
            variant="outline"
            onClick={() => handleOpenFolderDialog()}
            className="gap-2"
          >
            <FolderPlus className="w-4 h-4" />
            Nova Pasta
          </Button>
          <Button onClick={() => handleOpenWorkflowDialog()} className="gap-2">
            <Plus className="w-4 h-4" />
            Novo Workflow
          </Button>
        </div>
      </div>

      <div className="border bg-card shadow-xs overflow-hidden flex flex-col flex-1 min-h-0">
        <Table>
          <TableHeader className="sticky  top-0 bg-card z-10">
            <TableRow className="hover:bg-transparent">
              <TableHead className="py-4 px-6 w-[50%]">Nome</TableHead>
              <TableHead className="py-4 px-6">Estado / Tipo</TableHead>
              <TableHead className="py-4 px-6">Data de Modificação</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {!hasItems ? (
              <TableRow>
                <TableCell
                  colSpan={3}
                  className="text-center h-36 text-muted-foreground"
                >
                  <div className="flex flex-col items-center justify-center gap-2">
                    <FolderIcon className="w-8 h-8 text-muted-foreground/50" />
                    <p>Esta pasta está vazia.</p>
                  </div>
                </TableCell>
              </TableRow>
            ) : (
              <>
                {folders.map((folder) => (
                  <ContextMenu key={`folder-${folder.id}`}>
                    <ContextMenuTrigger
                      render={
                        <TableRow
                          className="hover:bg-muted/50 cursor-pointer transition-colors"
                          onClick={() => onRowClick("folder", folder.id)}
                        />
                      }
                    >
                      <TableCell className="font-medium py-4 px-6">
                        <div className="flex items-center gap-3">
                          <FolderIcon className="w-5 h-5 text-primary fill-primary/20 shrink-0" />
                          <span
                            className="truncate max-w-[200px] sm:max-w-[300px] block"
                            title={folder.name}
                          >
                            {folder.name}
                          </span>
                        </div>
                      </TableCell>
                      <TableCell className="py-4 px-6 text-muted-foreground">
                        Pasta
                      </TableCell>
                      <TableCell className="py-4 px-6 text-muted-foreground text-sm">
                        {formatDate(folder.updated_at || folder.created_at)}
                      </TableCell>
                    </ContextMenuTrigger>
                    <ContextMenuContent className="w-48">
                      <ContextMenuItem
                        onClick={() => onRowClick("folder", folder.id)}
                      >
                        Abrir
                      </ContextMenuItem>
                      <ContextMenuItem
                        onClick={() => handleOpenFolderDialog(folder)}
                      >
                        Mudar Nome
                      </ContextMenuItem>
                      <ContextMenuItem
                        onClick={() =>
                          setItemToMove({
                            type: "folder",
                            id: folder.id,
                            name: folder.name,
                          })
                        }
                      >
                        Mover Para...
                      </ContextMenuItem>
                      <ContextMenuSeparator />
                      <ContextMenuItem
                        variant="destructive"
                        onClick={() =>
                          setItemToDelete({ type: "folder", id: folder.id })
                        }
                      >
                        Eliminar
                      </ContextMenuItem>
                    </ContextMenuContent>
                  </ContextMenu>
                ))}

                {workflows.map((wf) => (
                  <ContextMenu key={`wf-${wf.id}`}>
                    <ContextMenuTrigger
                      render={
                        <TableRow
                          className="hover:bg-muted/50 cursor-pointer transition-colors"
                          onClick={() => onRowClick("workflow", wf.id)}
                        />
                      }
                    >
                      <TableCell className="font-medium py-4 px-6">
                        <div className="flex items-center gap-3">
                          <WorkflowIcon className="w-5 h-5 text-amber-500 shrink-0" />
                          <div className="flex flex-col overflow-hidden">
                            <span
                              className="truncate max-w-[200px] sm:max-w-[300px] block"
                              title={wf.name}
                            >
                              {wf.name}
                            </span>
                            {folderPaths &&
                              wf.folder_id &&
                              folderPaths[wf.folder_id] && (
                                <span className="text-xs text-muted-foreground flex items-center gap-1 mt-0.5">
                                  <FolderIcon className="w-3 h-3" />
                                  {folderPaths[wf.folder_id]}
                                </span>
                              )}
                          </div>
                        </div>
                      </TableCell>
                      <TableCell className="py-4 px-6">
                        {wf.active_version > 0 ? (
                          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-semibold bg-emerald-500/10 text-emerald-600 border border-emerald-500/20">
                            <CheckCircle2 className="w-3 h-3" />
                            Publicado v{wf.active_version}
                          </span>
                        ) : (
                          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-semibold bg-amber-500/10 text-amber-600 border border-amber-500/20">
                            <FileEdit className="w-3 h-3" />
                            Rascunho v{wf.draft_version}
                          </span>
                        )}
                      </TableCell>
                      <TableCell className="py-4 px-6 text-muted-foreground text-sm">
                        {formatDate(wf.updated_at || wf.created_at)}
                      </TableCell>
                    </ContextMenuTrigger>
                    <ContextMenuContent className="w-48">
                      <ContextMenuItem
                        onClick={() => onRowClick("workflow", wf.id)}
                      >
                        Abrir (Editar)
                      </ContextMenuItem>
                      <ContextMenuItem
                        onClick={() => handleOpenWorkflowDialog(wf)}
                      >
                        Propriedades
                      </ContextMenuItem>
                      {folderPaths && (
                        <ContextMenuItem
                          onClick={() => onOpenLocation(wf.folder_id)}
                        >
                          Abrir Localização
                        </ContextMenuItem>
                      )}
                      <ContextMenuItem
                        onClick={() =>
                          setItemToMove({
                            type: "workflow",
                            id: wf.id,
                            name: wf.name,
                          })
                        }
                      >
                        Mover Para...
                      </ContextMenuItem>
                      <ContextMenuSeparator />
                      <ContextMenuItem
                        variant="destructive"
                        onClick={() =>
                          setItemToDelete({ type: "workflow", id: wf.id })
                        }
                      >
                        Eliminar
                      </ContextMenuItem>
                    </ContextMenuContent>
                  </ContextMenu>
                ))}
              </>
            )}
          </TableBody>
        </Table>
      </div>

      {(totalPages || 0) > 1 && (
        <div className="pt-2 border-t border-border/40 mt-4">
          <PaginationControls
            page={page || 1}
            totalPages={totalPages}
            total={total || 0}
            entityName="itens"
          />
        </div>
      )}

      {/* Modals */}
      <WorkflowDialog
        open={isWorkflowDialogOpen}
        onOpenChange={setIsWorkflowDialogOpen}
        workflowToEdit={workflowToEdit}
        currentFolderId={currentFolderId}
      />

      <FolderDialog
        open={isFolderDialogOpen}
        onOpenChange={setIsFolderDialogOpen}
        folderToEdit={folderToEdit}
        currentFolderId={currentFolderId}
      />

      {itemToMove && (
        <MoveDialog
          open={!!itemToMove}
          onOpenChange={(open) => !open && setItemToMove(null)}
          item={itemToMove}
          currentFolderId={currentFolderId}
        />
      )}

      <AlertDialog
        open={itemToDelete !== null}
        onOpenChange={(open) => !open && setItemToDelete(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Tem a certeza?</AlertDialogTitle>
            <AlertDialogDescription>
              Esta ação é permanente.
              {itemToDelete?.type === "folder"
                ? " O conteúdo da pasta será movido para o diretório raiz."
                : " O workflow e o seu histórico de execuções serão apagados."}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction variant="destructive" onClick={handleDelete}>
              Confirmar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
```

---

## `frontend/src/features/explorer/components/move-dialog.tsx`

```tsx
import { useTransition, useState, useEffect } from "react";
import { toast } from "sonner";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { updateFolderAction, getFolders } from "@/features/folders/actions/folder.actions";
import { updateWorkflowAction } from "@/features/workflows/actions/workflow.actions";
import { Folder } from "@/features/folders/types";
import { FolderIcon, Home } from "lucide-react";
import { useQueryClient } from "@tanstack/react-query";

interface MoveDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  item: { type: 'folder' | 'workflow', id: string, name: string };
  currentFolderId?: string | null;
}

export function MoveDialog({ open, onOpenChange, item, currentFolderId }: MoveDialogProps) {
  const [isPending, startTransition] = useTransition();
  const [folders, setFolders] = useState<Folder[]>([]);
  const [selectedFolderId, setSelectedFolderId] = useState<string | null>(currentFolderId || null);
  const [isLoading, setIsLoading] = useState(false);
  const queryClient = useQueryClient();

  useEffect(() => {
    if (open) {
      setSelectedFolderId(currentFolderId || null);
      setIsLoading(true);
      getFolders(null, true).then((res) => {
        if (res && res.folders) {
          const validFolders = res.folders.filter(f => !(item.type === 'folder' && f.id === item.id));
          setFolders(validFolders);
        }
        setIsLoading(false);
      });
    }
  }, [open, item, currentFolderId]);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();

    startTransition(async () => {
      let res;
      if (item.type === 'folder') {
        res = await updateFolderAction(item.id, { parent_folder_id: selectedFolderId });
      } else {
        res = await updateWorkflowAction(item.id, { folder_id: selectedFolderId });
      }

      if (res.success) {
        toast.success(`${item.name} movido com sucesso`);
        queryClient.invalidateQueries({ queryKey: ["folders"] });
        queryClient.invalidateQueries({ queryKey: ["workflows"] });
        onOpenChange(false);
      } else {
        toast.error(res.error || "Ocorreu um erro ao mover");
      }
    });
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Mover "{item.name}"</DialogTitle>
          <DialogDescription>
            Selecione a pasta de destino para este {item.type === 'folder' ? 'diretório' : 'workflow'}.
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={handleSubmit} className="space-y-4 pt-4">
          
          <div className="border rounded-md max-h-[300px] overflow-y-auto p-1 bg-muted/20">
            {isLoading ? (
              <div className="p-4 text-center text-sm text-muted-foreground">A carregar pastas...</div>
            ) : (
              <div className="flex flex-col gap-1">
                <button
                  type="button"
                  onClick={() => setSelectedFolderId(null)}
                  className={`flex items-center gap-2 px-3 py-2 rounded-md text-sm text-left transition-colors ${
                    selectedFolderId === null 
                      ? "bg-accent text-accent-foreground font-medium" 
                      : "hover:bg-accent/50"
                  }`}
                >
                  <Home className="w-4 h-4 text-muted-foreground" />
                  Diretório Raiz
                </button>
                
                {folders.map((f) => (
                  <button
                    key={f.id}
                    type="button"
                    onClick={() => setSelectedFolderId(f.id)}
                    className={`flex items-center gap-2 px-3 py-2 rounded-md text-sm text-left transition-colors ${
                      selectedFolderId === f.id 
                        ? "bg-accent text-accent-foreground font-medium" 
                        : "hover:bg-accent/50"
                    }`}
                  >
                    <FolderIcon className="w-4 h-4 text-primary fill-primary/20" />
                    {f.name}
                  </button>
                ))}

                {folders.length === 0 && (
                  <div className="p-4 text-center text-sm text-muted-foreground">
                    Não existem outras pastas.
                  </div>
                )}
              </div>
            )}
          </div>

          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)} disabled={isPending}>
              Cancelar
            </Button>
            <Button type="submit" disabled={isPending || isLoading || selectedFolderId === (currentFolderId || null)}>
              {isPending ? "A mover..." : "Mover"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
```

---

## `frontend/src/features/folders/actions/folder.actions.ts`

```typescript
import { fetchApi } from "@/lib/api";
import { FolderListResponse } from "../types";

export async function getFolders(parentId?: string | null, all: boolean = false): Promise<FolderListResponse | null> {
  try {
    let url = "/folders";
    if (all) {
      url += "?all=true";
    } else if (parentId) {
      url += `?parent_id=${parentId}`;
    }
    const res = await fetchApi(url);
    return res;
  } catch (error) {
    console.error("Error fetching folders:", error);
    return null;
  }
}

export async function createFolderAction(name: string, parentId?: string | null) {
  try {
    const body = parentId ? { name, parent_folder_id: parentId } : { name };
    const res = await fetchApi("/folders", {
      method: "POST",
      body: JSON.stringify(body),
    });
    return { success: true, data: res };
  } catch (error: any) {
    console.error("Error creating folder:", error);
    return { success: false, error: error.message || "Failed to create folder" };
  }
}

export async function updateFolderAction(id: string, data: { name?: string; parent_folder_id?: string | null }) {
  try {
    const res = await fetchApi(`/folders/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    });
    return { success: true, data: res };
  } catch (error: any) {
    console.error("Error updating folder:", error);
    return { success: false, error: error.message || "Failed to update folder" };
  }
}

export async function deleteFolderAction(id: string) {
  try {
    const res = await fetchApi(`/folders/${id}`, {
      method: "DELETE",
    });
    return { success: true, data: res };
  } catch (error: any) {
    console.error("Error deleting folder:", error);
    return { success: false, error: error.message || "Failed to delete folder" };
  }
}
```

---

## `frontend/src/features/folders/components/folder-dialog.tsx`

```tsx
import { useTransition, useState, useEffect } from "react";
import { toast } from "sonner";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { createFolderAction, updateFolderAction } from "../actions/folder.actions";
import { Folder } from "../types";
import { useQueryClient } from "@tanstack/react-query";

interface FolderDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  folderToEdit?: Folder | null;
  currentFolderId?: string | null;
}

export function FolderDialog({ open, onOpenChange, folderToEdit, currentFolderId }: FolderDialogProps) {
  const [isPending, startTransition] = useTransition();
  const [name, setName] = useState("");
  const queryClient = useQueryClient();

  useEffect(() => {
    if (open) {
      setName(folderToEdit?.name || "");
    }
  }, [open, folderToEdit]);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!name.trim()) return;

    startTransition(async () => {
      let res;
      if (folderToEdit) {
        res = await updateFolderAction(folderToEdit.id, { name: name.trim() });
      } else {
        res = await createFolderAction(name.trim(), currentFolderId);
      }

      if (res.success) {
        toast.success(folderToEdit ? "Pasta atualizada" : "Pasta criada");
        queryClient.invalidateQueries({ queryKey: ["folders"] });
        queryClient.invalidateQueries({ queryKey: ["workflows"] });
        onOpenChange(false);
      } else {
        toast.error(res.error || "Ocorreu um erro");
      }
    });
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{folderToEdit ? "Mudar Nome da Pasta" : "Nova Pasta"}</DialogTitle>
          <DialogDescription>
            {folderToEdit ? "Altere o nome da pasta selecionada." : "Crie uma nova pasta no diretório atual."}
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={handleSubmit} className="space-y-4 pt-4">
          <Input
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Nome da pasta"
            disabled={isPending}
            autoFocus
          />
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)} disabled={isPending}>
              Cancelar
            </Button>
            <Button type="submit" disabled={isPending || !name.trim()}>
              {isPending ? "A guardar..." : "Guardar"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
```

---

## `frontend/src/features/folders/types/index.ts`

```typescript
export interface Folder {
  id: string;
  name: string;
  parent_folder_id: string | null;
  workspace_id: string;
  created_at: string;
  updated_at: string;
}

export interface FolderListResponse {
  folders: Folder[];
  ancestors: Folder[];
}
```

---

## `frontend/src/features/schedules/actions/schedule.actions.ts`

```typescript
import { fetchApi } from "@/lib/api";

export async function createScheduleAction(workflowId: string, cronExpr: string) {
  try {
    const res = await fetchApi(`/workflows/${workflowId}/schedule`, {
      method: "POST",
      body: JSON.stringify({ cron_expr: cronExpr }),
    });

    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function deleteScheduleAction(id: string) {
  try {
    await fetchApi(`/schedules/${id}`, {
      method: "DELETE",
    });

    return { success: true };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}
```

---

## `frontend/src/features/schedules/components/schedule-dialog.tsx`

```tsx
"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";
import { Loader2, CalendarClock } from "lucide-react";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { createScheduleAction } from "../actions/schedule.actions";

interface ScheduleDialogProps {
  workflowId: string;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function ScheduleDialog({
  workflowId,
  open,
  onOpenChange,
}: ScheduleDialogProps) {
  const [isPending, startTransition] = useTransition();
  const [cronExpr, setCronExpr] = useState("");

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!cronExpr.trim()) {
      toast.error("Por favor, introduza uma expressão cron.");
      return;
    }

    startTransition(async () => {
      const res = await createScheduleAction(workflowId, cronExpr);
      if (res.success) {
        toast.success("Workflow agendado com sucesso!");
        onOpenChange(false);
        setCronExpr("");
      } else {
        toast.error(res.error || "Erro ao agendar workflow");
      }
    });
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[425px]">
        <form onSubmit={handleSubmit}>
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <CalendarClock className="w-5 h-5 text-primary" />
              Agendar Workflow
            </DialogTitle>
            <DialogDescription>
              Configure uma expressão Cron para executar este workflow automaticamente de forma recorrente.
            </DialogDescription>
          </DialogHeader>
          <div className="grid gap-4 py-4">
            <div className="space-y-2">
              <Label htmlFor="cron">Expressão Cron</Label>
              <Input
                id="cron"
                placeholder="Ex: */5 * * * * (A cada 5 minutos)"
                value={cronExpr}
                onChange={(e) => setCronExpr(e.target.value)}
                disabled={isPending}
              />
              <p className="text-xs text-muted-foreground mt-1">
                Utilize o formato padrão de 5 campos (minuto, hora, dia do mês, mês, dia da semana).
              </p>
            </div>
          </div>
          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
              disabled={isPending}
            >
              Cancelar
            </Button>
            <Button type="submit" disabled={isPending || !cronExpr.trim()}>
              {isPending && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
              Guardar Agendamento
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
```

---

## `frontend/src/features/schedules/components/schedules-table.tsx`

```tsx
import { useTransition, useState } from "react";
import { toast } from "sonner";
import { Trash2, CalendarClock, Play, Pause } from "lucide-react";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Button } from "@/components/ui/button";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { ScheduleListResponse } from "../types/schedule.types";
import { deleteScheduleAction } from "../actions/schedule.actions";
import { PaginationControls } from "@/features/users/components/pagination-controls";
import { Link } from "@tanstack/react-router";
import { useQueryClient } from "@tanstack/react-query";

interface SchedulesTableProps {
  data: ScheduleListResponse | null;
}

export function SchedulesTable({ data }: SchedulesTableProps) {
  const [isPending, startTransition] = useTransition();
  const [scheduleToDelete, setScheduleToDelete] = useState<string | null>(null);
  const queryClient = useQueryClient();

  const handleDelete = (id: string) => {
    startTransition(async () => {
      const res = await deleteScheduleAction(id);
      if (res.success) {
        toast.success("Agendamento eliminado com sucesso");
        queryClient.invalidateQueries({ queryKey: ["schedules"] });
      } else {
        toast.error(res.error || "Erro ao eliminar agendamento");
      }
    });
  };

  const formatDate = (dateString: string | null) => {
    if (!dateString) return "-";
    try {
      return new Date(dateString).toLocaleString("pt-PT", {
        day: "2-digit",
        month: "2-digit",
        year: "numeric",
        hour: "2-digit",
        minute: "2-digit",
      });
    } catch {
      return dateString;
    }
  };

  return (
    <div className="space-y-6">
      <div className="border rounded-xl bg-card shadow-xs overflow-hidden">
        <Table>
          <TableHeader>
            <TableRow className="hover:bg-transparent">
              <TableHead className="py-4 px-6">Workflow</TableHead>
              <TableHead className="py-4 px-6">Cron Expression</TableHead>
              <TableHead className="py-4 px-6">Estado</TableHead>
              <TableHead className="py-4 px-6">Próxima Execução</TableHead>
              <TableHead className="py-4 px-6">Última Execução</TableHead>
              <TableHead className="text-right py-4 px-6">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {!data || !data.schedules || data.schedules.length === 0 ? (
              <TableRow>
                <TableCell
                  colSpan={6}
                  className="text-center h-36 text-muted-foreground"
                >
                  <div className="flex flex-col items-center justify-center gap-2">
                    <CalendarClock className="w-8 h-8 text-muted-foreground/50" />
                    <p>Nenhum agendamento encontrado.</p>
                  </div>
                </TableCell>
              </TableRow>
            ) : (
              data.schedules.map((schedule) => (
                <TableRow
                  key={schedule.id}
                  className={`${
                    isPending ? "opacity-50 pointer-events-none" : ""
                  } hover:bg-muted/50 transition-colors`}
                >
                  <TableCell className="font-medium py-4 px-6">
                    <Link 
                      to="/workflows/$workflowId"
                      params={{ workflowId: schedule.workflow_id }}
                      className="hover:underline text-primary"
                    >
                      {schedule.workflow?.name || "Workflow Removido"}
                    </Link>
                  </TableCell>
                  <TableCell className="py-4 px-6 font-mono text-sm">
                    {schedule.cron_expr}
                  </TableCell>
                  <TableCell className="py-4 px-6">
                    {schedule.enabled ? (
                      <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-semibold bg-emerald-500/10 text-emerald-600 border border-emerald-500/20">
                        <Play className="w-3 h-3" />
                        Ativo
                      </span>
                    ) : (
                      <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-semibold bg-muted text-muted-foreground border border-border">
                        <Pause className="w-3 h-3" />
                        Pausado
                      </span>
                    )}
                  </TableCell>
                  <TableCell className="py-4 px-6 text-sm text-muted-foreground">
                    {formatDate(schedule.next_run)}
                  </TableCell>
                  <TableCell className="py-4 px-6 text-sm text-muted-foreground">
                    {formatDate(schedule.last_run)}
                  </TableCell>
                  <TableCell className="text-right py-4 px-6">
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() => setScheduleToDelete(schedule.id)}
                      disabled={isPending}
                      className="h-9 w-9 rounded-lg hover:bg-destructive/10 hover:text-destructive"
                    >
                      <Trash2 className="w-4 h-4" />
                      <span className="sr-only">Eliminar</span>
                    </Button>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>

      {data && data.totalPages > 1 && (
        <div className="pt-2 border-t border-border/40 mt-4">
          <PaginationControls 
            page={data.page} 
            totalPages={data.totalPages} 
            total={data.total} 
            entityName="agendamentos" 
          />
        </div>
      )}

      <AlertDialog
        open={scheduleToDelete !== null}
        onOpenChange={(open) => !open && setScheduleToDelete(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Tem a certeza?</AlertDialogTitle>
            <AlertDialogDescription>
              Esta ação é permanente. O agendamento será eliminado e o workflow deixará de executar automaticamente nestes horários.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              onClick={() => {
                if (scheduleToDelete !== null) {
                  handleDelete(scheduleToDelete);
                  setScheduleToDelete(null);
                }
              }}
            >
              Confirmar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
```

---

## `frontend/src/features/schedules/types/schedule.types.ts`

```typescript
export interface ScheduledWorkflow {
  id: string;
  workflow_id: string;
  cron_expr: string;
  enabled: boolean;
  last_run: string | null;
  next_run: string | null;
  created_at: string;
  updated_at: string;
  workflow?: {
    id: string;
    name: string;
  };
}

export interface ScheduleListResponse {
  schedules: ScheduledWorkflow[];
  page: number;
  limit: number;
  total: number;
  totalPages: number;
}
```

---

## `frontend/src/features/schedules/views/schedules-view.tsx`

```tsx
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
```

---

## `frontend/src/features/triggers/components/base-trigger-node.tsx`

```tsx
import { NodeProps, Position, useReactFlow } from "@xyflow/react";
import { LucideIcon } from "lucide-react";
import { memo, ReactNode, useCallback } from "react";
import { WorkflowNode } from "@/features/editor/components/nodes/node_wrapper";
import { BaseNode, BaseNodeContent } from "@/components/base-node";
import { BaseHandle } from "@/components/base-handle";
import {
  NodeStatus,
  NodeStatusIndicator,
} from "@/components/node-status-indicator";
import type { PortDef } from "@/features/editor/types/node-descriptor.types";

interface BaseTriggerNodeProps extends NodeProps {
  icon: LucideIcon | string;
  name: string;
  description?: string;
  children?: ReactNode;
  status?: NodeStatus;
  outputs?: PortDef[];
  onSettings?: () => void;
  onDoubleClick?: () => void;
  hasWarning?: boolean;
}

export const BaseTriggerNode = memo(
  ({
    id,
    icon: Icon,
    name,
    description,
    children,
    status = "initial",
    outputs = [],
    onSettings,
    onDoubleClick,
    hasWarning,
  }: BaseTriggerNodeProps) => {
    const { setNodes, setEdges } = useReactFlow();

    const handleDelete = useCallback(() => {
      setNodes((nodes) => nodes.filter((node) => node.id !== id));
      setEdges((edges) =>
        edges.filter((edge) => edge.source !== id && edge.target !== id),
      );
    }, [id, setNodes, setEdges]);

    const maxPorts = outputs.length;
    const minHeight = maxPorts > 4 ? `${52 + (maxPorts - 4) * 18}px` : undefined;

    return (
      <WorkflowNode
        name={name}
        description={description}
        onDelete={handleDelete}
        onSettings={onSettings}
      >
        <NodeStatusIndicator
          status={status}
          variant="border"
          className="rounded-l-2xl"
        >
          <BaseNode
            status={status}
            hasWarning={hasWarning}
            onDoubleClick={onDoubleClick}
            className="rounded-l-2xl relative group transition-[height,min-height] duration-200"
            style={{ minHeight }}
          >
            <BaseNodeContent className="h-full min-h-[inherit] justify-center items-center">
              {typeof Icon === "string" ? (
                <img src={Icon} alt={name} className="w-4 h-4 object-contain" />
              ) : (
                <Icon className="size-4 text-muted-foreground" />
              )}
              {children}
              {outputs.map((output, index) => (
                <BaseHandle
                  key={`output-${output.name}`}
                  id={output.name}
                  type="source"
                  position={Position.Right}
                  title={output.name}
                  style={{
                    top:
                      outputs.length === 1
                        ? "50%"
                        : `${((index + 1) / (outputs.length + 1)) * 100}%`,
                  }}
                />
              ))}
            </BaseNodeContent>
          </BaseNode>
        </NodeStatusIndicator>
      </WorkflowNode>
    );
  },
);

BaseTriggerNode.displayName = "BaseTriggerNode";
```

---

## `frontend/src/features/triggers/components/dialog.tsx`

```tsx
"use client";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  Field,
  FieldDescription,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import z from "zod";
import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, useForm } from "react-hook-form";
import { useEffect } from "react";

const formSchema = z.object({
  name: z.string().optional(),
});

interface Props {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSubmit?: (values: { name?: string }) => void;
  defaultValues?: { name?: string };
}

export const ManualTriggerDialog = ({
  open,
  onOpenChange,
  onSubmit,
  defaultValues = {},
}: Props) => {
  const form = useForm<z.infer<typeof formSchema>>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      name: defaultValues.name || "",
    },
  });

  useEffect(() => {
    if (open) {
      form.reset({
        name: defaultValues.name || "",
      });
    }
  }, [open, defaultValues, form]);

  const handleSubmit = (values: z.infer<typeof formSchema>) => {
    onSubmit?.(values);
    onOpenChange(false);
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[85vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>Manual Trigger</DialogTitle>
          <DialogDescription>
            Configure settings for the manual trigger node.
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={form.handleSubmit(handleSubmit)} className="mt-4">
          <FieldGroup>
            <Controller
              name="name"
              control={form.control}
              render={({ field }) => (
                <Field>
                  <FieldLabel htmlFor="name">Node Name</FieldLabel>
                  <Input
                    {...field}
                    id="name"
                    placeholder="e.g. Start workflow"
                  />
                  <FieldDescription>
                    Custom name for this node to identify it in execution logs
                  </FieldDescription>
                </Field>
              )}
            />
          </FieldGroup>
          <DialogFooter className="mt-6">
            <Button type="submit">Save</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
};
```

---

## `frontend/src/features/triggers/components/manual-trigger/node.tsx`

```tsx
import { NodeProps } from "@xyflow/react";
import { memo, useState } from "react";
import { BaseTriggerNode } from "../base-trigger-node";
import { MousePointerIcon } from "lucide-react";
import { ManualTriggerDialog } from "../dialog";
import { NodeStatus } from "@/components/node-status-indicator";

type ManualTriggerNodeData = {
  name?: string;
  status?: NodeStatus;
};

export const ManualTriggerNode = memo((props: NodeProps) => {
  const [dialogOpen, setDialogOpen] = useState(false);

  const handleOpenSettings = () => setDialogOpen(true);
  const nodeData = props.data as ManualTriggerNodeData;
  const nodeStatus = nodeData?.status || "initial";
  const nodeName = nodeData?.name || "Manual Trigger";

  return (
    <>
      <ManualTriggerDialog open={dialogOpen} onOpenChange={setDialogOpen} />
      <BaseTriggerNode
        {...props}
        icon={MousePointerIcon}
        name={nodeName}
        status={nodeStatus}
        onSettings={handleOpenSettings}
        onDoubleClick={handleOpenSettings}
      />
    </>
  );
});
```

---

## `frontend/src/features/triggers/components/webhook-trigger/dialog.tsx`

```tsx
"use client";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  Field,
  FieldDescription,
  FieldLabel,
} from "@/components/ui/field";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { CopyIcon, CheckIcon, ShieldCheck, ShieldAlert, Play, Loader2 } from "lucide-react";
import { useState, useTransition } from "react";
import { useParams } from "@tanstack/react-router";
import { toast } from "sonner";
import { testWebhookAction } from "@/features/workflows/actions/workflow.actions";
import { useSetAtom } from "jotai";
import { activeExecutionIdAtom, editorModeAtom } from "@/features/editor/store/atoms";

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

interface Props {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  workflowId?: string;
  nodeData?: Record<string, any>;
}

export const WebhookTriggerDialog = ({
  open,
  onOpenChange,
  workflowId,
  nodeData,
}: Props) => {
  const [copied, setCopied] = useState(false);
  const [testPayload, setTestPayload] = useState('{\n  "event": "test_webhook",\n  "message": "Mensagem de teste do editor"\n}');
  const [isTesting, startTestTransition] = useTransition();

  const setActiveExecutionId = useSetAtom(activeExecutionIdAtom);
  const setEditorMode = useSetAtom(editorModeAtom);

  const routeParams = useParams({ strict: false }) as { id?: string };
  const effectiveWorkflowId =
    workflowId && !workflowId.startsWith("node") && workflowId.length > 20
      ? workflowId
      : routeParams.id || "";

  const customPath = nodeData?.webhookPath
    ? `/${String(nodeData.webhookPath).replace(/^\//, "")}`
    : "";
  const webhookUrl = `${API_BASE_URL}/api/webhooks/${effectiveWorkflowId}${customPath}`;

  const requireSignature = nodeData?.requireSignature !== false;

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(webhookUrl);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
      toast.success("URL do Webhook copiada!");
    } catch {
      // Fallback
    }
  };

  const handleTestWebhook = () => {
    if (!effectiveWorkflowId) {
      toast.error("ID do workflow inválido.");
      return;
    }

    let parsedBody: any = { test: true };
    try {
      if (testPayload.trim()) {
        parsedBody = JSON.parse(testPayload);
      }
    } catch {
      toast.error("Payload JSON inválido. Por favor corrija a sintaxe.");
      return;
    }

    startTestTransition(async () => {
      const res = await testWebhookAction(effectiveWorkflowId, parsedBody);
      if (res.success && res.data) {
        toast.success("Webhook de teste disparado com sucesso!");
        if (res.data.execution_id) {
          setActiveExecutionId(res.data.execution_id);
          setEditorMode("EXECUTION_MODE");
        }
      } else {
        toast.error(res.error || "Erro ao disparar webhook de teste");
      }
    });
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-[650px] max-h-[85vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle className="flex items-center justify-between gap-2">
            <span>Webhook Trigger</span>
            {requireSignature ? (
              <span className="inline-flex items-center gap-1 text-xs font-semibold px-2.5 py-0.5 rounded-full bg-amber-500/10 text-amber-600 border border-amber-500/20">
                <ShieldCheck className="w-3.5 h-3.5" /> Assinatura HMAC Ativa
              </span>
            ) : (
              <span className="inline-flex items-center gap-1 text-xs font-semibold px-2.5 py-0.5 rounded-full bg-emerald-500/10 text-emerald-600 border border-emerald-500/20">
                <ShieldAlert className="w-3.5 h-3.5" /> Sem Assinatura (Público)
              </span>
            )}
          </DialogTitle>
          <DialogDescription>
            Configure o endpoint HTTP para acionar este workflow externamente.
          </DialogDescription>
        </DialogHeader>

        <div className="mt-4 space-y-5">
          <Field>
            <FieldLabel>Webhook URL</FieldLabel>
            <div className="flex gap-2 items-start">
              <div className="flex-1 min-w-0 p-2.5 bg-muted rounded-lg border font-mono text-xs break-all select-all">
                {webhookUrl}
              </div>
              <Button
                type="button"
                variant="outline"
                size="icon"
                onClick={handleCopy}
                className="shrink-0"
              >
                {copied ? (
                  <CheckIcon className="h-4 w-4 text-emerald-500" />
                ) : (
                  <CopyIcon className="h-4 w-4" />
                )}
              </Button>
            </div>
            <FieldDescription>
              {customPath
                ? `Endpoint personalizado para o nó "${nodeData?.name || "Webhook"}".`
                : "URL padrão do webhook deste workflow."}
            </FieldDescription>
          </Field>

          <div className="p-4 bg-muted/40 border rounded-lg text-sm space-y-2">
            <p className="font-semibold text-xs">Variáveis injetadas no contexto:</p>
            <ul className="text-muted-foreground text-xs space-y-1 font-mono">
              <li><code>{"{{webhook.method}}"}</code> - Método HTTP da requisição (ex: POST)</li>
              <li><code>{"{{webhook.headers}}"}</code> - Objeto com os cabeçalhos recebidos</li>
              <li><code>{"{{webhook.body}}"}</code> - Corpo do payload (JSON/Text/Form)</li>
              <li><code>{"{{webhook.path}}"}</code> - Caminho relativo da requisição</li>
            </ul>
          </div>

          <div className="p-4 bg-muted/40 border rounded-lg text-sm space-y-3">
            <p className="font-semibold text-xs">Exemplo de Chamada (cURL):</p>
            <pre className="text-xs text-muted-foreground font-mono overflow-x-auto whitespace-pre-wrap break-all p-3 bg-card border rounded">
{`curl -X POST ${webhookUrl} \\
  -H "Content-Type: application/json" \\
${requireSignature ? '  -H "X-Autoyetu-Signature: <hmac-sha256-signature>" \\\n' : ''}  -d '${testPayload.replace(/\n/g, "")}'`}
            </pre>
          </div>

          {/* Secção de Teste do Webhook */}
          <div className="p-4 border border-blue-500/20 bg-blue-500/5 rounded-lg space-y-3">
            <div className="flex items-center justify-between">
              <span className="text-xs font-bold text-blue-600">Disparar Teste no Editor</span>
              <Button
                type="button"
                size="sm"
                onClick={handleTestWebhook}
                disabled={isTesting}
                className="bg-blue-600 hover:bg-blue-700 text-white text-xs h-8"
              >
                {isTesting ? (
                  <Loader2 className="w-3.5 h-3.5 mr-1.5 animate-spin" />
                ) : (
                  <Play className="w-3.5 h-3.5 mr-1.5" />
                )}
                Enviar Payload de Teste
              </Button>
            </div>
            <p className="text-xs text-muted-foreground">
              Simule um envio de webhook com este payload para ver a animação de nós no editor.
            </p>
            <Textarea
              value={testPayload}
              onChange={(e) => setTestPayload(e.target.value)}
              className="font-mono text-xs h-24 bg-card"
              placeholder="Digite o payload JSON de teste..."
            />
          </div>
        </div>

        <DialogFooter className="mt-6">
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            Fechar
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
};
```

---

## `frontend/src/features/triggers/components/webhook-trigger/node.tsx`

```tsx
"use client";

import { NodeProps } from "@xyflow/react";
import { memo, useState } from "react";
import { BaseTriggerNode } from "../base-trigger-node";
import { WebhookIcon } from "lucide-react";
import { WebhookTriggerDialog } from "./dialog";
import { NodeStatus } from "@/components/node-status-indicator";

type WebhookTriggerNodeData = {
  name?: string;
  status?: NodeStatus;
};

export const WebhookTriggerNode = memo((props: NodeProps) => {
  const [dialogOpen, setDialogOpen] = useState(false);

  const handleOpenSettings = () => setDialogOpen(true);
  const nodeData = props.data as WebhookTriggerNodeData;
  const nodeStatus = nodeData?.status || "initial";
  const nodeName = nodeData?.name || "Webhook Trigger";

  return (
    <>
      <WebhookTriggerDialog open={dialogOpen} onOpenChange={setDialogOpen} nodeData={nodeData} />
      <BaseTriggerNode
        {...props}
        icon={WebhookIcon}
        name={nodeName}
        status={nodeStatus}
        onSettings={handleOpenSettings}
        onDoubleClick={handleOpenSettings}
      />
    </>
  );
});

WebhookTriggerNode.displayName = "WebhookTriggerNode";
```

---

## `frontend/src/features/users/actions/user.actions.ts`

```typescript
import { fetchApi } from "@/lib/api";

export async function createUserAction(data: { name: string; email: string; password?: string; role?: string }) {
  try {
    const res = await fetchApi("/admin/users", {
      method: "POST",
      body: JSON.stringify(data),
    });
    
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function updateUserAction(id: number, data: { name?: string; email?: string; password?: string; role?: string }) {
  try {
    const res = await fetchApi(`/admin/users/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    });
    
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function deleteUserAction(id: number) {
  try {
    await fetchApi(`/admin/users/${id}`, {
      method: "DELETE",
    });
    
    return { success: true };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}
```

---

## `frontend/src/features/users/components/create-user-modal.tsx`

```tsx
import { useState, useTransition } from "react";
import { toast } from "sonner";
import { UserPlus } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { createUserAction } from "../actions/user.actions";
import { useQueryClient } from "@tanstack/react-query";

export function CreateUserModal() {
  const [open, setOpen] = useState(false);
  const [isPending, startTransition] = useTransition();
  const queryClient = useQueryClient();

  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [role, setRole] = useState("user");

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!name || !email || !password) {
      toast.error("Preencha todos os campos obrigatórios");
      return;
    }

    startTransition(async () => {
      const res = await createUserAction({ name, email, password, role });
      if (res.success) {
        toast.success("Utilizador criado com sucesso");
        queryClient.invalidateQueries({ queryKey: ["admin-users"] });
        queryClient.invalidateQueries({ queryKey: ["metrics"] });
        setOpen(false);
        setName("");
        setEmail("");
        setPassword("");
        setRole("user");
      } else {
        toast.error(res.error || "Falha ao criar utilizador");
      }
    });
  };

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <Button onClick={() => setOpen(true)} className="gap-2 font-medium">
        <UserPlus className="w-4 h-4" />
        Novo Utilizador
      </Button>
      <DialogContent className="sm:max-w-[425px]">
        <form onSubmit={handleSubmit}>
          <DialogHeader>
            <DialogTitle>Criar Novo Utilizador</DialogTitle>
            <DialogDescription>
              Adicione um novo utilizador ao sistema. Defina o seu cargo e credenciais.
            </DialogDescription>
          </DialogHeader>
          <div className="grid gap-4 py-4">
            <div className="grid gap-2">
              <Label htmlFor="name">Nome Completo</Label>
              <Input
                id="name"
                placeholder="Ex: João Silva"
                value={name}
                onChange={(e) => setName(e.target.value)}
                required
              />
            </div>
            <div className="grid gap-2">
              <Label htmlFor="email">Endereço de E-mail</Label>
              <Input
                id="email"
                type="email"
                placeholder="joao@autoyetu.com"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
              />
            </div>
            <div className="grid gap-2">
              <Label htmlFor="password">Palavra-passe</Label>
              <Input
                id="password"
                type="password"
                placeholder="Mínimo 6 caracteres"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
              />
            </div>
            <div className="grid gap-2">
              <Label htmlFor="role">Cargo / Role</Label>
              <select
                id="role"
                value={role}
                onChange={(e) => setRole(e.target.value)}
                className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
              >
                <option value="user">Utilizador Normal (user)</option>
                <option value="admin">Administrador (admin)</option>
              </select>
            </div>
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setOpen(false)}>
              Cancelar
            </Button>
            <Button type="submit" disabled={isPending}>
              {isPending ? "A criar..." : "Criar Utilizador"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
```

---

## `frontend/src/features/users/components/pagination-controls.tsx`

```tsx
"use client";

import { Button } from "@/components/ui/button";
import { Pagination } from "../types/user.types";
import { usePathname, useRouter, useSearchParams } from "next/navigation";

interface PaginationProps {
  pagination?: Pagination;
  page?: number;
  totalPages?: number;
  total?: number;
  entityName?: string;
}

export function PaginationControls({ pagination, page, totalPages, total, entityName = "itens" }: PaginationProps) {
  const searchParams = useSearchParams();
  const pathname = usePathname();
  const router = useRouter();

  const currentPage = page || pagination?.current_page || 1;
  const maxPages = totalPages || pagination?.total_pages || 1;
  const totalCount = total !== undefined ? total : (pagination?.total_items || 0);

  const handlePageChange = (newPage: number) => {
    const params = new URLSearchParams(searchParams.toString());
    params.set("page", newPage.toString());
    router.push(pathname + "?" + params.toString());
  };

  return (
    <div className="flex items-center justify-between">
      <div className="text-sm text-muted-foreground">
        Página {currentPage} de {maxPages} ({totalCount} {entityName} no total)
      </div>
      <div className="flex items-center gap-2">
        <Button
          variant="outline"
          size="sm"
          onClick={() => handlePageChange(currentPage - 1)}
          disabled={currentPage <= 1}
        >
          Anterior
        </Button>
        <Button
          variant="outline"
          size="sm"
          onClick={() => handlePageChange(currentPage + 1)}
          disabled={currentPage >= maxPages}
        >
          Próxima
        </Button>
      </div>
    </div>
  );
}

```

---

## `frontend/src/features/users/components/search-input.tsx`

```tsx
"use client";

import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { Input } from "@/components/ui/input";
import { Search } from "lucide-react";

export function SearchInput({ placeholder }: { placeholder: string }) {
  const searchParams = useSearchParams();
  const pathname = usePathname();
  const router = useRouter();

  const currentQuery = searchParams.get("search") || "";
  const [value, setValue] = useState(currentQuery);

  const createQueryString = useCallback(
    (name: string, value: string) => {
      const params = new URLSearchParams(searchParams.toString());
      if (value) {
        params.set(name, value);
      } else {
        params.delete(name);
      }
      params.delete("page"); // Reset page on search
      return params.toString();
    },
    [searchParams]
  );

  useEffect(() => {
    const timeout = setTimeout(() => {
      if (value !== currentQuery) {
        router.push(pathname + "?" + createQueryString("search", value));
      }
    }, 600); // 600ms debounce (só envia a pesquisa após o utilizador parar de escrever)

    return () => clearTimeout(timeout);
  }, [value, currentQuery, pathname, router, createQueryString]);

  return (
    <div className="relative w-full max-w-sm">
      <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4.5 w-4.5 text-muted-foreground pointer-events-none" />
      <Input
        type="search"
        placeholder={placeholder}
        className="pl-10 focus-visible:ring-primary/20 focus-visible:border-primary"
        value={value}
        onChange={(e) => setValue(e.target.value)}
      />
    </div>
  );
}
```

---

## `frontend/src/features/users/components/users-skeleton.tsx`

```tsx
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";

export function UsersSkeleton() {
  return (
    <div className="space-y-4">
      <div className="flex justify-between items-center gap-4">
        <Skeleton className="h-10 w-full max-w-sm" />
      </div>
      <div className="border rounded-md">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>ID</TableHead>
              <TableHead>Nome</TableHead>
              <TableHead>Email</TableHead>
              <TableHead>Cargo</TableHead>
              <TableHead className="text-right">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {Array.from({ length: 5 }).map((_, i) => (
              <TableRow key={i}>
                <TableCell><Skeleton className="h-4 w-4" /></TableCell>
                <TableCell><Skeleton className="h-4 w-24" /></TableCell>
                <TableCell><Skeleton className="h-4 w-40" /></TableCell>
                <TableCell><Skeleton className="h-4 w-12" /></TableCell>
                <TableCell className="text-right"><Skeleton className="h-8 w-8 ml-auto" /></TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </div>
    </div>
  );
}
```

---

## `frontend/src/features/users/components/users-table.tsx`

```tsx
import { useTransition, useState } from "react";
import { toast } from "sonner";
import { Trash2, Edit } from "lucide-react";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Button } from "@/components/ui/button";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { deleteUserAction, updateUserAction } from "../actions/user.actions";
import { User, UserListResponse } from "../types/user.types";
import { PaginationControls } from "./pagination-controls";
import { SearchInput } from "./search-input";
import { CreateUserModal } from "./create-user-modal";
import { useQueryClient } from "@tanstack/react-query";

interface UsersTableProps {
  data: UserListResponse | null;
}

export function UsersTable({ data }: UsersTableProps) {
  const [isPending, startTransition] = useTransition();
  const [userToDelete, setUserToDelete] = useState<number | null>(null);
  const queryClient = useQueryClient();

  const [userToEdit, setUserToEdit] = useState<User | null>(null);
  const [editName, setEditName] = useState("");
  const [editEmail, setEditEmail] = useState("");
  const [editPassword, setEditPassword] = useState("");
  const [editRole, setEditRole] = useState("user");

  const handleDelete = (id: number) => {
    startTransition(async () => {
      const res = await deleteUserAction(id);
      if (res.success) {
        toast.success("Utilizador eliminado com sucesso");
        queryClient.invalidateQueries({ queryKey: ["admin-users"] });
        queryClient.invalidateQueries({ queryKey: ["metrics"] });
      } else {
        toast.error(res.error || "Erro ao eliminar utilizador");
      }
    });
  };

  const handleOpenEdit = (user: User) => {
    setUserToEdit(user);
    setEditName(user.name);
    setEditEmail(user.email);
    setEditPassword("");
    setEditRole(user.role);
  };

  const handleSaveEdit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!userToEdit) return;

    startTransition(async () => {
      const updateData: { name?: string; email?: string; password?: string; role?: string } = {
        name: editName,
        email: editEmail,
        role: editRole,
      };
      if (editPassword.trim()) {
        updateData.password = editPassword;
      }

      const res = await updateUserAction(userToEdit.id, updateData);
      if (res.success) {
        toast.success("Utilizador atualizado com sucesso");
        queryClient.invalidateQueries({ queryKey: ["admin-users"] });
        queryClient.invalidateQueries({ queryKey: ["metrics"] });
        setUserToEdit(null);
      } else {
        toast.error(res.error || "Erro ao atualizar utilizador");
      }
    });
  };

  const page = data?.page || data?.pagination?.current_page || 1;
  const totalPages = data?.totalPages || data?.pagination?.total_pages || 1;
  const total = data?.total !== undefined ? data.total : (data?.pagination?.total_items || 0);

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row justify-between items-stretch sm:items-center gap-4">
        <SearchInput placeholder="Pesquisar por nome ou email..." />
        <CreateUserModal />
      </div>

      <div className="border rounded-xl bg-card shadow-xs overflow-hidden">
        <Table>
          <TableHeader>
            <TableRow className="hover:bg-transparent">
              <TableHead className="py-4 px-6">ID</TableHead>
              <TableHead className="py-4 px-6">Nome</TableHead>
              <TableHead className="py-4 px-6">Email</TableHead>
              <TableHead className="py-4 px-6">Cargo</TableHead>
              <TableHead className="text-right py-4 px-6">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(!data || !data.users || data.users.length === 0) ? (
              <TableRow>
                <TableCell colSpan={5} className="text-center h-32 text-muted-foreground">
                  Nenhum utilizador encontrado.
                </TableCell>
              </TableRow>
            ) : (
              data.users.map((user) => (
                <TableRow key={user.id} className={`${isPending ? "opacity-50 pointer-events-none" : ""} hover:bg-muted/50 transition-colors`}>
                  <TableCell className="py-4 px-6">{user.id}</TableCell>
                  <TableCell className="font-medium py-4 px-6">{user.name}</TableCell>
                  <TableCell className="py-4 px-6 text-muted-foreground">{user.email}</TableCell>
                  <TableCell className="py-4 px-6">
                    <span className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-semibold ${
                      user.role === "admin" 
                        ? "bg-primary/10 text-primary border border-primary/20" 
                        : "bg-muted text-muted-foreground"
                    }`}>
                      {user.role === "admin" ? "Administrador" : "Utilizador"}
                    </span>
                  </TableCell>
                  <TableCell className="text-right py-4 px-6">
                    <div className="flex justify-end gap-1">
                      <Button
                        variant="ghost"
                        size="icon"
                        onClick={() => handleOpenEdit(user)}
                        disabled={isPending}
                        className="h-8 w-8 rounded-lg text-muted-foreground hover:text-foreground"
                      >
                        <Edit className="w-4 h-4" />
                        <span className="sr-only">Editar</span>
                      </Button>
                      <Button 
                        variant="ghost" 
                        size="icon"
                        onClick={() => setUserToDelete(user.id)}
                        disabled={isPending || user.role === "admin"}
                        className={`h-8 w-8 rounded-lg text-muted-foreground hover:bg-destructive/10 hover:text-destructive ${user.role === "admin" ? "invisible" : ""}`}
                      >
                        <Trash2 className="w-4 h-4" />
                        <span className="sr-only">Eliminar</span>
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>
      
      <div className="pt-2 border-t border-border/40 mt-4">
        <PaginationControls page={page} totalPages={totalPages} total={total} pagination={data?.pagination} />
      </div>

      {/* Modal de Editar Utilizador */}
      <Dialog open={userToEdit !== null} onOpenChange={(open) => !open && setUserToEdit(null)}>
        <DialogContent className="sm:max-w-[425px]">
          <form onSubmit={handleSaveEdit}>
            <DialogHeader>
              <DialogTitle>Editar Utilizador</DialogTitle>
              <DialogDescription>
                Atualize as informações do utilizador #{userToEdit?.id}.
              </DialogDescription>
            </DialogHeader>
            <div className="grid gap-4 py-4">
              <div className="grid gap-2">
                <Label htmlFor="editName">Nome Completo</Label>
                <Input
                  id="editName"
                  value={editName}
                  onChange={(e) => setEditName(e.target.value)}
                  required
                />
              </div>
              <div className="grid gap-2">
                <Label htmlFor="editEmail">Endereço de E-mail</Label>
                <Input
                  id="editEmail"
                  type="email"
                  value={editEmail}
                  onChange={(e) => setEditEmail(e.target.value)}
                  required
                />
              </div>
              <div className="grid gap-2">
                <Label htmlFor="editPassword">Nova Palavra-passe (opcional)</Label>
                <Input
                  id="editPassword"
                  type="password"
                  placeholder="Deixar em branco para não alterar"
                  value={editPassword}
                  onChange={(e) => setEditPassword(e.target.value)}
                />
              </div>
              <div className="grid gap-2">
                <Label htmlFor="editRole">Cargo / Role</Label>
                <select
                  id="editRole"
                  value={editRole}
                  onChange={(e) => setEditRole(e.target.value)}
                  className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
                >
                  <option value="user">Utilizador Normal (user)</option>
                  <option value="admin">Administrador (admin)</option>
                </select>
              </div>
            </div>
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setUserToEdit(null)}>
                Cancelar
              </Button>
              <Button type="submit" disabled={isPending}>
                {isPending ? "A guardar..." : "Guardar Alterações"}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* Dialog de Confirmação de Eliminação */}
      <AlertDialog open={userToDelete !== null} onOpenChange={(open) => !open && setUserToDelete(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Tem a certeza?</AlertDialogTitle>
            <AlertDialogDescription>
              Esta ação é permanente e não poderá ser anulada. O utilizador será totalmente eliminado do sistema.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction 
              variant="destructive"
              onClick={() => {
                if (userToDelete !== null) {
                  handleDelete(userToDelete);
                  setUserToDelete(null);
                }
              }}
            >
              Confirmar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
```

---

## `frontend/src/features/users/types/user.types.ts`

```typescript
export interface User {
  id: number;
  name: string;
  email: string;
  role: string;
  created_at: string;
  updated_at: string;
}

export interface Pagination {
  total_items: number;
  total_pages: number;
  current_page: number;
  limit: number;
}

export interface UserListResponse {
  users: User[];
  page?: number;
  limit?: number;
  total?: number;
  totalPages?: number;
  pagination?: Pagination;
}
```

---

## `frontend/src/features/users/views/users-view.tsx`

```tsx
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
```

---

## `frontend/src/features/workflows/actions/webhook.actions.ts`

```typescript
import { fetchApi } from "@/lib/api";

/**
 * Regenerates the webhook secret for a given workflow.
 */
export async function regenerateWebhookSecretAction(workflowId: string) {
  try {
    const data = await fetchApi(`/workflows/${workflowId}/webhook-secret`, {
      method: "PUT",
    });

    return { success: true, secret: data.webhook_secret };
  } catch (error: unknown) {
    console.error("Error regenerating webhook secret:", error);
    const message = error instanceof Error ? error.message : "Erro desconhecido";
    return { success: false, error: message };
  }
}
```

---

## `frontend/src/features/workflows/actions/workflow.actions.ts`

```typescript
import { fetchApi } from "@/lib/api";
import { CreateWorkflowInput, UpdateWorkflowInput } from "../types/workflow.types";

export async function createWorkflowAction(data: CreateWorkflowInput) {
  try {
    const res = await fetchApi("/workflows", {
      method: "POST",
      body: JSON.stringify(data),
    });

    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function updateWorkflowAction(id: string, data: Record<string, any>) {
  try {
    const res = await fetchApi(`/workflows/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    });

    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function deleteWorkflowAction(id: string) {
  try {
    await fetchApi(`/workflows/${id}`, {
      method: "DELETE",
    });

    return { success: true };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export interface ExecuteWorkflowOptions {
  test?: boolean;
  mode?: "single" | "upto";
  nodeId?: string;
  pinnedData?: Record<string, any>;
}

export async function executeWorkflowAction(id: string, options?: ExecuteWorkflowOptions) {
  try {
    let url = `/workflows/${id}/execute`;
    const params = new URLSearchParams();
    
    if (options?.test) params.append("test", "true");
    if (options?.mode) params.append("mode", options.mode);
    if (options?.nodeId) params.append("nodeId", options.nodeId);
    // Sempre envia editor=true quando executado a partir do editor.
    // Isto activa eventos WebSocket em tempo real no canvas do editor.
    params.append("editor", "true");
    
    const queryString = params.toString();
    if (queryString) {
      url += `?${queryString}`;
    }

    const res = await fetchApi(url, {
      method: "POST",
      body: options?.pinnedData ? JSON.stringify({ pinnedData: options.pinnedData }) : undefined,
    });

    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function testWebhookAction(id: string, payload?: any) {
  try {
    const res = await fetchApi(`/webhooks/${id}/test`, {
      method: "POST",
      body: JSON.stringify(payload || { test: true, timestamp: new Date().toISOString() }),
    });

    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function getWorkflowVersionsAction(id: string) {
  try {
    const res = await fetchApi(`/workflows/${id}/versions`, {
      method: "GET",
    });
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function restoreWorkflowVersionAction(id: string, versionId: string) {
  try {
    const res = await fetchApi(`/workflows/${id}/versions/${versionId}/restore`, {
      method: "POST",
    });
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function getWorkflowAction(id: string) {
  return await fetchApi(`/workflows/${id}`);
}

export async function publishWorkflowAction(id: string, version?: number) {
  try {
    const res = await fetchApi(`/workflows/${id}/publish`, {
      method: "POST",
      body: version ? JSON.stringify({ version }) : undefined,
    });

    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}
```

---

## `frontend/src/features/workflows/components/workflow-dialog.tsx`

```tsx
import { useState, useTransition, useEffect } from "react";
import { toast } from "sonner";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Workflow } from "../types/workflow.types";
import { createWorkflowAction, updateWorkflowAction } from "../actions/workflow.actions";
import { useQueryClient } from "@tanstack/react-query";

interface WorkflowDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  workflowToEdit?: Workflow | null;
  currentFolderId?: string | null;
}

export function WorkflowDialog({
  open,
  onOpenChange,
  workflowToEdit,
  currentFolderId,
}: WorkflowDialogProps) {
  const [name, setName] = useState("");
  const [isPending, startTransition] = useTransition();
  const queryClient = useQueryClient();

  useEffect(() => {
    if (workflowToEdit) {
      setName(workflowToEdit.name);
    } else {
      setName("");
    }
  }, [workflowToEdit, open]);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!name.trim()) {
      toast.error("O nome do workflow é obrigatório.");
      return;
    }

    startTransition(async () => {
      if (workflowToEdit) {
        const res = await updateWorkflowAction(workflowToEdit.id, { name });
        if (res.success) {
          toast.success("Workflow atualizado com sucesso");
          queryClient.invalidateQueries({ queryKey: ["workflows"] });
          queryClient.invalidateQueries({ queryKey: ["metrics"] });
          onOpenChange(false);
        } else {
          toast.error(res.error || "Erro ao atualizar workflow");
        }
      } else {
        const res = await createWorkflowAction({ name, folder_id: currentFolderId });
        if (res.success) {
          toast.success("Workflow criado com sucesso");
          queryClient.invalidateQueries({ queryKey: ["workflows"] });
          queryClient.invalidateQueries({ queryKey: ["metrics"] });
          onOpenChange(false);
        } else {
          toast.error(res.error || "Erro ao criar workflow");
        }
      }
    });
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <form onSubmit={handleSubmit}>
          <DialogHeader>
            <DialogTitle>
              {workflowToEdit ? "Editar Workflow" : "Novo Workflow"}
            </DialogTitle>
          </DialogHeader>

          <div className="py-4 space-y-2">
            <label className="text-sm font-medium leading-none">
              Nome do Workflow
            </label>
            <Input
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Ex: Automatização de Email"
              disabled={isPending}
              autoFocus
            />
          </div>

          <DialogFooter className="gap-2 sm:gap-0">
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
              disabled={isPending}
            >
              Cancelar
            </Button>
            <Button type="submit" disabled={isPending}>
              {isPending
                ? "A guardar..."
                : workflowToEdit
                ? "Guardar Alterações"
                : "Criar Workflow"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
```

---

## `frontend/src/features/workflows/components/workflows-skeleton.tsx`

```tsx
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";

export function WorkflowsSkeleton() {
  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row justify-between items-stretch sm:items-center gap-4">
        <Skeleton className="h-10 w-full max-w-sm" />
        <Skeleton className="h-10 w-36" />
      </div>
      <div className="border rounded-xl bg-card shadow-xs overflow-hidden">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="py-4 px-6">ID</TableHead>
              <TableHead className="py-4 px-6">Nome</TableHead>
              <TableHead className="py-4 px-6">Data de Criação</TableHead>
              <TableHead className="text-right py-4 px-6">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {Array.from({ length: 5 }).map((_, i) => (
              <TableRow key={i}>
                <TableCell className="py-4 px-6"><Skeleton className="h-4 w-28" /></TableCell>
                <TableCell className="py-4 px-6"><Skeleton className="h-4 w-40" /></TableCell>
                <TableCell className="py-4 px-6"><Skeleton className="h-4 w-32" /></TableCell>
                <TableCell className="text-right py-4 px-6"><Skeleton className="h-8 w-16 ml-auto" /></TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </div>
    </div>
  );
}
```

---

## `frontend/src/features/workflows/components/workflows-table.tsx`

```tsx
"use client";

import { useTransition, useState } from "react";
import { toast } from "sonner";
import { Trash2, Pencil, Plus, Workflow as WorkflowIcon, CheckCircle2, FileEdit } from "lucide-react";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Button } from "@/components/ui/button";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { deleteWorkflowAction } from "../actions/workflow.actions";
import { Workflow, WorkflowListResponse } from "../types/workflow.types";
import { PaginationControls } from "@/features/users/components/pagination-controls";
import { SearchInput } from "@/features/users/components/search-input";
import { useRouter } from "next/navigation";
import { WorkflowDialog } from "./workflow-dialog";

interface WorkflowsTableProps {
  data: WorkflowListResponse | null;
}

export function WorkflowsTable({ data }: WorkflowsTableProps) {
  const router = useRouter();
  const [isPending, startTransition] = useTransition();
  const [workflowToDelete, setWorkflowToDelete] = useState<string | null>(null);
  const [isDialogOpen, setIsDialogOpen] = useState(false);
  const [workflowToEdit, setWorkflowToEdit] = useState<Workflow | null>(null);

  const handleDelete = (id: string) => {
    startTransition(async () => {
      const res = await deleteWorkflowAction(id);
      if (res.success) {
        toast.success("Workflow eliminado com sucesso");
      } else {
        toast.error(res.error || "Erro ao eliminar workflow");
      }
    });
  };

  const handleOpenCreate = () => {
    setWorkflowToEdit(null);
    setIsDialogOpen(true);
  };

  const handleOpenEdit = (workflow: Workflow) => {
    setWorkflowToEdit(workflow);
    setIsDialogOpen(true);
  };

  const formatDate = (dateString: string) => {
    try {
      return new Date(dateString).toLocaleDateString("pt-PT", {
        day: "2-digit",
        month: "2-digit",
        year: "numeric",
        hour: "2-digit",
        minute: "2-digit",
      });
    } catch {
      return dateString;
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row justify-between items-stretch sm:items-center gap-4">
        <SearchInput placeholder="Pesquisar workflows por nome..." />
        <Button onClick={handleOpenCreate} className="gap-2 shrink-0">
          <Plus className="w-4 h-4" />
          Novo Workflow
        </Button>
      </div>

      <div className="border rounded-xl bg-card shadow-xs overflow-hidden">
        <Table>
          <TableHeader>
            <TableRow className="hover:bg-transparent">
              <TableHead className="py-4 px-6">Nome</TableHead>
              <TableHead className="py-4 px-6">Estado</TableHead>
              <TableHead className="py-4 px-6">Data de Criação</TableHead>
              <TableHead className="text-right py-4 px-6">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {!data || !data.workflows || data.workflows.length === 0 ? (
              <TableRow>
                <TableCell
                  colSpan={4}
                  className="text-center h-36 text-muted-foreground"
                >
                  <div className="flex flex-col items-center justify-center gap-2">
                    <WorkflowIcon className="w-8 h-8 text-muted-foreground/50" />
                    <p>Nenhum workflow encontrado.</p>
                  </div>
                </TableCell>
              </TableRow>
            ) : (
              data.workflows.map((wf) => (
                <TableRow
                  key={wf.id}
                  onClick={() => router.push(`/workflows/${wf.id}`)}
                  className={`${
                    isPending ? "opacity-50 pointer-events-none" : ""
                  } hover:bg-muted/50 transition-colors cursor-pointer`}
                >
                  <TableCell className="font-medium py-4 px-6">
                    <div>
                      <span>{wf.name}</span>
                      <span className="block text-xs font-mono text-muted-foreground mt-0.5">{wf.id.substring(0, 8)}...</span>
                    </div>
                  </TableCell>
                  <TableCell className="py-4 px-6">
                    {wf.active_version > 0 ? (
                      <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-semibold bg-emerald-500/10 text-emerald-600 border border-emerald-500/20">
                        <CheckCircle2 className="w-3 h-3" />
                        Publicado v{wf.active_version}
                      </span>
                    ) : (
                      <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-semibold bg-amber-500/10 text-amber-600 border border-amber-500/20">
                        <FileEdit className="w-3 h-3" />
                        Rascunho v{wf.draft_version}
                      </span>
                    )}
                  </TableCell>
                  <TableCell className="py-4 px-6 text-muted-foreground text-sm">
                    {formatDate(wf.created_at)}
                  </TableCell>
                  <TableCell className="text-right py-4 px-6" onClick={(e) => e.stopPropagation()}>
                    <div className="flex items-center justify-end gap-1">
                      <Button
                        variant="ghost"
                        size="icon"
                        onClick={(e) => {
                          e.stopPropagation();
                          handleOpenEdit(wf);
                        }}
                        disabled={isPending}
                        className="h-9 w-9 rounded-lg hover:bg-accent hover:text-accent-foreground"
                      >
                        <Pencil className="w-4 h-4" />
                        <span className="sr-only">Editar</span>
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon"
                        onClick={(e) => {
                          e.stopPropagation();
                          setWorkflowToDelete(wf.id);
                        }}
                        disabled={isPending}
                        className="h-9 w-9 rounded-lg hover:bg-destructive/10 hover:text-destructive"
                      >
                        <Trash2 className="w-4 h-4" />
                        <span className="sr-only">Eliminar</span>
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>

      {data && data.totalPages > 1 && (
        <div className="pt-2 border-t border-border/40 mt-4">
          <PaginationControls page={data.page} totalPages={data.totalPages} total={data.total} entityName="workflows" />
        </div>
      )}

      <WorkflowDialog
        open={isDialogOpen}
        onOpenChange={setIsDialogOpen}
        workflowToEdit={workflowToEdit}
      />

      <AlertDialog
        open={workflowToDelete !== null}
        onOpenChange={(open) => !open && setWorkflowToDelete(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Tem a certeza?</AlertDialogTitle>
            <AlertDialogDescription>
              Esta ação é permanente. O workflow será totalmente eliminado.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              onClick={() => {
                if (workflowToDelete !== null) {
                  handleDelete(workflowToDelete);
                  setWorkflowToDelete(null);
                }
              }}
            >
              Confirmar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
```

---

## `frontend/src/features/workflows/hooks/use-workflows.ts`

```typescript
"use client";

import { useSuspenseQuery, useMutation, useQueryClient, useQuery } from "@tanstack/react-query";
import { clientFetchApi } from "@/lib/client-api";
import { Workflow } from "../types/workflow.types";
import { Node, Edge } from "@xyflow/react";
import {
  mapReactFlowNodesToDBNodes,
  mapReactFlowEdgesToDBConnections,
} from "@/features/editor/config/node-types";
import { executeWorkflowAction, updateWorkflowAction, publishWorkflowAction, testWebhookAction } from "../actions/workflow.actions";
import { toast } from "sonner";

export function useSuspenseWorkflow(workflowId: string, initialData?: Workflow) {
  return useSuspenseQuery<Workflow>({
    queryKey: ["workflow", workflowId],
    queryFn: async () => {
      const res = await clientFetchApi(`/workflows/${workflowId}`);
      if (!res) {
        throw new Error("Workflow não encontrado");
      }
      return res as Workflow;
    },
    initialData,
  });
}

export function useUpdateWorkflowName() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ id, name }: { id: string; name: string }) => {
      const res = await updateWorkflowAction(id, { name });
      if (!res.success) {
        throw new Error(res.error || "Erro ao atualizar nome do workflow");
      }
      return res.data as Workflow;
    },
    onSuccess: (data, variables) => {
      toast.success("Nome do workflow atualizado!");
      queryClient.setQueryData(["workflow", variables.id], data);
      queryClient.invalidateQueries({ queryKey: ["workflow", variables.id] });
    },
    onError: (err: any) => {
      toast.error(err?.message || "Erro ao atualizar o nome do workflow");
    },
  });
}

export function useUpdateWorkflow() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({
      id,
      name,
      nodes,
      edges,
    }: {
      id: string;
      name?: string;
      nodes?: Node[];
      edges?: Edge[];
    }) => {
      const dbNodes = nodes ? mapReactFlowNodesToDBNodes(nodes, id) : undefined;
      const dbConnections = edges ? mapReactFlowEdgesToDBConnections(edges, id) : undefined;

      const payload: Record<string, any> = {};
      if (name !== undefined) payload.name = name;
      if (dbNodes !== undefined) payload.nodes = dbNodes;
      if (dbConnections !== undefined) payload.connections = dbConnections;

      const res = await updateWorkflowAction(id, payload);
      if (!res.success) {
        throw new Error(res.error || "Erro ao salvar o workflow");
      }
      return res.data;
    },
    onSuccess: (data: any, variables) => {
      toast.success("Workflow salvo com sucesso!");
      
      if (data.warnings && data.warnings.length > 0) {
        data.warnings.forEach((warning: string) => {
           toast.warning(warning, { duration: 8000 });
        });
      }

      const updatedWorkflow = data.workflow || data;

      queryClient.setQueryData(["workflow", variables.id], updatedWorkflow);
      queryClient.invalidateQueries({ queryKey: ["workflow", variables.id] });
    },
    onError: (err: any) => {
      toast.error(err?.message || "Erro ao salvar o workflow");
    },
  });
}

export function useExecuteWorkflow() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ id, options }: { id: string; options?: any }) => {
      const res = await executeWorkflowAction(id, options);
      if (!res.success) {
        throw new Error(res.error || "Erro ao executar workflow");
      }
      return res.data;
    },
    onSuccess: () => {
      toast.success("Execução iniciada em segundo plano!");
      queryClient.invalidateQueries({ queryKey: ["executions"] });
    },
    onError: (err: any) => {
      toast.error(err?.message || "Erro ao executar workflow");
    },
  });
}

export function useTestWebhook() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ id, payload }: { id: string; payload?: any }) => {
      const res = await testWebhookAction(id, payload);
      if (!res.success) {
        throw new Error(res.error || "Erro ao disparar webhook de teste");
      }
      return res.data;
    },
    onSuccess: () => {
      toast.success("Webhook de teste disparado com sucesso!");
      queryClient.invalidateQueries({ queryKey: ["executions"] });
    },
    onError: (err: any) => {
      toast.error(err?.message || "Erro ao disparar webhook de teste");
    },
  });
}

export function usePublishWorkflow() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ id, version }: { id: string; version?: number }) => {
      const res = await publishWorkflowAction(id, version);
      if (!res.success) {
        throw new Error(res.error || "Erro ao publicar workflow");
      }
      return res.data;
    },
    onSuccess: (_, variables) => {
      toast.success("Workflow publicado com sucesso!");
      queryClient.invalidateQueries({ queryKey: ["workflow", variables.id] });
      queryClient.invalidateQueries({ queryKey: ["workflows"] });
    },
    onError: (err: any) => {
      toast.error(err?.message || "Erro ao publicar workflow");
    },
  });
}

export function useWorkflows({
  page = 1,
  limit = 10,
  all = false,
  folderId = "",
}: {
  page?: number;
  limit?: number;
  all?: boolean;
  folderId?: string;
} = {}) {
  return useQuery({
    queryKey: ["workflows", page, limit, all, folderId],
    queryFn: async () => {
      const query = new URLSearchParams({
        page: page.toString(),
        limit: limit.toString(),
      });
      if (all) query.append("all", "true");
      if (folderId) query.append("folder_id", folderId);

      const res = await clientFetchApi(`/workflows?${query.toString()}`);
      if (!res) {
        throw new Error("Falha ao buscar workflows");
      }
      return res;
    },
  });
}

export function useWorkflowVersions(workflowId: string) {
  return useQuery({
    queryKey: ["workflow", workflowId, "versions"],
    queryFn: async () => {
      const res = await clientFetchApi(`/workflows/${workflowId}/versions`);
      if (!res) {
        throw new Error("Falha ao buscar versões do workflow");
      }
      return res as { versions: import("../types/workflow.types").WorkflowVersion[] };
    },
  });
}

export function useRestoreWorkflowVersion() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ id, versionId }: { id: string; versionId: string }) => {
      const { restoreWorkflowVersionAction } = await import("../actions/workflow.actions");
      const res = await restoreWorkflowVersionAction(id, versionId);
      if (!res.success) {
        throw new Error(res.error || "Erro ao restaurar versão");
      }
      return res.data;
    },
    onSuccess: (_, variables) => {
      toast.success("Versão restaurada com sucesso!");
      queryClient.invalidateQueries({ queryKey: ["workflow", variables.id] });
      queryClient.invalidateQueries({ queryKey: ["workflow", variables.id, "versions"] });
    },
    onError: (err: any) => {
      toast.error(err?.message || "Erro ao restaurar versão");
    },
  });
}
```

---

## `frontend/src/features/workflows/types/workflow.types.ts`

```typescript
// NodeType is now a plain string — types are dynamic, loaded from the backend registry.
// Constants are kept for backward compatibility in code that references specific node types.
export type NodeType = string;

export const BUILTIN_NODE_TYPES = {
  INITIAL: "INITIAL",
  MANUAL_TRIGGER: "MANUAL_TRIGGER",
  WEBHOOK_TRIGGER: "WEBHOOK_TRIGGER",
  POLLING_TRIGGER: "POLLING_TRIGGER",
  CRON_TRIGGER: "CRON_TRIGGER",
  HTTP_REQUEST: "HTTP_REQUEST",
  GOOGLE_FORM_TRIGGER: "GOOGLE_FORM_TRIGGER",
  GEMINI: "GEMINI",
  DISCORD: "DISCORD",
  SLACK: "SLACK",
  CALL_WORKFLOW: "CALL_WORKFLOW",
  WAIT_APPROVAL: "WAIT_APPROVAL",
  WAIT: "WAIT",
  EDIT_FIELDS: "EDIT_FIELDS",
  FILTER: "FILTER",
  AGGREGATE: "AGGREGATE",
  SORT: "SORT",
  LIMIT: "LIMIT",
  REMOVE_DUPLICATES: "REMOVE_DUPLICATES",
  DATE_TIME: "DATE_TIME",
} as const;

// Re-export as "NodeType" object for backward compat with code using NodeType.MANUAL_TRIGGER etc.
// eslint-disable-next-line @typescript-eslint/no-redeclare
export const NodeType = BUILTIN_NODE_TYPES;

export interface Position {
  x: number;
  y: number;
}

export interface WorkflowConnection {
  id: string;
  workflow_id: string;
  from_node_id: string;
  from_node?: WorkflowNode;
  to_node_id: string;
  to_node?: WorkflowNode;
  from_output: string;
  to_input: string;
  version?: number;
  created_at: string;
  updated_at: string;
}

export interface WorkflowNode {
  id: string;
  workflow_id: string;
  name: string;
  type: NodeType;
  position?: Position;
  position_x?: number;
  position_y?: number;
  data: Record<string, any>;
  credential_id?: string | null;
  version?: number;
  output_connections?: WorkflowConnection[];
  input_connections?: WorkflowConnection[];
  created_at: string;
  updated_at: string;
}

export interface Workflow {
  id: string;
  name: string;
  user_id: number;
  workspace_id?: string;
  folder_id?: string | null;
  nodes?: WorkflowNode[];
  connections?: WorkflowConnection[];
  webhook_secret?: string;
  active_version: number;
  draft_version: number;
  created_at: string;
  updated_at: string;
}

export interface WorkflowListResponse {
  workflows: Workflow[];
  page: number;
  limit: number;
  total: number;
  totalPages: number;
  folder_paths?: Record<string, string>;
}

export interface CreateWorkflowInput {
  name: string;
  folder_id?: string | null;
}

export interface UpdateWorkflowInput {
  name?: string;
  folder_id?: string | null;
  nodes?: WorkflowNode[];
  connections?: WorkflowConnection[];
}

export interface WorkflowVersion {
  id: string;
  workflow_id: string;
  version: number;
  author_id: number;
  message: string;
  snapshot: WorkflowSnapshot;
  created_at: string;
}

export interface WorkflowSnapshot {
  nodes: WorkflowNode[];
  connections: WorkflowConnection[];
}
```

---

## `frontend/src/features/workflows/views/workflow-detail-view.tsx`

```tsx
import {
  Editor,
  EditorError,
  EditorLoading
} from "@/features/editor/components/editor";
import { EditorHeader } from "@/features/editor/components/editor-header";
import { EditorProvider } from "@/features/editor/components/editor-provider";
import { fetchApi } from "@/lib/api";
import { ErrorBoundary } from "react-error-boundary";
import { NotFound } from "@/components/not-found";
import { useQuery } from "@tanstack/react-query";
import { useDocumentTitle } from "@/hooks/use-document-title";

const UUID_REGEX = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export function WorkflowDetailView({ workflowId }: { workflowId: string }) {
  const isValidUuid = UUID_REGEX.test(workflowId);

  const { data: initialWorkflow, isLoading } = useQuery({
    queryKey: ["workflow", workflowId],
    queryFn: () => fetchApi(`/workflows/${workflowId}`),
    enabled: isValidUuid,
  });

  useDocumentTitle(initialWorkflow?.name ? `Editor - ${initialWorkflow.name}` : "Workflow");

  if (!isValidUuid) {
    return (
      <div className="flex flex-col h-full w-full flex-1 min-h-0 overflow-hidden p-4">
        <NotFound
          title="ID inválido"
          description="O identificador do workflow não é válido."
          backHref="/workflows"
          backLabel="Voltar aos Workflows"
        />
      </div>
    );
  }

  if (isLoading) {
    return <EditorLoading />;
  }

  if (!initialWorkflow) {
    return (
      <div className="flex flex-col h-full w-full flex-1 min-h-0 overflow-hidden p-4">
        <NotFound
          title="Workflow não encontrado"
          description="O workflow que procura não existe ou foi removido."
          backHref="/workflows"
          backLabel="Voltar aos Workflows"
        />
      </div>
    );
  }

  return (
    <div className="flex flex-col h-full w-full flex-1 min-h-0 overflow-hidden">
      <EditorProvider>
        <ErrorBoundary fallback={<EditorError />}>
          <EditorHeader workflowId={workflowId} initialData={initialWorkflow} />
          <main className="flex-1 w-full h-full relative overflow-hidden flex flex-col">
            <Editor workflowId={workflowId} />
          </main>
        </ErrorBoundary>
      </EditorProvider>
    </div>
  );
}
```

---

## `frontend/src/features/workflows/views/workflows-view.tsx`

```tsx
import { fetchApi } from "@/lib/api";
import { WorkflowListResponse } from "@/features/workflows/types/workflow.types";
import { FolderListResponse, Folder } from "@/features/folders/types";
import { Fragment } from "react";
import { WorkflowsSkeleton } from "@/features/workflows/components/workflows-skeleton";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
  BreadcrumbEllipsis,
} from "@/components/ui/breadcrumb";
import { Link, useSearch } from "@tanstack/react-router";
import { FileExplorer } from "@/features/explorer/components/file-explorer";
import { ChevronRight } from "lucide-react";
import { useQuery } from "@tanstack/react-query";
import { useDocumentTitle } from "@/hooks/use-document-title";

export function WorkflowsView() {
  useDocumentTitle("Workflows");
  const searchParams = (useSearch({ strict: false }) as Record<string, any>) || {};
  const page = searchParams.page || "1";
  const limit = searchParams.limit || "10";
  const search = searchParams.search || "";
  const folderId = searchParams.folderId || null;

  const { data: breadcrumbsData } = useQuery<Folder[]>({
    queryKey: ["folders-breadcrumbs", folderId],
    queryFn: async () => {
      if (!folderId) return [];
      try {
        const res: FolderListResponse = await fetchApi(`/folders?parent_id=${folderId}`);
        return res?.ancestors || [];
      } catch (e) {
        return [];
      }
    },
    enabled: !!folderId,
  });

  const { data: workflowsData, isLoading: isLoadingWorkflows } = useQuery<WorkflowListResponse | null>({
    queryKey: ["workflows", page, limit, search, folderId],
    queryFn: () =>
      fetchApi(
        `/workflows?page=${page}&limit=${limit}&search=${encodeURIComponent(search)}${folderId ? `&folder_id=${folderId}` : ""}`
      ),
  });

  const { data: foldersData, isLoading: isLoadingFolders } = useQuery<FolderListResponse | null>({
    queryKey: ["folders", folderId],
    queryFn: () => fetchApi(folderId ? `/folders?parent_id=${folderId}` : `/folders`),
  });

  const ancestors = breadcrumbsData || [];
  let folders = foldersData?.folders || [];
  if (search) {
    const s = search.toLowerCase();
    folders = folders.filter((f) => f.name.toLowerCase().includes(s));
  }

  const isLoading = isLoadingWorkflows || isLoadingFolders;

  return (
    <div className="p-4 md:p-8 max-w-6xl mx-auto w-full flex flex-col flex-1 h-full min-h-0 space-y-6">
      <Breadcrumb className="mb-2">
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink render={<Link to="/dashboard" />}>Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />

          {ancestors.length === 0 && !folderId ? (
            <BreadcrumbItem>
              <BreadcrumbPage>Workflows</BreadcrumbPage>
            </BreadcrumbItem>
          ) : (
            <BreadcrumbItem>
              <BreadcrumbLink render={<Link to="/workflows" />}>Workflows</BreadcrumbLink>
            </BreadcrumbItem>
          )}

          {ancestors.map((ancestor, index) => {
            const isLast = index === ancestors.length - 1;

            if (ancestors.length > 3 && index > 0 && index < ancestors.length - 2) {
              if (index === 1) {
                return (
                  <Fragment key="ellipsis">
                    <BreadcrumbSeparator>
                      <ChevronRight className="w-3.5 h-3.5" />
                    </BreadcrumbSeparator>
                    <BreadcrumbItem>
                      <BreadcrumbEllipsis />
                    </BreadcrumbItem>
                  </Fragment>
                );
              }
              return null;
            }

            return (
              <Fragment key={ancestor.id}>
                <BreadcrumbSeparator>
                  <ChevronRight className="w-3.5 h-3.5" />
                </BreadcrumbSeparator>
                <BreadcrumbItem>
                  {isLast ? (
                    <BreadcrumbPage>{ancestor.name}</BreadcrumbPage>
                  ) : (
                    <BreadcrumbLink render={<Link to="/workflows" search={{ folderId: ancestor.id }} />}>
                      {ancestor.name}
                    </BreadcrumbLink>
                  )}
                </BreadcrumbItem>
              </Fragment>
            );
          })}
        </BreadcrumbList>
      </Breadcrumb>

      {isLoading ? (
        <WorkflowsSkeleton />
      ) : (
        <FileExplorer
          folders={folders}
          workflows={workflowsData?.workflows || []}
          currentFolderId={folderId}
          page={workflowsData?.page}
          totalPages={workflowsData?.totalPages}
          total={workflowsData?.total}
          folderPaths={workflowsData?.folder_paths}
        />
      )}
    </div>
  );
}
```

---

## `frontend/src/features/workspaces/actions/workspace.actions.ts`

```typescript
import { fetchApi } from "@/lib/api";
import Cookies from "js-cookie";
import { Workspace, WorkspaceMember } from "../types";

export async function getWorkspaces(): Promise<Workspace[]> {
  try {
    const res = await fetchApi("/workspaces");
    return Array.isArray(res) ? res : res?.workspaces || [];
  } catch (error) {
    console.error("Error fetching workspaces:", error);
    return [];
  }
}

export async function setActiveWorkspace(id: string) {
  Cookies.set("x-workspace-id", id, {
    path: "/",
    expires: 30, // 30 days
  });
}

export async function getWorkspaceMembers(id: string): Promise<WorkspaceMember[]> {
  try {
    const res = await fetchApi(`/workspaces/${id}/members`);
    return Array.isArray(res) ? res : res?.members || [];
  } catch (error) {
    console.error("Error fetching workspace members:", error);
    return [];
  }
}

export async function inviteToWorkspace(id: string, email: string, role: string = "member") {
  try {
    const res = await fetchApi(`/workspaces/${id}/invite`, {
      method: "POST",
      body: JSON.stringify({ email, role }),
    });
    return { success: true, data: res };
  } catch (error: any) {
    console.error("Error inviting to workspace:", error);
    return { success: false, error: error.message || "Failed to invite member" };
  }
}

export async function updateWorkspaceMemberRole(workspaceId: string, userId: string, role: string) {
  try {
    const res = await fetchApi(`/workspaces/${workspaceId}/members/${userId}`, {
      method: "PUT",
      body: JSON.stringify({ role }),
    });
    return { success: true, data: res };
  } catch (error: any) {
    console.error("Error updating member role:", error);
    return { success: false, error: error.message || "Failed to update role" };
  }
}

export async function createWorkspace(name: string) {
  try {
    const res = await fetchApi("/workspaces", {
      method: "POST",
      body: JSON.stringify({ name }),
    });
    return { success: true, data: res };
  } catch (error: any) {
    console.error("Error creating workspace:", error);
    return { success: false, error: error.message || "Failed to create workspace" };
  }
}
```

---

## `frontend/src/features/workspaces/components/workspace-switcher.tsx`

```tsx
"use client";

import * as React from "react";
import { ChevronsUpDown, Plus, Settings } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { toast } from "sonner";

import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuShortcut,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar,
} from "@/components/ui/sidebar";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import { Workspace } from "../types";
import { setActiveWorkspace, createWorkspace } from "../actions/workspace.actions";

export function WorkspaceSwitcher({
  workspaces,
  activeWorkspaceId,
}: {
  workspaces: Workspace[];
  activeWorkspaceId: string;
}) {
  const { isMobile } = useSidebar();
  const router = useRouter();
  
  const [isCreateOpen, setIsCreateOpen] = useState(false);
  const [newWorkspaceName, setNewWorkspaceName] = useState("");
  const [isCreating, setIsCreating] = useState(false);

  const activeWorkspace = workspaces.find((w) => w.id === activeWorkspaceId) || workspaces[0];

  const handleSelectWorkspace = async (id: string) => {
    await setActiveWorkspace(id);
    window.location.href = "/app/dashboard";
  };

  const handleCreateWorkspace = async () => {
    if (!newWorkspaceName.trim()) return;
    setIsCreating(true);
    const res = await createWorkspace(newWorkspaceName);
    setIsCreating(false);
    if (res.success) {
      toast.success("Workspace criado com sucesso!");
      setIsCreateOpen(false);
      setNewWorkspaceName("");
      // Select the new workspace
      if (res.data && res.data.id) {
        await setActiveWorkspace(res.data.id);
        window.location.href = "/app/dashboard";
      }
    } else {
      toast.error(res.error || "Falha ao criar workspace");
    }
  };

  if (!activeWorkspace) return null;

  return (
    <>
    <SidebarMenu>
      <SidebarMenuItem>
        <DropdownMenu>
          <SidebarMenuButton
            size="lg"
            className="data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground"
            render={<DropdownMenuTrigger />}
          >
            <div className="flex aspect-square size-8 items-center justify-center rounded-lg bg-primary text-primary-foreground">
              <span className="font-bold text-lg">{activeWorkspace.name.charAt(0).toUpperCase()}</span>
            </div>
            <div className="grid flex-1 text-left text-sm leading-tight">
              <span className="truncate font-semibold">
                {activeWorkspace.name}
              </span>
              <span className="truncate text-xs capitalize">{activeWorkspace.type}</span>
            </div>
            <ChevronsUpDown className="ml-auto" />
          </SidebarMenuButton>
          <DropdownMenuContent
            className="w-[--radix-dropdown-menu-trigger-width] min-w-56 rounded-lg"
            align="start"
            side={isMobile ? "bottom" : "right"}
            sideOffset={4}
          >
            <DropdownMenuGroup>
              <DropdownMenuLabel className="text-xs text-muted-foreground">
                Workspaces
              </DropdownMenuLabel>
              {workspaces.map((workspace) => (
                <DropdownMenuItem
                  key={workspace.id}
                  onClick={() => handleSelectWorkspace(workspace.id)}
                  className="gap-2 p-2 cursor-pointer"
                >
                  <div className="flex size-6 items-center justify-center rounded-sm border">
                    {workspace.name.charAt(0).toUpperCase()}
                  </div>
                  {workspace.name}
                  {workspace.id === activeWorkspaceId && (
                    <DropdownMenuShortcut>✓</DropdownMenuShortcut>
                  )}
                </DropdownMenuItem>
              ))}
            </DropdownMenuGroup>
            <DropdownMenuSeparator />
            <DropdownMenuItem 
              className="gap-2 p-2 cursor-pointer"
              onClick={() => router.push("/workspaces/settings")}
            >
              <div className="flex size-6 items-center justify-center rounded-md border bg-background">
                <Settings className="size-4" />
              </div>
              <div className="font-medium text-muted-foreground">Gerir Workspace</div>
            </DropdownMenuItem>
            <DropdownMenuItem 
              className="gap-2 p-2 cursor-pointer"
              onClick={() => setIsCreateOpen(true)}
            >
              <div className="flex size-6 items-center justify-center rounded-md border bg-background">
                <Plus className="size-4" />
              </div>
              <div className="font-medium text-muted-foreground">Novo Workspace</div>
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </SidebarMenuItem>
    </SidebarMenu>
    <Dialog open={isCreateOpen} onOpenChange={setIsCreateOpen}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Criar Workspace</DialogTitle>
          <DialogDescription>
            Crie um novo espaço de trabalho para organizar os seus workflows e partilhá-los com a equipa.
          </DialogDescription>
        </DialogHeader>
        <div className="grid gap-4 py-4">
          <Input 
            placeholder="Nome da equipa ou projeto..." 
            value={newWorkspaceName} 
            onChange={(e) => setNewWorkspaceName(e.target.value)}
          />
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => setIsCreateOpen(false)}>Cancelar</Button>
          <Button onClick={handleCreateWorkspace} disabled={isCreating || !newWorkspaceName.trim()}>
            {isCreating ? "A criar..." : "Criar Workspace"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
    </>
  );
}
```

---

## `frontend/src/features/workspaces/types/index.ts`

```typescript
export interface Workspace {
  id: string;
  name: string;
  type: string;
  owner_id: number;
  owner?: any; // Podes tipar como User se o tipo User estiver disponível globalmente
  members?: WorkspaceMember[];
  created_at: string;
  updated_at: string;
}

export interface WorkspaceMember {
  id: string;
  workspace_id: string;
  user_id: number;
  user?: {
    id: number;
    name: string;
    email: string;
  };
  role: string;
  joined_at: string;
}
```

---

## `frontend/src/features/workspaces/views/workspace-settings-view.tsx`

```tsx
import { useEffect, useState } from "react";
import { getWorkspaces, getWorkspaceMembers, inviteToWorkspace, updateWorkspaceMemberRole } from "@/features/workspaces/actions/workspace.actions";
import { Workspace, WorkspaceMember } from "@/features/workspaces/types";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { toast } from "sonner";
import Cookies from "js-cookie";
import { useDocumentTitle } from "@/hooks/use-document-title";

export function WorkspaceSettingsView() {
  useDocumentTitle("Configurações do Workspace");
  const [activeWorkspace, setActiveWorkspace] = useState<Workspace | null>(null);
  const [members, setMembers] = useState<WorkspaceMember[]>([]);
  const [loading, setLoading] = useState(true);
  const [inviteEmail, setInviteEmail] = useState("");
  const [inviteRole, setInviteRole] = useState("member");
  const [inviting, setInviting] = useState(false);

  useEffect(() => {
    async function loadData() {
      setLoading(true);
      try {
        const workspaces = await getWorkspaces();
        const idFromCookie = Cookies.get("x-workspace-id");
        
        const active = workspaces.find(w => w.id === idFromCookie) || workspaces[0];
        
        if (active) {
          setActiveWorkspace(active);
          const mems = await getWorkspaceMembers(active.id);
          setMembers(mems);
        }
      } catch (error) {
        console.error("Erro ao carregar dados do workspace", error);
      } finally {
        setLoading(false);
      }
    }
    loadData();
  }, []);

  const handleInvite = async () => {
    if (!inviteEmail || !activeWorkspace) return;
    setInviting(true);
    const res = await inviteToWorkspace(activeWorkspace.id, inviteEmail, inviteRole);
    if (res.success) {
      toast.success("Convite enviado com sucesso!");
      setInviteEmail("");
      const mems = await getWorkspaceMembers(activeWorkspace.id);
      setMembers(mems);
    } else {
      toast.error(res.error || "Falha ao enviar convite.");
    }
    setInviting(false);
  };

  const handleRoleChange = async (userId: string, newRole: string) => {
    if (!activeWorkspace) return;
    const res = await updateWorkspaceMemberRole(activeWorkspace.id, userId, newRole);
    if (res.success) {
      toast.success("Permissão atualizada!");
      const mems = await getWorkspaceMembers(activeWorkspace.id);
      setMembers(mems);
    } else {
      toast.error(res.error || "Falha ao atualizar permissão.");
    }
  };

  if (loading) {
    return <div className="p-8">A carregar configurações...</div>;
  }

  if (!activeWorkspace) {
    return <div className="p-8">Workspace não encontrado.</div>;
  }

  return (
    <div className="flex-1 space-y-4 p-8 pt-6">
      <div className="flex items-center justify-between space-y-2">
        <h2 className="text-3xl font-bold tracking-tight">Configurações do Workspace</h2>
      </div>
      
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-7">
        <Card className="col-span-4">
          <CardHeader>
            <CardTitle>{activeWorkspace.name}</CardTitle>
            <CardDescription>
              Tipo: <span className="capitalize">{activeWorkspace.type}</span>
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-4">
              <h3 className="font-semibold text-lg">Membros</h3>
              <div className="flex flex-col gap-4">
                {members.map((member) => (
                  <div key={member.id} className="flex items-center justify-between p-4 border rounded-lg">
                    <div>
                      <p className="font-medium">{member.user?.name || "Utilizador"}</p>
                      <p className="text-sm text-muted-foreground">{member.user?.email || "Email indisponível"}</p>
                    </div>
                    <div>
                      <Select
                        value={member.role}
                        onValueChange={(val) => {
                          if (val) {
                            const uId = member.user_id != null ? String(member.user_id) : member.id;
                            handleRoleChange(uId, val);
                          }
                        }}
                        disabled={member.role === "owner" || activeWorkspace.type === "personal"}
                      >
                        <SelectTrigger className="w-[120px]">
                          <SelectValue placeholder="Papel" />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectItem value="admin">Admin</SelectItem>
                          <SelectItem value="member">Member</SelectItem>
                          <SelectItem value="viewer">Viewer</SelectItem>
                        </SelectContent>
                      </Select>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </CardContent>
        </Card>

        {activeWorkspace.type !== "personal" && (
          <Card className="col-span-3">
            <CardHeader>
              <CardTitle>Convidar Membro</CardTitle>
              <CardDescription>Adicione novos membros ao workspace</CardDescription>
            </CardHeader>
            <CardContent>
              <div className="space-y-4">
                <div className="space-y-2">
                  <label className="text-sm font-medium">Email</label>
                  <Input 
                    type="email" 
                    placeholder="email@exemplo.com" 
                    value={inviteEmail}
                    onChange={(e) => setInviteEmail(e.target.value)}
                  />
                </div>
                <div className="space-y-2">
                  <label className="text-sm font-medium">Papel</label>
                  <Select value={inviteRole} onValueChange={(val) => val && setInviteRole(val)}>
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="admin">Admin</SelectItem>
                      <SelectItem value="member">Member</SelectItem>
                      <SelectItem value="viewer">Viewer</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
                <Button className="w-full" onClick={handleInvite} disabled={inviting || !inviteEmail}>
                  {inviting ? "A convidar..." : "Enviar Convite"}
                </Button>
              </div>
            </CardContent>
          </Card>
        )}
      </div>
    </div>
  );
}
```

---

## `frontend/src/hooks/use-document-title.ts`

```typescript
import { useEffect } from "react";

export function useDocumentTitle(title: string) {
  useEffect(() => {
    const defaultTitle = "Autoyetu - Automação de Workflows";
    if (title) {
      document.title = `${title} | Autoyetu`;
    } else {
      document.title = defaultTitle;
    }
  }, [title]);
}
```

---

## `frontend/src/hooks/use-mobile.ts`

```typescript
import * as React from "react"

const MOBILE_BREAKPOINT = 768

export function useIsMobile() {
  const [isMobile, setIsMobile] = React.useState<boolean | undefined>(undefined)

  React.useEffect(() => {
    const mql = window.matchMedia(`(max-width: ${MOBILE_BREAKPOINT - 1}px)`)
    const onChange = () => {
      setIsMobile(window.innerWidth < MOBILE_BREAKPOINT)
    }
    mql.addEventListener("change", onChange)
    setIsMobile(window.innerWidth < MOBILE_BREAKPOINT)
    return () => mql.removeEventListener("change", onChange)
  }, [])

  return !!isMobile
}
```

---

## `frontend/src/lib/api.ts`

```typescript
import axios, { AxiosError, AxiosRequestConfig } from "axios";
import Cookies from "js-cookie";

const API_URL = import.meta.env.VITE_API_URL || "http://localhost:8080/api";

export const api = axios.create({
  baseURL: API_URL,
  withCredentials: true,
  headers: {
    "Content-Type": "application/json",
  },
});

api.interceptors.request.use((config) => {
  const workspaceId = Cookies.get("x-workspace-id");

  if (workspaceId && !config.headers["X-Workspace-ID"]) {
    config.headers["X-Workspace-ID"] = workspaceId;
  }

  return config;
});

export async function fetchApi(endpoint: string, options: AxiosRequestConfig & { body?: any; cache?: any } = {}) {
  try {
    const method = (options.method || "GET").toLowerCase();
    const data = options.body ? (typeof options.body === "string" ? JSON.parse(options.body) : options.body) : options.data;

    const response = await api.request({
      url: endpoint,
      method,
      data,
      headers: options.headers,
      params: options.params,
    });

    return response.data;
  } catch (error: any) {
    if (axios.isAxiosError(error)) {
      const serverMessage = error.response?.data?.error || error.response?.data?.message || error.response?.data;
      const errorMessage = typeof serverMessage === "string" ? serverMessage : error.message;
      throw new Error(errorMessage || `Erro na API: ${error.response?.status}`);
    }
    throw error;
  }
}

export function getWsUrl(token: string): string {
  let envApiUrl = "http://localhost:8080/api";
  if (typeof process !== "undefined" && process.env?.NEXT_PUBLIC_API_URL) {
    envApiUrl = process.env.NEXT_PUBLIC_API_URL;
  } else if (typeof import.meta !== "undefined" && (import.meta as any).env?.VITE_API_URL) {
    envApiUrl = (import.meta as any).env.VITE_API_URL;
  }

  let wsUrl = envApiUrl.replace(/^http/, "ws");
  if (!wsUrl.endsWith("/ws")) {
    if (wsUrl.endsWith("/api")) {
      wsUrl = `${wsUrl}/ws`;
    } else {
      wsUrl = `${wsUrl}/api/ws`;
    }
  }

  return `${wsUrl}?token=${encodeURIComponent(token)}`;
}

```

---

## `frontend/src/lib/client-api.ts`

```typescript
import { fetchApi } from "./api";

export async function clientFetchApi(endpoint: string, options: any = {}) {
  return fetchApi(endpoint, options);
}
```

---

## `frontend/src/lib/monaco-theme.ts`

```typescript
import type { Monaco } from "@monaco-editor/react";

export const AUTOYETU_LIGHT_THEME_NAME = "autoyetu-light";
export const AUTOYETU_DARK_THEME_NAME = "autoyetu-dark";

export const DEFAULT_FONT_FAMILY = "'Fira Code', 'JetBrains Mono', 'Geist Mono', 'Source Code Pro', Menlo, Monaco, Consolas, monospace";

export const COMMON_MONACO_OPTIONS = {
  fontFamily: DEFAULT_FONT_FAMILY,
  fontWeight: "400",
  fontLigatures: true,
  fontSize: 12.5,
  lineHeight: 19,
  renderLineHighlight: "line" as const,
  cursorBlinking: "smooth" as const,
  smoothScrolling: true,
};

export function setupAutoyetuMonaco(monaco: Monaco) {
  // 1. Define Night Owl Light theme with light font weights and high-contrast suggest widget
  monaco.editor.defineTheme(AUTOYETU_LIGHT_THEME_NAME, {
    base: "vs",
    inherit: true,
    rules: [
      { token: "", foreground: "403f53", background: "ffffff" },
      { token: "string", foreground: "0c969b" },
      { token: "string.key.json", foreground: "994085" },
      { token: "string.value.json", foreground: "0c969b" },
      { token: "number", foreground: "aa0982" },
      { token: "keyword", foreground: "994085" },
      { token: "identifier", foreground: "403f53" },
      { token: "variable", foreground: "4876bc" },
      { token: "function", foreground: "4876bc" },
      { token: "operator", foreground: "994085" },
      { token: "comment", foreground: "989fb1", fontStyle: "italic" },
    ],
    colors: {
      "editor.background": "#ffffff",
      "editor.foreground": "#403f53",
      "editorLineNumber.foreground": "#90a4ae",
      "editorLineNumber.activeForeground": "#4876bc",
      "editor.lineHighlightBackground": "#f3f4f6",
      "editor.selectionBackground": "#d6deeb",
      "editorCursor.foreground": "#7e57c2",
      "editorWidget.background": "#ffffff",
      "editorWidget.foreground": "#403f53",
      "editorWidget.border": "#cbd5e1",
      "editorSuggestWidget.background": "#ffffff",
      "editorSuggestWidget.foreground": "#403f53",
      "editorSuggestWidget.border": "#cbd5e1",
      "editorSuggestWidget.selectedBackground": "#d6deeb",
      "editorSuggestWidget.selectedForeground": "#1e1b4b",
      "editorSuggestWidget.highlightForeground": "#0284c7",
      "editorSuggestWidget.focusHighlightForeground": "#0369a1",
      "editorHoverWidget.background": "#ffffff",
      "editorHoverWidget.foreground": "#403f53",
      "editorHoverWidget.border": "#cbd5e1",
      "list.hoverBackground": "#f1f5f9",
      "list.hoverForeground": "#403f53",
      "list.activeSelectionBackground": "#d6deeb",
      "list.activeSelectionForeground": "#1e1b4b",
      "list.highlightForeground": "#0284c7",
    },
  });

  // 2. Define Nord Dark theme for Monaco in dark mode
  monaco.editor.defineTheme(AUTOYETU_DARK_THEME_NAME, {
    base: "vs-dark",
    inherit: true,
    rules: [
      { token: "", foreground: "d8dee9", background: "2e3440" },
      { token: "string", foreground: "a3be8c" },
      { token: "string.key.json", foreground: "88c0d0" },
      { token: "string.value.json", foreground: "a3be8c" },
      { token: "number", foreground: "b48ead" },
      { token: "keyword", foreground: "81a1c1" },
      { token: "identifier", foreground: "d8dee9" },
      { token: "variable", foreground: "88c0d0" },
      { token: "function", foreground: "88c0d0" },
      { token: "operator", foreground: "81a1c1" },
      { token: "comment", foreground: "616e88", fontStyle: "italic" },
    ],
    colors: {
      "editor.background": "#2e3440",
      "editor.foreground": "#d8dee9",
      "editorLineNumber.foreground": "#4c566a",
      "editorLineNumber.activeForeground": "#88c0d0",
      "editor.lineHighlightBackground": "#3b4252",
      "editor.selectionBackground": "#434c5e",
      "editorCursor.foreground": "#d8dee9",
      "editorWidget.background": "#2e3440",
      "editorWidget.foreground": "#d8dee9",
      "editorWidget.border": "#4c566a",
      "editorSuggestWidget.background": "#3b4252",
      "editorSuggestWidget.foreground": "#d8dee9",
      "editorSuggestWidget.border": "#4c566a",
      "editorSuggestWidget.selectedBackground": "#434c5e",
      "editorSuggestWidget.selectedForeground": "#eceff4",
      "editorSuggestWidget.highlightForeground": "#88c0d0",
      "editorSuggestWidget.focusHighlightForeground": "#8fbcbb",
      "editorHoverWidget.background": "#3b4252",
      "editorHoverWidget.foreground": "#d8dee9",
      "editorHoverWidget.border": "#4c566a",
      "list.hoverBackground": "#3b4252",
      "list.hoverForeground": "#d8dee9",
      "list.activeSelectionBackground": "#434c5e",
      "list.activeSelectionForeground": "#eceff4",
      "list.highlightForeground": "#88c0d0",
    },
  });

  // 2. Register custom 'expr' language for Go Expr / Autoyetu expressions
  const languages = monaco.languages.getLanguages();
  if (!languages.some((lang: any) => lang.id === "expr")) {
    monaco.languages.register({ id: "expr" });
    monaco.languages.setLanguageConfiguration("expr", {
      brackets: [
        ["{", "}"],
        ["[", "]"],
        ["(", ")"],
      ],
      autoClosingPairs: [
        { open: "{", close: "}" },
        { open: "[", close: "]" },
        { open: "(", close: ")" },
        { open: '"', close: '"' },
        { open: "'", close: "'" },
        { open: "`", close: "`" },
      ],
      surroundingPairs: [
        { open: "{", close: "}" },
        { open: "[", close: "]" },
        { open: "(", close: ")" },
        { open: '"', close: '"' },
        { open: "'", close: "'" },
        { open: "`", close: "`" },
      ],
      comments: {
        lineComment: "//",
        blockComment: ["/*", "*/"],
      },
    });
    monaco.languages.setMonarchTokensProvider("expr", {
      tokenizer: {
        root: [
          [/\$(json|inputItems|prev|node|item|now|env)/, "variable"],
          [
            /\b(contains|startsWith|endsWith|join|split|trim|upper|lower|len|get|first|last|map|filter|find|sum|avg|max|min|ceil|floor|round|add|sub|mul|div)\b/,
            "function",
          ],
          [/\b(true|false|null|nil|if|else|in|and|or|not)\b/, "keyword"],
          [/[a-zA-Z_]\w*/, "identifier"],
          [/\d+(\.\d+)?/, "number"],
          [/"([^"\\]|\\.)*"/, "string"],
          [/'([^'\\]|\\.)*'/, "string"],
          [/`([^`\\]|\\.)*`/, "string"],
          [/[{}()\[\]]/, "@brackets"],
          [/[=><!&|+*/-]+/, "operator"],
          [/\/\/.*/, "comment"],
        ],
      },
    });
  }
}
```

---

## `frontend/src/lib/next-compat.tsx`

```tsx
import React from "react";
import {
  Link as TanStackLink,
  useNavigate,
  useLocation,
  useSearch,
  useParams as useTanStackParams,
  redirect as tanstackRedirect,
} from "@tanstack/react-router";

// --- Next/Link Compatibility ---
export interface LinkProps extends React.AnchorHTMLAttributes<HTMLAnchorElement> {
  href: string;
  children?: React.ReactNode;
}

export const Link = React.forwardRef<HTMLAnchorElement, LinkProps>(({ href, children, ...props }, ref) => {
  return (
    <TanStackLink to={href} ref={ref} {...props}>
      {children}
    </TanStackLink>
  );
});
Link.displayName = "Link";

// --- Next/Navigation Compatibility ---
export function useRouter() {
  const navigate = useNavigate();
  const location = useLocation();

  return {
    push: (url: string) => navigate({ to: url }),
    replace: (url: string) => navigate({ to: url, replace: true }),
    back: () => window.history.back(),
    forward: () => window.history.forward(),
    refresh: () => window.location.reload(),
    pathname: location.pathname,
  };
}

export function usePathname(): string {
  const location = useLocation();
  return location.pathname;
}

export function useSearchParams(): URLSearchParams {
  const search = (useSearch as any)({ strict: false }) as Record<string, any>;
  const params = new URLSearchParams();
  if (search && typeof search === "object") {
    Object.entries(search).forEach(([key, value]) => {
      if (value !== undefined && value !== null) {
        params.set(key, String(value));
      }
    });
  }
  return params;
}

export function useParams<T extends Record<string, string> = Record<string, string>>(): T {
  try {
    return (useTanStackParams as any)({ strict: false }) as T;
  } catch {
    return {} as T;
  }
}

export function redirect(url: string) {
  throw tanstackRedirect({ to: url });
}

// --- Next/Image Compatibility ---
export interface ImageProps extends React.ImgHTMLAttributes<HTMLImageElement> {
  src: string;
  alt: string;
  width?: number | string;
  height?: number | string;
  fill?: boolean;
  priority?: boolean;
}

export function Image({ src, alt, width, height, fill, priority, className, style, ...props }: ImageProps) {
  const combinedStyle: React.CSSProperties = {
    ...(fill
      ? {
          position: "absolute",
          height: "100%",
          width: "100%",
          left: 0,
          top: 0,
          right: 0,
          bottom: 0,
          objectFit: "cover",
        }
      : {}),
    ...style,
  };

  return (
    <img
      src={src}
      alt={alt}
      width={width}
      height={height}
      className={className}
      style={combinedStyle}
      {...props}
    />
  );
}

// --- Next/Font/Google Compatibility ---
export function Inter(options?: any) {
  return { className: "font-sans", variable: "--font-sans" };
}

export function JetBrains_Mono(options?: any) {
  return { className: "font-mono", variable: "--font-geist-mono" };
}

export default Link;
```

---

## `frontend/src/lib/session.ts`

```typescript
import { fetchApi } from "./api";

export interface SessionPayload {
  user_id?: number;
  sub?: number;
  role: string;
  exp: number;
  iat: number;
}

export async function checkAuth(): Promise<any> {
  try {
    const data = await fetchApi('/auth/me');
    return data.user;
  } catch (error) {
    return null;
  }
}

export async function logout(): Promise<void> {
  try {
    await fetchApi('/auth/logout', { method: 'POST' });
  } catch (error) {
    console.error("Logout error", error);
  }
}
```

---

## `frontend/src/lib/theme-store.ts`

```typescript
import { useState, useEffect } from "react";
import { AUTOYETU_LIGHT_THEME_NAME, AUTOYETU_DARK_THEME_NAME } from "./monaco-theme";

export type AppTheme = "light" | "dark";

const THEME_STORAGE_KEY = "autoyetu_theme";

export function getStoredTheme(): AppTheme {
  if (typeof window === "undefined") return "light";
  const stored = localStorage.getItem(THEME_STORAGE_KEY);
  if (stored === "dark" || stored === "light") return stored;
  return "light";
}

export function applyThemeClass(theme: AppTheme) {
  if (typeof window === "undefined") return;
  const root = document.documentElement;
  if (theme === "dark") {
    root.classList.add("dark");
  } else {
    root.classList.remove("dark");
  }
}

if (typeof window !== "undefined") {
  applyThemeClass(getStoredTheme());
}

export function useAppTheme() {
  const [theme, setTheme] = useState<AppTheme>(getStoredTheme);

  useEffect(() => {
    applyThemeClass(theme);
    localStorage.setItem(THEME_STORAGE_KEY, theme);
  }, [theme]);

  const toggleTheme = () => {
    setTheme((prev) => (prev === "light" ? "dark" : "light"));
  };

  const monacoThemeName = theme === "dark" ? AUTOYETU_DARK_THEME_NAME : AUTOYETU_LIGHT_THEME_NAME;

  return {
    theme,
    setTheme,
    toggleTheme,
    isDark: theme === "dark",
    monacoThemeName,
  };
}
```

---

## `frontend/src/lib/utils.ts`

```typescript
import { clsx, type ClassValue } from "clsx"
import { twMerge } from "tailwind-merge"

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}
```

---

## `frontend/src/main.tsx`

```tsx
import React from 'react';
import ReactDOM from 'react-dom/client';
import { createRouter, RouterProvider } from '@tanstack/react-router';
import { routeTree } from './routeTree.gen';
import './globals.css';

// Create a new router instance
const router = createRouter({ routeTree, basepath: '/app' });

// Register the router instance for type safety
declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router;
  }
}

const rootElement = document.getElementById('root')!;
if (!rootElement.innerHTML) {
  const root = ReactDOM.createRoot(rootElement);
  root.render(
    <React.StrictMode>
      <RouterProvider router={router} />
    </React.StrictMode>
  );
}
```

---

## `frontend/src/routes/__root.tsx`

```tsx
import { createRootRoute, Outlet } from '@tanstack/react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Toaster } from '@/components/ui/sonner';
import React, { useState } from 'react';
import '@/globals.css';

export const Route = createRootRoute({
  component: RootComponent,
});

function RootComponent() {
  const [queryClient] = useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: {
            staleTime: 60 * 1000,
            refetchOnWindowFocus: false,
          },
        },
      })
  );

  return (
    <QueryClientProvider client={queryClient}>
      <div className="min-h-screen bg-background text-foreground font-sans antialiased flex flex-col">
        <Outlet />
        <Toaster />
      </div>
    </QueryClientProvider>
  );
}
```

---

## `frontend/src/routes/_auth.login.tsx`

```tsx
import { createFileRoute } from '@tanstack/react-router';
import { LoginView } from '@/features/auth/views/login-view';

export const Route = createFileRoute('/_auth/login')({
  component: LoginView,
});
```

---

## `frontend/src/routes/_auth.register.tsx`

```tsx
import { createFileRoute } from '@tanstack/react-router';
import { RegisterView } from '@/features/auth/views/register-view';

export const Route = createFileRoute('/_auth/register')({
  component: RegisterView,
});
```

---

## `frontend/src/routes/_auth.tsx`

```tsx
import { createFileRoute, Outlet, redirect } from '@tanstack/react-router';
import { AuthLayout } from '@/components/layout/auth-layout';
import { checkAuth } from '@/lib/session';

export const Route = createFileRoute('/_auth')({
  beforeLoad: async () => {
    const user = await checkAuth();
    if (user) {
      throw redirect({ to: '/dashboard' });
    }
  },
  component: () => (
    <AuthLayout>
      <Outlet />
    </AuthLayout>
  ),
});
```

---

## `frontend/src/routes/_dashboard.credentials.tsx`

```tsx
import { createFileRoute } from '@tanstack/react-router';
import { CredentialsView } from '@/features/credentials/views/credentials-view';

export const Route = createFileRoute('/_dashboard/credentials')({
  component: CredentialsView,
});
```

---

## `frontend/src/routes/_dashboard.custom-nodes.$id.tsx`

```tsx
import { createFileRoute } from '@tanstack/react-router';
import { EditCustomNodeView } from '@/features/custom-nodes/views/edit-custom-node-view';

export const Route = createFileRoute('/_dashboard/custom-nodes/$id')({
  component: EditCustomNodeRoute,
});

function EditCustomNodeRoute() {
  const { id } = Route.useParams();
  return <EditCustomNodeView id={id} />;
}
```

---

## `frontend/src/routes/_dashboard.custom-nodes.index.tsx`

```tsx
import { createFileRoute } from '@tanstack/react-router';
import { CustomNodesView } from '@/features/custom-nodes/views/custom-nodes-view';

export const Route = createFileRoute('/_dashboard/custom-nodes/')({
  component: CustomNodesView,
});
```

---

## `frontend/src/routes/_dashboard.custom-nodes.new.tsx`

```tsx
import { createFileRoute } from '@tanstack/react-router';
import { NewCustomNodeView } from '@/features/custom-nodes/views/new-custom-node-view';

export const Route = createFileRoute('/_dashboard/custom-nodes/new')({
  component: NewCustomNodeView,
});
```

---

## `frontend/src/routes/_dashboard.dashboard.tsx`

```tsx
import { createFileRoute } from '@tanstack/react-router';
import { DashboardView } from '@/features/dashboard/views/dashboard-view';

export const Route = createFileRoute('/_dashboard/dashboard')({
  component: DashboardView,
});
```

---

## `frontend/src/routes/_dashboard.executions.$id.tsx`

```tsx
import { createFileRoute } from '@tanstack/react-router';
import { ExecutionDetailView } from '@/features/executions/views/execution-detail-view';

export const Route = createFileRoute('/_dashboard/executions/$id')({
  component: ExecutionDetailRoute,
});

function ExecutionDetailRoute() {
  const { id } = Route.useParams();
  return <ExecutionDetailView id={id} />;
}
```

---

## `frontend/src/routes/_dashboard.executions.index.tsx`

```tsx
import { createFileRoute } from '@tanstack/react-router';
import { ExecutionsView } from '@/features/executions/views/executions-view';

export const Route = createFileRoute('/_dashboard/executions/')({
  component: ExecutionsView,
});
```

---

## `frontend/src/routes/_dashboard.schedules.tsx`

```tsx
import { createFileRoute } from '@tanstack/react-router';
import { SchedulesView } from '@/features/schedules/views/schedules-view';

export const Route = createFileRoute('/_dashboard/schedules')({
  component: SchedulesView,
});
```

---

## `frontend/src/routes/_dashboard.tsx`

```tsx
import { createFileRoute, Outlet, redirect } from '@tanstack/react-router';
import { DashboardLayout } from '@/components/layout/dashboard-layout';
import { checkAuth } from '@/lib/session';

export const Route = createFileRoute('/_dashboard')({
  beforeLoad: async () => {
    const user = await checkAuth();
    if (!user) {
      throw redirect({ to: '/login' });
    }
    return { user };
  },
  component: () => (
    <DashboardLayout>
      <Outlet />
    </DashboardLayout>
  ),
});
```

---

## `frontend/src/routes/_dashboard.users.tsx`

```tsx
import { createFileRoute } from '@tanstack/react-router';
import { UsersView } from '@/features/users/views/users-view';

export const Route = createFileRoute('/_dashboard/users')({
  component: UsersView,
});
```

---

## `frontend/src/routes/_dashboard.workflows.$workflowId.tsx`

```tsx
import { createFileRoute } from '@tanstack/react-router';
import { WorkflowDetailView } from '@/features/workflows/views/workflow-detail-view';

export const Route = createFileRoute('/_dashboard/workflows/$workflowId')({
  component: WorkflowDetailRoute,
});

function WorkflowDetailRoute() {
  const { workflowId } = Route.useParams();
  return <WorkflowDetailView workflowId={workflowId} />;
}
```

---

## `frontend/src/routes/_dashboard.workflows.index.tsx`

```tsx
import { createFileRoute } from '@tanstack/react-router';
import { WorkflowsView } from '@/features/workflows/views/workflows-view';

export const Route = createFileRoute('/_dashboard/workflows/')({
  component: WorkflowsView,
});
```

---

## `frontend/src/routes/_dashboard.workspaces.settings.tsx`

```tsx
import { createFileRoute } from '@tanstack/react-router';
import { WorkspaceSettingsView } from '@/features/workspaces/views/workspace-settings-view';

export const Route = createFileRoute('/_dashboard/workspaces/settings')({
  component: WorkspaceSettingsView,
});
```

---

## `frontend/src/routes/index.tsx`

```tsx
import { createFileRoute, redirect } from '@tanstack/react-router';
import { checkAuth } from '@/lib/session';

export const Route = createFileRoute('/')({
  beforeLoad: async () => {
    const user = await checkAuth();
    if (user) {
      throw redirect({ to: '/dashboard' });
    } else {
      throw redirect({ to: '/login' });
    }
  },
});
```

---

## `frontend/src/routeTree.gen.ts`

```typescript
/* eslint-disable */

// @ts-nocheck

// noinspection JSUnusedGlobalSymbols

// This file was automatically generated by TanStack Router.
// You should NOT make any changes in this file as it will be overwritten.
// Additionally, you should also exclude this file from your linter and/or formatter to prevent it from being checked or modified.

import { Route as rootRouteImport } from './routes/__root'
import { Route as IndexRouteImport } from './routes/index'
import { Route as AuthRouteImport } from './routes/_auth'
import { Route as DashboardRouteImport } from './routes/_dashboard'
import { Route as AuthLoginRouteImport } from './routes/_auth.login'
import { Route as AuthRegisterRouteImport } from './routes/_auth.register'
import { Route as DashboardCredentialsRouteImport } from './routes/_dashboard.credentials'
import { Route as DashboardDashboardRouteImport } from './routes/_dashboard.dashboard'
import { Route as DashboardSchedulesRouteImport } from './routes/_dashboard.schedules'
import { Route as DashboardUsersRouteImport } from './routes/_dashboard.users'
import { Route as DashboardCustomNodesIndexRouteImport } from './routes/_dashboard.custom-nodes.index'
import { Route as DashboardCustomNodesIdRouteImport } from './routes/_dashboard.custom-nodes.$id'
import { Route as DashboardCustomNodesNewRouteImport } from './routes/_dashboard.custom-nodes.new'
import { Route as DashboardExecutionsIndexRouteImport } from './routes/_dashboard.executions.index'
import { Route as DashboardExecutionsIdRouteImport } from './routes/_dashboard.executions.$id'
import { Route as DashboardWorkflowsIndexRouteImport } from './routes/_dashboard.workflows.index'
import { Route as DashboardWorkflowsWorkflowIdRouteImport } from './routes/_dashboard.workflows.$workflowId'
import { Route as DashboardWorkspacesSettingsRouteImport } from './routes/_dashboard.workspaces.settings'

const IndexRoute = IndexRouteImport.update({
  id: '/',
  path: '/',
  getParentRoute: () => rootRouteImport,
} as any)
const AuthRoute = AuthRouteImport.update({
  id: '/_auth',
  getParentRoute: () => rootRouteImport,
} as any)
const DashboardRoute = DashboardRouteImport.update({
  id: '/_dashboard',
  getParentRoute: () => rootRouteImport,
} as any)
const AuthLoginRoute = AuthLoginRouteImport.update({
  id: '/login',
  path: '/login',
  getParentRoute: () => AuthRoute,
} as any)
const AuthRegisterRoute = AuthRegisterRouteImport.update({
  id: '/register',
  path: '/register',
  getParentRoute: () => AuthRoute,
} as any)
const DashboardCredentialsRoute = DashboardCredentialsRouteImport.update({
  id: '/credentials',
  path: '/credentials',
  getParentRoute: () => DashboardRoute,
} as any)
const DashboardDashboardRoute = DashboardDashboardRouteImport.update({
  id: '/dashboard',
  path: '/dashboard',
  getParentRoute: () => DashboardRoute,
} as any)
const DashboardSchedulesRoute = DashboardSchedulesRouteImport.update({
  id: '/schedules',
  path: '/schedules',
  getParentRoute: () => DashboardRoute,
} as any)
const DashboardUsersRoute = DashboardUsersRouteImport.update({
  id: '/users',
  path: '/users',
  getParentRoute: () => DashboardRoute,
} as any)
const DashboardCustomNodesIndexRoute =
  DashboardCustomNodesIndexRouteImport.update({
    id: '/custom-nodes/',
    path: '/custom-nodes/',
    getParentRoute: () => DashboardRoute,
  } as any)
const DashboardCustomNodesIdRoute = DashboardCustomNodesIdRouteImport.update({
  id: '/custom-nodes/$id',
  path: '/custom-nodes/$id',
  getParentRoute: () => DashboardRoute,
} as any)
const DashboardCustomNodesNewRoute = DashboardCustomNodesNewRouteImport.update({
  id: '/custom-nodes/new',
  path: '/custom-nodes/new',
  getParentRoute: () => DashboardRoute,
} as any)
const DashboardExecutionsIndexRoute =
  DashboardExecutionsIndexRouteImport.update({
    id: '/executions/',
    path: '/executions/',
    getParentRoute: () => DashboardRoute,
  } as any)
const DashboardExecutionsIdRoute = DashboardExecutionsIdRouteImport.update({
  id: '/executions/$id',
  path: '/executions/$id',
  getParentRoute: () => DashboardRoute,
} as any)
const DashboardWorkflowsIndexRoute = DashboardWorkflowsIndexRouteImport.update({
  id: '/workflows/',
  path: '/workflows/',
  getParentRoute: () => DashboardRoute,
} as any)
const DashboardWorkflowsWorkflowIdRoute =
  DashboardWorkflowsWorkflowIdRouteImport.update({
    id: '/workflows/$workflowId',
    path: '/workflows/$workflowId',
    getParentRoute: () => DashboardRoute,
  } as any)
const DashboardWorkspacesSettingsRoute =
  DashboardWorkspacesSettingsRouteImport.update({
    id: '/workspaces/settings',
    path: '/workspaces/settings',
    getParentRoute: () => DashboardRoute,
  } as any)

export interface FileRoutesByFullPath {
  '/': typeof IndexRoute
  '/login': typeof AuthLoginRoute
  '/register': typeof AuthRegisterRoute
  '/credentials': typeof DashboardCredentialsRoute
  '/dashboard': typeof DashboardDashboardRoute
  '/schedules': typeof DashboardSchedulesRoute
  '/users': typeof DashboardUsersRoute
  '/custom-nodes/$id': typeof DashboardCustomNodesIdRoute
  '/custom-nodes/new': typeof DashboardCustomNodesNewRoute
  '/executions/$id': typeof DashboardExecutionsIdRoute
  '/workflows/$workflowId': typeof DashboardWorkflowsWorkflowIdRoute
  '/workspaces/settings': typeof DashboardWorkspacesSettingsRoute
  '/custom-nodes/': typeof DashboardCustomNodesIndexRoute
  '/executions/': typeof DashboardExecutionsIndexRoute
  '/workflows/': typeof DashboardWorkflowsIndexRoute
}
export interface FileRoutesByTo {
  '/': typeof IndexRoute
  '/login': typeof AuthLoginRoute
  '/register': typeof AuthRegisterRoute
  '/credentials': typeof DashboardCredentialsRoute
  '/dashboard': typeof DashboardDashboardRoute
  '/schedules': typeof DashboardSchedulesRoute
  '/users': typeof DashboardUsersRoute
  '/custom-nodes/$id': typeof DashboardCustomNodesIdRoute
  '/custom-nodes/new': typeof DashboardCustomNodesNewRoute
  '/executions/$id': typeof DashboardExecutionsIdRoute
  '/workflows/$workflowId': typeof DashboardWorkflowsWorkflowIdRoute
  '/workspaces/settings': typeof DashboardWorkspacesSettingsRoute
  '/custom-nodes': typeof DashboardCustomNodesIndexRoute
  '/executions': typeof DashboardExecutionsIndexRoute
  '/workflows': typeof DashboardWorkflowsIndexRoute
}
export interface FileRoutesById {
  __root__: typeof rootRouteImport
  '/': typeof IndexRoute
  '/_auth': typeof AuthRouteWithChildren
  '/_dashboard': typeof DashboardRouteWithChildren
  '/_auth/login': typeof AuthLoginRoute
  '/_auth/register': typeof AuthRegisterRoute
  '/_dashboard/credentials': typeof DashboardCredentialsRoute
  '/_dashboard/dashboard': typeof DashboardDashboardRoute
  '/_dashboard/schedules': typeof DashboardSchedulesRoute
  '/_dashboard/users': typeof DashboardUsersRoute
  '/_dashboard/custom-nodes/$id': typeof DashboardCustomNodesIdRoute
  '/_dashboard/custom-nodes/new': typeof DashboardCustomNodesNewRoute
  '/_dashboard/executions/$id': typeof DashboardExecutionsIdRoute
  '/_dashboard/workflows/$workflowId': typeof DashboardWorkflowsWorkflowIdRoute
  '/_dashboard/workspaces/settings': typeof DashboardWorkspacesSettingsRoute
  '/_dashboard/custom-nodes/': typeof DashboardCustomNodesIndexRoute
  '/_dashboard/executions/': typeof DashboardExecutionsIndexRoute
  '/_dashboard/workflows/': typeof DashboardWorkflowsIndexRoute
}
export interface FileRouteTypes {
  fileRoutesByFullPath: FileRoutesByFullPath
  fullPaths:
    | '/'
    | '/login'
    | '/register'
    | '/credentials'
    | '/dashboard'
    | '/schedules'
    | '/users'
    | '/custom-nodes/$id'
    | '/custom-nodes/new'
    | '/executions/$id'
    | '/workflows/$workflowId'
    | '/workspaces/settings'
    | '/custom-nodes/'
    | '/executions/'
    | '/workflows/'
  fileRoutesByTo: FileRoutesByTo
  to:
    | '/'
    | '/login'
    | '/register'
    | '/credentials'
    | '/dashboard'
    | '/schedules'
    | '/users'
    | '/custom-nodes/$id'
    | '/custom-nodes/new'
    | '/executions/$id'
    | '/workflows/$workflowId'
    | '/workspaces/settings'
    | '/custom-nodes'
    | '/executions'
    | '/workflows'
  id:
    | '__root__'
    | '/'
    | '/_auth'
    | '/_dashboard'
    | '/_auth/login'
    | '/_auth/register'
    | '/_dashboard/credentials'
    | '/_dashboard/dashboard'
    | '/_dashboard/schedules'
    | '/_dashboard/users'
    | '/_dashboard/custom-nodes/$id'
    | '/_dashboard/custom-nodes/new'
    | '/_dashboard/executions/$id'
    | '/_dashboard/workflows/$workflowId'
    | '/_dashboard/workspaces/settings'
    | '/_dashboard/custom-nodes/'
    | '/_dashboard/executions/'
    | '/_dashboard/workflows/'
  fileRoutesById: FileRoutesById
}
export interface RootRouteChildren {
  IndexRoute: typeof IndexRoute
  AuthRoute: typeof AuthRouteWithChildren
  DashboardRoute: typeof DashboardRouteWithChildren
}

declare module '@tanstack/react-router' {
  interface FileRoutesByPath {
    '/': {
      id: '/'
      path: '/'
      fullPath: '/'
      preLoaderRoute: typeof IndexRouteImport
      parentRoute: typeof rootRouteImport
    }
    '/_auth': {
      id: '/_auth'
      path: ''
      fullPath: '/'
      preLoaderRoute: typeof AuthRouteImport
      parentRoute: typeof rootRouteImport
    }
    '/_dashboard': {
      id: '/_dashboard'
      path: ''
      fullPath: '/'
      preLoaderRoute: typeof DashboardRouteImport
      parentRoute: typeof rootRouteImport
    }
    '/_auth/login': {
      id: '/_auth/login'
      path: '/login'
      fullPath: '/login'
      preLoaderRoute: typeof AuthLoginRouteImport
      parentRoute: typeof AuthRoute
    }
    '/_auth/register': {
      id: '/_auth/register'
      path: '/register'
      fullPath: '/register'
      preLoaderRoute: typeof AuthRegisterRouteImport
      parentRoute: typeof AuthRoute
    }
    '/_dashboard/credentials': {
      id: '/_dashboard/credentials'
      path: '/credentials'
      fullPath: '/credentials'
      preLoaderRoute: typeof DashboardCredentialsRouteImport
      parentRoute: typeof DashboardRoute
    }
    '/_dashboard/dashboard': {
      id: '/_dashboard/dashboard'
      path: '/dashboard'
      fullPath: '/dashboard'
      preLoaderRoute: typeof DashboardDashboardRouteImport
      parentRoute: typeof DashboardRoute
    }
    '/_dashboard/schedules': {
      id: '/_dashboard/schedules'
      path: '/schedules'
      fullPath: '/schedules'
      preLoaderRoute: typeof DashboardSchedulesRouteImport
      parentRoute: typeof DashboardRoute
    }
    '/_dashboard/users': {
      id: '/_dashboard/users'
      path: '/users'
      fullPath: '/users'
      preLoaderRoute: typeof DashboardUsersRouteImport
      parentRoute: typeof DashboardRoute
    }
    '/_dashboard/custom-nodes/': {
      id: '/_dashboard/custom-nodes/'
      path: '/custom-nodes'
      fullPath: '/custom-nodes/'
      preLoaderRoute: typeof DashboardCustomNodesIndexRouteImport
      parentRoute: typeof DashboardRoute
    }
    '/_dashboard/custom-nodes/$id': {
      id: '/_dashboard/custom-nodes/$id'
      path: '/custom-nodes/$id'
      fullPath: '/custom-nodes/$id'
      preLoaderRoute: typeof DashboardCustomNodesIdRouteImport
      parentRoute: typeof DashboardRoute
    }
    '/_dashboard/custom-nodes/new': {
      id: '/_dashboard/custom-nodes/new'
      path: '/custom-nodes/new'
      fullPath: '/custom-nodes/new'
      preLoaderRoute: typeof DashboardCustomNodesNewRouteImport
      parentRoute: typeof DashboardRoute
    }
    '/_dashboard/executions/': {
      id: '/_dashboard/executions/'
      path: '/executions'
      fullPath: '/executions/'
      preLoaderRoute: typeof DashboardExecutionsIndexRouteImport
      parentRoute: typeof DashboardRoute
    }
    '/_dashboard/executions/$id': {
      id: '/_dashboard/executions/$id'
      path: '/executions/$id'
      fullPath: '/executions/$id'
      preLoaderRoute: typeof DashboardExecutionsIdRouteImport
      parentRoute: typeof DashboardRoute
    }
    '/_dashboard/workflows/': {
      id: '/_dashboard/workflows/'
      path: '/workflows'
      fullPath: '/workflows/'
      preLoaderRoute: typeof DashboardWorkflowsIndexRouteImport
      parentRoute: typeof DashboardRoute
    }
    '/_dashboard/workflows/$workflowId': {
      id: '/_dashboard/workflows/$workflowId'
      path: '/workflows/$workflowId'
      fullPath: '/workflows/$workflowId'
      preLoaderRoute: typeof DashboardWorkflowsWorkflowIdRouteImport
      parentRoute: typeof DashboardRoute
    }
    '/_dashboard/workspaces/settings': {
      id: '/_dashboard/workspaces/settings'
      path: '/workspaces/settings'
      fullPath: '/workspaces/settings'
      preLoaderRoute: typeof DashboardWorkspacesSettingsRouteImport
      parentRoute: typeof DashboardRoute
    }
  }
}

interface AuthRouteChildren {
  AuthLoginRoute: typeof AuthLoginRoute
  AuthRegisterRoute: typeof AuthRegisterRoute
}

const AuthRouteChildren: AuthRouteChildren = {
  AuthLoginRoute: AuthLoginRoute,
  AuthRegisterRoute: AuthRegisterRoute,
}

const AuthRouteWithChildren = AuthRoute._addFileChildren(AuthRouteChildren)

interface DashboardRouteChildren {
  DashboardCredentialsRoute: typeof DashboardCredentialsRoute
  DashboardDashboardRoute: typeof DashboardDashboardRoute
  DashboardSchedulesRoute: typeof DashboardSchedulesRoute
  DashboardUsersRoute: typeof DashboardUsersRoute
  DashboardCustomNodesIdRoute: typeof DashboardCustomNodesIdRoute
  DashboardCustomNodesNewRoute: typeof DashboardCustomNodesNewRoute
  DashboardExecutionsIdRoute: typeof DashboardExecutionsIdRoute
  DashboardWorkflowsWorkflowIdRoute: typeof DashboardWorkflowsWorkflowIdRoute
  DashboardWorkspacesSettingsRoute: typeof DashboardWorkspacesSettingsRoute
  DashboardCustomNodesIndexRoute: typeof DashboardCustomNodesIndexRoute
  DashboardExecutionsIndexRoute: typeof DashboardExecutionsIndexRoute
  DashboardWorkflowsIndexRoute: typeof DashboardWorkflowsIndexRoute
}

const DashboardRouteChildren: DashboardRouteChildren = {
  DashboardCredentialsRoute: DashboardCredentialsRoute,
  DashboardDashboardRoute: DashboardDashboardRoute,
  DashboardSchedulesRoute: DashboardSchedulesRoute,
  DashboardUsersRoute: DashboardUsersRoute,
  DashboardCustomNodesIdRoute: DashboardCustomNodesIdRoute,
  DashboardCustomNodesNewRoute: DashboardCustomNodesNewRoute,
  DashboardExecutionsIdRoute: DashboardExecutionsIdRoute,
  DashboardWorkflowsWorkflowIdRoute: DashboardWorkflowsWorkflowIdRoute,
  DashboardWorkspacesSettingsRoute: DashboardWorkspacesSettingsRoute,
  DashboardCustomNodesIndexRoute: DashboardCustomNodesIndexRoute,
  DashboardExecutionsIndexRoute: DashboardExecutionsIndexRoute,
  DashboardWorkflowsIndexRoute: DashboardWorkflowsIndexRoute,
}

const DashboardRouteWithChildren = DashboardRoute._addFileChildren(
  DashboardRouteChildren,
)

const rootRouteChildren: RootRouteChildren = {
  IndexRoute: IndexRoute,
  AuthRoute: AuthRouteWithChildren,
  DashboardRoute: DashboardRouteWithChildren,
}
export const routeTree = rootRouteImport
  ._addFileChildren(rootRouteChildren)
  ._addFileTypes<FileRouteTypes>()
```

---

## `frontend/vite.config.ts`

```typescript
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import { TanStackRouterVite } from '@tanstack/router-plugin/vite';
import path from 'path';

export default defineConfig({
  plugins: [
    TanStackRouterVite({
      routesDirectory: './src/routes',
      generatedRouteTree: './src/routeTree.gen.ts',
    }),
    react(),
  ],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
      'next/link': path.resolve(__dirname, './src/lib/next-compat.tsx'),
      'next/navigation': path.resolve(__dirname, './src/lib/next-compat.tsx'),
      'next/image': path.resolve(__dirname, './src/lib/next-compat.tsx'),
      'next/font/google': path.resolve(__dirname, './src/lib/next-compat.tsx'),
      'next/headers': path.resolve(__dirname, './src/lib/next-compat.tsx'),
      'next/cache': path.resolve(__dirname, './src/lib/next-compat.tsx'),
    },
  },
  base: '/app/',
  server: {
    port: 3000,
    cors: true,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        ws: true,
      },
    },
  },
});
```

---

