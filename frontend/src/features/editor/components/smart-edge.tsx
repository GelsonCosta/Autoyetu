import React, { useState, useCallback } from "react";
import {
  BaseEdge,
  EdgeProps,
  EdgeLabelRenderer,
  getBezierPath,
  getSmoothStepPath,
  useReactFlow,
} from "@xyflow/react";
import { useSetAtom } from "jotai";
import { edgesAtom } from "../store/atoms";

/**
 * Gera um caminho Bézier suave e orgânico para conexões de sub-nós (model, tools, memory).
 * Garante que a linha NUNCA seja reta ou ortogonal, independentemente do alinhamento ou disposição.
 */
function getSubNodeCurvedPath({
  sourceX,
  sourceY,
  targetX,
  targetY,
  handleType,
}: {
  sourceX: number;
  sourceY: number;
  targetX: number;
  targetY: number;
  handleType?: string;
}): [string, number, number] {
  const dx = targetX - sourceX;
  const dy = targetY - sourceY;
  const absDx = Math.abs(dx);
  const absDy = Math.abs(dy);

  // Fator de curvatura vertical baseado na distância
  const curvatureY = Math.min(Math.max(absDy * 0.45, 30), 160);

  // Garantia absoluta de curva: se os nós estiverem alinhados verticalmente (|dx| < 35),
  // adiciona um deslocamento de arco lateral para NUNCA ser uma linha reta.
  let lateralBulge = 0;
  if (absDx < 35) {
    const isModel = handleType === "model";
    const defaultSign = isModel ? -1 : 1;
    const sign = dx === 0 ? defaultSign : dx > 0 ? 1 : -1;
    lateralBulge = sign * (35 - absDx);
  }

  // A ferramenta normalmente fica abaixo do agente (sourceY >= targetY)
  const isToolBelow = sourceY >= targetY;
  const cp1Y = isToolBelow ? sourceY - curvatureY : sourceY + curvatureY;
  const cp2Y = isToolBelow ? targetY + curvatureY : targetY - curvatureY;

  const cp1X = sourceX + lateralBulge * 0.75;
  const cp2X = targetX + lateralBulge * 0.75;

  const path = `M ${sourceX} ${sourceY} C ${cp1X} ${cp1Y}, ${cp2X} ${cp2Y}, ${targetX} ${targetY}`;
  const labelX = (sourceX + targetX) / 2 + lateralBulge * 0.5;
  const labelY = (sourceY + targetY) / 2;

  return [path, labelX, labelY];
}

export default function SmartEdge({
  id,
  source,
  target,
  sourceHandleId,
  targetHandleId,
  sourceX,
  sourceY,
  targetX,
  targetY,
  sourcePosition,
  targetPosition,
  style,
  markerEnd,
  label,
  labelStyle,
  labelBgStyle,
  labelBgPadding,
  labelBgBorderRadius,
  selected,
  animated,
}: EdgeProps) {
  const setEdges = useSetAtom(edgesAtom);
  const { getNode } = useReactFlow();
  const [hovered, setHovered] = useState(false);

  const isBackward = sourceX > targetX - 40;

  const isSubNodeConnection =
    targetHandleId === "model" ||
    sourceHandleId === "model" ||
    targetHandleId === "tools" ||
    sourceHandleId === "tool" ||
    sourceHandleId === "tools" ||
    targetHandleId === "memory" ||
    sourceHandleId === "memory" ||
    targetHandleId === "embedding" ||
    sourceHandleId === "embedding" ||
    targetHandleId === "vectorStore" ||
    sourceHandleId === "vectorStore" ||
    targetHandleId === "document" ||
    sourceHandleId === "document";

  const isModelOrMemoryConnection =
    targetHandleId === "model" ||
    sourceHandleId === "model" ||
    targetHandleId === "memory" ||
    sourceHandleId === "memory" ||
    targetHandleId === "embedding" ||
    sourceHandleId === "embedding" ||
    targetHandleId === "vectorStore" ||
    sourceHandleId === "vectorStore" ||
    targetHandleId === "document" ||
    sourceHandleId === "document";

  // Linhas de model, memory, embedding, etc. são sempre estáticas.
  // Linhas de tools só animam quando a tool específica estiver sendo executada (animated === true).
  const isEdgeAnimated = isModelOrMemoryConnection ? false : animated;

  let edgePath = "";
  let labelX = 0;
  let labelY = 0;

  if (isSubNodeConnection) {
    // Conexões com o AI Agent (model, tools, memory) NUNCA devem ser retas, sempre curvas
    const handleType =
      targetHandleId === "model" || sourceHandleId === "model"
        ? "model"
        : targetHandleId === "tools" || sourceHandleId === "tool" || sourceHandleId === "tools"
        ? "tools"
        : "memory";

    const [path, lx, ly] = getSubNodeCurvedPath({
      sourceX,
      sourceY,
      targetX,
      targetY,
      handleType,
    });
    edgePath = path;
    labelX = lx;
    labelY = ly;
  } else if (isBackward) {
    const [path, lx, ly] = getSmoothStepPath({
      sourceX,
      sourceY,
      sourcePosition,
      targetX,
      targetY,
      targetPosition,
      borderRadius: 20,
      offset: 40,
    });
    edgePath = path;
    labelX = lx;
    labelY = ly;
  } else {
    const [path, lx, ly] = getBezierPath({
      sourceX,
      sourceY,
      sourcePosition,
      targetX,
      targetY,
      targetPosition,
      curvature: 0.35,
    });
    edgePath = path;
    labelX = lx;
    labelY = ly;
  }

  const isActive = hovered || selected;

  let computedStroke = (style as any)?.stroke;
  if (!computedStroke) {
    if (targetHandleId === "model" || sourceHandleId === "model") {
      computedStroke = "#8b5cf6";
    } else if (targetHandleId === "tools" || sourceHandleId === "tool" || sourceHandleId === "tools") {
      computedStroke = "#f59e0b";
    } else if (targetHandleId === "memory" || sourceHandleId === "memory") {
      computedStroke = "#3b82f6";
    } else if (targetHandleId === "embedding" || sourceHandleId === "embedding") {
      computedStroke = "#10b981";
    } else if (targetHandleId === "vectorStore" || sourceHandleId === "vectorStore") {
      computedStroke = "#06b6d4";
    } else if (targetHandleId === "document" || sourceHandleId === "document") {
      computedStroke = "#ec4899";
    } else {
      computedStroke = "#b1b1b7";
    }
  }

  const baseColor = computedStroke;
  const activeColor = computedStroke !== "#b1b1b7" ? computedStroke : "#555555";
  const strokeWidth = isSubNodeConnection
    ? isActive
      ? 2
      : ((style?.strokeWidth as number) || 1.5)
    : isActive
      ? ((style?.strokeWidth as number) || 2) + 1
      : (style?.strokeWidth as number) || 2;


  const handleMouseEnter = useCallback(() => setHovered(true), []);
  const handleMouseLeave = useCallback(() => setHovered(false), []);

  const handleDelete = useCallback(
    (e: React.MouseEvent) => {
      e.stopPropagation();
      setEdges((eds) => eds.filter((edge) => edge.id !== id));
    },
    [id, setEdges],
  );

  const handleAddNode = useCallback(
    (e: React.MouseEvent) => {
      e.stopPropagation();
      const sourceNode = getNode(source as string);
      const targetNode = getNode(target as string);

      const midX =
        sourceNode && targetNode
          ? (sourceNode.position.x +
              (sourceNode.width ?? 0) / 2 +
              (targetNode.position.x + (targetNode.width ?? 0) / 2)) /
            2
          : labelX;
      const midY =
        sourceNode && targetNode
          ? (sourceNode.position.y +
              (sourceNode.height ?? 0) / 2 +
              (targetNode.position.y + (targetNode.height ?? 0) / 2)) /
            2
          : labelY;

      const addNodeAtEdge = (window as any).__editorAddNodeAtEdge;
      if (addNodeAtEdge) {
        addNodeAtEdge({
          edgeId: id,
          source,
          target,
          sourceHandle: sourceHandleId,
          targetHandle: targetHandleId,
          position: { x: midX, y: midY },
        });
      }
    },
    [
      id,
      source,
      target,
      sourceHandleId,
      targetHandleId,
      getNode,
      labelX,
      labelY,
    ],
  );

  return (
    <>
      <style>
        {`
          @keyframes smartEdgeDash {
            from { stroke-dashoffset: 12; }
            to { stroke-dashoffset: 0; }
          }
        `}
      </style>
      <BaseEdge
        id={id}
        path={edgePath}
        markerEnd={markerEnd}
        style={{
          ...style,
          stroke: isActive ? activeColor : baseColor,
          strokeWidth,
          strokeDasharray: isSubNodeConnection
            ? "4 4"
            : isEdgeAnimated
              ? "6 6"
              : (style as any)?.strokeDasharray,
          animation: isEdgeAnimated
            ? "smartEdgeDash 0.5s linear infinite"
            : undefined,
          strokeOpacity: isSubNodeConnection && !isActive ? 0.85 : 1,
          transition: "stroke 0.15s ease, stroke-width 0.15s ease",
        }}
      />

      {/* área de hover ampliada, igual n8n */}
      <path
        d={edgePath}
        fill="none"
        stroke="transparent"
        strokeWidth={20}
        style={{ cursor: "pointer" }}
        onMouseEnter={handleMouseEnter}
        onMouseLeave={handleMouseLeave}
      />

      <EdgeLabelRenderer>
        {label && !isSubNodeConnection && (
          <div
            style={{
              position: "absolute",
              transform: `translate(-50%, -50%) translate(${labelX}px, ${labelY}px)`,
              background: (labelBgStyle as any)?.fill || "#fff",
              padding: labelBgPadding
                ? `${(labelBgPadding as any)[1]}px ${(labelBgPadding as any)[0]}px`
                : "4px 6px",
              borderRadius: labelBgBorderRadius || 4,
              color: (labelStyle as any)?.fill || "#000",
              fontSize: (labelStyle as any)?.fontSize || 10,
              fontWeight: (labelStyle as any)?.fontWeight || 500,
              pointerEvents: "all",
            }}
            className="nodrag nopan"
          >
            {label}
          </div>
        )}

        {isActive && (
          <div
            onMouseEnter={handleMouseEnter}
            onMouseLeave={handleMouseLeave}
            style={{
              position: "absolute",
              transform: `translate(-50%, -50%) translate(${labelX}px, ${labelY}px)`,
              display: "flex",
              gap: 4,
              pointerEvents: "all",
            }}
            className="nodrag nopan"
          >
            {!isSubNodeConnection && (
              <button
                onClick={handleAddNode}
                title="Adicionar nó"
                style={{
                  width: 20,
                  height: 20,
                  borderRadius: "50%",
                  border: "1px solid #d1d5db",
                  background: "#fff",
                  color: "#555",
                  display: "flex",
                  alignItems: "center",
                  justifyContent: "center",
                  cursor: "pointer",
                  boxShadow: "0 1px 3px rgba(0,0,0,0.15)",
                  fontSize: 13,
                  lineHeight: 1,
                  padding: 0,
                }}
              >
                +
              </button>
            )}
            <button
              onClick={handleDelete}
              title="Remover conexão"
              style={{
                width: 20,
                height: 20,
                borderRadius: "50%",
                border: "1px solid #d1d5db",
                background: "#fff",
                color: "#555",
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                cursor: "pointer",
                boxShadow: "0 1px 3px rgba(0,0,0,0.15)",
                fontSize: 11,
                lineHeight: 1,
                padding: 0,
              }}
            >
              ✕
            </button>
          </div>
        )}
      </EdgeLabelRenderer>
    </>
  );
}
