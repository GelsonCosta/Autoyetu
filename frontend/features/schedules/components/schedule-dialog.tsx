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
