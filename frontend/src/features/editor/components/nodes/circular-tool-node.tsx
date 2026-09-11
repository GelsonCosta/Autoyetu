import { type NodeProps, Handle, Position } from "@xyflow/react";
import { memo, useState, useMemo } from "react";
import { Wrench, Database, FileText, Layers, Cpu, Loader2, Check, AlertCircle } from "lucide-react";
import { NodeStatus } from "@/components/node-status-indicator";
import { NodeSettingsPanel } from "../node-settings-panel";
import type { NodeDescriptor } from "../../types/node-descriptor.types";
import { NodeIcon } from "../node-icon-helper";

interface CircularToolNodeProps extends NodeProps {
  descriptor: NodeDescriptor;
}

export const CircularToolNode = memo((props: CircularToolNodeProps) => {
  const [settingsOpen, setSettingsOpen] = useState(false);
  const nodeData = (props.data as Record<string, any>) || {};
  const nodeName = nodeData.name || props.descriptor?.displayName || "Sub Node";
  const icon = props.descriptor?.icon || "wrench";

  const nodeType = props.descriptor?.type || props.type || "";
  const rootCategory = props.descriptor?.rootCategoryId || "";
  const integrationId = props.descriptor?.integrationId || "";

  const isModel =
    nodeType.endsWith("_CHAT_MODEL") ||
    nodeType.startsWith("AI_MODEL_") ||
    rootCategory === "ai_models" ||
    integrationId === "ai_models";

  const isMemory =
    nodeType.startsWith("AI_MEMORY_") ||
    rootCategory === "ai_memory" ||
    integrationId === "ai_memory";

  const isVectorStore =
    nodeType.startsWith("AI_VECTOR_STORE_") ||
    rootCategory === "ai_vector_stores" ||
    integrationId === "ai_vector_stores";

  const isEmbedding =
    nodeType.startsWith("AI_EMBEDDINGS_") ||
    rootCategory === "ai_embeddings" ||
    integrationId === "ai_embeddings";

  const isDocumentLoader =
    nodeType.startsWith("AI_DOCUMENT_LOADER_") ||
    rootCategory === "ai_documents" ||
    integrationId === "ai_documents";

  const isMCPTool =
    nodeType.startsWith("AI_TOOL_MCP_") ||
    props.descriptor?.groupId === "mcp_google_tools" ||
    nodeData?.isMCPTool === true;

  // Dynamic Theme according to AI Sub-node Category
  const theme = useMemo(() => {
    if (isMCPTool) {
      return {
        handleId: "tool",
        handleBg: "!bg-amber-500",
        borderClass: "border-amber-500/80 group-hover:border-amber-400",
        glowClass: "shadow-[0_0_14px_rgba(245,158,11,0.35)] group-hover:shadow-[0_0_20px_rgba(245,158,11,0.55)]",
        gradientClass: "from-amber-500/20 via-orange-500/10 to-transparent",
        dotBg: "bg-amber-500",
        labelBorderHover: "group-hover:border-amber-500/50",
        DefaultIcon: Wrench,
        iconColor: "text-amber-400",
      };
    }
    if (isModel) {
      return {
        handleId: "model",
        handleBg: "!bg-purple-500",
        borderClass: "border-purple-500/70 group-hover:border-purple-400",
        glowClass: "shadow-[0_0_12px_rgba(168,85,247,0.3)] group-hover:shadow-[0_0_18px_rgba(168,85,247,0.45)]",
        gradientClass: "from-purple-500/15 via-violet-500/5 to-transparent",
        dotBg: "bg-purple-500",
        labelBorderHover: "group-hover:border-purple-500/50",
        DefaultIcon: Cpu,
        iconColor: "text-purple-400",
      };
    }
    if (isMemory) {
      return {
        handleId: "memory",
        handleBg: "!bg-blue-500",
        borderClass: "border-blue-500/70 group-hover:border-blue-400",
        glowClass: "shadow-[0_0_12px_rgba(59,130,246,0.3)] group-hover:shadow-[0_0_18px_rgba(59,130,246,0.45)]",
        gradientClass: "from-blue-500/15 via-cyan-500/5 to-transparent",
        dotBg: "bg-blue-500",
        labelBorderHover: "group-hover:border-blue-500/50",
        DefaultIcon: Database,
        iconColor: "text-blue-400",
      };
    }
    if (isVectorStore) {
      return {
        handleId: "vectorStore",
        handleBg: "!bg-cyan-500",
        borderClass: "border-cyan-500/70 group-hover:border-cyan-400",
        glowClass: "shadow-[0_0_12px_rgba(6,182,212,0.3)] group-hover:shadow-[0_0_18px_rgba(6,182,212,0.45)]",
        gradientClass: "from-cyan-500/15 via-teal-500/5 to-transparent",
        dotBg: "bg-cyan-500",
        labelBorderHover: "group-hover:border-cyan-500/50",
        DefaultIcon: Database,
        iconColor: "text-cyan-400",
      };
    }
    if (isEmbedding) {
      return {
        handleId: "embedding",
        handleBg: "!bg-emerald-500",
        borderClass: "border-emerald-500/70 group-hover:border-emerald-400",
        glowClass: "shadow-[0_0_12px_rgba(16,185,129,0.3)] group-hover:shadow-[0_0_18px_rgba(16,185,129,0.45)]",
        gradientClass: "from-emerald-500/15 via-green-500/5 to-transparent",
        dotBg: "bg-emerald-500",
        labelBorderHover: "group-hover:border-emerald-500/50",
        DefaultIcon: Layers,
        iconColor: "text-emerald-400",
      };
    }
    if (isDocumentLoader) {
      return {
        handleId: "document",
        handleBg: "!bg-orange-500",
        borderClass: "border-orange-500/70 group-hover:border-orange-400",
        glowClass: "shadow-[0_0_12px_rgba(249,115,22,0.3)] group-hover:shadow-[0_0_18px_rgba(249,115,22,0.45)]",
        gradientClass: "from-orange-500/15 via-amber-500/5 to-transparent",
        dotBg: "bg-orange-500",
        labelBorderHover: "group-hover:border-orange-500/50",
        DefaultIcon: FileText,
        iconColor: "text-orange-400",
      };
    }
    // Default: Tool
    return {
      handleId: "tool",
      handleBg: "!bg-amber-500",
      borderClass: "border-amber-500/70 group-hover:border-amber-400",
      glowClass: "shadow-[0_0_12px_rgba(245,158,11,0.3)] group-hover:shadow-[0_0_18px_rgba(245,158,11,0.45)]",
      gradientClass: "from-amber-500/15 via-yellow-500/5 to-transparent",
      dotBg: "bg-amber-500",
      labelBorderHover: "group-hover:border-amber-500/50",
      DefaultIcon: Wrench,
      iconColor: "text-amber-400",
    };
  }, [isMCPTool, isModel, isMemory, isVectorStore, isEmbedding, isDocumentLoader]);

  const handleOpenSettings = () => {
    setSettingsOpen(true);
  };

  const status = (nodeData.status as NodeStatus) || "initial";
  const isLoading = status === "loading";
  const isSuccess = status === "success";
  const isError = status === "error";

  let statusBorderClass = theme.borderClass;
  let statusGlowClass = theme.glowClass;
  let dotBg = theme.dotBg;

  if (isLoading) {
    statusBorderClass = "!border-amber-500 dark:!border-amber-400 ring-2 ring-amber-500/80 dark:ring-amber-400/60";
    statusGlowClass = "shadow-[0_0_16px_rgba(217,119,6,0.45)] dark:shadow-[0_0_18px_rgba(245,158,11,0.65)]";
    dotBg = "!bg-amber-600 dark:!bg-amber-500";
  } else if (isSuccess) {
    statusBorderClass = "!border-emerald-500/90 ring-1 ring-emerald-500/40";
    statusGlowClass = "shadow-[0_0_12px_rgba(16,185,129,0.4)]";
    dotBg = "!bg-emerald-500";
  } else if (isError) {
    statusBorderClass = "!border-rose-500/90 ring-1 ring-rose-500/40";
    statusGlowClass = "shadow-[0_0_12px_rgba(244,63,94,0.4)]";
    dotBg = "!bg-rose-500";
  }

  const IconComponent = theme.DefaultIcon;

  return (
    <>
      <NodeSettingsPanel
        open={settingsOpen}
        onOpenChange={setSettingsOpen}
        nodeId={props.id}
        descriptor={props.descriptor}
      />

      <div
        onDoubleClick={handleOpenSettings}
        className="group relative flex flex-col items-center select-none cursor-pointer"
      >
        {/* Top Handle connected to Agent's respective socket */}
        <Handle
          type="source"
          position={Position.Top}
          id={theme.handleId}
          isConnectable={true}
          className={`!w-2 !h-2 ${theme.handleBg} !border-2 !border-background shadow-2xs hover:scale-125 transition-transform cursor-crosshair z-30`}
        />

        {/* Squircle Badge (Technical Sub-node) */}
        <div
          className={`relative w-10 h-10 rounded-lg bg-card border border-border shadow-xs hover:border-primary/50 hover:shadow-sm transition-all duration-150 flex items-center justify-center ${
            isLoading ? "border-amber-500/80 ring-1 ring-amber-500/30" : isSuccess ? "border-emerald-500/60" : isError ? "border-destructive/60" : ""
          } ${props.selected ? "ring-2 ring-primary/80 border-primary" : ""}`}
        >
          {/* Service / Node Icon */}
          <div className="relative z-10 w-5 h-5 flex items-center justify-center">
            {icon ? (
              <NodeIcon icon={icon} className="w-4 h-4 object-contain" />
            ) : (
              <IconComponent className={`w-4 h-4 ${theme.iconColor}`} />
            )}
          </div>

          {/* Mini Status Indicator */}
          {(isLoading || isSuccess || isError) && (
            <div
              className={`absolute -bottom-1 -right-1 size-3.5 rounded-full bg-card border border-border flex items-center justify-center shadow-2xs ${
                isLoading ? "text-amber-500" : isSuccess ? "text-emerald-500" : "text-destructive"
              }`}
            >
              {isLoading ? (
                <Loader2 className="w-2.5 h-2.5 animate-spin" />
              ) : isSuccess ? (
                <Check className="w-2.5 h-2.5 stroke-[3]" />
              ) : (
                <AlertCircle className="w-2.5 h-2.5" />
              )}
            </div>
          )}
        </div>

        {/* Clean Label Text below the squircle */}
        <span
          className="mt-1 max-w-[110px] text-[10px] font-mono text-center truncate select-none text-muted-foreground group-hover:text-foreground transition-colors"
          title={nodeName}
        >
          {nodeName}
        </span>

        {/* Target Handle for Vector Stores receiving Embeddings */}
        {isVectorStore && (
          <Handle
            type="target"
            position={Position.Bottom}
            id="embedding"
            className="!w-2.5 !h-2.5 !bg-emerald-500 !border-2 !border-background shadow hover:scale-125 transition-transform"
          />
        )}

        {/* Sub-inputs handle (e.g. for Vector Retriever tool receiving a vectorStore) */}
        {props.descriptor?.inputs?.some((p) => p.name === "vectorStore" || p.type === "ai_vectorStore") && (
          <Handle
            type="target"
            position={Position.Bottom}
            id="vectorStore"
            className="!w-2.5 !h-2.5 !bg-cyan-500 !border-2 !border-background shadow hover:scale-125 transition-transform"
          />
        )}
      </div>
    </>
  );
});

CircularToolNode.displayName = "CircularToolNode";
