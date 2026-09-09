import { fetchApi } from "@/lib/api";
import { Link } from "@tanstack/react-router";
import {
  Workflow,
  PlayCircle,
  CheckCircle2,
  XCircle,
  KeyRound,
  Plus,
  CalendarClock,
  Clock,
  Activity,
  Zap,
} from "lucide-react";
import { useQuery } from "@tanstack/react-query";
import { useDocumentTitle } from "@/hooks/use-document-title";
import { useMetricsStream } from "../hooks/use-metrics-stream";
import { AnimatedNumber } from "@/components/ui/animated-number";
import Cookies from "js-cookie";
import { getWorkspaces } from "@/features/workspaces/actions/workspace.actions";

export function DashboardView() {
  useDocumentTitle("Painel de Controlo");

  const { data: workspaces = [] } = useQuery({
    queryKey: ["workspaces"],
    queryFn: () => getWorkspaces(),
  });

  const activeWorkspaceId = Cookies.get("x-workspace-id") || (workspaces.length > 0 ? workspaces[0].id : "");
  const activeWorkspace = workspaces.find((w) => w.id === activeWorkspaceId) || workspaces[0];
  const isPersonalSpace = !activeWorkspace || activeWorkspace.type === "personal";

  const { data: initialMetrics } = useQuery({
    queryKey: ["metrics", activeWorkspaceId],
    queryFn: () => fetchApi("/metrics", {
      headers: activeWorkspaceId ? { "X-Workspace-ID": activeWorkspaceId } : {},
      params: activeWorkspaceId ? { workspace_id: activeWorkspaceId } : {},
    }),
    retry: 1,
  });

  const { metrics } = useMetricsStream(initialMetrics, activeWorkspaceId);

  const workflowsCount = metrics?.user_workflows ?? (metrics?.total_workflows ?? 0);
  const userExecsCount = metrics?.user_executions ?? (metrics?.total_executions ?? 0);
  const successExecsCount = metrics?.success_executions ?? 0;
  const failedExecsCount = metrics?.failed_executions ?? 0;
  const queueWaitingCount = metrics?.queue_waiting ?? 0;
  const execPerSec = metrics?.executions_per_sec ?? 0.0;

  return (
    <div className="w-full bg-[#fafafa] dark:bg-background min-h-[calc(100vh-3.5rem)] pb-12 overflow-y-auto">
      <div className="w-full px-6 sm:px-8 py-6 flex flex-col gap-8">
        
        {/* ================= HEADER / TOP BAR ================= */}
        <header className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 bg-transparent">
          {/* Breadcrumbs */}
          <nav className="flex items-center gap-2 text-sm text-zinc-400 dark:text-muted-foreground font-normal">
            <Link to="/dashboard" className="hover:text-zinc-600 dark:hover:text-foreground cursor-pointer transition-colors">
              Dashboard
            </Link>
            <span className="text-zinc-300 dark:text-muted-foreground/50">›</span>
            <span className="text-zinc-900 dark:text-foreground font-medium">Visão Geral</span>
          </nav>

          {/* Action Buttons */}
          <div className="flex items-center gap-3">
            {/* + Novo Workflow (Primary Cyan) */}
            <Link to="/workflows">
              <button className="h-9 px-4 rounded-lg bg-[#0891b2] hover:bg-[#0e7490] text-white text-sm font-medium flex items-center gap-1.5 transition-colors shadow-sm active:scale-[0.99]">
                <Plus className="w-4 h-4" />
                <span>Novo Workflow</span>
              </button>
            </Link>

            {/* Credenciais (Secondary button with key icon) */}
            <Link to="/credentials">
              <button className="h-9 px-4 rounded-lg bg-white dark:bg-card border border-zinc-200 dark:border-border hover:bg-zinc-50 dark:hover:bg-muted text-zinc-800 dark:text-foreground text-sm font-medium flex items-center gap-2 transition-colors shadow-xs active:scale-[0.99]">
                <KeyRound className="w-4 h-4 text-zinc-500 dark:text-muted-foreground" />
                <span>Credenciais</span>
              </button>
            </Link>
          </div>
        </header>

        {/* ================= PAGE TITLE & SUBTITLE ================= */}
        <div className="flex flex-col gap-1 mt-1">
          <h1 className="text-2xl font-bold tracking-tight text-zinc-900 dark:text-foreground font-sans">
            Painel de Controlo
          </h1>
          <p className="text-sm text-zinc-500 dark:text-muted-foreground font-normal">
            Acompanhe os seus workflows, o histórico de execuções e a fila de processamento.
          </p>
        </div>

        {/* ================= 5 KPI CARDS ================= */}
        <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-5 gap-4">
          {/* Card 1: WORKFLOWS */}
          <div className="p-5 rounded-xl bg-white dark:bg-card border border-zinc-200 dark:border-border shadow-xs flex flex-col justify-between min-h-[140px]">
            <div className="flex items-center justify-between">
              <span className="text-[11px] font-semibold tracking-wider text-zinc-400 dark:text-muted-foreground uppercase font-sans">
                {isPersonalSpace ? "MEUS WORKFLOWS" : "WORKFLOWS"}
              </span>
              <Workflow className="w-4 h-4 text-zinc-400 dark:text-muted-foreground" />
            </div>
            <div className="text-3xl font-bold text-zinc-900 dark:text-foreground tracking-tight my-1">
              <AnimatedNumber value={workflowsCount} />
            </div>
            <div className="text-xs text-zinc-400 dark:text-muted-foreground font-normal">
              Pipelines de automação
            </div>
          </div>

          {/* Card 2: EXECUÇÕES */}
          <div className="p-5 rounded-xl bg-white dark:bg-card border border-zinc-200 dark:border-border shadow-xs flex flex-col justify-between min-h-[140px]">
            <div className="flex items-center justify-between">
              <span className="text-[11px] font-semibold tracking-wider text-zinc-400 dark:text-muted-foreground uppercase font-sans">
                {isPersonalSpace ? "MINHAS EXECUÇÕES" : "EXECUÇÕES"}
              </span>
              <PlayCircle className="w-4 h-4 text-zinc-400 dark:text-muted-foreground" />
            </div>
            <div className="text-3xl font-bold text-zinc-900 dark:text-foreground tracking-tight my-1">
              <AnimatedNumber value={userExecsCount} />
            </div>
            <div className="text-xs text-zinc-400 dark:text-muted-foreground font-normal">
              Disparadas ou agendadas
            </div>
          </div>

          {/* Card 3: SUCESSO */}
          <div className="p-5 rounded-xl bg-white dark:bg-card border border-zinc-200 dark:border-border shadow-xs flex flex-col justify-between min-h-[140px]">
            <div className="flex items-center justify-between">
              <span className="text-[11px] font-semibold tracking-wider text-zinc-400 dark:text-muted-foreground uppercase font-sans">
                SUCESSO
              </span>
              <CheckCircle2 className="w-4 h-4 text-zinc-400 dark:text-muted-foreground" />
            </div>
            <div className="text-3xl font-bold text-zinc-900 dark:text-foreground tracking-tight my-1">
              <AnimatedNumber value={successExecsCount} />
            </div>
            <div className="text-xs text-zinc-400 dark:text-muted-foreground font-normal">
              Concluídas com êxito
            </div>
          </div>

          {/* Card 4: FALHAS */}
          <div className="p-5 rounded-xl bg-white dark:bg-card border border-zinc-200 dark:border-border shadow-xs flex flex-col justify-between min-h-[140px]">
            <div className="flex items-center justify-between">
              <span className="text-[11px] font-semibold tracking-wider text-zinc-400 dark:text-muted-foreground uppercase font-sans">
                FALHAS
              </span>
              <XCircle className="w-4 h-4 text-zinc-400 dark:text-muted-foreground" />
            </div>
            <div className="text-3xl font-bold text-zinc-900 dark:text-foreground tracking-tight my-1">
              <AnimatedNumber value={failedExecsCount} />
            </div>
            <div className="text-xs text-zinc-400 dark:text-muted-foreground font-normal">
              Execuções com erro
            </div>
          </div>

          {/* Card 5: FILA DE ESPERA */}
          <div className="p-5 rounded-xl bg-white dark:bg-card border border-zinc-200 dark:border-border shadow-xs flex flex-col justify-between min-h-[140px]">
            <div className="flex items-center justify-between">
              <span className="text-[11px] font-semibold tracking-wider text-zinc-400 dark:text-muted-foreground uppercase font-sans">
                FILA DE ESPERA
              </span>
              <Clock className="w-4 h-4 text-zinc-400 dark:text-muted-foreground" />
            </div>
            <div className="flex items-baseline gap-2 my-1">
              <span className="text-3xl font-bold text-zinc-900 dark:text-foreground tracking-tight">
                <AnimatedNumber value={queueWaitingCount} />
              </span>
              <span className="text-xs text-zinc-400 dark:text-muted-foreground">pendentes</span>
            </div>
            <div className="text-xs text-zinc-400 dark:text-muted-foreground font-normal flex items-center gap-1.5">
              <Zap className="w-3 h-3 text-zinc-400 dark:text-muted-foreground" />
              <span>Média: {execPerSec.toFixed(1)}/seg</span>
            </div>
          </div>
        </div>

        {/* ================= ACESSO RÁPIDO A FUNCIONALIDADES ================= */}
        <div className="p-6 rounded-xl bg-white dark:bg-card border border-zinc-200 dark:border-border shadow-xs flex flex-col gap-5">
          {/* Section Header with Operational Badge */}
          <div className="flex items-center justify-between">
            <h2 className="text-lg font-bold text-zinc-900 dark:text-foreground tracking-tight">
              Acesso Rápido a Funcionalidades
            </h2>
            <div className="flex items-center gap-1.5 text-xs text-emerald-600 dark:text-emerald-400 font-medium">
              <Activity className="w-4 h-4 text-emerald-600 dark:text-emerald-400" />
              <span>Sistema operacional</span>
            </div>
          </div>

          {/* 4 Quick Action Cards Grid */}
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            {/* Item 1: Editor de Workflows */}
            <Link
              to="/workflows"
              className="p-5 rounded-xl border border-zinc-200/80 dark:border-border/80 bg-white dark:bg-card hover:border-[#0891b2]/50 hover:shadow-sm transition-all flex flex-col gap-3 group"
            >
              <div className="w-10 h-10 rounded-lg bg-[#ecfeff] dark:bg-[#0891b2]/10 border border-[#cffafe] dark:border-[#0891b2]/20 flex items-center justify-center text-[#0891b2] group-hover:bg-[#cffafe] dark:group-hover:bg-[#0891b2]/20 transition-colors">
                <Workflow className="w-5 h-5" />
              </div>
              <div className="flex flex-col gap-1">
                <span className="text-sm font-bold text-zinc-900 dark:text-foreground group-hover:text-[#0891b2] transition-colors">
                  Editor de Workflows
                </span>
                <span className="text-xs text-zinc-500 dark:text-muted-foreground leading-relaxed">
                  Crie e configure automações visuais
                </span>
              </div>
            </Link>

            {/* Item 2: Cofre de Credenciais */}
            <Link
              to="/credentials"
              className="p-5 rounded-xl border border-zinc-200/80 dark:border-border/80 bg-white dark:bg-card hover:border-[#0891b2]/50 hover:shadow-sm transition-all flex flex-col gap-3 group"
            >
              <div className="w-10 h-10 rounded-lg bg-[#ecfeff] dark:bg-[#0891b2]/10 border border-[#cffafe] dark:border-[#0891b2]/20 flex items-center justify-center text-[#0891b2] group-hover:bg-[#cffafe] dark:group-hover:bg-[#0891b2]/20 transition-colors">
                <KeyRound className="w-5 h-5" />
              </div>
              <div className="flex flex-col gap-1">
                <span className="text-sm font-bold text-zinc-900 dark:text-foreground group-hover:text-[#0891b2] transition-colors">
                  Cofre de Credenciais
                </span>
                <span className="text-xs text-zinc-500 dark:text-muted-foreground leading-relaxed">
                  Armazene chaves encriptadas com segurança
                </span>
              </div>
            </Link>

            {/* Item 3: Histórico de Execuções */}
            <Link
              to="/executions"
              className="p-5 rounded-xl border border-zinc-200/80 dark:border-border/80 bg-white dark:bg-card hover:border-[#0891b2]/50 hover:shadow-sm transition-all flex flex-col gap-3 group"
            >
              <div className="w-10 h-10 rounded-lg bg-[#ecfeff] dark:bg-[#0891b2]/10 border border-[#cffafe] dark:border-[#0891b2]/20 flex items-center justify-center text-[#0891b2] group-hover:bg-[#cffafe] dark:group-hover:bg-[#0891b2]/20 transition-colors">
                <PlayCircle className="w-5 h-5" />
              </div>
              <div className="flex flex-col gap-1">
                <span className="text-sm font-bold text-zinc-900 dark:text-foreground group-hover:text-[#0891b2] transition-colors">
                  Histórico de Execuções
                </span>
                <span className="text-xs text-zinc-500 dark:text-muted-foreground leading-relaxed">
                  Acompanhe logs detalhados e estados
                </span>
              </div>
            </Link>

            {/* Item 4: Agendamentos */}
            <Link
              to="/schedules"
              className="p-5 rounded-xl border border-zinc-200/80 dark:border-border/80 bg-white dark:bg-card hover:border-[#0891b2]/50 hover:shadow-sm transition-all flex flex-col gap-3 group"
            >
              <div className="w-10 h-10 rounded-lg bg-[#ecfeff] dark:bg-[#0891b2]/10 border border-[#cffafe] dark:border-[#0891b2]/20 flex items-center justify-center text-[#0891b2] group-hover:bg-[#cffafe] dark:group-hover:bg-[#0891b2]/20 transition-colors">
                <CalendarClock className="w-5 h-5" />
              </div>
              <div className="flex flex-col gap-1">
                <span className="text-sm font-bold text-zinc-900 dark:text-foreground group-hover:text-[#0891b2] transition-colors">
                  {isPersonalSpace ? "Meus Agendamentos" : "Agendamentos"}
                </span>
                <span className="text-xs text-zinc-500 dark:text-muted-foreground leading-relaxed">
                  Gira automações programadas no tempo
                </span>
              </div>
            </Link>
          </div>
        </div>

      </div>
    </div>
  );
}
