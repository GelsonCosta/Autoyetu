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
                        <span className="text-[10px] uppercase font-mono font-medium text-emerald-600 dark:text-emerald-400 bg-emerald-500/10 border border-emerald-500/20 px-1.5 py-0.5 rounded">
                          Publicada
                        </span>
                      )}
                      {isCurrentDraft && (
                        <span className="text-[10px] uppercase font-mono font-medium text-muted-foreground bg-muted/70 border border-border px-1.5 py-0.5 rounded">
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
