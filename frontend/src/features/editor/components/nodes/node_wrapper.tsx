import { Button } from "@/components/ui/button";
import { NodeToolbar, Position } from "@xyflow/react";
import { SettingsIcon, TrashIcon } from "lucide-react";
import { ReactNode } from "react";
import { NodeRunDuration } from "./node-run-duration";

interface WorkflowNodeProps {
  children: ReactNode;
  showToolBar?: boolean;
  onDelete?: () => void;
  onSettings?: () => void;
  /** Used to look up this node's last run time; nothing is shown without it. */
  nodeId?: string;
  name?: string;
  description?: string;
}

export function WorkflowNode({
  children,
  showToolBar = true,
  nodeId,
  name,
  description,
  onDelete,
  onSettings,
}: WorkflowNodeProps) {
  return (
    <>
      {showToolBar && (
        <NodeToolbar className="flex items-center gap-0.5 bg-background/95 backdrop-blur-xs border border-border/80 p-0.5 rounded-md shadow-xs">
          <Button size="icon" variant="ghost" className="h-6 w-6 rounded text-muted-foreground hover:text-foreground" onClick={onSettings} title="Configurações">
            <SettingsIcon className="w-3.5 h-3.5" />
          </Button>
          <Button size="icon" variant="ghost" className="h-6 w-6 rounded text-muted-foreground hover:text-destructive" onClick={onDelete} title="Eliminar nó">
            <TrashIcon className="w-3.5 h-3.5" />
          </Button>
        </NodeToolbar>
      )}
      {children}
      {name && (
        <NodeToolbar
          position={Position.Bottom}
          isVisible
          className="max-w-44 text-center pointer-events-none select-none"
        >
          <div className="flex items-center justify-center gap-1.5 leading-tight">
            <p className="font-medium text-xs text-foreground tracking-tight">{name}</p>
            {nodeId && <NodeRunDuration nodeId={nodeId} className="text-[11px]" />}
          </div>
          {description && (
            <p className="text-muted-foreground truncate text-[10px] font-mono mt-0.5">
              {description}
            </p>
          )}
        </NodeToolbar>
      )}
    </>
  );
}
