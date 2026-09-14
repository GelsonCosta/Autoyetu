"use client";

import React from "react";
import { useQuery } from "@tanstack/react-query";
import { AlertCircle, Loader2, Check, ListTree } from "lucide-react";
import { fetchApi } from "@/lib/api";

export interface PendingResourceField {
  nodeId: string;
  nodeName: string;
  nodeType: string;
  fieldName: string;
  fieldLabel: string;
  resourceType: string;
  /** Map of parameter name -> field name in the node data (descriptor's LoadOptions.DependsOn). */
  dependsOn: Record<string, string>;
  currentValue?: any;
}

interface ResourceBindingDropdownProps {
  field: PendingResourceField;
  nodeData: Record<string, any>;
  onBind: (nodeId: string, fieldName: string, value: any) => void;
}

/**
 * Lets the user resolve a dynamic selector (spreadsheet, worksheet, channel, label...) while
 * reviewing a plan, using exactly the same option source as the node panel.
 *
 * The copilot cannot know these values — they live in the user's account — so it omits them and the
 * plan is applied with the field pending. Resolving it here turns "apply, then hunt for the field"
 * into one choice at review time.
 */
export const ResourceBindingDropdown: React.FC<ResourceBindingDropdownProps> = ({
  field,
  nodeData,
  onBind,
}) => {
  const params = new URLSearchParams({ type: field.resourceType });

  let missingDependency: string | null = null;
  for (const [paramKey, dataKey] of Object.entries(field.dependsOn || {})) {
    const dependency = nodeData?.[dataKey];
    if (!dependency) {
      // The credential is bound in its own dropdown; report it like any other dependency.
      missingDependency = dataKey;
      break;
    }
    params.append(paramKey, String(dependency));
  }

  const { data, isLoading, error } = useQuery({
    queryKey: ["ai-review-resource-options", field.resourceType, params.toString()],
    queryFn: async () => {
      const response = await fetchApi(`/node-types/resources?${params.toString()}`);
      return response as { options?: { name: string; value: any }[] };
    },
    enabled: Boolean(field.resourceType) && !missingDependency,
    staleTime: 1000 * 60 * 5,
  });

  const options = data?.options ?? [];
  const currentValue = field.currentValue ?? "";
  const hasValue = currentValue !== "" && currentValue !== undefined;

  return (
    <div className="flex items-center justify-between gap-2 p-2 rounded-lg border border-border/60 bg-muted/30 text-xs">
      <div className="flex items-center gap-1.5 min-w-0">
        {hasValue ? (
          <Check className="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400 shrink-0" />
        ) : (
          <ListTree className="w-3.5 h-3.5 text-amber-600 dark:text-amber-400 shrink-0" />
        )}
        <span className="truncate" title={`${field.nodeName} · ${field.fieldLabel}`}>
          <span className="text-muted-foreground">{field.nodeName}</span>
          <span className="text-muted-foreground/60"> · </span>
          <span className="font-medium">{field.fieldLabel}</span>
        </span>
      </div>

      {missingDependency ? (
        <span className="text-[11px] text-amber-600 dark:text-amber-400 whitespace-nowrap">
          {missingDependency === "credentialId"
            ? "Escolhe primeiro a credencial"
            : `Falta ${missingDependency}`}
        </span>
      ) : isLoading ? (
        <Loader2 className="w-3.5 h-3.5 animate-spin text-muted-foreground" />
      ) : error ? (
        <span className="flex items-center gap-1 text-[11px] text-destructive" title={String(error)}>
          <AlertCircle className="w-3 h-3" />
          Sem acesso
        </span>
      ) : (
        <select
          value={String(currentValue)}
          onChange={(event) => onBind(field.nodeId, field.fieldName, event.target.value)}
          className="text-[11px] bg-background border border-border rounded px-2 py-1 focus:outline-none focus:ring-1 focus:ring-primary max-w-[170px] truncate"
        >
          <option value="">
            {options.length === 0 ? "-- sem opções na conta --" : "-- selecionar --"}
          </option>
          {options.map((option) => (
            <option key={String(option.value)} value={String(option.value)}>
              {option.name || String(option.value)}
            </option>
          ))}
        </select>
      )}
    </div>
  );
};
