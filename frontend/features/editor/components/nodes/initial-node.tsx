import { memo } from "react";
import { NodeProps } from "@xyflow/react";
import { PlaceholderNode } from "@/components/placeholder-node";
import { PlusIcon } from "lucide-react";
import { WorkflowNode } from "./node_wrapper";

export const InitialNode = memo((props: NodeProps) => {
  return (
    <WorkflowNode showToolBar={false}>
      <PlaceholderNode {...props} onClick={() => {}}>
        <div className="cursor-pointer flex items-center justify-center">
          <PlusIcon className="size-4" />
        </div>
      </PlaceholderNode>
    </WorkflowNode>
  );
});

InitialNode.displayName = "InitialNode";
