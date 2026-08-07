"use client";

import { useCallback, useMemo, useEffect, useState } from "react";
import { useReactFlow } from "@xyflow/react";
import { useAtomValue } from "jotai";
import { DynamicNodeForm } from "./dynamic-node-form";
import type { NodeDescriptor, NodeProperty } from "../types/node-descriptor.types";
import { nodeIODataAtom, activeExecutionIdAtom, editorModeAtom, nodesAtom, edgesAtom } from "../store/atoms";
import { ExecutionNodeDialog } from "@/features/executions/components/execution-node-dialog";
import { useParams } from "@tanstack/react-router";
import { useExecuteWorkflow, useUpdateWorkflow } from "@/features/workflows/hooks/use-workflows";
import { useSetAtom } from "jotai";
import { PinDataModal } from "./pin-data-modal";
import {
  GlobeIcon,
  MousePointerIcon,
  WebhookIcon,
  SparklesIcon,
  MessageCircleIcon,
  HashIcon,
  CopyIcon,
  ClipboardIcon,
  GitBranchIcon,
  GitCommitIcon,
  RepeatIcon,
  GitMergeIcon,
  GitPullRequestIcon,
  Workflow,
  type LucideIcon,
  FileTextIcon,
} from "lucide-react";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { useCustomNodePublishedVersions } from "@/features/custom-nodes/hooks/use-custom-nodes";
import { toast } from "sonner";

// Helper to extract the actual payload from the full context, to make visualization cleaner like n8n
function extractPayload(
  contextData: any,
  variableName: string,
  nodeType: string,
) {
  if (!contextData || typeof contextData !== "object") return contextData;

  // Resolve target variable key, checking variableName or "httpRequest" fallback
  let targetKey = variableName;
  if (contextData[targetKey] === undefined && contextData["httpRequest"] !== undefined) {
    targetKey = "httpRequest";
  }

  // If the output contains targetKey, inspect it
  if (contextData[targetKey] !== undefined) {
    const nodeOutput = contextData[targetKey];
    if (!nodeOutput || typeof nodeOutput !== "object") return nodeOutput;

    // Unpack HTTP response structure (.httpResponse.data)
    if ((nodeOutput as any).httpResponse) {
      return (nodeOutput as any).httpResponse?.data !== undefined
        ? (nodeOutput as any).httpResponse.data
        : (nodeOutput as any).httpResponse;
    }

    return nodeOutput;
  }

  // Unpack HTTP response structure from top-level context
  if (contextData.httpResponse) {
    return contextData.httpResponse?.data !== undefined
      ? contextData.httpResponse.data
      : contextData.httpResponse;
  }

  // Unpack EXPR_TRANSFORM result structure
  if (nodeType === "EXPR_TRANSFORM" && contextData.result !== undefined) {
    return contextData.result;
  }

  // For CODE nodes, show items directly if present, stripping internal metadata
  if ("items" in contextData || "count" in contextData) {
    const { __activePorts, logs, count, items, ...rest } = contextData as any;
    if (items !== undefined) return items;
    if (Object.keys(rest).length > 0) return rest;
  }

  // Strip internal metadata keys and return the rest
  const {
    __activePorts,
    __parallel,
    __pause,
    __byNode,
    $isTest,
    $runIndex,
    $executionID,
    $resumeApproved,
    $childExecutionID,
    __callStack,
    ...clean
  } = contextData as any;
  return Object.keys(clean).length > 0 ? clean : contextData;
}

// Map descriptor icon names to Lucide icon components
const ICON_MAP: Record<string, LucideIcon> = {
  globe: GlobeIcon,
  "mouse-pointer": MousePointerIcon,
  webhook: WebhookIcon,
  sparkles: SparklesIcon,
  "message-circle": MessageCircleIcon,
  hash: HashIcon,
  "file-text": FileTextIcon,
  "git-branch": GitBranchIcon,
  "git-commit": GitCommitIcon,
  repeat: RepeatIcon,
  "git-merge": GitMergeIcon,
  "git-pull-request": GitPullRequestIcon,
  workflow: Workflow,
};

function resolveIcon(iconName: string): React.ReactNode {
  if (iconName.startsWith("/")) {
    return <img src={iconName} alt="icon" className="w-5 h-5" />;
  }
  const Icon = ICON_MAP[iconName] || GlobeIcon;
  return <Icon className="w-5 h-5" />;
}

interface NodeSettingsPanelProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  nodeId: string;
  descriptor: NodeDescriptor;
}

export function NodeSettingsPanel({
  open,
  onOpenChange,
  nodeId,
  descriptor,
}: NodeSettingsPanelProps) {
  const { id: workflowId } = useParams({ strict: false }) as { id?: string };
  const executeWorkflow = useExecuteWorkflow();
  const saveWorkflow = useUpdateWorkflow();
  const setActiveExecutionId = useSetAtom(activeExecutionIdAtom);
  const setEditorMode = useSetAtom(editorModeAtom);
  const { setNodes, getNode, getEdges } = useReactFlow();
  const nodeIOData = useAtomValue(nodeIODataAtom);
  const nodeData = (getNode(nodeId)?.data as Record<string, any>) || {};
  const nodes = useAtomValue(nodesAtom);
  const edges = useAtomValue(edgesAtom);

  const [isPinDataModalOpen, setIsPinDataModalOpen] = useState(false);
  const [draftValues, setDraftValues] = useState<Record<string, any>>(() => ({
    cleanedOutput: true,
    ...nodeData,
  }));

  useEffect(() => {
    if (open) {
      setDraftValues({ cleanedOutput: true, ...nodeData });
    }
  }, [open, nodeId, nodeData]);

  const handleValuesChange = useCallback(
    (newValues: Record<string, any>) => {
      setDraftValues((prev) => {
        const updated = { ...prev, ...newValues };
        setNodes((nodes) =>
          nodes.map((n) =>
            n.id === nodeId ? { ...n, data: { ...n.data, ...updated } } : n,
          ),
        );
        return updated;
      });
    },
    [nodeId, setNodes],
  );

  const handleDiscard = useCallback(() => {
    setDraftValues(nodeData);
    onOpenChange(false);
  }, [nodeData, onOpenChange]);

  const handleSubmit = useCallback(() => {
    const oldName = nodeData.variableName as string;
    const newName = draftValues.variableName as string;

    setNodes((nodes) => {
      let updatedNodes = nodes.map((n) => {
        if (n.id === nodeId) {
          return {
            ...n,
            data: { ...n.data, ...draftValues },
          };
        }
        return n;
      });

      // Check if variableName changed to propagate rename
      if (oldName && newName && oldName !== newName && newName.trim() !== "") {
        let replacedCount = 0;
        const replaceInString = (str: string) => {
          if (!str || typeof str !== "string" || !str.includes(oldName)) {
            return str;
          }
          return str.replace(
            /\{\{([\s\S]*?)\}\}/g,
            (match, templateContent) => {
              const wordRegex = new RegExp(`\\b${oldName}\\b`);
              if (wordRegex.test(templateContent)) {
                replacedCount++;
                const updatedContent = templateContent.replace(
                  new RegExp(`\\b${oldName}\\b`, "g"),
                  newName,
                );
                return `{{${updatedContent}}}`;
              }
              return match;
            },
          );
        };

        const traverse = (obj: any): any => {
          if (typeof obj === "string") return replaceInString(obj);
          if (Array.isArray(obj)) return obj.map(traverse);
          if (obj !== null && typeof obj === "object") {
            const newObj: any = {};
            for (const key in obj) {
              if (key === "variableName") {
                newObj[key] = obj[key];
              } else {
                newObj[key] = traverse(obj[key]);
              }
            }
            return newObj;
          }
          return obj;
        };

        updatedNodes = updatedNodes.map((n) => {
          if (n.id === nodeId) return n;
          return { ...n, data: traverse(n.data) };
        });

        if (replacedCount > 0) {
          toast.success(
            `${replacedCount} referências de '${oldName}' atualizadas para '${newName}'.`,
          );
        }
      }

      return updatedNodes;
    });

    onOpenChange(false);
  }, [nodeId, nodeData, draftValues, setNodes, onOpenChange]);

  const ioData = nodeIOData[nodeId];

  // Process Output & Input Data based on Cleaned Output toggle (ON by default)
  const isCleaned = draftValues.cleanedOutput !== false;
  const nodeType = descriptor.type;
  const isCustomOrHttp = nodeType === "HTTP_REQUEST" || nodeType.startsWith("CUSTOM_") || descriptor.isCustom;
  const variableName =
    (nodeData?.variableName as string) ||
    (isCustomOrHttp ? "httpRequest" : nodeType);

  const visualOutputData = isCleaned
    ? extractPayload(ioData?.output, variableName, nodeType)
    : ioData?.output;

  let visualInputData = ioData?.input;
  if (Array.isArray(ioData?.input) && ioData.input.length > 0) {
    const edges = getEdges();
    const incomingEdges = edges.filter((e) => e.target === nodeId);

    visualInputData = incomingEdges.map((edge, index) => {
      const sourceNode = getNode(edge.source);
      if (!sourceNode) return ioData.input[index];

      const isSourceHttp = sourceNode.type === "HTTP_REQUEST" || sourceNode.type?.startsWith("CUSTOM_");
      const sourceVarName =
        (sourceNode.data?.variableName as string) ||
        (isSourceHttp ? "httpRequest" : sourceNode.type);
      const sourceContext = ioData.input[index] || ioData.input[0];
      return isCleaned
        ? extractPayload(
            sourceContext,
            sourceVarName as string,
            sourceNode.type as string,
          )
        : sourceContext;
    });

    if (visualInputData.length === 1) {
      visualInputData = visualInputData[0];
    }
  }

  const isCustomNode =
    descriptor.isCustom || descriptor.type.startsWith("CUSTOM_");
  const { data: publishedVersions } = useCustomNodePublishedVersions(
    descriptor.type,
    isCustomNode,
  );

  const activeDescriptor = useMemo(() => {
    const selectedVersion = draftValues.version || descriptor.version;
    let desc = descriptor;
    if (publishedVersions && publishedVersions.length > 0 && selectedVersion) {
      const match = publishedVersions.find(
        (pv) => pv.version === Number(selectedVersion),
      );
      if (match) desc = match.descriptor;
    }

    const hasCleaned = desc.properties?.some((p) => p.name === "cleanedOutput");
    if (!hasCleaned) {
      const cleanedProp: NodeProperty = {
        displayName: "Cleaned Output",
        name: "cleanedOutput",
        type: "boolean",
        default: true,
        description:
          "Simplify output visualization by stripping internal system keys and unpacking responses. Turn off for debugging.",
        group: "setting",
      };
      return {
        ...desc,
        properties: [...(desc.properties || []), cleanedProp],
      };
    }

    return desc;
  }, [descriptor, draftValues.version, publishedVersions]);

  const hasSettings = activeDescriptor.properties.some(
    (p) => (p.group || "parameter") === "setting",
  );

  const versionSelectorElement =
    publishedVersions && publishedVersions.length > 1 ? (
      <div className="mb-4 p-2.5 bg-primary/5 rounded-md border border-primary/20 flex items-center justify-between">
        <div className="flex flex-col">
          <span className="text-xs font-semibold text-foreground uppercase tracking-wider">
            Versão do Nó
          </span>
          <span className="text-[11px] text-muted-foreground">
            Escolha a versão específica para este nó no workflow
          </span>
        </div>
        <Select
          value={String(
            draftValues.version ||
              descriptor.version ||
              publishedVersions[0].version,
          )}
          onValueChange={(val) => handleValuesChange({ version: Number(val) })}
        >
          <SelectTrigger className="w-[160px] h-8 text-xs bg-background border-primary/30">
            <SelectValue placeholder="Selecione versão" />
          </SelectTrigger>
          <SelectContent>
            {publishedVersions.map((pv) => (
              <SelectItem
                key={pv.version}
                value={String(pv.version)}
                className="text-xs"
              >
                Versão {pv.version} {pv.is_active ? "(Ativa Default)" : ""}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
    ) : null;

  return (
    <ExecutionNodeDialog
      open={open}
      onOpenChange={onOpenChange}
      nodeName={activeDescriptor.displayName}
      nodeIcon={resolveIcon(activeDescriptor.icon)}
      nodeId={nodeId}
      nodeVersion={String(activeDescriptor.version || 1)}
      formId={`form-${nodeId}`}
      inputData={visualInputData}
      outputData={visualOutputData}
      hasError={nodeData?.status === "error"}
      isExecuting={nodeData?.status === "running"}
      isSuccess={nodeData?.status === "success"}
      errorData={nodeData?.error}
      onExecuteStep={async (mode) => {
        if (!workflowId) {
          toast.error("Erro: Workflow ID não encontrado.");
          return;
        }
        try {
          const toastId = toast.loading("A iniciar execução...");
          // Auto-save antes de executar
          await saveWorkflow.mutateAsync({
            id: workflowId,
            nodes,
            edges,
          });
          const res = await executeWorkflow.mutateAsync({
            id: workflowId,
            options: { mode, nodeId },
          });
          if (res?.execution_id) {
            setActiveExecutionId(res.execution_id);
            setEditorMode("EXECUTION_MODE");
            // onOpenChange(false); // Mantemos o modal aberto para ver os resultados
            toast.success("Execução iniciada", { id: toastId });
          } else {
            toast.dismiss(toastId);
          }
        } catch (err: any) {
          console.error("Execute step failed", err);
          toast.error(err.message || "Falha ao iniciar a execução");
        }
      }}
      onPinData={() => setIsPinDataModalOpen(true)}
      onDiscard={handleDiscard}
      settingsContent={
        <div className="space-y-4">
          {versionSelectorElement}
          {hasSettings ? (
            <DynamicNodeForm
              descriptor={activeDescriptor}
              values={draftValues}
              onChange={handleValuesChange}
              onSubmit={handleSubmit}
              formId={`form-settings-${nodeId}`}
              hideSubmitButton={true}
              filterGroup="setting"
            />
          ) : !versionSelectorElement ? (
            <div className="text-sm text-muted-foreground flex items-center justify-center h-20">
              No settings available for this node.
            </div>
          ) : null}
        </div>
      }
    >
      <PinDataModal
        open={isPinDataModalOpen}
        onOpenChange={setIsPinDataModalOpen}
        nodeId={nodeId}
        initialData={nodeData.pinnedData}
        onSave={(data) => handleValuesChange({ pinnedData: data })}
      />

      <div className="mb-4 p-2 bg-muted/30 rounded-md border flex items-center justify-between">
        <div className="flex flex-col">
          <span className="text-xs text-muted-foreground uppercase font-semibold">
            Node ID
          </span>
          <span className="font-mono text-xs">{nodeId}</span>
        </div>
        <button
          type="button"
          className="p-1.5 hover:bg-muted rounded-md text-muted-foreground hover:text-foreground transition-colors"
          onClick={() => {
            navigator.clipboard.writeText(nodeId);
            toast.success("Node ID copiado");
          }}
        >
          <CopyIcon className="w-4 h-4" />
        </button>
      </div>

      {/* Parameters form — only shows properties with group="parameter" (or no group) */}
      <div className="space-y-4">
        <DynamicNodeForm
          descriptor={activeDescriptor}
          values={draftValues}
          onChange={handleValuesChange}
          onSubmit={handleSubmit}
          formId={`form-${nodeId}`}
          hideSubmitButton={true}
          filterGroup="parameter"
          inputData={visualInputData}
          outputData={visualOutputData}
          nodeName={activeDescriptor.displayName}
          nodeId={nodeId}
          onExecuteStep={() => {
            console.log("Execute Step");
          }}
        />
      </div>
    </ExecutionNodeDialog>
  );
}
