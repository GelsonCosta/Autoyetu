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
