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
