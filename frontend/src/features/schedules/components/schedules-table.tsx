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
      <div className="border border-border rounded-lg bg-card shadow-xs overflow-hidden">
        <Table>
          <TableHeader>
            <TableRow className="hover:bg-transparent border-b border-border bg-muted/40">
              <TableHead className="py-2.5 px-4 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">Workflow</TableHead>
              <TableHead className="py-2.5 px-4 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">Cron Expression</TableHead>
              <TableHead className="py-2.5 px-4 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">Estado</TableHead>
              <TableHead className="py-2.5 px-4 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">Próxima Execução</TableHead>
              <TableHead className="py-2.5 px-4 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">Última Execução</TableHead>
              <TableHead className="text-right py-2.5 px-4 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {!data || !data.schedules || data.schedules.length === 0 ? (
              <TableRow>
                <TableCell
                  colSpan={6}
                  className="text-center h-32 text-muted-foreground text-xs"
                >
                  <div className="flex flex-col items-center justify-center gap-2">
                    <CalendarClock className="w-6 h-6 text-muted-foreground/50" />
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
                  } hover:bg-muted/40 transition-colors border-b border-border/60`}
                >
                  <TableCell className="font-medium py-2.5 px-4 text-xs">
                    <Link 
                      to="/workflows/$workflowId"
                      params={{ workflowId: schedule.workflow_id }}
                      className="hover:underline text-foreground font-medium"
                    >
                      {schedule.workflow?.name || "Workflow Removido"}
                    </Link>
                  </TableCell>
                  <TableCell className="py-2.5 px-4">
                    <span className="font-mono text-[11px] px-2 py-0.5 rounded bg-muted/60 text-foreground border border-border/70">
                      {schedule.cron_expr}
                    </span>
                  </TableCell>
                  <TableCell className="py-2.5 px-4">
                    {schedule.enabled ? (
                      <span className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded text-[11px] font-mono font-medium bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20">
                        <Play className="w-3 h-3" />
                        Ativo
                      </span>
                    ) : (
                      <span className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded text-[11px] font-mono font-medium bg-muted/70 text-muted-foreground border border-border">
                        <Pause className="w-3 h-3" />
                        Pausado
                      </span>
                    )}
                  </TableCell>
                  <TableCell className="py-2.5 px-4 text-xs font-mono text-muted-foreground">
                    {formatDate(schedule.next_run)}
                  </TableCell>
                  <TableCell className="py-2.5 px-4 text-xs font-mono text-muted-foreground">
                    {formatDate(schedule.last_run)}
                  </TableCell>
                  <TableCell className="text-right py-2.5 px-4">
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() => setScheduleToDelete(schedule.id)}
                      disabled={isPending}
                      className="h-7 w-7 rounded-md hover:bg-destructive/10 hover:text-destructive"
                    >
                      <Trash2 className="w-3.5 h-3.5" />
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
