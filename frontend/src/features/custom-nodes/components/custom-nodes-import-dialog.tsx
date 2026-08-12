"use client";

import { useState } from "react";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { Upload, FileJson, CheckCircle2, AlertCircle, Copy, RefreshCw, SkipForward } from "lucide-react";
import { toast } from "sonner";
import { useImportCustomNodes } from "../hooks/use-custom-nodes";
import { ExportCustomNodesPackage, ImportConflictStrategy } from "../types/custom-node.types";

import { useQuery } from "@tanstack/react-query";
import { clientFetchApi } from "@/lib/client-api";

interface CustomNodesImportDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  targetFolderId?: string | null;
}

export function CustomNodesImportDialog({
  open,
  onOpenChange,
  targetFolderId,
}: CustomNodesImportDialogProps) {
  const [parsedPackage, setParsedPackage] = useState<ExportCustomNodesPackage | null>(null);
  const [fileName, setFileName] = useState<string>("");
  const [strategy, setStrategy] = useState<ImportConflictStrategy>("KEEP_BOTH");
  const importMutation = useImportCustomNodes();

  const { data: currentUser } = useQuery({
    queryKey: ["auth-me"],
    queryFn: () => clientFetchApi("/auth/me").then((res: any) => res?.user || res),
    staleTime: 300000,
  });
  const isAdmin = currentUser?.role === "admin";
  const nodeTitle = isAdmin ? "Nós Nativos" : "Custom Nodes";

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    setFileName(file.name);
    const reader = new FileReader();
    reader.onload = (event) => {
      try {
        const text = event.target?.result as string;
        const parsed = JSON.parse(text);
        if (!parsed || !Array.isArray(parsed.custom_nodes)) {
          toast.error(`Ficheiro JSON inválido. Deve ser um pacote de ${nodeTitle}.`);
          setParsedPackage(null);
          return;
        }
        setParsedPackage(parsed);
      } catch (err) {
        toast.error("Erro ao ler o ficheiro JSON.");
        setParsedPackage(null);
      }
    };
    reader.readAsText(file);
  };

  const handleExecuteImport = async () => {
    if (!parsedPackage) {
      toast.error("Selecione um ficheiro JSON válido antes de importar.");
      return;
    }

    try {
      const res = await importMutation.mutateAsync({
        conflict_strategy: strategy,
        target_folder_id: targetFolderId,
        package: parsedPackage,
      });

      const details = [];
      if (res.imported_count > 0) details.push(`${res.imported_count} novos`);
      if (res.copies_created > 0) details.push(`${res.copies_created} cópias`);
      if (res.overwritten_count > 0) details.push(`${res.overwritten_count} sobrescritos`);
      if (res.skipped_count > 0) details.push(`${res.skipped_count} ignorados`);

      toast.success(`Importação concluída: ${details.join(", ") || "Sem alterações"}`);
      onOpenChange(false);
      setParsedPackage(null);
      setFileName("");
    } catch (err: any) {
      toast.error(err?.message || "Erro ao importar pacote");
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[500px]">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2 text-lg">
            <Upload className="size-5 text-primary" />
            Importar {nodeTitle} (JSON)
          </DialogTitle>
          <DialogDescription>
            Carregue um pacote `.json` para importar nós e estrutura de pastas.
          </DialogDescription>
        </DialogHeader>

        <div className="py-3 space-y-4">
          {/* File Upload Dropzone */}
          <div className="border-2 border-dashed rounded-xl p-4 text-center hover:border-primary/50 transition-colors bg-muted/20">
            <input
              type="file"
              accept=".json,application/json"
              onChange={handleFileChange}
              id="custom-nodes-file-input"
              className="hidden"
            />
            <label
              htmlFor="custom-nodes-file-input"
              className="cursor-pointer flex flex-col items-center justify-center space-y-2"
            >
              <FileJson className="size-8 text-primary/80" />
              <div className="text-xs font-medium">
                {fileName ? (
                  <span className="text-primary font-semibold flex items-center gap-1">
                    <CheckCircle2 className="size-3.5 text-emerald-500" />
                    {fileName}
                  </span>
                ) : (
                  "Clique para selecionar o ficheiro .json"
                )}
              </div>
              <span className="text-[11px] text-muted-foreground">
                Pacotes `.json` exportados do AutoYetu
              </span>
            </label>
          </div>

          {/* Package Summary Preview */}
          {parsedPackage && (
            <div className="p-3 border rounded-lg bg-card text-xs space-y-1">
              <div className="font-semibold text-primary flex items-center justify-between">
                <span>Pacote Detetado</span>
                <span className="text-[10px] font-mono text-muted-foreground">
                  v{parsedPackage.version || "1.0"}
                </span>
              </div>
              <div className="flex gap-4 text-muted-foreground pt-1">
                <span>📦 <strong>{parsedPackage.custom_nodes?.length || 0}</strong> {nodeTitle}</span>
                <span>📁 <strong>{parsedPackage.folders?.length || 0}</strong> Pastas</span>
              </div>
            </div>
          )}

          {/* Conflict Resolution Strategy Options */}
          <div className="space-y-2">
            <Label className="text-xs font-semibold">Resolução de Conflitos (Se o nó já existir)</Label>
            <div className="space-y-2">
              <label
                onClick={() => setStrategy("KEEP_BOTH")}
                className={`flex items-start gap-3 p-3 border rounded-lg cursor-pointer transition-colors ${
                  strategy === "KEEP_BOTH" ? "border-primary bg-primary/5" : "hover:bg-muted/30"
                }`}
              >
                <input
                  type="radio"
                  name="conflict_strategy"
                  checked={strategy === "KEEP_BOTH"}
                  onChange={() => setStrategy("KEEP_BOTH")}
                  className="mt-0.5"
                />
                <div>
                  <div className="text-xs font-semibold flex items-center gap-1.5">
                    <Copy className="size-3.5 text-primary" />
                    Manter Ambos (Criar Cópia)
                  </div>
                  <div className="text-[11px] text-muted-foreground">
                    Cria uma nova versão copiada com sufixo (Cópia) sem alterar o existente.
                  </div>
                </div>
              </label>

              <label
                onClick={() => setStrategy("OVERWRITE")}
                className={`flex items-start gap-3 p-3 border rounded-lg cursor-pointer transition-colors ${
                  strategy === "OVERWRITE" ? "border-amber-500 bg-amber-500/5" : "hover:bg-muted/30"
                }`}
              >
                <input
                  type="radio"
                  name="conflict_strategy"
                  checked={strategy === "OVERWRITE"}
                  onChange={() => setStrategy("OVERWRITE")}
                  className="mt-0.5"
                />
                <div>
                  <div className="text-xs font-semibold flex items-center gap-1.5 text-amber-600 dark:text-amber-400">
                    <RefreshCw className="size-3.5" />
                    Sobrescrever Existente
                  </div>
                  <div className="text-[11px] text-muted-foreground">
                    Substitui o descritor e a configuração de execução do nó em conflito.
                  </div>
                </div>
              </label>

              <label
                onClick={() => setStrategy("SKIP")}
                className={`flex items-start gap-3 p-3 border rounded-lg cursor-pointer transition-colors ${
                  strategy === "SKIP" ? "border-muted-foreground bg-muted/20" : "hover:bg-muted/30"
                }`}
              >
                <input
                  type="radio"
                  name="conflict_strategy"
                  checked={strategy === "SKIP"}
                  onChange={() => setStrategy("SKIP")}
                  className="mt-0.5"
                />
                <div>
                  <div className="text-xs font-semibold flex items-center gap-1.5 text-muted-foreground">
                    <SkipForward className="size-3.5" />
                    Ignorar Duplicados
                  </div>
                  <div className="text-[11px] text-muted-foreground">
                    Ignora importação dos nós que já existem no workspace.
                  </div>
                </div>
              </label>
            </div>
          </div>
        </div>

        <DialogFooter>
          <Button variant="ghost" onClick={() => onOpenChange(false)}>
            Cancelar
          </Button>
          <Button
            onClick={handleExecuteImport}
            disabled={!parsedPackage || importMutation.isPending}
            className="gap-2"
          >
            {importMutation.isPending ? "A Importar..." : "Importar Pacote"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
