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
import { Download, Folder, Layers } from "lucide-react";
import { toast } from "sonner";
import { useQuery } from "@tanstack/react-query";
import { clientFetchApi } from "@/lib/client-api";
import { exportCustomNodes } from "../actions/custom-node.actions";

interface CustomNodesExportDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  currentFolderId?: string | null;
  currentFolderName?: string;
}

export const CustomNodesExportDialog = ({
  open,
  onOpenChange,
  currentFolderId,
  currentFolderName,
}: CustomNodesExportDialogProps) => {
  const [isExporting, setIsExporting] = useState(false);
  const { data: currentUser } = useQuery({
    queryKey: ["auth-me"],
    queryFn: () => clientFetchApi("/auth/me").then((res: any) => res?.user || res),
    staleTime: 300000,
  });
  const isAdmin = currentUser?.role === "admin";
  const nodeTitle = isAdmin ? "Nós Nativos" : "Custom Nodes";

  const handleDownloadPackage = async (folderId?: string | null) => {
    setIsExporting(true);
    try {
      let url = "/custom-nodes/export";
      if (folderId && folderId !== "all") {
        url += `?folder_id=${folderId}`;
      }

      const pkg = await clientFetchApi(url);
      const jsonString = JSON.stringify(pkg, null, 2);
      const blob = new Blob([jsonString], { type: "application/json" });

      const downloadAnchor = document.createElement("a");
      downloadAnchor.href = URL.createObjectURL(blob);
      const fileName = folderId && currentFolderName
        ? `autoyetu_nodes_${currentFolderName.toLowerCase().replace(/[^a-z0-9]/g, "_")}.json`
        : "autoyetu_all_nodes.json";
        
      downloadAnchor.setAttribute("download", fileName);
      document.body.appendChild(downloadAnchor);
      downloadAnchor.click();
      downloadAnchor.remove();

      toast.success(`Pacote de ${nodeTitle} descarregado com sucesso!`);
      onOpenChange(false);
    } catch (err: any) {
      toast.error(err?.message || "Erro ao exportar nó(s)");
    } finally {
      setIsExporting(false);
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[425px]">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2 text-lg">
            <Download className="size-5 text-primary" />
            Exportar {nodeTitle}
          </DialogTitle>
          <DialogDescription>
            Exporte descritores e configurações num ficheiro JSON portátil.
          </DialogDescription>
        </DialogHeader>

        <div className="py-4 space-y-3">
          {currentFolderId && (
            <Button
              variant="outline"
              onClick={() => handleDownloadPackage(currentFolderId)}
              disabled={isExporting}
              className="w-full justify-start gap-3 h-12 text-left"
            >
              <Folder className="size-5 text-amber-500 shrink-0" />
              <div>
                <div className="font-semibold text-xs">Exportar Pasta Atual</div>
                <div className="text-[11px] text-muted-foreground line-clamp-1">
                  Apenas os nós de "{currentFolderName || "Pasta"}" e subdiretórios
                </div>
              </div>
            </Button>
          )}

          <Button
            variant="outline"
            onClick={() => handleDownloadPackage("all")}
            disabled={isExporting}
            className="w-full justify-start gap-3 h-12 text-left"
          >
            <Layers className="size-5 text-primary shrink-0" />
            <div>
              <div className="font-semibold text-xs">Exportar Todos os {nodeTitle}</div>
              <div className="text-[11px] text-muted-foreground">
                Todos os nós e pastas do diretório
              </div>
            </div>
          </Button>
        </div>

        <DialogFooter>
          <Button variant="ghost" onClick={() => onOpenChange(false)}>
            Cancelar
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
