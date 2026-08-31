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
import {
  Users,
  Workflow,
  PlayCircle,
  Cpu,
  CheckCircle2,
  XCircle,
  KeyRound,
  Plus,
  CalendarClock,
  Clock,
  Zap,
  Activity,
} from "lucide-react";
import { useQuery } from "@tanstack/react-query";
import { useDocumentTitle } from "@/hooks/use-document-title";
import { useMetricsStream } from "../hooks/use-metrics-stream";
import { AnimatedNumber } from "@/components/ui/animated-number";

export function DashboardView() {
  useDocumentTitle("Visão Geral");

  const { data: initialMetrics } = useQuery({
    queryKey: ["metrics"],
    queryFn: () => fetchApi("/metrics"),
    retry: 1,
  });

  const { metrics } = useMetricsStream(initialMetrics);
  const isAdmin = metrics?.role === "admin";

  return (
    <div className="p-4 md:p-8 max-w-7xl mx-auto w-full overflow-y-auto flex-1 space-y-6">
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
              ? "Visão geral e métricas de desempenho da infraestrutura."
              : "Acompanhe os seus workflows, o histórico de execuções e a fila de processamento."}
          </p>
        </div>

        {!isAdmin && (
          <div className="flex gap-2">
            <Link to="/workflows">
              <Button className="gap-2 shadow-xs">
                <Plus className="w-4 h-4" />
                Novo Workflow
              </Button>
            </Link>
            <Link to="/credentials">
              <Button variant="outline" className="gap-2 shadow-xs">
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
          <Card className="border shadow-xs transition-all duration-300">
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">Utilizadores</CardTitle>
              <Users className="w-4 h-4 text-primary" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">
                <AnimatedNumber value={metrics?.total_users ?? 0} />
              </div>
              <p className="text-xs text-muted-foreground mt-1">Registados na plataforma</p>
            </CardContent>
          </Card>

          <Card className="border shadow-xs transition-all duration-300">
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">Workflows Totais</CardTitle>
              <Workflow className="w-4 h-4 text-primary" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">
                <AnimatedNumber value={metrics?.total_workflows ?? 0} />
              </div>
              <p className="text-xs text-muted-foreground mt-1">Criados pelos utilizadores</p>
            </CardContent>
          </Card>

          <Card className="border shadow-xs transition-all duration-300">
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">Execuções Realizadas</CardTitle>
              <PlayCircle className="w-4 h-4 text-primary" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">
                <AnimatedNumber value={metrics?.total_executions ?? 0} />
              </div>
              <p className="text-xs text-muted-foreground mt-1">Total acumulado no sistema</p>
            </CardContent>
          </Card>

          <Card className="border shadow-xs transition-all duration-300">
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">Capacidade do Motor</CardTitle>
              <Cpu className="w-4 h-4 text-primary" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">
                <AnimatedNumber value={metrics?.executions_per_sec ?? 0} decimals={1} />
                <span className="text-xs font-normal text-muted-foreground ml-1">exec/seg</span>
              </div>
              <p className="text-xs text-muted-foreground mt-1">
                Fila: {metrics?.queue_waiting ?? 0} pendentes • {metrics?.queue_processing ?? 0} em curso
              </p>
            </CardContent>
          </Card>
        </div>
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-5 gap-4">
          <Card className="border shadow-xs hover:border-primary/50 transition-all duration-300">
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">Meus Workflows</CardTitle>
              <Workflow className="w-4 h-4 text-primary" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">
                <AnimatedNumber value={metrics?.user_workflows ?? 0} />
              </div>
              <p className="text-xs text-muted-foreground mt-1">Pipelines de automação</p>
            </CardContent>
          </Card>

          <Card className="border shadow-xs hover:border-blue-500/50 transition-all duration-300">
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">Minhas Execuções</CardTitle>
              <PlayCircle className="w-4 h-4 text-blue-500" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold text-foreground">
                <AnimatedNumber value={metrics?.user_executions ?? 0} />
              </div>
              <p className="text-xs text-muted-foreground mt-1">Disparadas ou agendadas</p>
            </CardContent>
          </Card>

          <Card className="border shadow-xs hover:border-emerald-500/50 transition-all duration-300">
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">Sucesso</CardTitle>
              <CheckCircle2 className="w-4 h-4 text-emerald-500" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold text-emerald-500">
                <AnimatedNumber value={metrics?.success_executions ?? 0} />
              </div>
              <p className="text-xs text-muted-foreground mt-1">Concluídas com êxito</p>
            </CardContent>
          </Card>

          <Card className="border shadow-xs hover:border-destructive/50 transition-all duration-300">
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">Falhas</CardTitle>
              <XCircle className="w-4 h-4 text-destructive" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold text-destructive">
                <AnimatedNumber value={metrics?.failed_executions ?? 0} />
              </div>
              <p className="text-xs text-muted-foreground mt-1">Execuções com erro</p>
            </CardContent>
          </Card>

          <Card className="border shadow-xs border-amber-500/20 bg-amber-500/5 hover:border-amber-500/40 transition-all duration-300">
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-xs font-semibold text-amber-600 dark:text-amber-400 uppercase">Fila de Espera</CardTitle>
              <Clock className="w-4 h-4 text-amber-500" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold text-amber-600 dark:text-amber-400 flex items-baseline gap-1">
                <AnimatedNumber value={metrics?.queue_waiting ?? 0} />
                <span className="text-xs font-normal text-muted-foreground">pendentes</span>
              </div>
              <div className="flex items-center gap-1 text-xs text-muted-foreground mt-1 font-medium">
                <Zap className="w-3 h-3 text-amber-500 shrink-0" />
                <span>
                  Média: <AnimatedNumber value={metrics?.executions_per_sec ?? 0} decimals={1} /> /seg
                </span>
              </div>
            </CardContent>
          </Card>
        </div>
      )}

      {/* Seção de Atalhos Rápidos */}
      <div className="border rounded-xl p-6 bg-card shadow-xs space-y-4">
        <div className="flex items-center justify-between">
          <h3 className="font-bold text-lg">Acesso Rápido a Funcionalidades</h3>
          <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
            <Activity className="w-3.5 h-3.5 text-emerald-500" />
            <span>Sistema operacional</span>
          </div>
        </div>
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
              <span className="text-xs text-muted-foreground">Armazene chaves encriptadas com segurança</span>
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
              <span className="text-xs text-muted-foreground">Gira automações programadas no tempo</span>
            </div>
          </Link>
        </div>
      </div>
    </div>
  );
}
