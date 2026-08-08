"use client";

import { type NodeProps } from "@xyflow/react";
import { memo, useState, useMemo } from "react";
import { BaseExecutionNode } from "@/features/executions/components/base-execution-node";
import { BaseTriggerNode } from "@/features/triggers/components/base-trigger-node";
import { NodeStatus } from "@/components/node-status-indicator";
import { NodeSettingsPanel } from "../node-settings-panel";
import type { NodeDescriptor, PortDef } from "../../types/node-descriptor.types";
import { WebhookTriggerDialog } from "@/features/triggers/components/webhook-trigger/dialog";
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

/**
 * Resolves an icon from a descriptor to a LucideIcon component or a string path.
 * If the icon starts with "/", it's a path to an image (e.g. "/logos/gemini.svg").
 * Otherwise, look it up in the ICON_MAP; fallback to GlobeIcon.
 */
function resolveIcon(iconName: string): LucideIcon | string {
  if (iconName.startsWith("/")) return iconName;
  return ICON_MAP[iconName] || GlobeIcon;
}

interface GenericNodeProps extends NodeProps {
  descriptor: NodeDescriptor;
}

/**
 * GenericNode — A single component that renders any node type based on its descriptor.
 * Uses BaseTriggerNode for triggers, BaseExecutionNode for actions.
 * Opens NodeSettingsPanel (dynamic form) on settings/double-click.
 * Special-cases WEBHOOK_TRIGGER to also show its custom dialog.
 */
const GenericNodeInner = memo(
  ({ descriptor, ...props }: GenericNodeProps) => {
    const [settingsOpen, setSettingsOpen] = useState(false);
    const [webhookDialogOpen, setWebhookDialogOpen] = useState(false);

    const nodeData = props.data as Record<string, any>;
    const nodeName = nodeData?.name || descriptor.displayName;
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
      if (descriptor.type === "WEBHOOK_TRIGGER") {
        setWebhookDialogOpen(true);
      }
      setSettingsOpen(true);
    };

    const isTrigger = descriptor.category === "trigger";
    const isComingSoon = descriptor.comingSoon;

    const BaseComponent = isTrigger ? BaseTriggerNode : BaseExecutionNode;

    const outputs = useMemo(() => {
      if (descriptor.defaults?.hasDynamicOutputs || descriptor.type === "SWITCH") {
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
          const casesProp = descriptor.properties?.find((p) => p.name === "cases");
          if (Array.isArray(casesProp?.default)) {
            casesArray = casesProp.default;
          }
        }

        const dynamicOutputs: PortDef[] = casesArray.map((_: any, index: number) => ({
          name: `case_${index}`,
          type: "main",
        }));
        dynamicOutputs.push({ name: "default", type: "main" });
        return dynamicOutputs;
      }
      return descriptor.outputs;
    }, [descriptor, nodeData?.cases]);

    return (
      <>
        <NodeSettingsPanel
          open={settingsOpen}
          onOpenChange={setSettingsOpen}
          nodeId={props.id}
          descriptor={descriptor}
        />
        {descriptor.type === "WEBHOOK_TRIGGER" && (
          <WebhookTriggerDialog
            open={webhookDialogOpen}
            onOpenChange={setWebhookDialogOpen}
            workflowId={props.id}
          />
        )}
        <BaseComponent
          {...props}
          id={props.id}
          icon={icon}
          name={isComingSoon ? `${nodeName} (Soon)` : nodeName}
          status={isComingSoon ? "initial" : nodeStatus}
          description={description}
          inputs={descriptor.inputs}
          outputs={outputs}
          onSettings={handleOpenSettings}
          onDoubleClick={handleOpenSettings}
          hasWarning={hasWarning}
        />
      </>
    );
  },
);

GenericNodeInner.displayName = "GenericNode";

/**
 * createGenericNode — Factory that creates a React component for a given descriptor.
 * Called once per descriptor at registration time.
 */
export function createGenericNode(
  descriptor: NodeDescriptor,
): React.ComponentType<NodeProps> {
  const Component = memo((props: NodeProps) => (
    <GenericNodeInner {...props} descriptor={descriptor} />
  ));
  Component.displayName = `GenericNode_${descriptor.type}`;
  return Component;
}
