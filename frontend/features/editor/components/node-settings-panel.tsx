"use client";

import { useCallback } from "react";
import { useReactFlow } from "@xyflow/react";
import { useAtomValue } from "jotai";
import { DynamicNodeForm } from "./dynamic-node-form";
import type { NodeDescriptor } from "../types/node-descriptor.types";
import { nodeIODataAtom } from "../store/atoms";
import { ExecutionNodeDialog } from "@/features/executions/components/execution-node-dialog";
import {
  GlobeIcon,
  MousePointerIcon,
  WebhookIcon,
  SparklesIcon,
  MessageCircleIcon,
  HashIcon,
  FileTextIcon,
  GitBranchIcon,
  GitCommitIcon,
  RepeatIcon,
  GitMergeIcon,
  GitPullRequestIcon,
  Workflow,
  type LucideIcon,
} from "lucide-react";

// Helper to extract the actual payload from the full context, to make visualization cleaner like n8n
function extractPayload(contextData: any, variableName: string, nodeType: string) {
  if (!contextData || typeof contextData !== "object") return contextData;

  // Search for variableName in context, fallback to contextData itself if not found or if contextData is already unpacked
  const nodeOutput = contextData[variableName] !== undefined ? contextData[variableName] : contextData;
  if (!nodeOutput || typeof nodeOutput !== "object") return nodeOutput;

  // Unpack HTTP_REQUEST response structure (.httpResponse.data)
  if (nodeType === "HTTP_REQUEST" && nodeOutput.httpResponse) {
    return nodeOutput.httpResponse.data !== undefined ? nodeOutput.httpResponse.data : nodeOutput.httpResponse;
  }
  
  // Unpack EXPR_TRANSFORM result structure
  if (nodeType === "EXPR_TRANSFORM" && nodeOutput.result !== undefined) {
    return nodeOutput.result;
  }

  return nodeOutput;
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
  const { setNodes, getNode, getEdges } = useReactFlow();
  const nodeIOData = useAtomValue(nodeIODataAtom);

  const node = getNode(nodeId);
  const nodeData = (node?.data ?? {}) as Record<string, any>;

  const handleValuesChange = useCallback(
    (newValues: Record<string, any>) => {
      setNodes((nodes) =>
        nodes.map((n) => {
          if (n.id === nodeId) {
            return {
              ...n,
              data: { ...n.data, ...newValues },
            };
          }
          return n;
        }),
      );
    },
    [nodeId, setNodes],
  );

  const handleSubmit = useCallback(() => {
    onOpenChange(false);
  }, [onOpenChange]);

  const ioData = nodeIOData[nodeId];

  // Process Output Data
  const nodeType = descriptor.type;
  const variableName = (nodeData?.variableName as string) || (nodeType === "HTTP_REQUEST" ? "httpRequest" : nodeType);
  const visualOutputData = extractPayload(ioData?.output, variableName, nodeType);

  // Process Input Data
  let visualInputData = ioData?.input;
  if (Array.isArray(ioData?.input) && ioData.input.length > 0) {
    const edges = getEdges();
    const incomingEdges = edges.filter(e => e.target === nodeId);
    
    visualInputData = incomingEdges.map((edge, index) => {
      const sourceNode = getNode(edge.source);
      if (!sourceNode) return ioData.input[index];
      
      const sourceVarName = (sourceNode.data?.variableName as string) || (sourceNode.type === "HTTP_REQUEST" ? "httpRequest" : sourceNode.type);
      const sourceContext = ioData.input[index] || ioData.input[0]; 
      return extractPayload(sourceContext, sourceVarName as string, sourceNode.type as string);
    });
    
    if (visualInputData.length === 1) {
      visualInputData = visualInputData[0];
    }
  }

  // Check if descriptor has any setting-group properties
  const hasSettings = descriptor.properties.some(
    (p) => (p.group || "parameter") === "setting",
  );

  return (
    <ExecutionNodeDialog
      open={open}
      onOpenChange={onOpenChange}
      nodeName={descriptor.displayName}
      nodeIcon={resolveIcon(descriptor.icon)}
      nodeId={nodeId}
      nodeVersion={String(descriptor.version)}
      formId={`form-${nodeId}`}
      inputData={visualInputData}
      outputData={visualOutputData}
      hasError={nodeData?.status === "error"}
      errorData={nodeData?.error}
      onExecuteStep={() => {
        console.log("Execute Step");
      }}
      onDiscard={() => onOpenChange(false)}
      settingsContent={
        hasSettings ? (
          <div className="space-y-4">
            <DynamicNodeForm
              descriptor={descriptor}
              values={nodeData}
              onChange={handleValuesChange}
              onSubmit={handleSubmit}
              formId={`form-settings-${nodeId}`}
              hideSubmitButton={true}
              filterGroup="setting"
            />
          </div>
        ) : undefined
      }
    >
      {/* Parameters form — only shows properties with group="parameter" (or no group) */}
      <div className="space-y-4">
        <DynamicNodeForm
          descriptor={descriptor}
          values={nodeData}
          onChange={handleValuesChange}
          onSubmit={handleSubmit}
          formId={`form-${nodeId}`}
          hideSubmitButton={true}
          filterGroup="parameter"
        />
      </div>
    </ExecutionNodeDialog>
  );
}
