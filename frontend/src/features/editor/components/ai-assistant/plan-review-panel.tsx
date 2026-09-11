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
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { CredentialBindingDropdown, WorkspaceCredentialItem } from "./credential-binding-dropdown";
import { cn } from "@/lib/utils";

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

  const nodesNeedingCredentials = nodes.filter(
    (n: any) =>
      n.type?.includes("GOOGLE") ||
      n.type?.includes("SLACK") ||
      n.type?.includes("GMAIL") ||
      n.type?.includes("NOTION") ||
      n.data?.credentialId !== undefined
  );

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
          <div className="flex items-center gap-1.5 text-xs font-medium text-amber-500">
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
        <span className="text-[10px] font-mono uppercase tracking-wider text-muted-foreground">
          Topologia Planejada
        </span>
        <div className="p-2 rounded-lg bg-muted/30 border border-border/40 flex flex-wrap items-center gap-1.5 max-h-28 overflow-y-auto">
          {nodes.map((n: any, idx: number) => (
            <React.Fragment key={n.id || idx}>
              <div className="inline-flex items-center gap-1 px-2 py-1 rounded-md bg-background border border-border/70 text-[11px] font-medium text-foreground shadow-2xs">
                <span className="text-[9.5px] font-mono text-primary/80">{n.type}</span>
                <span className="text-muted-foreground font-normal">({n.name || n.data?.label})</span>
                {n.data?.credentialId && (
                  <span title="Credencial vinculada">
                    <ShieldCheck className="size-3 text-emerald-500 shrink-0 ml-0.5" />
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
          <span className="text-[10px] font-mono uppercase tracking-wider text-muted-foreground">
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
