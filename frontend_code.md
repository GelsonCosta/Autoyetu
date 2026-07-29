# Merged Frontend TS/TSX Files

Total files: 103

---

## `frontend/app/(auth)/layout.tsx`

```tsx
import Image from "next/image";
import Link from "next/link";

export default function AuthLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="relative flex min-h-svh flex-col justify-center items-center p-6 md:p-10 bg-radial-[circle_at_top] from-primary/10 via-background to-background overflow-hidden">
      {/* Decorative blurred background shapes */}
      <div className="absolute top-[-20%] left-[-10%] -z-10 h-[600px] w-[600px] rounded-full bg-primary/10 blur-[120px] opacity-70 animate-pulse duration-[8000ms]" />
      <div className="absolute bottom-[-20%] right-[-10%] -z-10 h-[600px] w-[600px] rounded-full bg-orange-600/5 blur-[120px] opacity-70" />

      <div className="flex w-full max-w-md flex-col gap-8 z-10">
        <Link href="/" className="flex items-center self-center transition-transform hover:scale-102 duration-200">
          <Image src="/logo.png" alt="Autoyetu" width={200} height={60} className="h-auto max-h-16 w-auto object-contain drop-shadow-sm" priority />
        </Link>
        {children}
      </div>
    </div>
  );
}
```

---

## `frontend/app/(auth)/login/page.tsx`

```tsx
import { LoginForm } from "@/features/auth/components/login-form";

export default function LoginPage() {
  return <LoginForm />;
}
```

---

## `frontend/app/(auth)/register/page.tsx`

```tsx
import { RegisterForm } from "@/features/auth/components/register-form";

export default function RegisterPage() {
  return <RegisterForm />;
}
```

---

## `frontend/app/(dashboard)/credentials/page.tsx`

```tsx
import { fetchApi } from "@/lib/api";
import { CredentialsTable } from "@/features/credentials/components/credentials-table";
import { CredentialListResponse } from "@/features/credentials/types/credential.types";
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

export const dynamic = "force-dynamic";

export default async function CredentialsPage() {
  return (
    <div className="p-4 md:p-8 max-w-6xl mx-auto w-full overflow-y-auto flex-1 space-y-6">
      <Breadcrumb className="mb-2">
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink render={<Link href="/dashboard" />}>Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbPage>Credenciais</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <Suspense fallback={<div className="h-64 flex items-center justify-center border rounded-xl animate-pulse bg-muted/20">A carregar credenciais...</div>}>
        <CredentialsFetcher />
      </Suspense>
    </div>
  );
}

async function CredentialsFetcher() {
  let data: CredentialListResponse | null = null;
  try {
    data = await fetchApi("/credentials", {
      cache: "no-store",
    });
  } catch (error) {
    console.error("Failed to fetch credentials:", error);
  }

  return <CredentialsTable data={data} />;
}
```

---

## `frontend/app/(dashboard)/custom-nodes/[id]/page.tsx`

```tsx
"use client";

import { useParams } from "next/navigation";
import { useCustomNode } from "@/features/custom-nodes/hooks/use-custom-nodes";
import { CustomNodeEditor } from "@/features/custom-nodes/components/custom-node-editor";

export default function EditCustomNodePage() {
  const params = useParams();
  const id = params.id as string;
  const { data, isLoading } = useCustomNode(id);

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

## `frontend/app/(dashboard)/custom-nodes/new/page.tsx`

```tsx
"use client";

import { CustomNodeEditor } from "@/features/custom-nodes/components/custom-node-editor";

export default function NewCustomNodePage() {
  return <CustomNodeEditor isNew={true} />;
}
```

---

## `frontend/app/(dashboard)/custom-nodes/page.tsx`

```tsx
"use client";

import { useCustomNodes, useDeleteCustomNode } from "@/features/custom-nodes/hooks/use-custom-nodes";
import { Button, buttonVariants } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { PlusIcon, TrashIcon, EditIcon, CheckIcon, GlobeIcon, ShareIcon } from "lucide-react";
import Link from "next/link";
import { Badge } from "@/components/ui/badge";
import { toast } from "sonner";
import { formatDistanceToNow } from "date-fns";

export default function CustomNodesPage() {
  const { data: nodes, isLoading } = useCustomNodes();
  const deleteMutation = useDeleteCustomNode();

  const handleDelete = (id: string) => {
    if (confirm("Tem a certeza que deseja eliminar este custom node?")) {
      deleteMutation.mutate(id, {
        onSuccess: () => toast.success("Custom node eliminado com sucesso"),
        onError: () => toast.error("Erro ao eliminar custom node"),
      });
    }
  };

  return (
    <div className="flex flex-col h-full overflow-auto bg-background/50 p-8">
      <div className="flex items-center justify-between mb-8 max-w-5xl mx-auto w-full">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">Custom Nodes</h1>
          <p className="text-muted-foreground mt-1">
            Crie e gira os seus próprios nós de integração sem código.
          </p>
        </div>
        <Link href="/custom-nodes/new" className={buttonVariants({ variant: "default", className: "gap-2" })}>
          <PlusIcon size={16} />
          Novo Custom Node
        </Link>
      </div>

      <div className="max-w-5xl mx-auto w-full">
        {isLoading ? (
          <div className="flex items-center justify-center py-12">
            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
          </div>
        ) : nodes?.length === 0 ? (
          <div className="text-center py-20 border rounded-xl bg-card border-dashed">
            <div className="bg-primary/10 w-16 h-16 rounded-full flex items-center justify-center mx-auto mb-4">
              <PlusIcon size={24} className="text-primary" />
            </div>
            <h3 className="text-lg font-semibold">Sem Custom Nodes</h3>
            <p className="text-muted-foreground mt-2 max-w-sm mx-auto">
              Ainda não criou nenhum nó personalizado. Pode criar integrações com qualquer API REST.
            </p>
            <Link href="/custom-nodes/new" className={buttonVariants({ variant: "outline", className: "mt-6" })}>Criar Primeiro Nó</Link>
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {nodes?.map((node) => (
              <Card key={node.id} className="flex flex-col hover:shadow-md transition-shadow">
                <CardHeader className="pb-3">
                  <div className="flex justify-between items-start">
                    <div className="flex items-center gap-3">
                      <div className="bg-primary/10 p-2 rounded-md shrink-0">
                        <GlobeIcon size={20} className="text-primary" />
                      </div>
                      <div>
                        <CardTitle className="text-lg">{node.name}</CardTitle>
                        <CardDescription className="line-clamp-1 mt-1">
                          {node.descriptor.description || "Sem descrição"}
                        </CardDescription>
                      </div>
                    </div>
                  </div>
                </CardHeader>
                <CardContent className="flex-1 pb-3">
                  <div className="flex flex-wrap gap-2 mt-2">
                    <Badge variant="outline">{node.type}</Badge>
                    {node.is_public && (
                      <Badge variant="secondary" className="gap-1 bg-green-500/10 text-green-600 hover:bg-green-500/20">
                        <ShareIcon size={10} />
                        Público
                      </Badge>
                    )}
                  </div>
                  <div className="text-xs text-muted-foreground mt-4">
                    Criado {formatDistanceToNow(new Date(node.created_at), { addSuffix: true })}
                  </div>
                </CardContent>
                <CardFooter className="pt-3 border-t bg-muted/20 gap-2">
                  <Link href={`/custom-nodes/${node.id}`} className={buttonVariants({ variant: "outline", size: "sm", className: "flex-1 gap-2" })}>
                    <EditIcon size={14} />
                    Editar
                  </Link>
                  <Button 
                    variant="ghost" 
                    size="icon" 
                    className="text-destructive hover:bg-destructive/10 shrink-0"
                    onClick={() => handleDelete(node.id)}
                  >
                    <TrashIcon size={16} />
                  </Button>
                </CardFooter>
              </Card>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
```

---

## `frontend/app/(dashboard)/dashboard/page.tsx`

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
import Link from "next/link";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Users, Workflow, PlayCircle, Cpu, CheckCircle2, XCircle, KeyRound, Plus, CalendarClock } from "lucide-react";

export const dynamic = "force-dynamic";

export default async function DashboardPage() {
  let metrics: any = null;
  try {
    metrics = await fetchApi("/metrics", { cache: "no-store" });
  } catch (error) {
    console.error("Failed to load metrics:", error);
  }

  const isAdmin = metrics?.role === "admin";

  return (
    <div className="p-4 md:p-8 max-w-6xl mx-auto w-full overflow-y-auto flex-1 space-y-6">
      <Breadcrumb className="mb-2">
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink render={<Link href="/dashboard" />}>Dashboard</BreadcrumbLink>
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
            <Link href="/workflows">
              <Button className="gap-2">
                <Plus className="w-4 h-4" />
                Novo Workflow
              </Button>
            </Link>
            <Link href="/credentials">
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
          <Link href="/workflows" className="p-4 border rounded-lg hover:border-primary transition-colors flex flex-col justify-between space-y-2">
            <Workflow className="w-6 h-6 text-primary" />
            <div>
              <span className="font-semibold block text-sm">Editor de Workflows</span>
              <span className="text-xs text-muted-foreground">Crie e configure automações visuais</span>
            </div>
          </Link>

          <Link href="/credentials" className="p-4 border rounded-lg hover:border-primary transition-colors flex flex-col justify-between space-y-2">
            <KeyRound className="w-6 h-6 text-primary" />
            <div>
              <span className="font-semibold block text-sm">Cofre de Credenciais</span>
              <span className="text-xs text-muted-foreground">Armazene chaves encriptadas com AES-256</span>
            </div>
          </Link>

          <Link href="/executions" className="p-4 border rounded-lg hover:border-primary transition-colors flex flex-col justify-between space-y-2">
            <PlayCircle className="w-6 h-6 text-primary" />
            <div>
              <span className="font-semibold block text-sm">Histórico de Execuções</span>
              <span className="text-xs text-muted-foreground">Acompanhe logs detalhados e estados</span>
            </div>
          </Link>

          <Link href="/schedules" className="p-4 border rounded-lg hover:border-primary transition-colors flex flex-col justify-between space-y-2">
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

## `frontend/app/(dashboard)/executions/[id]/page.tsx`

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
import Link from "next/link";
import { NotFound } from "@/components/not-found";

export const dynamic = "force-dynamic";

const UUID_REGEX = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export default async function ExecutionDetailPage(props: {
  params: Promise<{ id: string }>;
}) {
  const params = await props.params;
  const id = params.id;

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

  let execution: Execution | null = null;
  let logs: ExecutionLog[] = [];

  try {
    execution = await fetchApi(`/executions/${id}`, { cache: "no-store" });
    const logsRes = await fetchApi(`/executions/${id}/logs`, { cache: "no-store" });
    logs = logsRes?.logs || [];
  } catch (error) {
    console.error("Error loading execution logs:", error);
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
            <BreadcrumbLink render={<Link href="/dashboard" />}>Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbLink render={<Link href="/executions" />}>Execuções</BreadcrumbLink>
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

## `frontend/app/(dashboard)/executions/page.tsx`

```tsx
import { fetchApi } from "@/lib/api";
import { ExecutionsTable } from "@/features/executions/components/executions-table";
import { ExecutionListResponse } from "@/features/executions/types/execution.types";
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

export const dynamic = "force-dynamic";

export default async function ExecutionsPage(props: {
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
            <BreadcrumbPage>Execuções</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <Suspense fallback={<div className="h-64 flex items-center justify-center border rounded-xl animate-pulse bg-muted/20">A carregar histórico de execuções...</div>}>
        <ExecutionsFetcher page={page} limit={limit} />
      </Suspense>
    </div>
  );
}

async function ExecutionsFetcher({ page, limit }: { page: string; limit: string }) {
  let data: ExecutionListResponse | null = null;
  try {
    data = await fetchApi(`/executions?page=${page}&limit=${limit}`, {
      cache: "no-store",
    });
  } catch (error) {
    console.error("Failed to fetch executions:", error);
  }

  return <ExecutionsTable data={data} />;
}
```

---

## `frontend/app/(dashboard)/layout.tsx`

```tsx
import { AppSidebar } from "@/components/app-sidebar"
import { SidebarProvider, SidebarTrigger } from "@/components/ui/sidebar"
import { getSessionRole } from "@/lib/session"

export default async function DashboardLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const role = await getSessionRole();

  return (
    <SidebarProvider>
      <AppSidebar userRole={role} />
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
```

---

## `frontend/app/(dashboard)/schedules/page.tsx`

```tsx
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
```

---

## `frontend/app/(dashboard)/users/page.tsx`

```tsx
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
```

---

## `frontend/app/(dashboard)/workflows/[workflowId]/page.tsx`

```tsx
import {
    Editor,
    EditorError,
    EditorLoading
} from "@/features/editor/components/editor";
import { EditorHeader } from "@/features/editor/components/editor-header";
import { EditorProvider } from "@/features/editor/components/editor-provider";
import { fetchApi } from "@/lib/api";
import { Suspense } from "react";
import { ErrorBoundary } from "react-error-boundary";
import { NotFound } from "@/components/not-found";

const UUID_REGEX = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

interface PageProps {
    params: Promise<{
        workflowId: string;
    }>
};

const Page = async ({ params }: PageProps) => {
    const { workflowId } = await params;

    if (!UUID_REGEX.test(workflowId)) {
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

    let initialWorkflow = undefined;
    try {
        initialWorkflow = await fetchApi(`/workflows/${workflowId}`);
    } catch {
        // Initial fetch fallback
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
                    <Suspense fallback={<EditorLoading />}>
                        <EditorHeader workflowId={workflowId} initialData={initialWorkflow} />
                        <main className="flex-1 w-full h-full relative overflow-hidden flex flex-col">
                            <Editor workflowId={workflowId} />
                        </main>
                    </Suspense>
                </ErrorBoundary>
            </EditorProvider>
        </div>
    );
};

export default Page;
```

---

## `frontend/app/(dashboard)/workflows/page.tsx`

```tsx
import { fetchApi } from "@/lib/api";
import { WorkflowsTable } from "@/features/workflows/components/workflows-table";
import { WorkflowListResponse } from "@/features/workflows/types/workflow.types";
import { Suspense } from "react";
import { WorkflowsSkeleton } from "@/features/workflows/components/workflows-skeleton";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import Link from "next/link";

export const dynamic = "force-dynamic";

export default async function WorkflowsPage(props: {
  searchParams?: Promise<{ page?: string; limit?: string; search?: string }>;
}) {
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
            <BreadcrumbPage>Workflows</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <Suspense key={`${page}-${search}`} fallback={<WorkflowsSkeleton />}>
        <WorkflowTableFetcher page={page} limit={limit} search={search} />
      </Suspense>
    </div>
  );
}

async function WorkflowTableFetcher({
  page,
  limit,
  search,
}: {
  page: string;
  limit: string;
  search: string;
}) {
  let data: WorkflowListResponse | null = null;
  try {
    data = await fetchApi(
      `/workflows?page=${page}&limit=${limit}&search=${encodeURIComponent(
        search
      )}`,
      {
        cache: "no-store",
      }
    );
  } catch (error) {
    console.error("Failed to fetch workflows:", error);
  }

  return <WorkflowsTable data={data} />;
}
```

---

## `frontend/app/api/[...path]/route.ts`

```typescript
import { NextRequest, NextResponse } from "next/server";
import { fetchApi } from "@/lib/api";

async function handleProxy(
  request: NextRequest,
  { params }: { params: Promise<{ path: string[] }> }
) {
  try {
    const { path } = await params;
    const endpoint = `/${path.join("/")}`;

    let body = undefined;
    if (["POST", "PUT", "PATCH"].includes(request.method)) {
      try {
        const text = await request.text();
        if (text) body = text;
      } catch {
        body = undefined;
      }
    }

    const res = await fetchApi(endpoint, {
      method: request.method,
      body,
    });

    return NextResponse.json(res ?? { success: true });
  } catch (error: any) {
    return NextResponse.json(
      { error: error.message || "Erro na requisição" },
      { status: 400 }
    );
  }
}

export const GET = handleProxy;
export const POST = handleProxy;
export const PUT = handleProxy;
export const DELETE = handleProxy;
export const PATCH = handleProxy;
```

---

## `frontend/app/api/workflows/[id]/execute/route.ts`

```typescript
import { NextRequest, NextResponse } from "next/server";
import { fetchApi } from "@/lib/api";

export async function POST(
  request: NextRequest,
  { params }: { params: Promise<{ id: string }> }
) {
  try {
    const { id } = await params;
    const res = await fetchApi(`/workflows/${id}/execute`, {
      method: "POST",
    });
    return NextResponse.json(res ?? { success: true });
  } catch (error: any) {
    return NextResponse.json(
      { error: error.message || "Falha ao executar workflow" },
      { status: 400 }
    );
  }
}
```

---

## `frontend/app/api/workflows/[id]/route.ts`

```typescript
import { NextRequest, NextResponse } from "next/server";
import { fetchApi } from "@/lib/api";

export async function GET(
  request: NextRequest,
  { params }: { params: Promise<{ id: string }> }
) {
  try {
    const { id } = await params;
    const res = await fetchApi(`/workflows/${id}`, {
      cache: "no-store",
    });
    return NextResponse.json(res);
  } catch (error: any) {
    return NextResponse.json(
      { error: error.message || "Failed to fetch workflow" },
      { status: 400 }
    );
  }
}

export async function PUT(
  request: NextRequest,
  { params }: { params: Promise<{ id: string }> }
) {
  try {
    const { id } = await params;
    const body = await request.json();
    const res = await fetchApi(`/workflows/${id}`, {
      method: "PUT",
      body: JSON.stringify(body),
    });
    return NextResponse.json(res);
  } catch (error: any) {
    return NextResponse.json(
      { error: error.message || "Failed to update workflow" },
      { status: 400 }
    );
  }
}
```

---

## `frontend/app/layout.tsx`

```tsx
import type { Metadata } from "next";
import { Inter, JetBrains_Mono } from "next/font/google";
import "./globals.css";
import { Toaster } from "@/components/ui/sonner";
import { Providers } from "@/components/providers";

const fontSans = Inter({
  variable: "--font-sans",
  subsets: ["latin"],
});

const fontMono = JetBrains_Mono({
  variable: "--font-mono",
  subsets: ["latin"],
});

export const metadata: Metadata = {
  title: "Autoyetu",
  description: "Plataforma de gestão de utilizadores e recursos",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html
      lang="pt"
      className={`${fontSans.variable} ${fontMono.variable} h-full antialiased`}
    >
      <body className="min-h-full flex flex-col">
        <Providers>
          {children}
          <Toaster />
        </Providers>
      </body>
    </html>
  );
}
```

---

## `frontend/app/page.tsx`

```tsx
import Image from "next/image";

export default function Home() {
  return (
    <div className="flex flex-col flex-1 items-center justify-center bg-zinc-50 font-sans dark:bg-black">
      <main className="flex flex-1 w-full max-w-3xl flex-col items-center justify-between py-32 px-16 bg-white dark:bg-black sm:items-start">
        <Image
          className="dark:invert"
          src="/next.svg"
          alt="Next.js logo"
          width={100}
          height={20}
          priority
        />
        <div className="flex flex-col items-center gap-6 text-center sm:items-start sm:text-left">
          <h1 className="max-w-xs text-3xl font-semibold leading-10 tracking-tight text-black dark:text-zinc-50">
            To get started, edit the page.tsx file.
          </h1>
          <p className="max-w-md text-lg leading-8 text-zinc-600 dark:text-zinc-400">
            Looking for a starting point or more instructions? Head over to{" "}
            <a
              href="https://vercel.com/templates?framework=next.js&utm_source=create-next-app&utm_medium=appdir-template-tw&utm_campaign=create-next-app"
              className="font-medium text-zinc-950 dark:text-zinc-50"
            >
              Templates
            </a>{" "}
            or the{" "}
            <a
              href="https://nextjs.org/learn?utm_source=create-next-app&utm_medium=appdir-template-tw&utm_campaign=create-next-app"
              className="font-medium text-zinc-950 dark:text-zinc-50"
            >
              Learning
            </a>{" "}
            center.
          </p>
        </div>
        <div className="flex flex-col gap-4 text-base font-medium sm:flex-row">
          <a
            className="flex h-12 w-full items-center justify-center gap-2 rounded-full bg-foreground px-5 text-background transition-colors hover:bg-[#383838] dark:hover:bg-[#ccc] md:w-[158px]"
            href="https://vercel.com/new?utm_source=create-next-app&utm_medium=appdir-template-tw&utm_campaign=create-next-app"
            target="_blank"
            rel="noopener noreferrer"
          >
            <Image
              className="dark:invert"
              src="/vercel.svg"
              alt="Vercel logomark"
              width={16}
              height={16}
            />
            Deploy Now
          </a>
          <a
            className="flex h-12 w-full items-center justify-center rounded-full border border-solid border-black/[.08] px-5 transition-colors hover:border-transparent hover:bg-black/[.04] dark:border-white/[.145] dark:hover:bg-[#1a1a1a] md:w-[158px]"
            href="https://nextjs.org/docs?utm_source=create-next-app&utm_medium=appdir-template-tw&utm_campaign=create-next-app"
            target="_blank"
            rel="noopener noreferrer"
          >
            Documentation
          </a>
        </div>
      </main>
    </div>
  );
}
```

---

## `frontend/components/app-sidebar.tsx`

```tsx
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

interface AppSidebarProps extends React.ComponentProps<typeof Sidebar> {
  userRole: string | null;
}

export function AppSidebar({ userRole, ...props }: AppSidebarProps) {
  const pathname = usePathname();

  const handleLogout = async () => {
    await logoutAction();
    window.location.href = "/login";
  };

  return (
    <Sidebar collapsible="icon" {...props}>
      <SidebarHeader className="flex-row items-center justify-between border-b px-3 py-4 group-data-[collapsible=icon]:justify-center">
        <Link href="/dashboard" className="flex items-center transition-opacity hover:opacity-90 group-data-[collapsible=icon]:hidden">
          <Image src="/logo.png" alt="Autoyetu" width={130} height={38} className="h-auto max-h-9 w-auto object-contain" priority />
        </Link>
        <SidebarTrigger className="hidden md:flex shrink-0" />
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
```

---

## `frontend/components/base-handle.tsx`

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

## `frontend/components/base-node.tsx`

```tsx
import { cn } from "@/lib/utils";
import { forwardRef, type HTMLAttributes } from "react";
import { NodeStatus } from "./node-status-indicator";
import { CheckCircle2Icon, Loader2Icon, XCircleIcon } from "lucide-react";

interface BaseNodeProps extends HTMLAttributes<HTMLDivElement> {
  status?: NodeStatus;
}

export const BaseNode = forwardRef<HTMLDivElement, BaseNodeProps>(
  ({ className, status, children, ...props }, ref) => (
    <div
      ref={ref}
      className={cn(
        "relative rounded-sm border border-muted-foreground bg-card text-card-foreground hover:bg-accent",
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

## `frontend/components/entity-components.tsx`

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

## `frontend/components/node-status-indicator.tsx`

```tsx
import { type ReactNode } from "react";
import { LoaderCircle } from "lucide-react";

import { cn } from "@/lib/utils";

export type NodeStatus = "loading" | "success" | "error" | "initial";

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
    default:
      return <>{children}</>;
  }
};
```

---

## `frontend/components/not-found.tsx`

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

## `frontend/components/placeholder-node.tsx`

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

## `frontend/components/providers.tsx`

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

## `frontend/features/auth/actions/auth.actions.ts`

```typescript
"use server";

import { cookies } from "next/headers";
import { fetchApi } from "@/lib/api";
import { LoginFormValues, RegisterFormValues } from "../schemas/auth.schema";

export async function loginAction(data: LoginFormValues) {
  try {
    const res = await fetchApi("/auth/login", {
      method: "POST",
      body: JSON.stringify(data),
    });

    if (res.token) {
      const cookieStore = await cookies();
      cookieStore.set("token", res.token, {
        httpOnly: true,
        secure: process.env.NODE_ENV === "production",
        sameSite: "lax",
        path: "/",
        maxAge: 60 * 60 * 24, // 1 day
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
      const cookieStore = await cookies();
      cookieStore.set("token", res.token, {
        httpOnly: true,
        secure: process.env.NODE_ENV === "production",
        sameSite: "lax",
        path: "/",
        maxAge: 60 * 60 * 24, // 1 day
      });
      return { success: true, user: res.user };
    }

    return { success: false, error: "Falha ao receber token" };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function logoutAction() {
  const cookieStore = await cookies();
  cookieStore.delete("token");
}
```

---

## `frontend/features/auth/actions/get-ws-token.ts`

```typescript
"use server";

import { cookies } from "next/headers";

export async function getWsToken(): Promise<string | null> {
  const cookieStore = await cookies();
  return cookieStore.get("token")?.value || null;
}
```

---

## `frontend/features/auth/components/login-form.tsx`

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

## `frontend/features/auth/components/register-form.tsx`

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

## `frontend/features/auth/schemas/auth.schema.ts`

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

## `frontend/features/credentials/actions/credential.actions.ts`

```typescript
"use server";

import { fetchApi } from "@/lib/api";
import { revalidatePath } from "next/cache";

export async function listCredentialsAction() {
  try {
    const res = await fetchApi("/credentials", { cache: "no-store" });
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
    
    revalidatePath("/credentials");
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
    
    revalidatePath("/credentials");
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function deleteCredentialAction(id: string) {
  try {
    await fetchApi(`/credentials/${id}`, {
      method: "DELETE",
    });
    
    revalidatePath("/credentials");
    return { success: true };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function getDecryptedCredentialAction(id: string) {
  try {
    const res = await fetchApi(`/credentials/${id}`, {
      cache: "no-store",
    });
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}
```

---

## `frontend/features/credentials/components/create-credential-modal.tsx`

```tsx
"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";
import { KeyRound, Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { createCredentialAction } from "../actions/credential.actions";

export function CreateCredentialModal() {
  const [open, setOpen] = useState(false);
  const [isPending, startTransition] = useTransition();

  const [name, setName] = useState("");
  const [value, setValue] = useState("");
  const [type, setType] = useState("OPENAI");

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!name || !value) {
      toast.error("Preencha o nome e o valor da credencial");
      return;
    }

    startTransition(async () => {
      const res = await createCredentialAction({ name, value, type });
      if (res.success) {
        toast.success("Credencial armazenada e encriptada (AES-256) com sucesso");
        setOpen(false);
        setName("");
        setValue("");
        setType("OPENAI");
      } else {
        toast.error(res.error || "Falha ao criar credencial");
      }
    });
  };

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <Button onClick={() => setOpen(true)} className="gap-2 font-medium">
        <Plus className="w-4 h-4" />
        Nova Credencial
      </Button>
      <DialogContent className="sm:max-w-[425px]">
        <form onSubmit={handleSubmit}>
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <KeyRound className="w-5 h-5 text-primary" />
              Adicionar Credencial Encriptada
            </DialogTitle>
            <DialogDescription>
              As suas credenciais são encriptadas no servidor via AES-256-GCM.
            </DialogDescription>
          </DialogHeader>
          <div className="grid gap-4 py-4">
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
                className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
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
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setOpen(false)}>
              Cancelar
            </Button>
            <Button type="submit" disabled={isPending}>
              {isPending ? "A encriptar..." : "Guardar Credencial"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
```

---

## `frontend/features/credentials/components/credentials-table.tsx`

```tsx
"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";
import { KeyRound, Trash2, Eye, EyeOff } from "lucide-react";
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
import { deleteCredentialAction, getDecryptedCredentialAction } from "../actions/credential.actions";
import { Credential, CredentialListResponse } from "../types/credential.types";
import { CreateCredentialModal } from "./create-credential-modal";

interface CredentialsTableProps {
  data: CredentialListResponse | null;
}

export function CredentialsTable({ data }: CredentialsTableProps) {
  const [isPending, startTransition] = useTransition();
  const [credToDelete, setCredToDelete] = useState<string | null>(null);
  const [revealedCreds, setRevealedCreds] = useState<Record<string, string>>({});
  const [loadingReveals, setLoadingReveals] = useState<Record<string, boolean>>({});

  const handleDelete = (id: string) => {
    startTransition(async () => {
      const res = await deleteCredentialAction(id);
      if (res.success) {
        toast.success("Credencial eliminada com sucesso");
      } else {
        toast.error(res.error || "Erro ao eliminar credencial");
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
        <div>
          <h2 className="text-xl font-bold tracking-tight">As Minhas Credenciais</h2>
          <p className="text-sm text-muted-foreground">
            Gerencie chaves de API e segredos encriptados com segurança via AES-256-GCM.
          </p>
        </div>
        <CreateCredentialModal />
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
                  <TableCell className="font-medium py-4 px-6 flex items-center gap-2">
                    <KeyRound className="w-4 h-4 text-primary shrink-0" />
                    {cred.name}
                  </TableCell>
                  <TableCell className="py-4 px-6">
                    <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold bg-muted text-muted-foreground border">
                      {cred.type}
                    </span>
                  </TableCell>
                  <TableCell className="py-4 px-6 font-mono text-xs">
                    {revealedCreds[cred.id] ? (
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
                      <Button
                        variant="ghost"
                        size="icon"
                        onClick={() => toggleReveal(cred.id)}
                        disabled={loadingReveals[cred.id]}
                        className="h-8 w-8 rounded-lg text-muted-foreground hover:text-foreground"
                      >
                        {revealedCreds[cred.id] ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                        <span className="sr-only">Revelar</span>
                      </Button>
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
            <AlertDialogTitle>Eliminar Credencial?</AlertDialogTitle>
            <AlertDialogDescription>
              Esta ação removerá a chave encriptada permanentemente. Workflows que dependem desta credencial falharão.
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
    </div>
  );
}
```

---

## `frontend/features/credentials/types/credential.types.ts`

```typescript
export interface Credential {
  id: string;
  name: string;
  value: string;
  type: string;
  user_id: number;
  created_at: string;
  updated_at: string;
}

export interface CredentialListResponse {
  credentials: Credential[];
}
```

---

## `frontend/features/custom-nodes/actions/custom-node.actions.ts`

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
```

---

## `frontend/features/custom-nodes/components/custom-node-editor.tsx`

```tsx
"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { CustomNode, CustomNodeType } from "../types/custom-node.types";
import { useCreateCustomNode, useUpdateCustomNode } from "../hooks/use-custom-nodes";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { toast } from "sonner";
import { ArrowLeftIcon, SaveIcon } from "lucide-react";
import { NodeDescriptor } from "@/features/editor/types/node-descriptor.types";
import Editor from "@monaco-editor/react";

interface CustomNodeEditorProps {
  initialData?: CustomNode;
  isNew?: boolean;
}

const DEFAULT_DESCRIPTOR: NodeDescriptor = {
  type: "CUSTOM_NODE",
  displayName: "My Custom Node",
  description: "A custom integration",
  icon: "globe",
  category: "action",
  version: 1,
  inputs: [{ name: "main", type: "main" }],
  outputs: [{ name: "main", type: "main" }],
  credentials: [],
  properties: [],
  defaults: {},
};

export const CustomNodeEditor = ({ initialData, isNew = false }: CustomNodeEditorProps) => {
  const router = useRouter();
  const createMutation = useCreateCustomNode();
  const updateMutation = useUpdateCustomNode();

  const [name, setName] = useState(initialData?.name || "");
  const [type, setType] = useState<CustomNodeType>(initialData?.type || "HTTP");
  const [isPublic, setIsPublic] = useState(initialData?.is_public || false);
  
  // JSON state for raw editing of descriptor and config for now
  // In a full visual builder, these would be managed by a drag&drop UI
  const [descriptorJson, setDescriptorJson] = useState(
    JSON.stringify(initialData?.descriptor || DEFAULT_DESCRIPTOR, null, 2)
  );
  
  const [configJson, setConfigJson] = useState(
    JSON.stringify(initialData?.execution_config || { url: "https://api.example.com", method: "GET" }, null, 2)
  );

  const handleSave = () => {
    if (!name) {
      toast.error("O nome é obrigatório");
      return;
    }

    let parsedDescriptor, parsedConfig;
    try {
      parsedDescriptor = JSON.parse(descriptorJson);
      // Ensure type matches for registry uniqueness
      if (isNew && parsedDescriptor.type === "CUSTOM_NODE") {
        parsedDescriptor.type = `CUSTOM_${name.toUpperCase().replace(/\s+/g, "_")}`;
      }
    } catch (e) {
      toast.error("Descriptor JSON inválido");
      return;
    }

    try {
      parsedConfig = JSON.parse(configJson);
    } catch (e) {
      toast.error("Execution Config JSON inválido");
      return;
    }

    const payload = {
      name,
      type,
      is_public: isPublic,
      descriptor: parsedDescriptor,
      execution_config: parsedConfig,
    };

    if (isNew) {
      createMutation.mutate(payload, {
        onSuccess: () => {
          toast.success("Custom node criado com sucesso");
          router.push("/custom-nodes");
        },
        onError: (err) => toast.error(`Erro: ${err.message}`),
      });
    } else {
      updateMutation.mutate(
        { id: initialData!.id, data: payload },
        {
          onSuccess: () => {
            toast.success("Custom node guardado com sucesso");
            router.push("/custom-nodes");
          },
          onError: (err) => toast.error(`Erro: ${err.message}`),
        }
      );
    }
  };

  return (
    <div className="flex flex-col h-full overflow-hidden bg-background">
      <div className="flex items-center justify-between p-4 border-b shrink-0 bg-card">
        <div className="flex items-center gap-4">
          <Button variant="ghost" size="icon" onClick={() => router.push("/custom-nodes")}>
            <ArrowLeftIcon size={18} />
          </Button>
          <h1 className="text-xl font-semibold">
            {isNew ? "Novo Custom Node" : `Editar ${initialData?.name}`}
          </h1>
        </div>
        <div className="flex items-center gap-4">
          <div className="flex items-center gap-2">
            <Label htmlFor="public-toggle" className="text-sm">Público</Label>
            <Switch id="public-toggle" checked={isPublic} onCheckedChange={setIsPublic} />
          </div>
          <Button onClick={handleSave} disabled={createMutation.isPending || updateMutation.isPending} className="gap-2">
            <SaveIcon size={16} />
            Guardar
          </Button>
        </div>
      </div>

      <div className="flex-1 overflow-auto p-6">
        <div className="max-w-5xl mx-auto space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>Detalhes Básicos</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-2">
                <Label>Nome da Integração</Label>
                <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="Ex: GitHub Get Repo" />
              </div>
              <div className="space-y-2">
                <Label>Tipo de Execução</Label>
                <div className="flex gap-4">
                  <div
                    className={`border rounded-lg p-4 cursor-pointer flex-1 flex flex-col gap-1 ${type === "HTTP" ? "border-primary bg-primary/5" : "hover:border-primary/50"}`}
                    onClick={() => setType("HTTP")}
                  >
                    <div className="font-semibold text-sm">HTTP Request</div>
                    <div className="text-xs text-muted-foreground">Mapeia propriedades para uma chamada API.</div>
                  </div>
                  <div
                    className={`border rounded-lg p-4 cursor-pointer flex-1 flex flex-col gap-1 ${type === "EXPR" ? "border-primary bg-primary/5" : "hover:border-primary/50"}`}
                    onClick={() => setType("EXPR")}
                  >
                    <div className="font-semibold text-sm">Expressão Go (expr)</div>
                    <div className="text-xs text-muted-foreground">Executa script expr para transformação.</div>
                  </div>
                </div>
              </div>
            </CardContent>
          </Card>

          <Tabs defaultValue="descriptor" className="w-full">
            <TabsList className="grid w-full grid-cols-2">
              <TabsTrigger value="descriptor">Node Descriptor (UI)</TabsTrigger>
              <TabsTrigger value="config">Execution Config</TabsTrigger>
            </TabsList>
            
            <TabsContent value="descriptor" className="mt-4">
              <Card>
                <CardHeader>
                  <CardTitle className="text-base">Configuração do Formulário</CardTitle>
                  <p className="text-sm text-muted-foreground">
                    Defina como este nó aparece no editor visual (JSON format).
                  </p>
                </CardHeader>
                <CardContent>
                  <div className="h-[400px] border rounded-md overflow-hidden">
                    <Editor
                      height="100%"
                      defaultLanguage="json"
                      value={descriptorJson}
                      onChange={(value) => setDescriptorJson(value || "")}
                      theme="vs-dark"
                      options={{ minimap: { enabled: false }, formatOnPaste: true }}
                    />
                  </div>
                </CardContent>
              </Card>
            </TabsContent>
            
            <TabsContent value="config" className="mt-4">
              <Card>
                <CardHeader>
                  <CardTitle className="text-base">Configuração Base</CardTitle>
                  <p className="text-sm text-muted-foreground">
                    {type === "HTTP" 
                      ? "Variáveis base para o HTTP request (fundidas com o input do utilizador)." 
                      : "Script de expressão a executar."}
                  </p>
                </CardHeader>
                <CardContent>
                  <div className="h-[400px] border rounded-md overflow-hidden">
                    <Editor
                      height="100%"
                      defaultLanguage="json"
                      value={configJson}
                      onChange={(value) => setConfigJson(value || "")}
                      theme="vs-dark"
                      options={{ minimap: { enabled: false }, formatOnPaste: true }}
                    />
                  </div>
                </CardContent>
              </Card>
            </TabsContent>
          </Tabs>
        </div>
      </div>
    </div>
  );
};
```

---

## `frontend/features/custom-nodes/hooks/use-custom-nodes.ts`

```typescript
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { getCustomNodes, getCustomNode, createCustomNode, updateCustomNode, deleteCustomNode } from "../actions/custom-node.actions";
import { CustomNode } from "../types/custom-node.types";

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
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["custom-nodes"] });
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

## `frontend/features/custom-nodes/types/custom-node.types.ts`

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
  is_public: boolean;
  created_at: string;
  updated_at: string;
}
```

---

## `frontend/features/editor/components/add-new-node.tsx`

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

## `frontend/features/editor/components/dynamic-node-form.tsx`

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
import { ExpressionEditorModal } from "./expression-editor-modal";
import { useWorkflows } from "@/features/workflows/hooks/use-workflows";
import { Workflow } from "@/features/workflows/types/workflow.types";

interface DynamicNodeFormProps {
  descriptor: NodeDescriptor;
  values: Record<string, any>;
  onChange: (values: Record<string, any>) => void;
  onSubmit?: () => void;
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
      onSubmit={(e) => {
        e.preventDefault();
        onSubmit?.();
      }}
      className="space-y-4"
    >
      {descriptor.properties.map((prop) => (
        <PropertyField
          key={prop.name}
          property={prop}
          value={values[prop.name]}
          allValues={values}
          onChange={(val) => handleChange(prop.name, val)}
          credentials={credentials}
        />
      ))}
      {onSubmit && (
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
}

function PropertyField({
  property,
  value,
  allValues,
  onChange,
  credentials,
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
          onChange={(e) => onChange(e.target.value)}
          placeholder={property.placeholder}
          rows={property.typeOptions.rows as number}
          className="font-mono text-xs resize-y"
        />
      ) : (
        <Input
          value={value ?? property.default ?? ""}
          onChange={(e) => onChange(e.target.value)}
          placeholder={property.placeholder}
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
  const checked = value ?? property.default ?? false;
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
  const { data } = useWorkflows({ page: 1, limit: 100 });
  const currentValue = String(value ?? property.default ?? "");
  const workflows = data?.workflows ?? [];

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
            return (
              <SelectItem key={wf.id} value={wf.id} disabled={!isPublished}>
                {wf.name} (v{isPublished ? wf.active_version : wf.draft_version}
                ){!isPublished && " - Not published"}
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
      <FieldLabel>{property.displayName}</FieldLabel>
      <Select
        value={value || ""}
        onValueChange={(v) => onChange(v === "none" ? "" : v)}
      >
        <SelectTrigger className="w-full">
          <SelectValue placeholder="Select a credential" />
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

## `frontend/features/editor/components/editor-context-menu.tsx`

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
  type LucideIcon,
} from "lucide-react";
import { toast } from "sonner";
import { useNodeDescriptors } from "../hooks/use-node-descriptors";
import type { NodeDescriptor } from "../types/node-descriptor.types";

type MenuType = "canvas" | "node" | null;

const ICON_MAP: Record<string, LucideIcon> = {
  globe: GlobeIcon,
  "mouse-pointer": MousePointerIcon,
  webhook: WebhookIcon,
  "git-branch": GitBranchIcon,
  "git-commit": GitCommitIcon,
  repeat: RepeatIcon,
  "git-merge": GitMergeIcon,
  "git-pull-request": GitPullRequestIcon,
};

export const EditorContextMenu = () => {
  const [menuType, setMenuType] = useState<MenuType>(null);
  const [position, setPosition] = useState({ x: 0, y: 0 });
  const [selectedNode, setSelectedNode] = useState<Node | null>(null);
  const [isRenaming, setIsRenaming] = useState(false);
  const [newName, setNewName] = useState("");
  const menuRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const { getNodes, setNodes, addNodes, deleteElements, screenToFlowPosition } =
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

  useEffect(() => {
    (window as any).__editorContextMenu = {
      handleCanvasContextMenu,
      handleNodeContextMenu,
    };
    return () => {
      delete (window as any).__editorContextMenu;
    };
  }, [handleCanvasContextMenu, handleNodeContextMenu]);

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

      addNodes({
        id: crypto.randomUUID(),
        type: descriptor.type,
        position: flowPosition,
        data: { name: descriptor.displayName },
      });

      handleClose();
    },
    [position, screenToFlowPosition, addNodes, getNodes, descriptors, handleClose]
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
    const newNode = {
      ...selectedNode,
      id: crypto.randomUUID(),
      position: {
        x: selectedNode.position.x + 50,
        y: selectedNode.position.y + 50,
      },
      data: { ...selectedNode.data },
      selected: false,
    };
    addNodes(newNode);
    toast.success("Node duplicado");
    handleClose();
  }, [selectedNode, addNodes, handleClose]);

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
      {menuType === "canvas" && (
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
                onClick={() => addNodeToCanvas(desc)}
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

## `frontend/features/editor/components/editor-header.tsx`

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

export const EditorActions = ({ workflowId, initialData }: { workflowId: string, initialData?: Workflow }) => {
  const { data: workflow } = useSuspenseWorkflow(workflowId, initialData);
  const editor = useAtomValue(editorAtom);
  const nodes = useAtomValue(nodesAtom);
  const edges = useAtomValue(edgesAtom);
  const saveWorkflow = useUpdateWorkflow();
  const publishWorkflow = usePublishWorkflow();

  const [isScheduleOpen, setIsScheduleOpen] = useState(false);
  const [isWebhookOpen, setIsWebhookOpen] = useState(false);

  const hasManualTrigger = useMemo(() => {
    return nodes.some((node) => node.type === NodeType.MANUAL_TRIGGER);
  }, [nodes]);

  const isTriggerConnected = useMemo(() => {
    const triggerNode = nodes.find(
      (node) => node.type === NodeType.MANUAL_TRIGGER || node.type === NodeType.WEBHOOK_TRIGGER
    );
    if (!triggerNode) return false;
    return edges.some((edge) => edge.source === triggerNode.id);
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
    if (!hasManualTrigger) {
      return "Este workflow não tem um trigger manual. Adicione um Manual Trigger para executar.";
    }
    if (!isTriggerConnected) {
      return "O trigger não está conectado a nenhum node. Conecte o trigger a um node para executar.";
    }
    return undefined;
  };

  const isDisabled = !hasManualTrigger || !isTriggerConnected;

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

## `frontend/features/editor/components/editor-provider.tsx`

```tsx
"use client";

import { ReactFlowProvider } from "@xyflow/react";

export function EditorProvider({ children }: { children: React.ReactNode }) {
  return <ReactFlowProvider>{children}</ReactFlowProvider>;
}
```

---

## `frontend/features/editor/components/editor.tsx`

```tsx
"use client";

import "@xyflow/react/dist/style.css";
import { useSuspenseWorkflow } from "@/features/workflows/hooks/use-workflows";
import { Loader2Icon, AlertCircleIcon } from "lucide-react";
import { useCallback, useEffect, useMemo } from "react";
import { useAtom, useAtomValue, useSetAtom } from "jotai";
import { editorAtom, nodesAtom, edgesAtom } from "../store/atoms";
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
import { useNodeDescriptors } from "../hooks/use-node-descriptors";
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

  useWorkflowWebSocket();
  useKeyboardShortcuts(workflowId);

  // Build nodeTypes dynamically from descriptors
  const nodeTypes = useMemo(() => {
    if (!descriptors || descriptors.length === 0) return defaultNodeTypes;
    return buildNodeTypes(descriptors);
  }, [descriptors]);

  useEffect(() => {
    setNodes(mapWorkflowNodesToReactFlowNodes(workflow?.nodes));
    setEdges(mapWorkflowConnectionsToReactFlowEdges(workflow?.connections));
  }, [workflow?.nodes, workflow?.connections, setNodes, setEdges]);

  const onInit = useCallback(
    (instance: any) => {
      setEditor(instance);
    },
    [setEditor],
  );

  const onNodesChange = useCallback(
    (changes: NodeChange[]) =>
      setNodes((nodesSnapshot) => applyNodeChanges(changes, nodesSnapshot)),
    [setNodes],
  );
  const onEdgesChange = useCallback(
    (changes: EdgeChange[]) =>
      setEdges((edgesSnapshot) => applyEdgeChanges(changes, edgesSnapshot)),
    [setEdges],
  );
  const onConnect = useCallback(
    (params: Connection) =>
      setEdges((edgesSnapshot) => {
        const edgeStyleConfig = getEdgeLabelConfig(params.sourceHandle);
        const edgeParam = {
          ...params,
          type: "smart",
          ...edgeStyleConfig,
        };
        return addEdge(edgeParam, edgesSnapshot);
      }),
    [setEdges],
  );
  const hasManualTrigger = useMemo(() => {
    return nodes.some((node) => node.type === NodeType.MANUAL_TRIGGER);
  }, [nodes]);

  const onPaneContextMenu = useCallback(
    (event: MouseEvent | React.MouseEvent) => {
      const ctxMenu = (window as any).__editorContextMenu;
      if (ctxMenu) {
        ctxMenu.handleCanvasContextMenu(event);
      }
    },
    [],
  );

  const onNodeContextMenu = useCallback(
    (event: MouseEvent | React.MouseEvent, node: Node) => {
      const ctxMenu = (window as any).__editorContextMenu;
      if (ctxMenu) {
        ctxMenu.handleNodeContextMenu(event, node);
      }
    },
    [],
  );

  const edgeTypes = useMemo(() => ({ smart: SmartEdge }), []);

  return (
    <div className="w-full h-full flex-1 relative bg-slate-50/80 dark:bg-slate-950/80">
      <ReactFlow
        nodes={nodes}
        edges={edges}
        nodeTypes={nodeTypes}
        edgeTypes={edgeTypes}
        defaultEdgeOptions={{ type: "smart" }}
        onInit={onInit}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        onConnect={onConnect}
        onPaneContextMenu={onPaneContextMenu}
        onNodeContextMenu={onNodeContextMenu}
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
        {hasManualTrigger && (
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

## `frontend/features/editor/components/execute-workflow-button.tsx`

```tsx
"use client";

import { Button } from "@/components/ui/button";
import { Play, Loader2 } from "lucide-react";
import {
  useExecuteWorkflow,
  useUpdateWorkflow,
} from "@/features/workflows/hooks/use-workflows";
import { useAtomValue } from "jotai";
import { editorAtom, nodesAtom, edgesAtom } from "../store/atoms";
import { useState } from "react";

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
  const executeWorkflow = useExecuteWorkflow();
  const saveWorkflow = useUpdateWorkflow();
  const [showTooltip, setShowTooltip] = useState(false);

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
      // Se o save falhar, não executa
      return;
    }

    executeWorkflow.mutate({ id: workflowId });
  };

  const isPending = executeWorkflow.isPending || saveWorkflow.isPending;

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
          <Play className="size-4 fill-emerald-600 disabled:fill-muted-foreground" />
        )}
        Executar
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

## `frontend/features/editor/components/expression-editor-modal.tsx`

```tsx
"use client";

import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Textarea } from "@/components/ui/textarea";
import { useAtomValue } from "jotai";
import { nodeIODataAtom } from "../store/atoms";
import { Badge } from "@/components/ui/badge";
import { ScrollArea } from "@/components/ui/scroll-area";
import { ChevronRight, ChevronDown } from "lucide-react";
import { useState, useRef } from "react";
import { Button } from "@/components/ui/button";
import Editor, { useMonaco } from "@monaco-editor/react";

interface ExpressionEditorModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  value: string;
  onChange: (value: string) => void;
  title?: string;
}

// Recursive component to render a tree of variables
const VariableNode = ({ label, value, onSelect, depth = 0 }: { label: string, value: any, onSelect: (path: string) => void, depth?: number }) => {
  const [expanded, setExpanded] = useState(false);
  const isObject = value !== null && typeof value === "object" && !Array.isArray(value);
  const isArray = Array.isArray(value);
  const isExpandable = isObject || isArray;

  const handleSelect = (e: React.MouseEvent) => {
    e.stopPropagation();
    onSelect(label);
  };

  return (
    <div className="flex flex-col w-full text-sm font-mono" style={{ paddingLeft: `${depth * 12}px` }}>
      <div 
        className="flex items-center group py-1 px-2 hover:bg-muted/50 rounded-md cursor-pointer"
        onClick={() => isExpandable && setExpanded(!expanded)}
      >
        <span className="w-4 h-4 mr-1 flex items-center justify-center text-muted-foreground">
          {isExpandable && (expanded ? <ChevronDown size={14} /> : <ChevronRight size={14} />)}
        </span>
        <span className="text-primary truncate flex-1">{label.split('.').pop()}</span>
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

  const editorRef = useRef<any>(null);

  const handleAddVariable = (path: string) => {
    const expr = `{{ ${path} }}`;
    if (editorRef.current) {
      const selection = editorRef.current.getSelection();
      const id = { major: 1, minor: 1 };
      const op = { identifier: id, range: selection, text: expr, forceMoveMarkers: true };
      editorRef.current.executeEdits("my-source", [op]);
      editorRef.current.focus();
    } else {
      const newValue = value ? `${value} ${expr}` : expr;
      onChange(newValue);
    }
  };

  const handleEditorDidMount = (editor: any, monaco: any) => {
    editorRef.current = editor;
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="w-[95vw] md:max-w-4xl h-[90vh] md:h-[80vh] flex flex-col p-0 overflow-hidden gap-0">
        <DialogHeader className="p-4 border-b shrink-0">
          <DialogTitle className="flex items-center gap-2">
            {title}
            <Badge variant="secondary">Go Template</Badge>
          </DialogTitle>
        </DialogHeader>

        <div className="flex flex-col md:flex-row flex-1 overflow-hidden">
          {/* Left Sidebar: Variable Tree */}
          <div className="w-full md:w-1/3 border-b md:border-b-0 md:border-r bg-muted/20 flex flex-col h-[35%] md:h-full shrink-0">
            <div className="p-3 border-b text-xs font-semibold text-muted-foreground uppercase tracking-wider">
              Available Variables
            </div>
            <ScrollArea className="flex-1">
              <div className="p-2 flex flex-col gap-2">
                {Object.entries(ioData).length === 0 ? (
                  <div className="text-sm text-muted-foreground p-4 text-center">
                    No execution data available. Run the workflow once to see variables.
                  </div>
                ) : (
                  <div className="mb-2">
                    <div className="text-xs font-semibold text-muted-foreground px-2 mb-1">
                      Global Context
                    </div>
                    {(() => {
                      // Merge all outputs to form the final global context available to templates
                      const globalContext = Object.values(ioData).reduce((acc: any, data: any) => ({ ...acc, ...(data.output || {}) }), {});
                      return Object.keys(globalContext).length > 0 ? (
                        <VariableNode 
                          label="$" 
                          value={globalContext} 
                          onSelect={handleAddVariable} 
                        />
                      ) : (
                        <div className="text-xs text-muted-foreground px-2 py-1">No variables found in context.</div>
                      );
                    })()}
                  </div>
                )}
              </div>
            </ScrollArea>
          </div>

          {/* Right Area: Code Editor */}
          <div className="w-full md:w-2/3 flex flex-col p-4 bg-background flex-1 md:h-full min-h-0 overflow-y-auto">
            <div className="flex-1 flex flex-col gap-2">
              <label className="text-sm font-medium">Expression Code</label>
              <div className="flex-1 border rounded-md overflow-hidden">
                <Editor
                  height="100%"
                  defaultLanguage="go"
                  value={value}
                  onChange={(val) => onChange(val || "")}
                  onMount={handleEditorDidMount}
                  theme="vs-dark"
                  options={{
                    minimap: { enabled: false },
                    wordWrap: "on",
                    formatOnPaste: true,
                  }}
                />
              </div>
            </div>
            <div className="mt-4 shrink-0 bg-muted/30 p-4 rounded-lg border">
              <label className="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-2 block">
                Result Preview
              </label>
              <div className="font-mono text-sm min-h-[60px] text-muted-foreground">
                Preview not available yet... (Save to evaluate)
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

## `frontend/features/editor/components/node-io-panel.tsx`

```tsx
"use client";

import { useState } from "react";
import { CopyIcon, CheckIcon } from "lucide-react";
import { Button } from "@/components/ui/button";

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
  const [viewMode, setViewMode] = useState<ViewMode>("json");
  const [copied, setCopied] = useState(false);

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
        <Button variant="ghost" size="icon" onClick={handleCopy} className="h-8 w-8">
          {copied ? (
            <CheckIcon className="h-3.5 w-3.5 text-emerald-500" />
          ) : (
            <CopyIcon className="h-3.5 w-3.5" />
          )}
        </Button>
      </div>

      {/* JSON View */}
      {viewMode === "json" && (
        <pre className="p-3 bg-muted rounded-lg text-xs font-mono overflow-auto max-h-[60vh] whitespace-pre-wrap break-all">
          {jsonString}
        </pre>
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

## `frontend/features/editor/components/node-selector.tsx`

```tsx
"use client";

import { useReactFlow } from "@xyflow/react";
import { useCallback, useMemo } from "react";
import { toast } from "sonner";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet";
import { NodeType } from "@/features/workflows/types/workflow.types";
import { Separator } from "@/components/ui/separator";
import { useNodeDescriptors } from "../hooks/use-node-descriptors";
import type { NodeDescriptor } from "../types/node-descriptor.types";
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
  type LucideIcon,
} from "lucide-react";

// Map icon names from descriptors to Lucide icons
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
};

function getNodeIcon(
  descriptor: NodeDescriptor,
): React.ComponentType<{ className?: string }> | string {
  const icon = descriptor.icon;
  // If it starts with "/" it's a path to an SVG
  if (icon.startsWith("/")) return icon;
  // Try to find in icon map
  return ICON_MAP[icon] || GlobeIcon;
}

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
  const { setNodes, getNodes, screenToFlowPosition } = useReactFlow();
  const { data: descriptors } = useNodeDescriptors();

  const triggerDescriptors = useMemo(
    () => (descriptors ?? []).filter((d) => d.category === "trigger"),
    [descriptors],
  );
  const actionDescriptors = useMemo(
    () => (descriptors ?? []).filter((d) => d.category === "action"),
    [descriptors],
  );
  const flowDescriptors = useMemo(
    () => (descriptors ?? []).filter((d) => d.category === "flow"),
    [descriptors],
  );
  const transformDescriptors = useMemo(
    () => (descriptors ?? []).filter((d) => d.category === "transform"),
    [descriptors],
  );

  const handleNodeSelect = useCallback(
    (descriptor: NodeDescriptor) => {
      // Prevent adding a trigger if one already exists
      if (descriptor.category === "trigger") {
        const nodes = getNodes();
        const hasTrigger = nodes.some(
          (node) =>
            node.type === NodeType.MANUAL_TRIGGER ||
            node.type === NodeType.WEBHOOK_TRIGGER ||
            (descriptors ?? []).some(
              (d) => d.category === "trigger" && d.type === node.type,
            ),
        );
        if (hasTrigger) {
          toast.error("Only one trigger is allowed per workflow");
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

        const newNode = {
          id: crypto.randomUUID(),
          data: { name: descriptor.displayName },
          position: flowPosition,
          type: descriptor.type,
        };

        if (hasInitialTrigger) {
          return [newNode];
        }

        return [...nodes, newNode];
      });

      onOpenChange(false);
    },
    [setNodes, getNodes, onOpenChange, screenToFlowPosition, descriptors],
  );

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetTrigger render={children as React.ReactElement} />
      <SheetContent side="right" className="w-full sm:max-w-md overflow-y-auto">
        <SheetHeader>
          <SheetTitle>What triggers this workflow?</SheetTitle>
          <SheetDescription>
            A trigger is a step that starts your workflow.
          </SheetDescription>
        </SheetHeader>

        {/* Triggers */}
        <div>
          {triggerDescriptors.map((desc) => (
            <NodeTypeItem
              key={desc.type}
              descriptor={desc}
              onClick={() => handleNodeSelect(desc)}
            />
          ))}
        </div>

        <Separator />

        {/* Actions */}
        <SheetHeader className="mt-2">
          <SheetTitle>Actions</SheetTitle>
          <SheetDescription>
            Add an action to execute after the trigger.
          </SheetDescription>
        </SheetHeader>
        <div>
          {actionDescriptors.map((desc) => (
            <NodeTypeItem
              key={desc.type}
              descriptor={desc}
              onClick={() => handleNodeSelect(desc)}
            />
          ))}
        </div>

        {flowDescriptors.length > 0 && (
          <>
            <Separator />
            <SheetHeader className="mt-2">
              <SheetTitle>Flow Control</SheetTitle>
              <SheetDescription>
                Manage the execution flow (If, Switch, Loop, etc).
              </SheetDescription>
            </SheetHeader>
            <div>
              {flowDescriptors.map((desc) => (
                <NodeTypeItem
                  key={desc.type}
                  descriptor={desc}
                  onClick={() => handleNodeSelect(desc)}
                />
              ))}
            </div>
          </>
        )}

        {transformDescriptors.length > 0 && (
          <>
            <Separator />
            <SheetHeader className="mt-2">
              <SheetTitle>Data Transformation</SheetTitle>
              <SheetDescription>
                Transform and parse data formats.
              </SheetDescription>
            </SheetHeader>
            <div>
              {transformDescriptors.map((desc) => (
                <NodeTypeItem
                  key={desc.type}
                  descriptor={desc}
                  onClick={() => handleNodeSelect(desc)}
                />
              ))}
            </div>
          </>
        )}
      </SheetContent>
    </Sheet>
  );
}

// ── Single Node Type Item ──────────────────────────────────────

function NodeTypeItem({
  descriptor,
  onClick,
}: {
  descriptor: NodeDescriptor;
  onClick: () => void;
}) {
  const Icon = getNodeIcon(descriptor);
  const isComingSoon = descriptor.comingSoon;

  return (
    <div
      className={`w-full justify-start h-auto py-5 px-4 rounded-none border-l-2 border-transparent hover:border-l-primary transition-colors ${
        isComingSoon
          ? "opacity-50 cursor-not-allowed"
          : "cursor-pointer"
      }`}
      onClick={isComingSoon ? undefined : onClick}
    >
      <div className="flex items-center gap-6 w-full overflow-hidden">
        {typeof Icon === "string" ? (
          <img
            src={Icon}
            alt={descriptor.displayName}
            className="size-5 object-contain rounded-sm"
          />
        ) : (
          <Icon className="size-5" />
        )}
        <div className="flex flex-col items-start text-left">
          <span className="font-medium text-sm">
            {descriptor.displayName}
            {isComingSoon && (
              <span className="ml-2 text-[10px] font-semibold uppercase bg-muted text-muted-foreground px-1.5 py-0.5 rounded">
                Soon
              </span>
            )}
          </span>
          <span className="text-xs text-muted-foreground">
            {descriptor.description}
          </span>
        </div>
      </div>
    </div>
  );
}
```

---

## `frontend/features/editor/components/node-settings-panel.tsx`

```tsx
"use client";

import { useCallback, useState } from "react";
import { useReactFlow } from "@xyflow/react";
import { useAtomValue } from "jotai";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import { DynamicNodeForm } from "./dynamic-node-form";
import { NodeIOPanel } from "./node-io-panel";
import type { NodeDescriptor } from "../types/node-descriptor.types";
import { nodeIODataAtom } from "../store/atoms";

interface NodeSettingsPanelProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  nodeId: string;
  descriptor: NodeDescriptor;
}

type TabId = "settings" | "input" | "output";

/**
 * NodeSettingsPanel — Right drawer with tabs for Settings, Input, and Output.
 * Settings tab renders the DynamicNodeForm from the descriptor.
 * Input/Output tabs show the I/O data from the last execution.
 */
export function NodeSettingsPanel({
  open,
  onOpenChange,
  nodeId,
  descriptor,
}: NodeSettingsPanelProps) {
  const { setNodes, getNode } = useReactFlow();
  const [activeTab, setActiveTab] = useState<TabId>("settings");
  const nodeIOData = useAtomValue(nodeIODataAtom);

  const node = getNode(nodeId);
  const nodeData = (node?.data ?? {}) as Record<string, any>;

  const handleValuesChange = useCallback(
    (newValues: Record<string, any>) => {
      setNodes((nodes) =>
        nodes.map((n) => {
          if (n.id === nodeId) {
            return {
              ...n,
              data: { ...n.data, ...newValues },
            };
          }
          return n;
        }),
      );
    },
    [nodeId, setNodes],
  );

  const handleSubmit = useCallback(() => {
    onOpenChange(false);
  }, [onOpenChange]);

  const ioData = nodeIOData[nodeId];

  const tabs: { id: TabId; label: string; badge?: number }[] = [
    { id: "settings", label: "Settings" },
    {
      id: "input",
      label: "Input",
      badge: ioData?.input ? 1 : undefined,
    },
    {
      id: "output",
      label: "Output",
      badge: ioData?.output ? 1 : undefined,
    },
  ];

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent side="right" className="w-[100vw] sm:max-w-xl md:max-w-2xl h-full flex flex-col p-0 overflow-hidden gap-0">
        <SheetHeader className="p-6 md:p-8 pb-4 shrink-0 border-b">
          <SheetTitle className="text-xl font-bold">{descriptor.displayName}</SheetTitle>
          <SheetDescription className="text-sm mt-1">{descriptor.description}</SheetDescription>
        </SheetHeader>

        {/* Tabs */}
        <div className="flex border-b px-6 md:px-8 bg-muted/10 overflow-x-auto flex-nowrap whitespace-nowrap scrollbar-none shrink-0">
          {tabs.map((tab) => (
            <button
              key={tab.id}
              type="button"
              onClick={() => setActiveTab(tab.id)}
              className={`px-4 py-3 text-sm font-medium border-b-2 transition-colors cursor-pointer shrink-0 ${
                activeTab === tab.id
                  ? "border-primary text-primary"
                  : "border-transparent text-muted-foreground hover:text-foreground"
              }`}
            >
              {tab.label}
              {tab.badge && (
                <span className="ml-1.5 inline-flex items-center justify-center h-4 w-4 text-[10px] font-bold bg-primary/10 text-primary rounded-full">
                  {tab.badge}
                </span>
              )}
            </button>
          ))}
        </div>

        {/* Tab Content */}
        <div className="flex-1 overflow-y-auto p-6 md:p-8">
          {activeTab === "settings" && (
            <DynamicNodeForm
              descriptor={descriptor}
              values={nodeData}
              onChange={handleValuesChange}
              onSubmit={handleSubmit}
            />
          )}
          {activeTab === "input" && (
            <NodeIOPanel
              data={ioData?.input}
              emptyMessage="No input data yet. Execute the workflow to see input data for this node."
            />
          )}
          {activeTab === "output" && (
            <NodeIOPanel
              data={ioData?.output}
              emptyMessage="No output data yet. Execute the workflow to see output data for this node."
            />
          )}
        </div>
      </SheetContent>
    </Sheet>
  );
}
```

---

## `frontend/features/editor/components/nodes/generic-node.tsx`

```tsx
"use client";

import { type NodeProps } from "@xyflow/react";
import { memo, useState, useMemo } from "react";
import { BaseExecutionNode } from "@/features/executions/components/base-execution-node";
import { BaseTriggerNode } from "@/features/triggers/components/base-trigger-node";
import { NodeStatus } from "@/components/node-status-indicator";
import { NodeSettingsPanel } from "../node-settings-panel";
import type { NodeDescriptor } from "../../types/node-descriptor.types";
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
            workflowId={props.id}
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
          outputs={descriptor.outputs}
          onSettings={handleOpenSettings}
          onDoubleClick={handleOpenSettings}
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

## `frontend/features/editor/components/nodes/initial-node.tsx`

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

## `frontend/features/editor/components/nodes/node_wrapper.tsx`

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

## `frontend/features/editor/components/smart-edge.tsx`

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

      // Ponto médio real no canvas (não só o midpoint da curva na tela)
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
      <BaseEdge
        id={id}
        path={edgePath}
        markerEnd={markerEnd}
        style={{
          ...style,
          stroke: isActive ? activeColor : baseColor,
          strokeWidth,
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

## `frontend/features/editor/components/webhook-info-dialog.tsx`

```tsx
"use client";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Webhook, Copy, Check, Eye, EyeOff, KeyRound, Loader2, RefreshCw } from "lucide-react";
import { useState, useTransition } from "react";
import { toast } from "sonner";
import { Workflow } from "../../workflows/types/workflow.types";
import { regenerateWebhookSecretAction } from "../../workflows/actions/webhook.actions";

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
  const [copiedUrl, setCopiedUrl] = useState(false);
  const [copiedCurl, setCopiedCurl] = useState(false);
  const [copiedSecret, setCopiedSecret] = useState(false);
  const [showSecret, setShowSecret] = useState(false);
  const [isPending, startTransition] = useTransition();

  const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";
  const webhookUrl = `${API_BASE}/api/webhooks/${workflow.id}`;
  
  // O tipo de workflow deve conter webhook_secret, mas se não vier usamos fallback
  const webhookSecret = (workflow as any).webhook_secret || "N/A";
  
  const curlExample = `curl -X POST ${webhookUrl} \\
  -H "Content-Type: application/json" \\
  -H "X-Autoyetu-Signature: <hmac-sha256-signature>" \\
  -d '{"key": "value"}'`;

  const handleCopy = (text: string, type: "url" | "curl" | "secret") => {
    navigator.clipboard.writeText(text);
    if (type === "url") {
      setCopiedUrl(true);
      setTimeout(() => setCopiedUrl(false), 2000);
      toast.success("URL copiado!");
    } else if (type === "secret") {
      setCopiedSecret(true);
      setTimeout(() => setCopiedSecret(false), 2000);
      toast.success("Segredo copiado!");
    } else {
      setCopiedCurl(true);
      setTimeout(() => setCopiedCurl(false), 2000);
      toast.success("Comando cURL copiado!");
    }
  };

  const handleRegenerate = () => {
    if (!confirm("Tem a certeza que deseja regenerar o segredo? Todos os sistemas que enviam webhooks atualmente irão falhar com erro 401 até serem atualizados.")) {
      return;
    }
    
    startTransition(async () => {
      const res = await regenerateWebhookSecretAction(workflow.id);
      if (res.success) {
        toast.success("Segredo de Webhook regenerado com sucesso.");
      } else {
        toast.error(res.error || "Erro ao regenerar o segredo.");
      }
    });
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[650px] max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Webhook className="w-5 h-5 text-primary" />
            Informação e Segurança do Webhook
          </DialogTitle>
          <DialogDescription>
            Utilize este URL e o segredo de assinatura para acionar a execução deste workflow a partir de sistemas externos com segurança.
          </DialogDescription>
        </DialogHeader>

        <div className="grid gap-6 py-4">
          <div className="space-y-2">
            <Label>Webhook URL</Label>
            <div className="flex gap-2">
              <Input readOnly value={webhookUrl} className="font-mono text-xs bg-muted/50" />
              <Button
                variant="outline"
                size="icon"
                onClick={() => handleCopy(webhookUrl, "url")}
                className="shrink-0"
              >
                {copiedUrl ? <Check className="w-4 h-4 text-emerald-500" /> : <Copy className="w-4 h-4" />}
              </Button>
            </div>
          </div>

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
                <strong>Importante:</strong> Os pedidos para este webhook irão falhar com <code>401 Unauthorized</code> se não incluírem o cabeçalho <code>X-Autoyetu-Signature</code>.
              </p>
              <p>
                A assinatura deve ser um hash <strong>HMAC-SHA256</strong> do raw body do pedido, utilizando o segredo acima como chave, codificado em formato <strong>hexadecimal</strong>.
              </p>
            </div>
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
          
          <div className="space-y-2">
            <Label>Exemplo NodeJS (Assinatura HMAC)</Label>
            <div className="relative">
              <pre className="bg-muted p-4 rounded-lg font-mono text-xs overflow-x-auto text-muted-foreground border">
{`const crypto = require('crypto');

const payload = JSON.stringify({ key: "value" });
const secret = "${showSecret ? webhookSecret : 'SEU_SEGREDO_AQUI'}";

const signature = crypto
  .createHmac('sha256', secret)
  .update(payload)
  .digest('hex');

console.log("X-Autoyetu-Signature:", signature);`}
              </pre>
            </div>
          </div>

        </div>
      </DialogContent>
    </Dialog>
  );
}
```

---

## `frontend/features/editor/components/workflow-import-export.tsx`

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

## `frontend/features/editor/config/node-types.tsx`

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
export function buildNodeTypes(descriptors: NodeDescriptor[]): NodeTypes {
  const types: Record<string, React.ComponentType<any>> = {
    INITIAL: InitialNode,
  };
  for (const desc of descriptors) {
    types[desc.type] = createGenericNode(desc);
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

## `frontend/features/editor/hooks/use-keyboard-shortcuts.ts`

```typescript
"use client";

import { useEffect, useCallback } from "react";
import { useAtomValue } from "jotai";
import { useReactFlow } from "@xyflow/react";
import { nodesAtom, edgesAtom } from "../store/atoms";
import { useUpdateWorkflow } from "@/features/workflows/hooks/use-workflows";
import { toast } from "sonner";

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

      const newNodes = clipboardData.nodes.map((node: any) => ({
        ...node,
        id: crypto.randomUUID(),
        position: {
          x: node.position.x + 50,
          y: node.position.y + 50,
        },
        selected: false,
      }));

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
  }, [addNodes, addEdges]);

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
    const handleKeyDown = (e: KeyboardEvent) => {
      // Ignorar se estiver num input/textarea
      const target = e.target as HTMLElement;
      if (
        target.tagName === "INPUT" ||
        target.tagName === "TEXTAREA" ||
        target.isContentEditable
      ) {
        return;
      }

      const isCtrl = e.ctrlKey || e.metaKey;

      if (isCtrl && e.key === "s") {
        e.preventDefault();
        handleSave();
      } else if (isCtrl && e.key === "c") {
        e.preventDefault();
        handleCopy();
      } else if (isCtrl && e.key === "v") {
        e.preventDefault();
        handlePaste();
      } else if (isCtrl && e.key === "a") {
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

## `frontend/features/editor/hooks/use-node-descriptors.ts`

```typescript
"use client";

import { useSuspenseQuery } from "@tanstack/react-query";
import { clientFetchApi } from "@/lib/client-api";
import type {
  NodeDescriptor,
  NodeTypesResponse,
} from "../types/node-descriptor.types";

/**
 * Fetches all node type descriptors from the backend.
 * Uses React Query with a long staleTime since descriptors rarely change at runtime.
 */
export function useNodeDescriptors() {
  return useSuspenseQuery<NodeDescriptor[]>({
    queryKey: ["node-types"],
    queryFn: async () => {
      const res = (await clientFetchApi("/node-types")) as NodeTypesResponse;
      return res.nodeTypes ?? [];
    },
    staleTime: 5 * 60 * 1000, // 5 minutes — descriptors don't change at runtime
  });
}

/**
 * Returns descriptors grouped by category: { trigger: [...], action: [...], transform: [...] }
 */
export function useNodeDescriptorsGrouped() {
  return useSuspenseQuery<Record<string, NodeDescriptor[]>>({
    queryKey: ["node-types-grouped"],
    queryFn: async () => {
      const res = (await clientFetchApi("/node-types")) as NodeTypesResponse;
      return res.grouped ?? {};
    },
    staleTime: 5 * 60 * 1000,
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

## `frontend/features/editor/hooks/use-workflow-websocket.ts`

```typescript
"use client";

import { useEffect, useRef, useCallback } from "react";
import { useAtom } from "jotai";
import { nodesAtom, edgesAtom, nodeIODataAtom } from "../store/atoms";
import { NodeStatus } from "@/components/node-status-indicator";
import { getWsToken } from "@/features/auth/actions/get-ws-token";

const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";
const WS_BASE = API_BASE.replace(/^http/, "ws");

interface WsEvent {
  type: string;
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
  const wsRef = useRef<WebSocket | null>(null);
  const reconnectTimeoutRef = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const reconnectAttempts = useRef(0);
  const maxReconnectAttempts = 5;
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
    // Clear I/O data for new execution
    setNodeIOData({});
  }, [setNodes, setEdges, setNodeIOData]);

  const connect = useCallback(async () => {
    const token = await getWsToken();
    if (!token) return;

    // Backend uses message-based auth: connect without token in URL,
    // then send the JWT as the first message after connection opens.
    const url = `${WS_BASE}/api/ws`;
    const ws = new WebSocket(url);
    wsRef.current = ws;
    let isAuthenticated = false;

    ws.onopen = () => {
      reconnectAttempts.current = 0;
      executionStartedRef.current = false;
      // Send JWT token as the first message for authentication
      // Backend expects this within 5 seconds of connection
      ws.send(token);
      isAuthenticated = true;
    };

    ws.onmessage = (event) => {
      if (!isAuthenticated) return;
      try {
        const data: WsEvent = JSON.parse(event.data);
        handleMessage(data);
      } catch {
        // ignore malformed messages
      }
    };

    ws.onclose = () => {
      wsRef.current = null;
      if (reconnectAttempts.current < maxReconnectAttempts) {
        const delay = Math.min(1000 * 2 ** reconnectAttempts.current, 30000);
        reconnectAttempts.current++;
        reconnectTimeoutRef.current = setTimeout(() => connect(), delay);
      }
    };

    ws.onerror = () => {
      ws.close();
    };
  }, []);

  const handleMessage = useCallback(
    (data: WsEvent) => {
      // ── Node status updates ──
      if (data.type === "node-status" && data.nodeId && data.status) {
        if (!executionStartedRef.current && data.status === "loading") {
          executionStartedRef.current = true;
          resetNodesToInitial();
        }

        const status = data.status as NodeStatus;

        setNodes((prev) =>
          prev.map((node) => {
            if (node.id === data.nodeId) {
              return {
                ...node,
                data: { ...node.data, status },
              };
            }
            return node;
          }),
        );

        setEdges((prev) =>
          prev.map((edge) => {
            if (status === "loading") {
              if (edge.target === data.nodeId) {
                return {
                  ...edge,
                  animated: true,
                  style: { ...edge.style, stroke: "#3b82f6", strokeWidth: 2 },
                };
              }
            }
            if (status === "success") {
              if (edge.target === data.nodeId) {
                return {
                  ...edge,
                  animated: false,
                  style: { ...edge.style, stroke: "#16a34a", strokeWidth: 2 },
                };
              }
            }
            if (status === "error") {
              if (edge.target === data.nodeId) {
                return {
                  ...edge,
                  animated: false,
                  style: { ...edge.style, stroke: "#dc2626", strokeWidth: 2 },
                };
              }
            }
            return edge;
          }),
        );
      }

      // ── Node Input data ──
      if (data.type === "node-input" && data.nodeId && data.data) {
        setNodeIOData((prev) => ({
          ...prev,
          [data.nodeId!]: {
            ...prev[data.nodeId!],
            input: data.data,
          },
        }));
      }

      // ── Node Output data ──
      if (data.type === "node-output" && data.nodeId && data.data) {
        setNodeIOData((prev) => ({
          ...prev,
          [data.nodeId!]: {
            ...prev[data.nodeId!],
            output: data.data,
          },
        }));
      }

      // ── Execution completed ──
      if (data.type === "execution-completed") {
        executionStartedRef.current = false;
        setEdges((prev) =>
          prev.map((edge) => ({
            ...edge,
            animated: false,
            style: {},
          })),
        );
      }
    },
    [setNodes, setEdges, setNodeIOData, resetNodesToInitial],
  );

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

## `frontend/features/editor/store/atoms.ts`

```typescript
import { atom } from "jotai";
import { Node, Edge } from "@xyflow/react";

export interface EditorInstance {
  getNodes: () => Node[];
  getEdges: () => Edge[];
}

export const editorAtom = atom<EditorInstance | null>(null);
export const nodesAtom = atom<Node[]>([]);
export const edgesAtom = atom<Edge[]>([]);

/** Per-node I/O data from the last execution, keyed by nodeId */
export const nodeIODataAtom = atom<
  Record<string, { input: any; output: any }>
>({});
```

---

## `frontend/features/editor/types/node-descriptor.types.ts`

```typescript
// Node Descriptor types — mirrors the backend Go types exactly.
// These are fetched from GET /api/node-types and used to dynamically render node UIs.

export interface NodeDescriptor {
  type: string;
  displayName: string;
  description: string;
  icon: string;
  category: "trigger" | "action" | "transform" | "flow";
  version: number;
  inputs: PortDef[];
  outputs: PortDef[];
  credentials?: CredentialRef[];
  properties: NodeProperty[];
  defaults?: Record<string, any>;
  comingSoon?: boolean;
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
  nodeTypes: NodeDescriptor[];
  grouped: Record<string, NodeDescriptor[]>;
}
```

---

## `frontend/features/executions/actions/execution.actions.ts`

```typescript
"use server";

import { fetchApi } from "@/lib/api";

export async function getExecutionAction(id: string) {
  try {
    const res = await fetchApi(`/executions/${id}`, {
      cache: "no-store",
    });
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function getExecutionLogsAction(id: string) {
  try {
    const res = await fetchApi(`/executions/${id}/logs`, {
      cache: "no-store",
    });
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

## `frontend/features/executions/components/base-execution-node.tsx`

```tsx
import { NodeProps, Position, useReactFlow } from "@xyflow/react";
import { LucideIcon } from "lucide-react";
import { memo, ReactNode, useCallback } from "react";
import { WorkflowNode } from "@/features/editor/components/nodes/node_wrapper";
import { BaseNode, BaseNodeContent } from "@/components/base-node";
import Image from "next/image";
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
  }: BaseExecutionNodeProps) => {
    const { setNodes, setEdges } = useReactFlow();

    const handleDelete = useCallback(() => {
      setNodes((nodes) => nodes.filter((node) => node.id !== id));
      setEdges((edges) =>
        edges.filter((edge) => edge.source !== id && edge.target !== id),
      );
    }, [id, setNodes, setEdges]);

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
            onDoubleClick={onDoubleClick}
            className="relative group"
          >
            <BaseNodeContent>
              {typeof Icon === "string" ? (
                <Image src={Icon} alt={name} width={16} height={16} />
              ) : (
                <Icon className="size-4 text-muted-foreground" />
              )}
              {children}
              {inputs.map((input, index) => (
                <BaseHandle
                  key={`input-${input.name}`}
                  id={input.name}
                  type="target"
                  position={Position.Left}
                  style={{
                    top:
                      inputs.length === 1
                        ? "50%"
                        : `${((index + 1) / (inputs.length + 1)) * 100}%`,
                  }}
                />
              ))}

              {outputs.map((output, index) => {
                const isError = output.name.toLowerCase() === "error";
                return (
                  <BaseHandle
                    key={`output-${output.name}`}
                    id={output.name}
                    type="source"
                    position={Position.Right}
                    className={isError ? "!bg-destructive border-destructive" : ""}
                    style={{
                      top:
                        outputs.length === 1
                          ? "50%"
                          : `${((index + 1) / (outputs.length + 1)) * 100}%`,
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

## `frontend/features/executions/components/execution-detail-client.tsx`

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

## `frontend/features/executions/components/execution-logs-viewer.tsx`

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
        <CardContent className="pt-4 grid grid-cols-1 md:grid-cols-3 gap-4 text-sm">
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

## `frontend/features/executions/components/executions-table.tsx`

```tsx
"use client";

import Link from "next/link";
import { useTransition, useState } from "react";
import { toast } from "sonner";
import { CheckCircle2, XCircle, Clock, PlayCircle, Eye, Play } from "lucide-react";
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
import { Execution, ExecutionListResponse } from "../types/execution.types";
import { PaginationControls } from "@/features/users/components/pagination-controls";
import { resumeExecutionAction } from "../actions/execution.actions";

interface ExecutionsTableProps {
  data: ExecutionListResponse | null;
}

export function ExecutionsTable({ data }: ExecutionsTableProps) {
  const [isPending, startTransition] = useTransition();
  const [executionToResume, setExecutionToResume] = useState<string | null>(null);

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

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-center gap-4">
        <div>
          <h2 className="text-xl font-bold tracking-tight">Histórico de Execuções</h2>
          <p className="text-sm text-muted-foreground">
            Acompanhe o estado de todas as execuções manuais e agendadas dos seus workflows.
          </p>
        </div>
      </div>

      <div className="border rounded-xl bg-card shadow-xs overflow-hidden">
        <Table>
          <TableHeader>
            <TableRow className="hover:bg-transparent">
              <TableHead className="py-4 px-6">ID da Execução</TableHead>
              <TableHead className="py-4 px-6">Workflow</TableHead>
              <TableHead className="py-4 px-6">Estado</TableHead>
              <TableHead className="py-4 px-6">Iniciado em</TableHead>
              <TableHead className="text-right py-4 px-6">Logs</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(!data || !data.executions || data.executions.length === 0) ? (
              <TableRow>
                <TableCell colSpan={5} className="text-center h-32 text-muted-foreground">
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

## `frontend/features/executions/components/http-request/dialog.tsx`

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
import { Button } from "@/components/ui/button";
import { Credential } from "@/features/credentials/types/credential.types";
import { listCredentialsAction } from "@/features/credentials/actions/credential.actions";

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
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[85vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>HTTP Request</DialogTitle>
          <DialogDescription>
            Configure settings for the HTTP Request node.
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={form.handleSubmit(handleSubmit)} className="mt-4">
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

## `frontend/features/executions/components/http-request/node.tsx`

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

## `frontend/features/executions/hooks/use-execution-logs.ts`

```typescript
"use client";

import { useEffect, useRef, useState, useCallback } from "react";
import { ExecutionLog } from "../types/execution.types";
import { getWsToken } from "@/features/auth/actions/get-ws-token";

const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";
const WS_BASE = API_BASE.replace(/^http/, "ws");

interface WsLogEvent {
  type: string;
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

  // Atualizar logs quando initialLogs mudar (ex: nova execucao)
  useEffect(() => {
    setLogs(initialLogs);
  }, [initialLogs]);

  const connect = useCallback(async () => {
    const token = await getWsToken();
    if (!token) return;

    const url = `${WS_BASE}/api/ws?token=${token}`;
    const ws = new WebSocket(url);
    wsRef.current = ws;

    ws.onopen = () => {
      reconnectAttempts.current = 0;
    };

    ws.onmessage = (event) => {
      try {
        const data: WsLogEvent = JSON.parse(event.data);
        if (data.type === "execution-log" && data.nodeId && data.status) {
          setLogs((prev) => {
            const existingIndex = prev.findIndex(
              (l) => l.node_id === data.nodeId && l.status === "running"
            );

            if (existingIndex >= 0) {
              // Atualizar log existente
              const updated = [...prev];
              updated[existingIndex] = {
                ...updated[existingIndex],
                status: data.status as ExecutionLog["status"],
                message: data.message || updated[existingIndex].message,
              };
              return updated;
            }

            // Criar novo log
            const newLog: ExecutionLog = {
              id: crypto.randomUUID(),
              execution_id: "",
              node_id: data.nodeId || "",
              node_type: "",
              node_name: "",
              step_order: data.step ? parseInt(data.step) : prev.length,
              status: data.status as ExecutionLog["status"],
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

    ws.onclose = () => {
      wsRef.current = null;
      if (reconnectAttempts.current < maxReconnectAttempts) {
        const delay = Math.min(1000 * 2 ** reconnectAttempts.current, 30000);
        reconnectAttempts.current++;
        reconnectTimeoutRef.current = setTimeout(() => connect(), delay);
      }
    };

    ws.onerror = () => {
      ws.close();
    };
  }, []);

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

## `frontend/features/executions/types/execution.types.ts`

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

## `frontend/features/schedules/actions/schedule.actions.ts`

```typescript
"use server";

import { fetchApi } from "@/lib/api";
import { revalidatePath } from "next/cache";

export async function createScheduleAction(workflowId: string, cronExpr: string) {
  try {
    const res = await fetchApi(`/workflows/${workflowId}/schedule`, {
      method: "POST",
      body: JSON.stringify({ cron_expr: cronExpr }),
    });

    revalidatePath("/schedules");
    revalidatePath(`/workflows/${workflowId}`);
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

    revalidatePath("/schedules");
    return { success: true };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}
```

---

## `frontend/features/schedules/components/schedule-dialog.tsx`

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

## `frontend/features/schedules/components/schedules-table.tsx`

```tsx
"use client";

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
import Link from "next/link";

interface SchedulesTableProps {
  data: ScheduleListResponse | null;
}

export function SchedulesTable({ data }: SchedulesTableProps) {
  const [isPending, startTransition] = useTransition();
  const [scheduleToDelete, setScheduleToDelete] = useState<string | null>(null);

  const handleDelete = (id: string) => {
    startTransition(async () => {
      const res = await deleteScheduleAction(id);
      if (res.success) {
        toast.success("Agendamento eliminado com sucesso");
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
                      href={`/workflows/${schedule.workflow_id}`}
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

## `frontend/features/schedules/types/schedule.types.ts`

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

## `frontend/features/triggers/components/base-trigger-node.tsx`

```tsx
import { NodeProps, Position, useReactFlow } from "@xyflow/react";
import { LucideIcon } from "lucide-react";
import { memo, ReactNode, useCallback } from "react";
import { WorkflowNode } from "@/features/editor/components/nodes/node_wrapper";
import { BaseNode, BaseNodeContent } from "@/components/base-node";
import Image from "next/image";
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
  }: BaseTriggerNodeProps) => {
    const { setNodes, setEdges } = useReactFlow();

    const handleDelete = useCallback(() => {
      setNodes((nodes) => nodes.filter((node) => node.id !== id));
      setEdges((edges) =>
        edges.filter((edge) => edge.source !== id && edge.target !== id),
      );
    }, [id, setNodes, setEdges]);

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
            onDoubleClick={onDoubleClick}
            className="rounded-l-2xl relative group"
          >
            <BaseNodeContent>
              {typeof Icon === "string" ? (
                <Image src={Icon} alt={name} width={16} height={16} />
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

## `frontend/features/triggers/components/dialog.tsx`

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

## `frontend/features/triggers/components/manual-trigger/node.tsx`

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

## `frontend/features/triggers/components/webhook-trigger/dialog.tsx`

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
import { CopyIcon, CheckIcon } from "lucide-react";
import { useState } from "react";

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

interface Props {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  workflowId: string;
}

export const WebhookTriggerDialog = ({
  open,
  onOpenChange,
  workflowId,
}: Props) => {
  const [copied, setCopied] = useState(false);

  const webhookUrl = `${API_BASE_URL}/api/webhooks/${workflowId}`;

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(webhookUrl);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // Fallback
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[85vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>Webhook Trigger</DialogTitle>
          <DialogDescription>
            Configure o webhook para acionar este workflow externamente.
          </DialogDescription>
        </DialogHeader>

        <div className="mt-4 space-y-4">
          <Field>
            <FieldLabel>Webhook URL</FieldLabel>
            <div className="flex gap-2 items-start">
              <div className="flex-1 min-w-0 p-2 bg-muted rounded border font-mono text-xs break-all">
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
              Envie uma requisição POST para esta URL para acionar o workflow.
            </FieldDescription>
          </Field>

          <div className="p-4 bg-muted/50 rounded-lg text-sm space-y-2">
            <p className="font-medium">Dados disponíveis no workflow:</p>
            <ul className="text-muted-foreground text-xs space-y-1 font-mono">
              <li>{"{{webhook.method}}"} - Método HTTP</li>
              <li>{"{{webhook.headers}}"} - Headers da requisição</li>
              <li>{"{{webhook.body}}"} - Body da requisição</li>
            </ul>
          </div>

          <div className="p-4 bg-muted/50 rounded-lg text-sm">
            <p className="font-medium mb-2">Exemplo de uso:</p>
            <pre className="text-xs text-muted-foreground font-mono overflow-x-auto whitespace-pre-wrap break-all">
{`curl -X POST ${webhookUrl} \\
  -H "Content-Type: application/json" \\
  -d '{"key": "value"}'`}
            </pre>
          </div>
        </div>

        <DialogFooter className="mt-6">
          <Button type="button" onClick={() => onOpenChange(false)}>
            Fechar
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
};
```

---

## `frontend/features/triggers/components/webhook-trigger/node.tsx`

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
      <WebhookTriggerDialog open={dialogOpen} onOpenChange={setDialogOpen} workflowId={props.id} />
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

## `frontend/features/users/actions/user.actions.ts`

```typescript
"use server";

import { fetchApi } from "@/lib/api";
import { revalidatePath } from "next/cache";

export async function createUserAction(data: { name: string; email: string; password?: string; role?: string }) {
  try {
    const res = await fetchApi("/admin/users", {
      method: "POST",
      body: JSON.stringify(data),
    });
    
    revalidatePath("/users");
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
    
    revalidatePath("/users");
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
    
    revalidatePath("/users");
    return { success: true };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}
```

---

## `frontend/features/users/components/create-user-modal.tsx`

```tsx
"use client";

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
  DialogTrigger,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { createUserAction } from "../actions/user.actions";

export function CreateUserModal() {
  const [open, setOpen] = useState(false);
  const [isPending, startTransition] = useTransition();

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

## `frontend/features/users/components/pagination-controls.tsx`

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

## `frontend/features/users/components/search-input.tsx`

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

## `frontend/features/users/components/users-skeleton.tsx`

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

## `frontend/features/users/components/users-table.tsx`

```tsx
"use client";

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

interface UsersTableProps {
  data: UserListResponse | null;
}

export function UsersTable({ data }: UsersTableProps) {
  const [isPending, startTransition] = useTransition();
  const [userToDelete, setUserToDelete] = useState<number | null>(null);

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

## `frontend/features/users/types/user.types.ts`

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

## `frontend/features/workflows/actions/webhook.actions.ts`

```typescript
"use server";

import { revalidatePath } from "next/cache";

/**
 * Regenerates the webhook secret for a given workflow.
 */
export async function regenerateWebhookSecretAction(workflowId: string) {
  try {
    const apiUrl = process.env.API_URL || "http://localhost:8080/api";
    
    const response = await fetch(`${apiUrl}/workflows/${workflowId}/webhook-secret`, {
      method: "PUT",
      headers: {
        "Content-Type": "application/json",
      },
    });

    if (!response.ok) {
      const errorText = await response.text();
      return { success: false, error: errorText || "Falha ao regenerar o secret" };
    }

    const data = await response.json();
    revalidatePath("/workflows");
    revalidatePath(`/workflows/${workflowId}`);
    return { success: true, secret: data.webhook_secret };
  } catch (error: unknown) {
    console.error("Error regenerating webhook secret:", error);
    return { success: false, error: error.message || "Erro desconhecido" };
  }
}
```

---

## `frontend/features/workflows/actions/workflow.actions.ts`

```typescript
"use server";

import { fetchApi } from "@/lib/api";
import { revalidatePath } from "next/cache";
import { CreateWorkflowInput, UpdateWorkflowInput } from "../types/workflow.types";

export async function createWorkflowAction(data: CreateWorkflowInput) {
  try {
    const res = await fetchApi("/workflows", {
      method: "POST",
      body: JSON.stringify(data),
    });

    revalidatePath("/workflows");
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

    revalidatePath("/workflows");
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

    revalidatePath("/workflows");
    return { success: true };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function executeWorkflowAction(id: string) {
  try {
    const res = await fetchApi(`/workflows/${id}/execute`, {
      method: "POST",
    });

    revalidatePath("/executions");
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function getWorkflowAction(id: string) {
  return await fetchApi(`/workflows/${id}`, {
    cache: "no-store",
  });
}

export async function publishWorkflowAction(id: string) {
  try {
    const res = await fetchApi(`/workflows/${id}/publish`, {
      method: "POST",
    });

    revalidatePath("/workflows");
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

```

---

## `frontend/features/workflows/components/workflow-dialog.tsx`

```tsx
"use client";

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

interface WorkflowDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  workflowToEdit?: Workflow | null;
}

export function WorkflowDialog({
  open,
  onOpenChange,
  workflowToEdit,
}: WorkflowDialogProps) {
  const [name, setName] = useState("");
  const [isPending, startTransition] = useTransition();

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
          onOpenChange(false);
        } else {
          toast.error(res.error || "Erro ao atualizar workflow");
        }
      } else {
        const res = await createWorkflowAction({ name });
        if (res.success) {
          toast.success("Workflow criado com sucesso");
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

## `frontend/features/workflows/components/workflows-skeleton.tsx`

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

## `frontend/features/workflows/components/workflows-table.tsx`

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
              <TableHead className="py-4 px-6">Nodes</TableHead>
              <TableHead className="py-4 px-6">Data de Criação</TableHead>
              <TableHead className="text-right py-4 px-6">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {!data || !data.workflows || data.workflows.length === 0 ? (
              <TableRow>
                <TableCell
                  colSpan={5}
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
                  <TableCell className="py-4 px-6 text-sm text-muted-foreground">
                    {wf.nodes?.length || 0} nodes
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

## `frontend/features/workflows/hooks/use-workflows.ts`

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
import { executeWorkflowAction, updateWorkflowAction, publishWorkflowAction } from "../actions/workflow.actions";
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
      return res.data as Workflow;
    },
    onSuccess: (data, variables) => {
      toast.success("Workflow salvo com sucesso!");
      queryClient.setQueryData(["workflow", variables.id], data);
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
    mutationFn: async ({ id }: { id: string }) => {
      const res = await executeWorkflowAction(id);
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

export function usePublishWorkflow() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ id }: { id: string }) => {
      const res = await publishWorkflowAction(id);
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

export function useWorkflows({ page = 1, limit = 10 } = {}) {
  return useQuery({
    queryKey: ["workflows", page, limit],
    queryFn: async () => {
      const query = new URLSearchParams({
        page: page.toString(),
        limit: limit.toString(),
      });
      const res = await clientFetchApi(`/workflows?${query.toString()}`);
      if (!res) {
        throw new Error("Falha ao buscar workflows");
      }
      return res;
    },
  });
}
```

---

## `frontend/features/workflows/types/workflow.types.ts`

```typescript
// NodeType is now a plain string — types are dynamic, loaded from the backend registry.
// Constants are kept for backward compatibility in code that references specific node types.
export type NodeType = string;

export const BUILTIN_NODE_TYPES = {
  INITIAL: "INITIAL",
  MANUAL_TRIGGER: "MANUAL_TRIGGER",
  WEBHOOK_TRIGGER: "WEBHOOK_TRIGGER",
  HTTP_REQUEST: "HTTP_REQUEST",
  GOOGLE_FORM_TRIGGER: "GOOGLE_FORM_TRIGGER",
  GEMINI: "GEMINI",
  DISCORD: "DISCORD",
  SLACK: "SLACK",
  CALL_WORKFLOW: "CALL_WORKFLOW",
  WAIT_APPROVAL: "WAIT_APPROVAL",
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
}

export interface CreateWorkflowInput {
  name: string;
}

export interface UpdateWorkflowInput {
  name?: string;
  nodes?: WorkflowNode[];
  connections?: WorkflowConnection[];
}
```

---

## `frontend/hooks/use-mobile.ts`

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

## `frontend/lib/api.ts`

```typescript
import { cookies } from "next/headers";

const API_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api";

export async function fetchApi(endpoint: string, options: RequestInit = {}) {
  const cookieStore = await cookies();
  const token = cookieStore.get("token")?.value;

  const headers = new Headers(options.headers);
  if (!headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  if (token) {
    headers.set("Authorization", `Bearer ${token}`);
  }

  const response = await fetch(`${API_URL}${endpoint}`, {
    ...options,
    headers,
  });

  if (!response.ok) {
    let errorMessage = `Erro na API: ${response.status} ${response.statusText}`;
    try {
      const text = await response.text();
      if (text) {
        try {
          const json = JSON.parse(text);
          if (json.error) errorMessage = json.error;
          else if (json.message) errorMessage = json.message;
          else errorMessage = text;
        } catch {
          errorMessage = text.trim();
        }
      }
    } catch {
      // Ignore
    }
    throw new Error(errorMessage);
  }

  const text = await response.text();
  if (!text) {
    return null;
  }

  try {
    return JSON.parse(text);
  } catch {
    return text;
  }
}
```

---

## `frontend/lib/client-api.ts`

```typescript
export async function clientFetchApi(endpoint: string, options: RequestInit = {}) {
  const isServer = typeof window === "undefined";
  const baseUrl = isServer ? (process.env.NEXT_PUBLIC_APP_URL || "http://localhost:3000") : "";
  const url = `${baseUrl}/api${endpoint}`;

  const headers = new Headers(options.headers);
  if (!headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  const res = await fetch(url, {
    ...options,
    headers,
  });

  if (!res.ok) {
    let msg = `API Error: ${res.status}`;
    try {
      const text = await res.text();
      if (text) {
        try {
          const json = JSON.parse(text);
          if (json.error) msg = json.error;
          else if (json.message) msg = json.message;
          else msg = text;
        } catch {
          msg = text;
        }
      }
    } catch {}
    throw new Error(msg);
  }

  const text = await res.text();
  if (!text) return null;
  try {
    return JSON.parse(text);
  } catch {
    return text;
  }
}
```

---

## `frontend/lib/session.ts`

```typescript
import { cookies } from "next/headers";

export interface SessionPayload {
  user_id?: number;
  sub?: number;
  role: string;
  exp: number;
  iat: number;
}

export function decodeJwt(token: string): SessionPayload | null {
  try {
    const base64Url = token.split('.')[1];
    if (!base64Url) return null;
    const base64 = base64Url.replace(/-/g, '+').replace(/_/g, '/');
    const jsonPayload = decodeURIComponent(
      atob(base64)
        .split('')
        .map((c) => '%' + ('00' + c.charCodeAt(0).toString(16)).slice(-2))
        .join('')
    );
    return JSON.parse(jsonPayload) as SessionPayload;
  } catch (error) {
    return null;
  }
}

export async function getSessionRole(): Promise<string | null> {
  const cookieStore = await cookies();
  const token = cookieStore.get("token")?.value;
  if (!token) return null;
  
  const payload = decodeJwt(token);
  return payload?.role || null;
}

export async function getSessionToken(): Promise<string | null> {
  const cookieStore = await cookies();
  return cookieStore.get("token")?.value || null;
}
```

---

## `frontend/lib/utils.ts`

```typescript
import { clsx, type ClassValue } from "clsx"
import { twMerge } from "tailwind-merge"

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}
```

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

