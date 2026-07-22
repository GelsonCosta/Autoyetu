import { Button } from "@/components/ui/button";
import { NodeToolbar, Position } from "@xyflow/react";
import { SettingsIcon, TrashIcon } from "lucide-react";
import { ReactNode } from "react";

interface WorkflowNodeProps {
  children: ReactNode;
  showToolBar?: boolean;
  onDelete?: () => void;
  onSettings?: () => void;
  name?: string;
  description?: string;
}

export function WorkflowNode({
  children,
  showToolBar = true,
  name,
  description,
  onDelete,
  onSettings,
}: WorkflowNodeProps) {
  return (
    <>
      {showToolBar && (
        <NodeToolbar>
          <Button size="sm" variant={"ghost"} onClick={onSettings}>
            <SettingsIcon />
          </Button>
          <Button size="sm" variant={"ghost"} onClick={onDelete}>
            <TrashIcon className="size-4" />
          </Button>
        </NodeToolbar>
      )}
      {children}
      {name && (
        <NodeToolbar
          position={Position.Bottom}
          isVisible
          className="max-w-50 text-center"
        >
          <p className="font-medium">{name}</p>
          <p className="text-muted-foreground truncate text-sm">
            {description}
          </p>
        </NodeToolbar>
      )}
    </>
  );
}
