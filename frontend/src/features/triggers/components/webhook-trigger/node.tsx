"use client";

import { NodeProps } from "@xyflow/react";
import { memo, useState } from "react";
import { BaseTriggerNode } from "../base-trigger-node";
import { WebhookIcon } from "lucide-react";
import { WebhookTriggerDialog } from "./dialog";
import { NodeStatus } from "@/components/node-status-indicator";

type WebhookTriggerNodeData = {
  name?: string;
  status?: NodeStatus;
};

export const WebhookTriggerNode = memo((props: NodeProps) => {
  const [dialogOpen, setDialogOpen] = useState(false);

  const handleOpenSettings = () => setDialogOpen(true);
  const nodeData = props.data as WebhookTriggerNodeData;
  const nodeStatus = nodeData?.status || "initial";
  const nodeName = nodeData?.name || "Webhook Trigger";

  return (
    <>
      <WebhookTriggerDialog open={dialogOpen} onOpenChange={setDialogOpen} workflowId={props.id} />
      <BaseTriggerNode
        {...props}
        icon={WebhookIcon}
        name={nodeName}
        status={nodeStatus}
        onSettings={handleOpenSettings}
        onDoubleClick={handleOpenSettings}
      />
    </>
  );
});

WebhookTriggerNode.displayName = "WebhookTriggerNode";
