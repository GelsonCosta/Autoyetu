"use client";

import React, { useState } from "react";
import {
  AlertTriangle,
  Play,
  X,
  Layers,
  ArrowRight,
  ShieldCheck,
  Check,
  ChevronDown,
  SlidersHorizontal,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { CredentialBindingDropdown, WorkspaceCredentialItem } from "./credential-binding-dropdown";
import { ResourceBindingDropdown, PendingResourceField } from "./resource-binding-dropdown";
import { useNodeDescriptors, findDescriptor } from "../../hooks/use-node-descriptors";
import { cn } from "@/lib/utils";

/** Fields the model manages itself and that must not be edited in the review panel. */
const INTERNAL_FIELDS = new Set(["label", "variableName", "status", "workflowId", "credentialId", "aiDescription"]);

interface NodeParamsEditorProps {
  node: any;
  onChange: (nodeId: string, key: string, value: any) => void;
}

/**
 * Minimal parameter editor: lets the user fix a URL, a condition or a message before applying the
 * plan, instead of having to apply it and edit the node afterwards.
 */
const NodeParamsEditor: React.FC<NodeParamsEditorProps> = ({ node, onChange }) => {
  const [open, setOpen] = useState(false);

  const entries = Object.entries(node.data || {}).filter(([key]) => !INTERNAL_FIELDS.has(key));
  if (entries.length === 0) return null;

  return (
    <div className="rounded-lg border border-border/50 bg-muted/20">
      <button
        type="button"
        onClick={() => setOpen((value) => !value)}
        className="w-full flex items-center justify-between px-2 py-1.5 text-[11px] text-muted-foreground hover:text-foreground transition-colors"
      >
        <span className="flex items-center gap-1.5">
          <SlidersHorizontal className="size-2.5" />
          <span className="font-mono">{node.type}</span>
          <span className="truncate max-w-[180px]">{node.name || node.data?.label}</span>
        </span>
        <ChevronDown className={cn("size-3 transition-transform", open && "rotate-180")} />
      </button>

      {open && (
        <div className="px-2 pb-2 space-y-1.5">
          {entries.map(([key, value]) => {
            const isStructured = typeof value === "object" && value !== null;
            return (
              <div key={key} className="space-y-0.5">
                <label className="text-[10px] font-mono text-muted-foreground/80">{key}</label>
                {isStructured ? (
                  <Textarea
                    value={typeof value === "string" ? value : JSON.stringify(value, null, 0)}
                    onChange={(event) => {
                      const raw = event.target.value;
                      try {
                        onChange(node.id, key, JSON.parse(raw));
                      } catch {
                        onChange(node.id, key, raw);
                      }
                    }}
                    rows={2}
                    className="text-[11px] font-mono min-h-[38px]"
                  />
                ) : (
                  <input
                    type={typeof value === "number" ? "number" : "text"}
                    value={value === null || value === undefined ? "" : String(value)}
                    onChange={(event) =>
                      onChange(
                        node.id,
                        key,
                        typeof value === "number" ? Number(event.target.value) : event.target.value,
                      )
                    }
                    className="w-full rounded border border-border/60 bg-background px-1.5 py-1 text-[11px] font-mono focus:outline-none focus:border-primary/50"
                  />
                )}
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
};

interface PlanReviewPanelProps {
  plan: any;
  availableCredentials: WorkspaceCredentialItem[];
  onApply: (modifiedPlan: any) => void;
  onCancel: () => void;
}

export const PlanReviewPanel: React.FC<PlanReviewPanelProps> = ({
  plan,
  availableCredentials,
  onApply,
  onCancel,
}) => {
  const [currentPlan, setCurrentPlan] = useState(plan);
  const { data: descriptors } = useNodeDescriptors();

  if (!plan) return null;

  const nodes = currentPlan.nodes || [];
  const edges = currentPlan.edges || [];
  const warnings = currentPlan.warnings || [];

  const handleBindCredential = (nodeId: string, credentialId: string) => {
    setCurrentPlan((prev: any) => ({
      ...prev,
      nodes: prev.nodes.map((n: any) => {
        if (n.id === nodeId) {
          return {
            ...n,
            data: {
              ...n.data,
              credentialId: credentialId || undefined,
            },
          };
        }
        return n;
      }),
    }));
  };

  const handleParamChange = (nodeId: string, key: string, value: any) => {
    setCurrentPlan((prev: any) => ({
      ...prev,
      nodes: prev.nodes.map((node: any) =>
        node.id === nodeId
          ? { ...node, data: { ...node.data, [key]: value } }
          : node,
      ),
    }));
  };

  const editableNodes = nodes.filter(
    (node: any) => node.data && Object.keys(node.data).some((key) => !INTERNAL_FIELDS.has(key)),
  );

  const nodesNeedingCredentials = nodes.filter(
    (n: any) =>
      n.type?.includes("GOOGLE") ||
      n.type?.includes("SLACK") ||
      n.type?.includes("GMAIL") ||
      n.type?.includes("NOTION") ||
      n.data?.credentialId !== undefined
  );

  /**
   * Dynamic selectors (spreadsheet, worksheet, channel, label…) that the copilot could not fill,
   * because the values only exist in the user's account. They are resolved here, at review time,
   * instead of after applying the plan.
   */
  const pendingResourceFields: PendingResourceField[] = [];
  for (const node of nodes) {
    const descriptor = findDescriptor(descriptors ?? [], node.type);
    if (!descriptor?.properties) continue;

    for (const property of descriptor.properties) {
      if (!property.loadOptions?.resourceType) continue;

      const rawValue = node.data?.[property.name];
      const hasValue =
        rawValue !== undefined &&
        rawValue !== null &&
        String(rawValue).trim() !== "" &&
        !String(rawValue).includes("{{");
      if (hasValue) continue;

      pendingResourceFields.push({
        nodeId: node.id,
        nodeName: node.name || node.data?.label || node.type,
        nodeType: node.type,
        fieldName: property.name,
        fieldLabel: property.displayName || property.name,
        resourceType: property.loadOptions.resourceType,
        dependsOn: property.loadOptions.dependsOn || { credentialId: "credentialId" },
        currentValue: rawValue,
      });
    }
  }

  const handleResourceBind = (nodeId: string, fieldName: string, value: any) => {
    handleParamChange(nodeId, fieldName, value);
  };

  return (
    <div className="rounded-xl border border-border/80 bg-card/95 backdrop-blur-md p-3.5 shadow-xl space-y-3 my-2 text-card-foreground">
      {/* Header bar */}
      <div className="flex items-center justify-between pb-2 border-b border-border/40">
        <div className="flex items-center gap-2">
          <div className="size-6 rounded-md bg-primary/10 border border-primary/20 flex items-center justify-center text-primary">
            <Layers className="size-3.5" />
          </div>
          <div>
            <div className="flex items-center gap-2">
              <span className="text-xs font-semibold text-foreground tracking-tight">
                Novo Plano de Workflow
              </span>
              <span className="text-[10px] font-mono text-muted-foreground px-1.5 py-0.2 rounded bg-muted">
                {nodes.length} nós • {edges.length} conexões
              </span>
            </div>
          </div>
        </div>
        <Button
          variant="ghost"
          size="icon"
          onClick={onCancel}
          className="size-6 text-muted-foreground hover:text-foreground"
        >
          <X className="size-3.5" />
        </Button>
      </div>

      {/* Warnings Banner (Only rendered when there are warnings) */}
      {warnings.length > 0 && (
        <div className="rounded-lg bg-amber-500/10 border border-amber-500/20 p-2.5 space-y-1">
          <div className="flex items-center gap-1.5 text-xs font-medium text-amber-600 dark:text-amber-400">
            <AlertTriangle className="size-3.5 shrink-0" />
            <span>Avisos de Dependência:</span>
          </div>
          <ul className="text-[11px] text-muted-foreground space-y-0.5 list-disc pl-4">
            {warnings.map((w: string, idx: number) => (
              <li key={idx}>{w}</li>
            ))}
          </ul>
        </div>
      )}

      {/* Visual Pipeline Flow Summary */}
      <div className="space-y-1.5">
        <span className="text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
          Topologia Planejada
        </span>
        <div className="p-2 rounded-lg bg-muted/30 border border-border/40 flex flex-wrap items-center gap-1.5 max-h-28 overflow-y-auto">
          {nodes.map((n: any, idx: number) => (
            <React.Fragment key={n.id || idx}>
              <div className="inline-flex items-center gap-1 px-2 py-1 rounded-md bg-background border border-border/70 text-[11px] font-medium text-foreground shadow-2xs">
                <span className="text-[10px] font-mono text-primary/80">{n.type}</span>
                <span className="text-muted-foreground font-normal">({n.name || n.data?.label})</span>
                {n.data?.credentialId && (
                  <span title="Credencial vinculada">
                    <ShieldCheck className="size-3 text-emerald-600 dark:text-emerald-400 shrink-0 ml-0.5" />
                  </span>
                )}
              </div>
              {idx < nodes.length - 1 && (
                <ArrowRight className="size-3 text-muted-foreground/40 shrink-0" />
              )}
            </React.Fragment>
          ))}
        </div>
      </div>

      {/* Credential Bindings section (if required) */}
      {nodesNeedingCredentials.length > 0 && availableCredentials.length > 0 && (
        <div className="space-y-1.5 pt-1 border-t border-border/40">
          <span className="text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
            Vincular Credenciais
          </span>
          <div className="space-y-1 max-h-32 overflow-y-auto">
            {nodesNeedingCredentials.map((n: any) => (
              <CredentialBindingDropdown
                key={n.id}
                nodeId={n.id}
                nodeName={n.name || n.data?.label}
                nodeType={n.type}
                currentCredentialId={n.data?.credentialId}
                availableCredentials={availableCredentials}
                onBind={handleBindCredential}
              />
            ))}
          </div>
        </div>
      )}

      {/* Parameter editing: fix values before applying instead of after */}
      {pendingResourceFields.length > 0 && (
        <div className="space-y-1.5 pt-1 border-t border-border/40">
          <div className="flex items-center justify-between">
            <span className="text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
              A Escolher Antes de Aplicar
            </span>
            <span className="text-[10px] font-mono text-amber-600 dark:text-amber-400">
              {pendingResourceFields.length} campo(s)
            </span>
          </div>
          <p className="text-[11px] text-muted-foreground leading-relaxed">
            Estes campos pertencem à tua conta (planilhas, canais, etiquetas…). O copilot não os
            inventa: escolhe-os aqui ou aplica o plano e configura-os depois no painel do nó.
          </p>
          <div className="space-y-1 max-h-44 overflow-y-auto">
            {pendingResourceFields.map((field) => (
              <ResourceBindingDropdown
                key={`${field.nodeId}-${field.fieldName}`}
                field={field}
                nodeData={nodes.find((n: any) => n.id === field.nodeId)?.data || {}}
                onBind={handleResourceBind}
              />
            ))}
          </div>
        </div>
      )}

      {editableNodes.length > 0 && (
        <div className="space-y-1.5 pt-1 border-t border-border/40">
          <span className="text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
            Parâmetros do Plano
          </span>
          <div className="space-y-1.5 max-h-56 overflow-y-auto">
            {editableNodes.map((node: any) => (
              <NodeParamsEditor key={node.id} node={node} onChange={handleParamChange} />
            ))}
          </div>
        </div>
      )}

      {/* Action Footer */}
      <div className="flex items-center justify-end gap-2 pt-1 border-t border-border/40">
        <Button
          variant="ghost"
          size="sm"
          onClick={onCancel}
          className="text-xs h-7.5 px-3 text-muted-foreground hover:text-foreground"
        >
          Descartar
        </Button>
        <Button
          size="sm"
          onClick={() => onApply(currentPlan)}
          className="text-xs h-7.5 px-3.5 bg-primary text-primary-foreground font-medium flex items-center gap-1.5 shadow-sm hover:shadow transition-all"
        >
          <Play className="size-3 fill-current" />
          <span>Aplicar ao Canvas</span>
        </Button>
      </div>
    </div>
  );
};
