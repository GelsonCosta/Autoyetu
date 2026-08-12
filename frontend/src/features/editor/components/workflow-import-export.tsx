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
  const { getNodes, getEdges, setNodes, setEdges } = useReactFlow();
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

  const importFromFile = useCallback(() => {
    fileInputRef.current?.click();
  }, []);

  const handleFileImport = useCallback(
    async (e: React.ChangeEvent<HTMLInputElement>) => {
      const file = e.target.files?.[0];
      if (!file) return;

      try {
        const text = await file.text();
        if (!file.name.endsWith(".json")) {
          toast.error("Formato não suportado. Utilize um ficheiro .json");
          return;
        }

        const importData = JSON.parse(text);

        if (!importData.nodes || !Array.isArray(importData.nodes)) {
          toast.error("Ficheiro inválido: nós não encontrados");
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

        setNodes(newNodes);
        setEdges(newEdges);

        toast.success(`${newNodes.length} nó(s) importado(s) com sucesso!`);
      } catch {
        toast.error("Erro ao ler ou processar o ficheiro JSON");
      }

      if (fileInputRef.current) {
        fileInputRef.current.value = "";
      }
    },
    [setNodes, setEdges]
  );

  return (
    <>
      <input
        type="file"
        ref={fileInputRef}
        onChange={handleFileImport}
        accept=".json,application/json"
        className="hidden"
      />
      <DropdownMenu>
        <DropdownMenuTrigger
          render={
            <Button size="sm" variant="outline" className="cursor-pointer" />
          }
        >
          <DownloadIcon className="size-4 mr-1" />
          Exportar / Importar
          <ChevronDownIcon className="size-3 ml-1" />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuItem onClick={exportAsJSON} className="cursor-pointer">
            <DownloadIcon className="size-4 mr-2" />
            Exportar como JSON
          </DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem onClick={importFromFile} className="cursor-pointer">
            <UploadIcon className="size-4 mr-2" />
            Importar JSON
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </>
  );
};
