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
  const { getNodes, getEdges, addNodes, addEdges } = useReactFlow();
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

  const exportAsYAML = useCallback(() => {
    const currentNodes = getNodes();
    const currentEdges = getEdges();

    const exportData = {
      version: "1.0",
      name: workflow?.name || "Workflow",
      exportedAt: new Date().toISOString(),
      nodes: currentNodes.map((n) => ({
        id: n.id,
        type: n.type,
        position: { x: n.position.x, y: n.position.y },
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

    const yaml = jsonToYaml(exportData);
    const blob = new Blob([yaml], { type: "text/yaml" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `${workflow?.name || "workflow"}.yaml`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);

    toast.success("Workflow exportado como YAML");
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
        let importData: any;

        if (file.name.endsWith(".json")) {
          importData = JSON.parse(text);
        } else if (file.name.endsWith(".yaml") || file.name.endsWith(".yml")) {
          importData = jsonFromYaml(text);
        } else {
          toast.error("Formato não suportado. Use JSON ou YAML.");
          return;
        }

        if (!importData.nodes || !Array.isArray(importData.nodes)) {
          toast.error("Arquivo inválido: nodes não encontrados");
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

        addNodes(newNodes);
        if (newEdges.length > 0) {
          addEdges(newEdges);
        }

        toast.success(`${newNodes.length} node(s) importado(s)`);
      } catch {
        toast.error("Erro ao importar arquivo");
      }

      if (fileInputRef.current) {
        fileInputRef.current.value = "";
      }
    },
    [addNodes, addEdges]
  );

  return (
    <>
      <input
        type="file"
        ref={fileInputRef}
        onChange={handleFileImport}
        accept=".json,.yaml,.yml"
        className="hidden"
      />
      <DropdownMenu>
        <DropdownMenuTrigger
          render={
            <Button size="sm" variant="outline" className="cursor-pointer" />
          }
        >
          <DownloadIcon className="size-4 mr-1" />
          Exportar
          <ChevronDownIcon className="size-3 ml-1" />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuItem onClick={exportAsJSON} className="cursor-pointer">
            <DownloadIcon className="size-4 mr-2" />
            Exportar como JSON
          </DropdownMenuItem>
          <DropdownMenuItem onClick={exportAsYAML} className="cursor-pointer">
            <DownloadIcon className="size-4 mr-2" />
            Exportar como YAML
          </DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem onClick={importFromFile} className="cursor-pointer">
            <UploadIcon className="size-4 mr-2" />
            Importar arquivo
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </>
  );
};

// Simple YAML helpers
function jsonToYaml(obj: any, indent = 0): string {
  const spaces = "  ".repeat(indent);
  let yaml = "";

  if (typeof obj === "object" && obj !== null) {
    if (Array.isArray(obj)) {
      if (obj.length === 0) return "[]";
      for (const item of obj) {
        if (typeof item === "object" && item !== null) {
          yaml += `${spaces}-\n${jsonToYaml(item, indent + 1)}`;
        } else {
          yaml += `${spaces}- ${JSON.stringify(item)}\n`;
        }
      }
    } else {
      for (const [key, value] of Object.entries(obj)) {
        if (typeof value === "object" && value !== null) {
          yaml += `${spaces}${key}:\n${jsonToYaml(value, indent + 1)}`;
        } else {
          yaml += `${spaces}${key}: ${JSON.stringify(value)}\n`;
        }
      }
    }
  } else {
    yaml = `${spaces}${JSON.stringify(obj)}\n`;
  }

  return yaml;
}

function jsonFromYaml(yaml: string): any {
  const lines = yaml.split("\n");
  const result: any = {};
  let currentObj = result;

  for (const line of lines) {
    const trimmed = line.trim();
    if (!trimmed || trimmed.startsWith("#")) continue;

    const match = trimmed.match(/^(\w[\w\s]*):\s*(.*)$/);

    if (match) {
      const [, key, value] = match;
      const cleanKey = key.trim();

      if (value === "" || value === undefined) {
        currentObj[cleanKey] = {};
        currentObj = currentObj[cleanKey];
      } else {
        try {
          currentObj[cleanKey] = JSON.parse(value);
        } catch {
          currentObj[cleanKey] = value.replace(/^["']|["']$/g, "");
        }
      }
    }
  }

  return result;
}
