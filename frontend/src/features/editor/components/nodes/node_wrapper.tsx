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
          <p className="font-medium text-xs text-foreground tracking-tight leading-tight">{name}</p>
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
