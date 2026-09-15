"use client";

import { type NodeProps, useEdges } from "@xyflow/react";
import { memo, useState, useMemo, useEffect } from "react";
import { useAtomValue, useSetAtom } from "jotai";
import { BaseExecutionNode } from "@/features/executions/components/base-execution-node";
import { BaseTriggerNode } from "@/features/triggers/components/base-trigger-node";
import { AIAgentNode } from "./ai-agent-node";
import { CircularToolNode } from "./circular-tool-node";
import { NodeStatus } from "@/components/node-status-indicator";
import { NodeSettingsPanel } from "../node-settings-panel";
import { pendingNodeOpenAtom } from "../../store/atoms";
import { useNodeDescriptors, findDescriptor } from "../../hooks/use-node-descriptors";
import type { NodeDescriptor, PortDef } from "../../types/node-descriptor.types";
import {
  GlobeIcon,
  MousePointerIcon,
  WebhookIcon,
  BrainCircuit,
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

// Map descriptor icon names to Lucide icon components
const ICON_MAP: Record<string, LucideIcon> = {
  globe: GlobeIcon,
  "mouse-pointer": MousePointerIcon,
  webhook: WebhookIcon,
  sparkles: BrainCircuit,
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

function resolveIcon(iconName?: string): LucideIcon | string {
  if (!iconName) return GlobeIcon;
  const isUrlOrPath =
    iconName.startsWith("/") ||
    iconName.startsWith("http://") ||
    iconName.startsWith("https://") ||
    iconName.startsWith("data:") ||
    iconName.includes(".svg") ||
    iconName.includes(".png") ||
    iconName.includes(".jpg") ||
    iconName.includes("<svg");

  if (isUrlOrPath) return iconName;
  return ICON_MAP[iconName.toLowerCase()] || GlobeIcon;
}

/**
 * Marks a node the copilot has just added, so it can be found without the viewport being moved to it.
 *
 * The outline is drawn on a plain wrapper: it takes no space and creates no positioning context, so
 * the node's own sockets and layout are untouched.
 */
function AiArrivalRing({
  active,
  children,
}: {
  active: boolean;
  children: React.ReactNode;
}) {
  if (!active) return <>{children}</>;

  return (
    <div className="rounded-xl outline-2 outline-offset-4 outline-primary/60">{children}</div>
  );
}

const DEFAULT_FALLBACK_DESCRIPTOR: NodeDescriptor = {
  type: "CUSTOM_NODE",
  displayName: "Nó Personalizado",
  description: "Configuração do nó",
  icon: "code",
  category: "action",
  rootCategoryId: "custom",
  integrationId: "custom",
  groupId: "custom",
  version: 1,
  isCustom: true,
  inputs: [{ name: "main", type: "main" }],
  outputs: [{ name: "main", type: "main" }],
  properties: [],
  defaults: {},
};

/**
 * GenericNode — A single component that renders any node type based on its descriptor.
 * Dynamically resolves the exact descriptor by node.type from useNodeDescriptors().
 */
export const GenericNode = memo((props: NodeProps) => {
  const [settingsOpen, setSettingsOpen] = useState(false);
  const { data: descriptors } = useNodeDescriptors();

  // The run bar's failure chips ask a node to open itself; it cannot reach into this component's own
  // state, so the request comes through an atom and is consumed here.
  const pendingOpen = useAtomValue(pendingNodeOpenAtom);
  const setPendingOpen = useSetAtom(pendingNodeOpenAtom);
  useEffect(() => {
    if (pendingOpen !== props.id) return;
    setSettingsOpen(true);
    setPendingOpen(null);
  }, [pendingOpen, props.id, setPendingOpen]);

  const descriptor = useMemo(() => {
    const nodeType = props.type;
    if (descriptors && nodeType) {
      const found = findDescriptor(descriptors, nodeType);
      if (found) return found;
    }
    const label =
      (props.data?.name as string) ||
      (props.data?.label as string) ||
      props.type ||
      "Nó";
    return {
      ...DEFAULT_FALLBACK_DESCRIPTOR,
      type: props.type || "CUSTOM_NODE",
      displayName: label,
    };
  }, [descriptors, props.type, props.data?.name, props.data?.label]);

  const nodeData = props.data as Record<string, any>;
  // The node's name is "label". "name" is deliberately not a fallback: several integrations use it
  // for a provider field, so a "Create Channel" node would end up called after the channel it
  // creates.
  const nodeName = nodeData?.label || descriptor.displayName;
  const nodeStatus = (nodeData?.status as NodeStatus) || "initial";
  const hasWarning = nodeData?.hasWarning === true;
  const icon = resolveIcon(descriptor.icon);

  // Build description from node data
  const description = useMemo(() => {
    if (descriptor.type === "HTTP_REQUEST") {
      const url = nodeData?.url || nodeData?.endpoint;
      const method = nodeData?.method || "GET";
      return url ? `${method}: ${url}` : "Not configured";
    }
    if (descriptor.type === "WEBHOOK_TRIGGER") {
      return "POST webhook";
    }
    return descriptor.description;
  }, [descriptor, nodeData]);

  const handleOpenSettings = () => {
    if (descriptor.type === "MANUAL_TRIGGER") return;
    setSettingsOpen(true);
  };

  const isTrigger = descriptor.category === "trigger";
  const isComingSoon = descriptor.comingSoon;

  const BaseComponent = isTrigger ? BaseTriggerNode : BaseExecutionNode;

  const outputs = useMemo(() => {
    if (
      descriptor.defaults?.hasDynamicOutputs ||
      descriptor.type === "SWITCH"
    ) {
      const rawCases = nodeData?.cases;
      let casesArray: any[] = [];
      if (Array.isArray(rawCases)) {
        casesArray = rawCases;
      } else if (typeof rawCases === "string") {
        try {
          const parsed = JSON.parse(rawCases);
          if (Array.isArray(parsed)) casesArray = parsed;
        } catch {}
      }
      if (casesArray.length === 0) {
        const casesProp = descriptor.properties?.find(
          (p) => p.name === "cases",
        );
        if (Array.isArray(casesProp?.default)) {
          casesArray = casesProp.default;
        }
      }

      const dynamicOutputs: PortDef[] = casesArray.map(
        (_: any, index: number) => ({
          name: `case_${index}`,
          type: "main",
        }),
      );
      dynamicOutputs.push({ name: "default", type: "main" });
      return dynamicOutputs;
    }
    return descriptor.outputs || [{ name: "main", type: "main" }];
  }, [descriptor, nodeData?.cases]);

  // If this node is the AI Agent, render the specialized n8n-style AI Agent node
  const arrived = nodeData?.isAiHighlight === true;

  if (descriptor.type === "AI_AGENT" || props.type === "AI_AGENT") {
    return (
      <AiArrivalRing active={arrived}>
        <AIAgentNode {...props} descriptor={descriptor} />
      </AiArrivalRing>
    );
  }

  const edges = useEdges();
  const isConnectedToTools = useMemo(() => {
    if (!edges || edges.length === 0) return false;
    return edges.some(
      (e) =>
        (e.source === props.id && (e.targetHandle === "tools" || e.sourceHandle === "tool")) ||
        (e.target === props.id && (e.sourceHandle === "tools" || e.targetHandle === "tools" || e.targetHandle === "tool")),
    );
  }, [edges, props.id]);

  // If this node is an AI Tool (or an action node configured/connected as a tool)
  const isTool =
    descriptor?.type.startsWith("AI_TOOL_") ||
    descriptor?.integrationId === "ai_tools" ||
    descriptor?.rootCategoryId === "ai_tool" ||
    descriptor?.rootCategoryId === "ai_tools" ||
    nodeData?.isTool === true ||
    nodeData?.isTool === "true" ||
    isConnectedToTools;

  // If this node is an AI Tool, Model, Memory, Vector Store, Embedding, etc. -> render the circular badge node
  const isSubNode =
    isTool ||
    descriptor?.type.endsWith("_CHAT_MODEL") ||
    descriptor?.type.startsWith("AI_MODEL_") ||
    descriptor?.type.startsWith("AI_MEMORY_") ||
    descriptor?.type.startsWith("AI_VECTOR_STORE_") ||
    descriptor?.type.startsWith("AI_EMBEDDINGS_") ||
    descriptor?.type.startsWith("AI_DOCUMENT_LOADER_") ||
    descriptor?.rootCategoryId === "ai_models" ||
    descriptor?.rootCategoryId === "ai_memory" ||
    descriptor?.rootCategoryId === "ai_vector_stores" ||
    descriptor?.rootCategoryId === "ai_embeddings" ||
    descriptor?.rootCategoryId === "ai_documents" ||
    descriptor?.integrationId === "ai_models" ||
    descriptor?.integrationId === "ai_memory" ||
    descriptor?.integrationId === "ai_vector_stores" ||
    descriptor?.integrationId === "ai_embeddings" ||
    descriptor?.integrationId === "ai_documents";

  if (isSubNode) {
    return (
      <AiArrivalRing active={arrived}>
        <CircularToolNode {...props} descriptor={descriptor} />
      </AiArrivalRing>
    );
  }

  return (
    <>
      <NodeSettingsPanel
        open={settingsOpen}
        onOpenChange={setSettingsOpen}
        nodeId={props.id}
        descriptor={descriptor}
      />
      <AiArrivalRing active={arrived}>
      <BaseComponent
        {...props}
        id={props.id}
        icon={icon}
        name={isComingSoon ? `${nodeName} (Soon)` : nodeName}
        status={isComingSoon ? "initial" : nodeStatus}
        description={description}
        inputs={descriptor.inputs || []}
        outputs={outputs || []}
        onSettings={handleOpenSettings}
        onDoubleClick={handleOpenSettings}
        hasWarning={hasWarning}
      />
      </AiArrivalRing>
    </>
  );
});

GenericNode.displayName = "GenericNode";
