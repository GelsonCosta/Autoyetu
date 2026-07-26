"use client";

import { useCallback, useState } from "react";
import { useReactFlow } from "@xyflow/react";
import { useAtomValue } from "jotai";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import { DynamicNodeForm } from "./dynamic-node-form";
import { NodeIOPanel } from "./node-io-panel";
import type { NodeDescriptor } from "../types/node-descriptor.types";
import { nodeIODataAtom } from "../store/atoms";

interface NodeSettingsPanelProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  nodeId: string;
  descriptor: NodeDescriptor;
}

type TabId = "settings" | "input" | "output";

/**
 * NodeSettingsPanel — Right drawer with tabs for Settings, Input, and Output.
 * Settings tab renders the DynamicNodeForm from the descriptor.
 * Input/Output tabs show the I/O data from the last execution.
 */
export function NodeSettingsPanel({
  open,
  onOpenChange,
  nodeId,
  descriptor,
}: NodeSettingsPanelProps) {
  const { setNodes, getNode } = useReactFlow();
  const [activeTab, setActiveTab] = useState<TabId>("settings");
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

  const tabs: { id: TabId; label: string; badge?: number }[] = [
    { id: "settings", label: "Settings" },
    {
      id: "input",
      label: "Input",
      badge: ioData?.input ? 1 : undefined,
    },
    {
      id: "output",
      label: "Output",
      badge: ioData?.output ? 1 : undefined,
    },
  ];

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent side="right" className="w-[100vw] sm:max-w-xl md:max-w-2xl h-full flex flex-col p-0 overflow-hidden gap-0">
        <SheetHeader className="p-6 md:p-8 pb-4 shrink-0 border-b">
          <SheetTitle className="text-xl font-bold">{descriptor.displayName}</SheetTitle>
          <SheetDescription className="text-sm mt-1">{descriptor.description}</SheetDescription>
        </SheetHeader>

        {/* Tabs */}
        <div className="flex border-b px-6 md:px-8 bg-muted/10 overflow-x-auto flex-nowrap whitespace-nowrap scrollbar-none shrink-0">
          {tabs.map((tab) => (
            <button
              key={tab.id}
              type="button"
              onClick={() => setActiveTab(tab.id)}
              className={`px-4 py-3 text-sm font-medium border-b-2 transition-colors cursor-pointer shrink-0 ${
                activeTab === tab.id
                  ? "border-primary text-primary"
                  : "border-transparent text-muted-foreground hover:text-foreground"
              }`}
            >
              {tab.label}
              {tab.badge && (
                <span className="ml-1.5 inline-flex items-center justify-center h-4 w-4 text-[10px] font-bold bg-primary/10 text-primary rounded-full">
                  {tab.badge}
                </span>
              )}
            </button>
          ))}
        </div>

        {/* Tab Content */}
        <div className="flex-1 overflow-y-auto p-6 md:p-8">
          {activeTab === "settings" && (
            <DynamicNodeForm
              descriptor={descriptor}
              values={nodeData}
              onChange={handleValuesChange}
              onSubmit={handleSubmit}
            />
          )}
          {activeTab === "input" && (
            <NodeIOPanel
              data={ioData?.input}
              emptyMessage="No input data yet. Execute the workflow to see input data for this node."
            />
          )}
          {activeTab === "output" && (
            <NodeIOPanel
              data={ioData?.output}
              emptyMessage="No output data yet. Execute the workflow to see output data for this node."
            />
          )}
        </div>
      </SheetContent>
    </Sheet>
  );
}
