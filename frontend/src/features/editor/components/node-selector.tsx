"use client";

import { useReactFlow } from "@xyflow/react";
import { useCallback, useMemo, useState } from "react";
import { toast } from "sonner";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet";
import { Input } from "@/components/ui/input";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { NodeType } from "@/features/workflows/types/workflow.types";
import {
  useNodeDescriptors,
  useNodeHierarchy,
  useSearchNodeTypes,
} from "../hooks/use-node-descriptors";
import type {
  NodeDescriptor,
  GroupWithNodes,
  IntegrationWithGroups,
  RootCategoryWithIntegrations,
} from "../types/node-descriptor.types";
import { generateUniqueVariableName } from "../utils/naming";
import { useNavigate } from "@tanstack/react-router";
import { NodeIcon } from "./node-icon-helper";
import {
  Search,
  X,
  ChevronRight,
  ArrowLeft,
  Layers,
  Plus,
  Wrench,
  Bot,
} from "lucide-react";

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
  const navigate = useNavigate();
  const { setNodes, getNodes, screenToFlowPosition } = useReactFlow();
  const { data: descriptors } = useNodeDescriptors();
  const { data: hierarchyData, isLoading: isLoadingHierarchy } = useNodeHierarchy();

  const [searchQuery, setSearchQuery] = useState("");
  const { data: searchResults, isLoading: isLoadingSearch } = useSearchNodeTypes(searchQuery);

  // Drill-down navigation stack with animation direction
  const [selectedRootCategory, setSelectedRootCategory] = useState<RootCategoryWithIntegrations | null>(null);
  const [selectedIntegration, setSelectedIntegration] = useState<IntegrationWithGroups | null>(null);
  const [navDirection, setNavDirection] = useState<"forward" | "backward">("forward");

  const rootCategories = hierarchyData?.hierarchy?.rootCategories ?? [];

  // Mode toggle: 'all' or 'tools'
  const [activeTab, setActiveTab] = useState<"all" | "tools">("all");

  const filteredSearchResults = useMemo((): NodeDescriptor[] => {
    if (!searchResults) return [];
    return searchResults.filter((node: NodeDescriptor) => {
      const isMCP = node.type.startsWith("AI_TOOL_MCP_") || (Boolean(node.groupId && node.groupId.startsWith("mcp_")));
      const isAITool = node.type.startsWith("AI_TOOL_");
      if (activeTab === "all") {
        if (node.type === "AI_TOOL_AGENT") return true;
        return !isMCP && !isAITool;
      }
      return isMCP || isAITool || node.category === "action";
    });
  }, [searchResults, activeTab]);

  const handleOpenChange = (isOpen: boolean) => {
    if (!isOpen) {
      // Reset stack on close
      setSearchQuery("");
      setSelectedRootCategory(null);
      setSelectedIntegration(null);
      setNavDirection("forward");
      setActiveTab("all");
    }
    onOpenChange(isOpen);
  };

  const handleSelectRootCategory = (rootCat: RootCategoryWithIntegrations) => {
    setNavDirection("forward");
    setSelectedRootCategory(rootCat);
  };

  const handleSelectIntegration = (integ: IntegrationWithGroups) => {
    const allNodes = integ.groups?.flatMap((g) => g.nodes) ?? [];

    if (allNodes.length === 1 && !integ.isComingSoon) {
      handleNodeSelect(allNodes[0]);
      return;
    }

    setNavDirection("forward");
    setSelectedIntegration(integ);
  };

  const handleBack = () => {
    setNavDirection("backward");
    if (selectedIntegration) {
      setSelectedIntegration(null);
    } else if (selectedRootCategory) {
      setSelectedRootCategory(null);
    }
  };

  const handleNodeSelect = useCallback(
    (descriptor: NodeDescriptor, asTool?: boolean) => {
      if (descriptor.comingSoon) {
        toast.info(`O nó "${descriptor.displayName}" estará disponível em breve!`);
        return;
      }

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

      const isToolNode =
        asTool ??
        (activeTab === "tools" ||
          descriptor.rootCategoryId === "ai_tool" ||
          descriptor.integrationId === "ai_tools" ||
          descriptor.type.startsWith("AI_TOOL_"));

      setNodes((nodes) => {
        const hasInitialTrigger = nodes.some(
          (node) => node.type === "INITIAL" || node.type === NodeType.INITIAL,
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

        const nodeData: Record<string, any> = {
          name: descriptor.displayName,
          version: descriptor.version || 1,
          isTool: isToolNode,
          isMCPTool: descriptor.type.startsWith("AI_TOOL_MCP_"),
        };

        // Populate default property values from descriptor
        descriptor.properties?.forEach((prop) => {
          if (prop.default !== undefined && !(prop.name in nodeData)) {
            nodeData[prop.name] = prop.default;
          }
        });

        if (hasVariableName) {
          const effectiveNodes = hasInitialTrigger
            ? nodes.filter((n) => n.type !== "INITIAL" && n.type !== NodeType.INITIAL)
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

      handleOpenChange(false);
    },
    [setNodes, getNodes, screenToFlowPosition, activeTab],
  );

  const isSearching = searchQuery.trim().length > 0;

  // Header Title & Subtitle based on drill-down level
  let headerTitle = "Adicionar Nó";
  let headerSubTitle = "Explore os nós disponíveis por categoria ou pesquise diretamente.";

  if (selectedIntegration) {
    headerTitle = formatDisplayName(selectedIntegration.displayName);
    headerSubTitle = "Selecione uma ação para adicionar ao fluxo.";
  } else if (selectedRootCategory) {
    headerTitle = formatDisplayName(selectedRootCategory.displayName);
    headerSubTitle = "Selecione uma integração ou grupo.";
  }

  return (
    <Sheet open={open} onOpenChange={handleOpenChange}>
      <SheetTrigger render={children as React.ReactElement} />
      <SheetContent side="right" className="w-full sm:max-w-md p-0 flex flex-col h-full bg-background border-l shadow-2xl">
        {/* Submenu Header with Back Button */}
        <SheetHeader className="p-4 border-b shrink-0 space-y-3 bg-muted/20">
          <div className="flex items-center gap-2">
            {(selectedRootCategory || selectedIntegration) && !isSearching && (
              <Button
                variant="ghost"
                size="icon"
                onClick={handleBack}
                className="size-8 hover:bg-muted shrink-0 text-foreground"
              >
                <ArrowLeft className="size-4" />
              </Button>
            )}

            <div className="min-w-0 flex-1">
              <SheetTitle className="text-base font-bold truncate">
                {headerTitle}
              </SheetTitle>
              <SheetDescription className="text-xs text-muted-foreground truncate">
                {headerSubTitle}
              </SheetDescription>
            </div>
          </div>

          <div className="relative">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 size-4 text-muted-foreground" />
            <Input
              placeholder="Pesquisar nós ou integrações..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="pl-9 pr-8 h-9 text-sm font-sans"
            />
            {searchQuery && (
              <button
                type="button"
                onClick={() => setSearchQuery("")}
                className="absolute right-2.5 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
              >
                <X className="size-4" />
              </button>
            )}
          </div>

          {/* Mode Switch: Todos os Nós vs AI Tools */}
          {!selectedRootCategory && !selectedIntegration && !isSearching && (
            <div className="flex rounded-lg bg-muted/60 p-1 border border-border text-xs">
              <button
                type="button"
                onClick={() => setActiveTab("all")}
                className={`flex-1 py-1 px-2.5 rounded-md font-medium text-xs transition-all ${
                  activeTab === "all"
                    ? "bg-background text-foreground shadow-xs font-semibold"
                    : "text-muted-foreground hover:text-foreground"
                }`}
              >
                Todos os Nós
              </button>
              <button
                type="button"
                onClick={() => setActiveTab("tools")}
                className={`flex-1 py-1 px-2.5 rounded-md font-medium text-xs flex items-center justify-center gap-1.5 transition-all ${
                  activeTab === "tools"
                    ? "bg-background text-foreground shadow-xs font-semibold"
                    : "text-muted-foreground hover:text-foreground"
                }`}
              >
                <Wrench className="w-3.5 h-3.5" />
                AI Tools
              </button>
            </div>
          )}
        </SheetHeader>

        {/* Submenu Content Area */}
        <div className="flex-1 overflow-y-auto p-3">
          {isSearching ? (
            /* Search Results (Flat List) */
            <div className="space-y-2 animate-in fade-in duration-200">
              <div className="text-xs font-semibold text-muted-foreground uppercase tracking-wider px-2 py-1 flex items-center justify-between">
                <span>Resultados da Pesquisa</span>
                <Badge variant="outline" className="text-[10px]">
                  {filteredSearchResults.length}
                </Badge>
              </div>

              {isLoadingSearch ? (
                <div className="p-8 text-center text-sm text-muted-foreground animate-pulse">
                  A pesquisar nós...
                </div>
              ) : filteredSearchResults.length > 0 ? (
                <div className="space-y-1">
                  {filteredSearchResults.map((node) => (
                    <NodeItem
                      key={node.type}
                      node={node}
                      asTool={activeTab === "tools"}
                      onClick={() => handleNodeSelect(node, activeTab === "tools")}
                    />
                  ))}
                </div>
              ) : (
                <div className="p-8 text-center space-y-2">
                  <p className="text-sm text-muted-foreground">
                    Nenhum nó encontrado para "{searchQuery}".
                  </p>
                </div>
              )}
            </div>
          ) : isLoadingHierarchy ? (
            <div className="p-8 text-center text-sm text-muted-foreground animate-pulse">
              A carregar categorias...
            </div>
          ) : selectedIntegration ? (
            /* Level 2 View: Action Groups and Nodes for Selected Integration */
            <div
              key={selectedIntegration.id}
              className={`space-y-4 animate-in fade-in ${
                navDirection === "forward"
                  ? "slide-in-from-right-6"
                  : "slide-in-from-left-6"
              } duration-200 ease-out`}
            >
              {(() => {
                const groupsWithVisibleNodes = (selectedIntegration.groups ?? []).filter((group) =>
                  group.nodes.some(
                    (node) => !node.type.startsWith("AI_TOOL_") && !node.type.startsWith("AI_TOOL_MCP_")
                  )
                );

                if (groupsWithVisibleNodes.length === 0) {
                  return (
                    <div className="p-6 text-center space-y-2 border border-dashed rounded-lg bg-card/40 my-4">
                      <p className="text-xs text-muted-foreground">
                        Nenhuma ação disponível nesta categoria para o fluxo.
                      </p>
                    </div>
                  );
                }

                return groupsWithVisibleNodes.map((group) => (
                  <ActionGroupList
                    key={group.id}
                    group={group}
                    hideHeader={groupsWithVisibleNodes.length === 1}
                    onNodeSelect={handleNodeSelect}
                  />
                ));
              })()}
            </div>
          ) : selectedRootCategory ? (
            /* Level 1 View: Integrations list inside selected Root Category */
            <div
              key={selectedRootCategory.id}
              className={`space-y-1.5 animate-in fade-in ${
                navDirection === "forward"
                  ? "slide-in-from-right-6"
                  : "slide-in-from-left-6"
              } duration-200 ease-out`}
            >
              {(() => {
                const visibleIntegrations = (selectedRootCategory.integrations ?? []).filter((integration) => {
                  if (integration.id === "ai_tools") return false;
                  const allNodes = integration.groups?.flatMap((g) => g.nodes) ?? [];
                  if (allNodes.length > 0) {
                    return allNodes.some(
                      (n) => !n.type.startsWith("AI_TOOL_") && !n.type.startsWith("AI_TOOL_MCP_")
                    );
                  }
                  return true;
                });

                if (visibleIntegrations.length > 0) {
                  return visibleIntegrations.map((integration) => (
                    <IntegrationSubmenuItem
                      key={integration.id}
                      integration={integration}
                      onClick={() => handleSelectIntegration(integration)}
                    />
                  ));
                }

                if (selectedRootCategory.id === "custom") {
                  return (
                    <div className="p-6 text-center space-y-3 border border-dashed rounded-lg bg-card/40 my-4">
                      <p className="text-xs text-muted-foreground">
                        Nenhum nó personalizado criado neste workspace.
                      </p>
                      <Button
                        size="sm"
                        variant="outline"
                        className="text-xs gap-1.5"
                        onClick={() => {
                          onOpenChange(false);
                          navigate({ to: "/custom-nodes/new" });
                        }}
                      >
                        <Plus className="size-3.5" />
                        Criar Custom Node
                      </Button>
                    </div>
                  );
                }

                return (
                  <div className="p-6 text-center space-y-2 border border-dashed rounded-lg bg-card/40 my-4">
                    <p className="text-xs text-muted-foreground">
                      Nenhum nó disponível nesta categoria.
                    </p>
                  </div>
                );
              })()}
            </div>
          ) : activeTab === "tools" ? (
            /* Dedicated AI Tools Mode View */
            <div className="space-y-4 animate-in fade-in duration-200">
              <div className="p-3 rounded-lg bg-muted/40 border border-border">
                <div className="flex items-center gap-2 text-foreground font-semibold text-xs tracking-tight">
                  <Wrench className="size-3.5 text-muted-foreground" />
                  <span>Ferramentas para o AI Agent</span>
                </div>
                <p className="text-[11px] text-muted-foreground mt-1">
                  Selecione ferramentas de IA ou qualquer integração de ação abaixo para o seu Agente utilizar autonomamente.
                </p>
              </div>

              {/* 1. MCP Tools Suites (Exclusivo AI Agent) */}
              <div className="space-y-1.5">
                <div className="text-[11px] font-semibold text-primary uppercase px-2 flex items-center justify-between">
                  <span>MCP Tools Suites (Exclusivo AI Agent)</span>
                  <span className="text-[10px] font-mono font-medium px-1.5 py-0.5 rounded bg-primary/10 text-primary border border-primary/20">
                    MCP Protocol
                  </span>
                </div>
                {(descriptors ?? [])
                  .filter(
                    (d) =>
                      d.type.startsWith("AI_TOOL_MCP_") ||
                      (Boolean(d.groupId && d.groupId.startsWith("mcp_"))),
                  )
                  .map((tool) => (
                    <NodeItem
                      key={tool.type}
                      node={tool}
                      asTool={true}
                      onClick={() => handleNodeSelect(tool, true)}
                    />
                  ))}
              </div>

              {/* 2. Dedicated AI Tools */}
              <div className="space-y-1.5 pt-2 border-t border-border/50">
                <div className="text-[11px] font-semibold text-muted-foreground uppercase px-2">
                  Ferramentas Nativas de IA
                </div>
                {(descriptors ?? [])
                  .filter(
                    (d) =>
                      (d.type.startsWith("AI_TOOL_") ||
                        d.integrationId === "ai_tools" ||
                        d.rootCategoryId === "ai_tool") &&
                      !d.type.startsWith("AI_TOOL_MCP_") &&
                      !Boolean(d.groupId && d.groupId.startsWith("mcp_")),
                  )
                  .map((tool) => (
                    <NodeItem
                      key={tool.type}
                      node={tool}
                      asTool={true}
                      onClick={() => handleNodeSelect(tool, true)}
                    />
                  ))}
              </div>

              {/* 2. All Action Nodes as Tools */}
              <div className="space-y-1.5 pt-2 border-t border-border/50">
                <div className="text-[11px] font-semibold text-muted-foreground uppercase px-2 flex items-center justify-between">
                  <span>Ações & Integrações (como Tool)</span>
                  <span className="text-[10px] font-mono font-medium px-1.5 py-0.5 rounded bg-muted text-muted-foreground border border-border">
                    Auto-Tool
                  </span>
                </div>
                {(descriptors ?? [])
                  .filter(
                    (d) =>
                      d.category === "action" &&
                      !d.type.startsWith("AI_TOOL_") &&
                      !d.type.startsWith("AI_MODEL_") &&
                      !d.type.startsWith("AI_MEMORY_") &&
                      !d.type.startsWith("OPENAI_EMBEDDINGS") &&
                      !d.type.startsWith("GEMINI_EMBEDDINGS") &&
                      d.type !== "AI_AGENT",
                  )
                  .map((actionNode) => (
                    <NodeItem
                      key={actionNode.type}
                      node={actionNode}
                      asTool={true}
                      onClick={() => handleNodeSelect(actionNode, true)}
                    />
                  ))}
              </div>
            </div>
          ) : rootCategories.length > 0 ? (
            /* Level 0 View: Root Categories List */
            <div
              key="root-view"
              className={`space-y-1.5 animate-in fade-in ${
                navDirection === "backward"
                  ? "slide-in-from-left-6"
                  : "slide-in-from-right-6"
              } duration-200 ease-out`}
            >
              {rootCategories.map((rootCat) => (
                <RootCategorySubmenuItem
                  key={rootCat.id}
                  rootCategory={rootCat}
                  onClick={() => handleSelectRootCategory(rootCat)}
                />
              ))}
            </div>
          ) : (
            /* Fallback if hierarchy API returns empty */
            <FallbackFlatList
              descriptors={descriptors ?? []}
              onNodeSelect={handleNodeSelect}
            />
          )}
        </div>
      </SheetContent>
    </Sheet>
  );
}

function formatDisplayName(str: string): string {
  if (!str) return "";
  if (!str.includes("_")) return str;
  return str
    .split("_")
    .map((w) => w.charAt(0).toUpperCase() + w.slice(1).toLowerCase())
    .join(" ");
}

// ── Submenu Level 0: Root Category Item ─────────────────────────────

function RootCategorySubmenuItem({
  rootCategory,
  onClick,
}: {
  rootCategory: RootCategoryWithIntegrations;
  onClick: () => void;
}) {
  return (
    <div
      onClick={onClick}
      className="w-full flex items-center justify-between p-3 rounded-lg border border-border/70 bg-card hover:bg-accent/60 hover:border-primary/50 cursor-pointer transition-all group text-left"
    >
      <div className="flex items-center gap-3">
        <div className="p-2 rounded-md bg-muted/60 group-hover:bg-primary/10 transition-colors">
          <NodeIcon icon={rootCategory.icon} className="size-4 text-foreground group-hover:text-primary" />
        </div>
        <div>
          <span className="font-semibold text-sm text-foreground group-hover:text-primary transition-colors block">
            {formatDisplayName(rootCategory.displayName)}
          </span>
        </div>
      </div>

      <ChevronRight className="size-4 text-muted-foreground group-hover:text-primary transition-transform group-hover:translate-x-0.5" />
    </div>
  );
}

// ── Submenu Level 1: Integration Item ──────────────────────────────

function IntegrationSubmenuItem({
  integration,
  onClick,
}: {
  integration: IntegrationWithGroups;
  onClick: () => void;
}) {
  const isComingSoon = integration.isComingSoon;
  const allNodes = (integration.groups?.flatMap((g) => g.nodes) ?? []).filter(
    (n) => !n.type.startsWith("AI_TOOL_") && !n.type.startsWith("AI_TOOL_MCP_")
  );
  const singleNode = allNodes.length === 1 ? allNodes[0] : null;
  const resolvedIcon = integration.icon || allNodes[0]?.icon;

  const handleDragStart = (e: React.DragEvent) => {
    if (isComingSoon || !singleNode) return;
    e.dataTransfer.setData("application/reactflow", singleNode.type);
    e.dataTransfer.effectAllowed = "move";
  };

  const handleClick = () => {
    if (isComingSoon) {
      toast.info(`A integração "${integration.displayName}" estará disponível em breve!`);
      return;
    }
    onClick();
  };

  return (
    <div
      draggable={!isComingSoon && !!singleNode}
      onDragStart={handleDragStart}
      onClick={handleClick}
      className={`w-full flex items-center justify-between p-3 rounded-lg border border-border/70 bg-card hover:bg-accent/60 hover:border-primary/50 transition-all group text-left ${
        isComingSoon
          ? "opacity-60 cursor-not-allowed bg-muted/20"
          : singleNode
            ? "cursor-grab active:cursor-grabbing hover:shadow-xs"
            : "cursor-pointer"
      }`}
    >
      <div className="flex items-center gap-3 min-w-0">
        <div className="p-2 rounded-md bg-muted/60 group-hover:bg-primary/10 transition-colors shrink-0">
          <NodeIcon icon={resolvedIcon} className="size-4" alt={integration.displayName} />
        </div>
        <div className="min-w-0">
          <div className="flex items-center gap-2">
            <span className="font-semibold text-sm text-foreground group-hover:text-primary transition-colors truncate">
              {formatDisplayName(singleNode ? singleNode.displayName : integration.displayName)}
            </span>
            {singleNode && formatDisplayName(singleNode.displayName) !== formatDisplayName(integration.displayName) && (
              <span className="text-[9px] font-mono font-medium px-1.5 py-0.5 rounded bg-muted text-muted-foreground border border-border/80 uppercase">
                {formatDisplayName(integration.displayName)}
              </span>
            )}
            {isComingSoon && (
              <span className="text-[9px] font-mono font-medium px-1.5 py-0.5 rounded bg-muted text-muted-foreground border border-border uppercase">
                Em breve
              </span>
            )}
          </div>
          <span className="text-xs text-muted-foreground line-clamp-1 block">
            {singleNode?.description || integration.description || "Clique para ver as ações disponíveis"}
          </span>
        </div>
      </div>

      {singleNode && !isComingSoon ? (
        <span className="text-xs font-semibold text-primary opacity-0 group-hover:opacity-100 transition-opacity shrink-0 ml-2">
          + Adicionar
        </span>
      ) : (
        <ChevronRight className="size-4 text-muted-foreground group-hover:text-primary transition-transform group-hover:translate-x-0.5 shrink-0" />
      )}
    </div>
  );
}

// ── Submenu Level 2: Action Group & Nodes ───────────────────────────

function ActionGroupList({
  group,
  hideHeader = false,
  asTool = false,
  onNodeSelect,
}: {
  group: GroupWithNodes;
  hideHeader?: boolean;
  asTool?: boolean;
  onNodeSelect: (node: NodeDescriptor, asTool?: boolean) => void;
}) {
  const visibleNodes = group.nodes.filter(
    (node) => asTool || (!node.type.startsWith("AI_TOOL_") && !node.type.startsWith("AI_TOOL_MCP_")),
  );

  if (visibleNodes.length === 0) return null;

  return (
    <div className="space-y-2">
      {!hideHeader && (
        <div className="flex items-center gap-1.5 px-1 text-xs font-semibold text-muted-foreground uppercase tracking-wider">
          <Layers className="size-3" />
          <span>{formatDisplayName(group.displayName)}</span>
        </div>
      )}

      <div className="space-y-1">
        {visibleNodes.map((node) => (
          <NodeItem
            key={node.type}
            node={node}
            asTool={asTool}
            onClick={() => onNodeSelect(node, asTool)}
          />
        ))}
      </div>
    </div>
  );
}

// ── Level 3 / Search Item Component ────────────────────────────────

function NodeItem({
  node,
  asTool,
  onClick,
}: {
  node: NodeDescriptor;
  asTool?: boolean;
  onClick: () => void;
}) {
  const isComingSoon = node.comingSoon;

  const handleDragStart = (e: React.DragEvent) => {
    if (isComingSoon) {
      e.preventDefault();
      return;
    }
    e.dataTransfer.setData("application/reactflow", node.type);
    if (asTool) {
      e.dataTransfer.setData("application/reactflow-istool", "true");
    }
    e.dataTransfer.effectAllowed = "move";
  };

  return (
    <div
      draggable={!isComingSoon}
      onDragStart={handleDragStart}
      onClick={isComingSoon ? undefined : onClick}
      className={`group w-full p-2.5 rounded-lg border border-border/60 bg-card hover:bg-accent/50 hover:border-primary/50 transition-all flex items-start gap-3 text-left ${
        isComingSoon
          ? "opacity-60 cursor-not-allowed bg-muted/20"
          : "cursor-grab active:cursor-grabbing hover:shadow-xs"
      }`}
    >
      <div className="p-1.5 rounded-md bg-muted/60 group-hover:bg-primary/10 transition-colors shrink-0 mt-0.5">
        <NodeIcon icon={node.icon} className="size-4 text-foreground group-hover:text-primary" alt={node.displayName} />
      </div>

      <div className="flex-1 min-w-0">
        <div className="flex items-center justify-between gap-2">
          <span className="font-medium text-xs text-foreground group-hover:text-primary transition-colors truncate">
            {node.displayName}
          </span>
          {isComingSoon ? (
            <span className="text-[9px] font-mono font-medium px-1.5 py-0.5 rounded bg-amber-500/10 text-amber-600 dark:text-amber-400 border border-amber-500/20 uppercase">
              Em breve
            </span>
          ) : node.type.startsWith("AI_TOOL_MCP_") ? (
            <span className="text-[9px] font-mono font-semibold px-1.5 py-0.5 rounded bg-amber-500/15 text-amber-600 dark:text-amber-400 border border-amber-500/30 uppercase tracking-wide">
              MCP Tool
            </span>
          ) : (node.isCustom || node.type.startsWith("CUSTOM_")) ? (
            <span className="text-[9px] font-mono font-medium px-1.5 py-0.5 rounded bg-purple-500/10 text-purple-600 dark:text-purple-400 border border-purple-500/20 uppercase">
              Custom
            </span>
          ) : null}
        </div>
        {node.description && (
          <p className="text-[11px] text-muted-foreground line-clamp-2 mt-0.5 leading-snug">
            {node.description}
          </p>
        )}
      </div>
    </div>
  );
}

// ── Fallback Flat List (If hierarchy API returns empty) ────────────

function FallbackFlatList({
  descriptors,
  onNodeSelect,
}: {
  descriptors: NodeDescriptor[];
  onNodeSelect: (node: NodeDescriptor) => void;
}) {
  const visibleNodes = descriptors.filter(
    (d) =>
      !d.type.startsWith("AI_TOOL_") &&
      !d.type.startsWith("AI_TOOL_MCP_") &&
      d.integrationId !== "ai_tools",
  );

  return (
    <div className="space-y-1">
      {visibleNodes.map((desc) => (
        <NodeItem
          key={desc.type}
          node={desc}
          onClick={() => onNodeSelect(desc)}
        />
      ))}
    </div>
  );
}
