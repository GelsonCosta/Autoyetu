"use client";

import { useReactFlow } from "@xyflow/react";
import { useCallback, useMemo } from "react";
import { toast } from "sonner";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet";
import { NodeType } from "@/features/workflows/types/workflow.types";
import { Separator } from "@/components/ui/separator";
import { useNodeDescriptors } from "../hooks/use-node-descriptors";
import type { NodeDescriptor } from "../types/node-descriptor.types";
import { generateUniqueVariableName } from "../utils/naming";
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

// Map icon names from descriptors to Lucide icons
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

function getNodeIcon(
  descriptor: NodeDescriptor,
): React.ComponentType<{ className?: string }> | string {
  const icon = descriptor.icon;
  // If it starts with "/" it's a path to an SVG
  if (icon.startsWith("/")) return icon;
  // Try to find in icon map
  return ICON_MAP[icon] || GlobeIcon;
}

interface NodeSelectorProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  children: React.ReactNode;
}

export function NodeSelector({
  open,
  onOpenChange,
  children,
}: NodeSelectorProps) {
  const { setNodes, getNodes, screenToFlowPosition } = useReactFlow();
  const { data: descriptors } = useNodeDescriptors();

  const triggerDescriptors = useMemo(
    () => (descriptors ?? []).filter((d) => d.category === "trigger"),
    [descriptors],
  );
  const actionDescriptors = useMemo(
    () => (descriptors ?? []).filter((d) => d.category === "action"),
    [descriptors],
  );
  const flowDescriptors = useMemo(
    () => (descriptors ?? []).filter((d) => d.category === "flow"),
    [descriptors],
  );
  const transformDescriptors = useMemo(
    () => (descriptors ?? []).filter((d) => d.category === "transform"),
    [descriptors],
  );

  const handleNodeSelect = useCallback(
    (descriptor: NodeDescriptor) => {
      // Restrict to max 1 MANUAL_TRIGGER per workflow
      if (descriptor.type === NodeType.MANUAL_TRIGGER) {
        const nodes = getNodes();
        const hasManualTrigger = nodes.some(
          (node) => node.type === NodeType.MANUAL_TRIGGER,
        );
        if (hasManualTrigger) {
          toast.error("Apenas 1 Manual Trigger é permitido por workflow");
          return;
        }
      }

      setNodes((nodes) => {
        const hasInitialTrigger = nodes.some(
          (node) => node.type === NodeType.INITIAL,
        );

        const centerX = window.innerWidth / 2;
        const centerY = window.innerHeight / 2;

        const flowPosition = screenToFlowPosition({
          x: centerX + (Math.random() - 0.5) * 200,
          y: centerY + (Math.random() - 0.5) * 200,
        });

        const hasVariableName = descriptor.properties?.some(
          (p) => p.name === "variableName",
        );

        const nodeData: Record<string, any> = { name: descriptor.displayName };
        if (hasVariableName) {
          const effectiveNodes = hasInitialTrigger
            ? nodes.filter((n) => n.type !== NodeType.INITIAL)
            : nodes;
          nodeData.variableName = generateUniqueVariableName(
            descriptor.type,
            effectiveNodes,
          );
        }

        const newNode = {
          id: crypto.randomUUID(),
          data: nodeData,
          position: flowPosition,
          type: descriptor.type,
        };

        if (hasInitialTrigger) {
          return [newNode];
        }

        return [...nodes, newNode];
      });

      onOpenChange(false);
    },
    [setNodes, getNodes, onOpenChange, screenToFlowPosition, descriptors],
  );

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetTrigger render={children as React.ReactElement} />
      <SheetContent side="right" className="w-full sm:max-w-md overflow-y-auto">
        <SheetHeader>
          <SheetTitle>What triggers this workflow?</SheetTitle>
          <SheetDescription>
            A trigger is a step that starts your workflow.
          </SheetDescription>
        </SheetHeader>

        {/* Triggers */}
        <div>
          {triggerDescriptors.map((desc) => (
            <NodeTypeItem
              key={desc.type}
              descriptor={desc}
              onClick={() => handleNodeSelect(desc)}
            />
          ))}
        </div>

        <Separator />

        {/* Actions */}
        <SheetHeader className="mt-2">
          <SheetTitle>Actions</SheetTitle>
          <SheetDescription>
            Add an action to execute after the trigger.
          </SheetDescription>
        </SheetHeader>
        <div>
          {actionDescriptors.map((desc) => (
            <NodeTypeItem
              key={desc.type}
              descriptor={desc}
              onClick={() => handleNodeSelect(desc)}
            />
          ))}
        </div>

        {flowDescriptors.length > 0 && (
          <>
            <Separator />
            <SheetHeader className="mt-2">
              <SheetTitle>Flow Control</SheetTitle>
              <SheetDescription>
                Manage the execution flow (If, Switch, Loop, etc).
              </SheetDescription>
            </SheetHeader>
            <div>
              {flowDescriptors.map((desc) => (
                <NodeTypeItem
                  key={desc.type}
                  descriptor={desc}
                  onClick={() => handleNodeSelect(desc)}
                />
              ))}
            </div>
          </>
        )}

        {transformDescriptors.length > 0 && (
          <>
            <Separator />
            <SheetHeader className="mt-2">
              <SheetTitle>Data Transformation</SheetTitle>
              <SheetDescription>
                Transform and parse data formats.
              </SheetDescription>
            </SheetHeader>
            <div>
              {transformDescriptors.map((desc) => (
                <NodeTypeItem
                  key={desc.type}
                  descriptor={desc}
                  onClick={() => handleNodeSelect(desc)}
                />
              ))}
            </div>
          </>
        )}
      </SheetContent>
    </Sheet>
  );
}

// ── Single Node Type Item ──────────────────────────────────────

function NodeTypeItem({
  descriptor,
  onClick,
}: {
  descriptor: NodeDescriptor;
  onClick: () => void;
}) {
  const Icon = getNodeIcon(descriptor);
  const isComingSoon = descriptor.comingSoon;

  return (
    <div
      className={`w-full justify-start h-auto py-5 px-4 rounded-none border-l-2 border-transparent hover:border-l-primary transition-colors ${
        isComingSoon
          ? "opacity-50 cursor-not-allowed"
          : "cursor-pointer"
      }`}
      onClick={isComingSoon ? undefined : onClick}
    >
      <div className="flex items-center gap-6 w-full overflow-hidden">
        {typeof Icon === "string" ? (
          <img
            src={Icon}
            alt={descriptor.displayName}
            className="size-5 object-contain rounded-sm"
          />
        ) : (
          <Icon className="size-5" />
        )}
        <div className="flex flex-col items-start text-left">
          <span className="font-medium text-sm">
            {descriptor.displayName}
            {isComingSoon && (
              <span className="ml-2 text-[10px] font-semibold uppercase bg-muted text-muted-foreground px-1.5 py-0.5 rounded">
                Soon
              </span>
            )}
          </span>
          <span className="text-xs text-muted-foreground">
            {descriptor.description}
          </span>
        </div>
      </div>
    </div>
  );
}
