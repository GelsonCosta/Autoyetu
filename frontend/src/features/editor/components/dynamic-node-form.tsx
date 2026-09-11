"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import type {
  NodeProperty,
  DisplayRule,
  NodeDescriptor,
} from "../types/node-descriptor.types";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  PlusIcon,
  TrashIcon,
  ChevronDownIcon,
  BracesIcon,
  Loader2,
  RefreshCw,
  BotIcon,
  CheckCircle2Icon,
  XCircleIcon,
  InfoIcon,
  ExternalLink,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { DataPillPicker } from "./data-pill-picker";
import { evaluateLivePreview, evaluateIfCondition } from "../utils/expression-preview";

import { Separator } from "@/components/ui/separator";
import { Credential } from "@/features/credentials/types/credential.types";
import {
  listCredentialsAction,
  reconnectOAuthCredentialAction,
} from "@/features/credentials/actions/credential.actions";
import { CreateCredentialModal } from "@/features/credentials/components/create-credential-modal";
import { getOAuthPresetByApp } from "@/features/credentials/config/oauth-presets";
import { ExpressionEditorModal } from "./expression-editor-modal";
import { CodeNodeEditor } from "./code-node-editor";
import { useWorkflows } from "@/features/workflows/hooks/use-workflows";
import { Workflow } from "@/features/workflows/types/workflow.types";
import { useQuery } from "@tanstack/react-query";
import { clientFetchApi } from "@/lib/client-api";
import { toast } from "sonner";
import { cn } from "@/lib/utils";
import { appPath } from "@/lib/app-path";


interface DynamicNodeFormProps {
  descriptor: NodeDescriptor;
  values: Record<string, any>;
  onChange: (values: Record<string, any>) => void;
  onSubmit?: () => void;
  formId?: string;
  hideSubmitButton?: boolean;
  filterGroup?: "parameter" | "setting";
  inputData?: any;
  outputData?: any;
  nodeName?: string;
  nodeId?: string;
  onExecuteStep?: (mode: "single" | "upto") => void;
  isExecuting?: boolean;
  isSuccess?: boolean;
}

/**
 * DynamicNodeForm renders a syntactic, data-dense form from a NodeDescriptor's properties.
 * Designed with clean technical aesthetics, clear typography, and subtle component borders.
 */
export function DynamicNodeForm({
  descriptor,
  values,
  onChange,
  onSubmit,
  formId,
  hideSubmitButton,
  filterGroup,
  inputData,
  outputData,
  nodeName,
  nodeId,
  onExecuteStep,
  isExecuting,
  isSuccess,
}: DynamicNodeFormProps) {
  const [credentials, setCredentials] = useState<Credential[]>([]);

  // Load credentials if any property needs them
  const hasCredentialField = descriptor.properties.some(
    (p) =>
      p.name === "credentialId" ||
      p.type === "credential" ||
      p.name.endsWith("CredentialId") ||
      p.name.toLowerCase().includes("credential"),
  );

  const reloadCredentials = useCallback(() => {
    listCredentialsAction().then((result) => {
      if (result.success) setCredentials(result.credentials);
    });
  }, []);

  useEffect(() => {
    if (hasCredentialField) {
      reloadCredentials();
    }
  }, [hasCredentialField, reloadCredentials]);

  const handleChange = useCallback(
    (name: string, value: any) => {
      onChange({ ...values, [name]: value });
    },
    [values, onChange],
  );

  const filteredProperties = descriptor.properties.filter((prop) => {
    if (!filterGroup) return true;
    const propGroup = prop.group || "parameter";
    return propGroup === filterGroup;
  });

  return (
    <form
      id={formId}
      onSubmit={(e) => {
        e.preventDefault();
        onSubmit?.();
      }}
      onKeyDown={(e) => {
        if (e.key === " " || e.code === "Space") {
          e.stopPropagation();
        }
      }}
      className="space-y-4.5"
    >
      {descriptor.type === "IF" && (
        <LiveIfConditionBanner values={values} inputData={inputData} />
      )}
      {filteredProperties.map((prop) => (
        <PropertyField
          key={prop.name}
          property={prop}
          descriptor={descriptor}
          value={values[prop.name]}
          allValues={values}
          onChange={(val) => handleChange(prop.name, val)}
          credentials={credentials}
          inputData={inputData}
          outputData={outputData}
          nodeName={nodeName || descriptor.displayName}
          nodeId={nodeId}
          onExecuteStep={onExecuteStep}
          isExecuting={isExecuting}
          isSuccess={isSuccess}
          onReloadCredentials={reloadCredentials}
        />
      ))}

      {onSubmit && !hideSubmitButton && (
        <div className="flex justify-end pt-2">
          <Button type="submit" size="sm">
            Save
          </Button>
        </div>
      )}
    </form>
  );
}

// ── Live IF Condition Banner ──────────────────────────────────

function LiveIfConditionBanner({
  values,
  inputData,
}: {
  values: Record<string, any>;
  inputData?: any;
}) {
  const evalResult = useMemo(() => {
    return evaluateIfCondition(values, inputData);
  }, [values, inputData]);

  if (!evalResult) return null;

  const { result, reason } = evalResult;

  if (result === null) {
    return (
      <div className="flex items-start gap-2.5 p-3 rounded-lg border border-border/60 bg-muted/20 text-muted-foreground text-xs">
        <InfoIcon className="w-4 h-4 text-muted-foreground shrink-0 mt-0.5" />
        <div className="space-y-0.5">
          <div className="font-semibold text-foreground">Prévia da Condição em Tempo Real</div>
          <div className="text-[11.5px] leading-relaxed">{reason}</div>
        </div>
      </div>
    );
  }

  if (result === true) {
    return (
      <div className="flex flex-col gap-1.5 p-3 rounded-lg border border-emerald-500/40 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 text-xs">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-1.5 font-semibold">
            <CheckCircle2Icon className="w-4 h-4 text-emerald-600 dark:text-emerald-400 shrink-0" />
            <span>Condição Verdadeira (True)</span>
          </div>
          <Badge
            variant="outline"
            className="bg-emerald-500/20 text-emerald-700 dark:text-emerald-300 border-emerald-500/30 text-[10px] uppercase font-mono"
          >
            Segue por: true
          </Badge>
        </div>
        <p className="text-[11.5px] text-emerald-600/90 dark:text-emerald-300/90 leading-relaxed">
          {reason} O fluxo prosseguirá pela saída <strong>true</strong>.
        </p>
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-1.5 p-3 rounded-lg border border-rose-500/40 bg-rose-500/10 text-rose-700 dark:text-rose-300 text-xs">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-1.5 font-semibold">
          <XCircleIcon className="w-4 h-4 text-rose-600 dark:text-rose-400 shrink-0" />
          <span>Condição Falsa (False)</span>
        </div>
        <Badge
          variant="outline"
          className="bg-rose-500/20 text-rose-700 dark:text-rose-300 border-rose-500/30 text-[10px] uppercase font-mono"
        >
          Segue por: false
        </Badge>
      </div>
      <p className="text-[11.5px] text-rose-600/90 dark:text-rose-300/90 leading-relaxed">
        {reason} O fluxo prosseguirá pela saída <strong>false</strong>.
      </p>
    </div>
  );
}

// ── Property Field Router ──────────────────────────────────────

interface PropertyFieldProps {
  property: NodeProperty;
  descriptor?: NodeDescriptor;
  value: any;
  allValues: Record<string, any>;
  onChange: (value: any) => void;
  credentials?: Credential[];
  inputData?: any;
  outputData?: any;
  nodeName?: string;
  nodeId?: string;
  onExecuteStep?: (mode: "single" | "upto") => void;
  isExecuting?: boolean;
  isSuccess?: boolean;
  onReloadCredentials?: () => void;
}

function PropertyField({
  property,
  descriptor,
  value,
  allValues,
  onChange,
  credentials,
  inputData,
  outputData,
  nodeName,
  nodeId,
  onExecuteStep,
  isExecuting,
  isSuccess,
  onReloadCredentials,
}: PropertyFieldProps) {
  // Check displayOptions visibility
  if (!isPropertyVisible(property.displayOptions, allValues)) {
    return null;
  }

  // Special case: credential selector (matches credentialId, aiCredentialId, or any property of type="credential")
  if (
    property.type === "credential" ||
    property.name === "credentialId" ||
    property.name.endsWith("CredentialId") ||
    property.name.toLowerCase().includes("credential")
  ) {
    return (
      <CredentialField
        property={property}
        value={value}
        onChange={onChange}
        credentials={credentials ?? []}
        onReloadCredentials={onReloadCredentials}
      />
    );
  }

  // Special case: workflowId renders a workflow selector
  if (property.name === "workflowId") {
    return (
      <WorkflowSelectField
        property={property}
        value={value}
        onChange={onChange}
      />
    );
  }

  // Special case: AI Context / Tool Description for AI Agents
  if (property.name === "aiDescription") {
    return (
      <AIContextField
        property={property}
        baseDescription={descriptor?.description}
        value={value}
        onChange={onChange}
      />
    );
  }


  // Dynamic resource locator fields (e.g. Gmail labels, Gmail drafts, etc.)
  if (property.type === "resourceLocator" || property.loadOptions) {

    return (
      <ResourceLocatorField
        property={property}
        value={value}
        allValues={allValues}
        onChange={onChange}
      />
    );
  }

  // JavaScript Code Editor (Monaco)
  if (
    property.type === "javascript" ||
    property.type === "code" ||
    property.typeOptions?.editor === "javascript" ||
    (property.name === "code" && (descriptor?.type === "AI_TOOL_CODE" || descriptor?.type === "CODE"))
  ) {
    return (
      <JavascriptField
        property={property}
        value={value}
        onChange={onChange}
        inputData={inputData}
        outputData={outputData}
        nodeName={nodeName}
        nodeId={nodeId}
        onExecuteStep={onExecuteStep}
        isExecuting={isExecuting}
        isSuccess={isSuccess}
      />
    );
  }

  // JSON Editor
  if (property.type === "json" || property.typeOptions?.editor === "json") {
    return (
      <JsonField property={property} value={value} onChange={onChange} />
    );
  }

  switch (property.type) {
    case "string":
      return (
        <StringField property={property} value={value} onChange={onChange} inputData={inputData} />
      );
    case "number":
      return (
        <NumberField property={property} value={value} onChange={onChange} inputData={inputData} />
      );
    case "boolean":
      return (
        <BooleanField property={property} value={value} onChange={onChange} />
      );
    case "options":
      return (
        <OptionsField property={property} value={value} onChange={onChange} />
      );
    case "keyValuePairs":
      return (
        <KeyValueField property={property} value={value} onChange={onChange} />
      );
    case "collection":
      return (
        <CollectionField
          property={property}
          value={value}
          allValues={allValues}
          onChange={onChange}
          credentials={credentials}
          inputData={inputData}
        />
      );
    default:
      return (
        <StringField property={property} value={value} onChange={onChange} inputData={inputData} />
      );
  }
}

// ── Field Components ───────────────────────────────────────────

function StringField({
  property,
  value,
  onChange,
  inputData,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
  inputData?: any;
}) {
  const [editorOpen, setEditorOpen] = useState(false);
  const isVariableField = property.name === "variableName";
  const hasInvalidPrefix = isVariableField && /^__/.test(value ?? "");

  const currentValue = value ?? property.default ?? "";
  const livePreview = useMemo(() => {
    return evaluateLivePreview(currentValue, inputData);
  }, [currentValue, inputData]);

  return (
    <div className="flex flex-col gap-1.5">
      <div className="flex items-center justify-between">
        <label className="text-[12px] font-medium text-foreground/90 flex items-center gap-1.5">
          <span>{property.displayName}</span>
          {property.required && (
            <span className="text-destructive font-mono text-xs">*</span>
          )}
        </label>
        <div className="flex items-center gap-1.5">
          <DataPillPicker
            inputData={inputData}
            onSelect={(tag) => {
              const cur = currentValue !== undefined && currentValue !== null ? String(currentValue) : "";
              onChange(cur ? `${cur} ${tag}` : tag);
            }}
          />
          <button
            type="button"
            onClick={() => setEditorOpen(true)}
            className="inline-flex items-center gap-1 px-1.5 py-0.5 text-[11px] font-mono font-medium rounded bg-muted/40 hover:bg-muted text-muted-foreground hover:text-foreground border border-border/40 transition-colors"
            title="Open Expression Editor"
          >
            <BracesIcon className="w-3 h-3 text-muted-foreground/80" />
            <span>Expr</span>
          </button>
        </div>
      </div>

      {property.typeOptions?.rows ? (
        <Textarea
          value={currentValue}
          onChange={(e) => {
            if (isVariableField && /^__/.test(e.target.value)) {
              toast.error("Variáveis não podem começar com '__'");
              return;
            }
            onChange(e.target.value);
          }}
          placeholder={property.placeholder}
          rows={property.typeOptions.rows as number}
          className={`font-mono text-xs bg-muted/15 border-input/80 focus-visible:ring-1 focus-visible:ring-primary/40 focus-visible:border-primary placeholder:text-muted-foreground/60 p-3 min-h-28 resize-y transition-all ${
            hasInvalidPrefix
              ? "border-destructive focus-visible:ring-destructive"
              : ""
          }`}
        />
      ) : (
        <Input
          value={currentValue}
          onChange={(e) => {
            if (isVariableField && /^__/.test(e.target.value)) {
              toast.error("Variáveis não podem começar com '__'");
              return;
            }
            onChange(e.target.value.replace(/[\r\n]+/g, ""));
          }}
          placeholder={property.placeholder}
          className={`h-9 bg-muted/15 border-input/80 focus-visible:ring-1 focus-visible:ring-primary/40 focus-visible:border-primary placeholder:text-muted-foreground/60 text-sm transition-all ${
            isVariableField ? "font-mono text-xs" : ""
          } ${
            hasInvalidPrefix
              ? "border-destructive focus-visible:ring-destructive"
              : ""
          }`}
        />
      )}

      {livePreview && (
        <div
          className={`flex items-center gap-2 px-2.5 py-1.5 rounded-md border text-xs transition-all ${
            livePreview.hasError
              ? "bg-amber-500/10 border-amber-500/30 text-amber-700 dark:text-amber-300"
              : "bg-primary/5 border-primary/20 text-foreground/90"
          }`}
        >
          <span className="text-[10px] font-semibold uppercase tracking-wider text-muted-foreground shrink-0">
            Prévia:
          </span>
          <span className="font-mono text-[11px] truncate flex-1" title={livePreview.displayText}>
            {livePreview.displayText}
          </span>
          <Badge
            variant="outline"
            className="text-[9px] px-1 py-0 h-4 uppercase shrink-0 font-mono font-normal"
          >
            {livePreview.type}
          </Badge>
        </div>
      )}

      {property.description && (
        <p className="text-[11.5px] text-muted-foreground leading-relaxed">
          {property.description}
        </p>
      )}

      <ExpressionEditorModal
        open={editorOpen}
        onOpenChange={setEditorOpen}
        value={currentValue}
        onChange={onChange}
        title={`Expression for ${property.displayName}`}
      />
    </div>
  );
}

function NumberField({
  property,
  value,
  onChange,
  inputData,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
  inputData?: any;
}) {
  const isExpression = typeof value === "string" && value.includes("{{");
  const livePreview = useMemo(() => {
    return evaluateLivePreview(value, inputData);
  }, [value, inputData]);

  return (
    <div className="flex flex-col gap-1.5">
      <div className="flex items-center justify-between">
        <label className="text-[12px] font-medium text-foreground/90 flex items-center gap-1.5">
          <span>{property.displayName}</span>
          {property.required && (
            <span className="text-destructive font-mono text-xs">*</span>
          )}
        </label>
        <DataPillPicker
          inputData={inputData}
          onSelect={(tag) => onChange(tag)}
        />
      </div>

      {isExpression ? (
        <Input
          value={value ?? ""}
          onChange={(e) => onChange(e.target.value)}
          placeholder={property.placeholder}
          className="h-9 bg-muted/15 border-input/80 font-mono text-sm focus-visible:ring-1 focus-visible:ring-primary/40 focus-visible:border-primary placeholder:text-muted-foreground/60"
        />
      ) : (
        <Input
          type="number"
          value={value ?? property.default ?? 0}
          onChange={(e) => onChange(e.target.value === "" ? "" : Number(e.target.value))}
          placeholder={property.placeholder}
          className="h-9 bg-muted/15 border-input/80 font-mono text-sm focus-visible:ring-1 focus-visible:ring-primary/40 focus-visible:border-primary placeholder:text-muted-foreground/60"
        />
      )}

      {livePreview && (
        <div
          className={`flex items-center gap-2 px-2.5 py-1.5 rounded-md border text-xs transition-all ${
            livePreview.hasError
              ? "bg-amber-500/10 border-amber-500/30 text-amber-700 dark:text-amber-300"
              : "bg-primary/5 border-primary/20 text-foreground/90"
          }`}
        >
          <span className="text-[10px] font-semibold uppercase tracking-wider text-muted-foreground shrink-0">
            Prévia:
          </span>
          <span className="font-mono text-[11px] truncate flex-1" title={livePreview.displayText}>
            {livePreview.displayText}
          </span>
          <Badge
            variant="outline"
            className="text-[9px] px-1 py-0 h-4 uppercase shrink-0 font-mono font-normal"
          >
            {livePreview.type}
          </Badge>
        </div>
      )}

      {property.description && (
        <p className="text-[11.5px] text-muted-foreground leading-relaxed">
          {property.description}
        </p>
      )}
    </div>
  );
}

function BooleanField({
  property,
  value,
  onChange,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
}) {
  const defaultValue =
    property.default !== undefined
      ? property.default
      : (property as any).Default !== undefined
        ? (property as any).Default
        : property.name === "cleanedOutput"
          ? true
          : false;

  const checked = value !== undefined ? Boolean(value) : Boolean(defaultValue);

  return (
    <div className="flex items-center justify-between p-3 rounded-lg border border-border/60 bg-muted/10 hover:bg-muted/15 transition-colors">
      <div className="space-y-0.5 pr-4">
        <span className="text-[12px] font-medium text-foreground leading-snug">
          {property.displayName}
        </span>
        {property.description && (
          <p className="text-[11.5px] text-muted-foreground leading-relaxed">
            {property.description}
          </p>
        )}
      </div>
      <Switch checked={checked} onCheckedChange={onChange} />
    </div>
  );
}

function OptionsField({
  property,
  value,
  onChange,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
}) {
  const currentValue = String(value ?? property.default ?? "");

  return (
    <div className="flex flex-col gap-1.5">
      <label className="text-[12px] font-medium text-foreground/90 flex items-center gap-1.5">
        <span>{property.displayName}</span>
        {property.required && (
          <span className="text-destructive font-mono text-xs">*</span>
        )}
      </label>
      <Select value={currentValue} onValueChange={onChange}>
        <SelectTrigger className="h-9 w-full bg-muted/15 border-input/80 text-sm focus:ring-1 focus:ring-primary/40 focus:border-primary">
          <SelectValue placeholder={`Select ${property.displayName}`} />
        </SelectTrigger>
        <SelectContent>
          {property.options?.map((opt) => (
            <SelectItem key={String(opt.value)} value={String(opt.value)}>
              {opt.name}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {property.description && (
        <p className="text-[11.5px] text-muted-foreground leading-relaxed">
          {property.description}
        </p>
      )}
    </div>
  );
}

function WorkflowSelectField({
  property,
  value,
  onChange,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
}) {
  // A sub-agent (AI_TOOL_AGENT) can only delegate to workflows that start with
  // CALLED_BY_AGENT_TRIGGER, so the picker must not offer anything else. The restriction is
  // descriptor-driven (typeOptions.onlyAgentCallable) rather than hardcoded per node type.
  const onlyAgentCallable = property.typeOptions?.onlyAgentCallable === true;
  const { data } = useWorkflows({
    page: 1,
    limit: 100,
    all: true,
    triggerType: onlyAgentCallable ? "CALLED_BY_AGENT_TRIGGER" : "",
  });
  const currentValue = String(value ?? property.default ?? "");
  const workflows = data?.workflows ?? [];
  const folderPaths = data?.folder_paths ?? {};

  return (
    <div className="flex flex-col gap-1.5">
      <label className="text-[12px] font-medium text-foreground/90 flex items-center gap-1.5">
        <span>{property.displayName}</span>
        {property.required && (
          <span className="text-destructive font-mono text-xs">*</span>
        )}
      </label>
      <Select value={currentValue} onValueChange={onChange}>
        <SelectTrigger className="h-9 w-full bg-muted/15 border-input/80 text-sm focus:ring-1 focus:ring-primary/40 focus:border-primary">
          <SelectValue
            placeholder={property.placeholder ?? "Selecione um workflow..."}
          />
        </SelectTrigger>
        <SelectContent>
          {workflows.map((wf: Workflow) => {
            const isPublished = wf.active_version > 0;
            const folderPath = wf.folder_id ? folderPaths[wf.folder_id] : null;
            return (
              <SelectItem key={wf.id} value={wf.id}>
                {wf.name}
                {folderPath ? ` (${folderPath})` : ""}
                {` (v${isPublished ? wf.active_version : wf.draft_version || 1})`}
                {!isPublished && " - Rascunho"}
              </SelectItem>
            );
          })}
        </SelectContent>
      </Select>
      {currentValue && (
        <div className="flex items-center justify-between pt-0.5">
          <Button
            type="button"
            variant="outline"
            size="xs"
            onClick={() => window.open(appPath(`/workflows/${currentValue}`), "_blank")}
            className="h-6 px-2 text-[11px] gap-1 text-primary hover:bg-primary/10 border-primary/30"
            title="Abrir Sub-Agente em novo separador do Editor"
          >
            <ExternalLink className="w-3 h-3" />
            Abrir Sub-Agente no Editor ↗
          </Button>
          <span className="text-[10px] font-mono text-muted-foreground">ID: {currentValue.slice(0, 8)}...</span>
        </div>
      )}
      {property.description && (
        <p className="text-[11.5px] text-muted-foreground leading-relaxed">
          {property.description}
        </p>
      )}
    </div>
  );
}

function ResourceLocatorField({
  property,
  value,
  allValues,
  onChange,
}: {
  property: NodeProperty;
  value: any;
  allValues: Record<string, any>;
  onChange: (v: any) => void;
}) {
  const [editorOpen, setEditorOpen] = useState(false);
  const loadOptions = property.loadOptions;
  const resourceType = loadOptions?.resourceType || "";

  // Coleta todas as dependências de dependsOn (ex: { credentialId: "credentialId", spreadsheetId: "spreadsheetId" })
  const dependsOn = loadOptions?.dependsOn || { credentialId: "credentialId" };
  const queryParams = new URLSearchParams({ type: resourceType });
  let missingDepKey: string | null = null;

  for (const [paramKey, fieldKey] of Object.entries(dependsOn)) {
    const depValue = allValues?.[fieldKey];
    if (!depValue) {
      missingDepKey = fieldKey;
      break;
    }
    queryParams.append(paramKey, String(depValue));
  }

  const credentialId = allValues?.["credentialId"] || allValues?.[dependsOn["credentialId"] || ""] || "";

  const { data, isLoading, isFetching, error, refetch } = useQuery({
    queryKey: ["node-resource-options", resourceType, queryParams.toString()],
    queryFn: async () => {
      if (missingDepKey) return { options: [] };
      const res = await clientFetchApi(`/node-types/resources?${queryParams.toString()}`);
      if (res?.error) {
        throw new Error(res.error);
      }
      return res as {
        options: { name: string; value: any; description?: string }[];
      };
    },
    enabled: Boolean(resourceType && !missingDepKey),
    staleTime: 1000 * 60 * 5, // 5 minutos de cache
  });

  const options = data?.options || property.options || [];
  const currentValue =
    value !== undefined && value !== null ? String(value) : "";
  const isExpression =
    typeof value === "string" && (value.includes("{{") || value.startsWith("="));


  return (
    <div className="flex flex-col gap-1.5">
      <div className="flex items-center justify-between">
        <label className="text-[12px] font-medium text-foreground/90 flex items-center gap-1.5">
          <span>{property.displayName}</span>
          {property.required && (
            <span className="text-destructive font-mono text-xs">*</span>
          )}
        </label>
        <div className="flex items-center gap-1">
          {credentialId && (
            <button
              type="button"
              onClick={() => refetch()}
              disabled={isFetching}
              className="inline-flex items-center gap-1 px-1.5 py-0.5 text-[11px] font-medium rounded bg-muted/40 hover:bg-muted text-muted-foreground hover:text-foreground border border-border/40 transition-colors disabled:opacity-50"
              title="Recarregar opções da API"
            >
              <RefreshCw
                className={`w-3 h-3 ${isFetching ? "animate-spin text-primary" : "text-muted-foreground/80"}`}
              />
              <span className="text-[10px]">Atualizar</span>
            </button>
          )}
          <button
            type="button"
            onClick={() => setEditorOpen(true)}
            className="inline-flex items-center gap-1 px-1.5 py-0.5 text-[11px] font-mono font-medium rounded bg-muted/40 hover:bg-muted text-muted-foreground hover:text-foreground border border-border/40 transition-colors"
            title="Open Expression Editor"
          >
            <BracesIcon className="w-3 h-3 text-muted-foreground/80" />
            <span>Expr</span>
          </button>
        </div>
      </div>

      {missingDepKey ? (
        <div className="flex items-center h-9 px-3 text-xs text-muted-foreground bg-muted/20 border border-dashed border-border rounded-md italic">
          {missingDepKey === "credentialId"
            ? "Selecione primeiro a Conta Google acima para carregar as opções"
            : missingDepKey === "spreadsheetId"
            ? "Selecione primeiro a Planilha (Document) acima para carregar as opções"
            : missingDepKey === "sheetName" || missingDepKey === "sheetId"
            ? "Selecione primeiro a Aba (Sheet) acima para carregar as opções"
            : `Selecione primeiro o campo '${missingDepKey}' para carregar as opções`}
        </div>
      ) : isLoading ? (
        <div className="flex items-center gap-2 h-9 px-3 text-xs text-muted-foreground bg-muted/20 border border-border rounded-md">
          <Loader2 className="w-3.5 h-3.5 animate-spin text-primary" />
          <span>A carregar opções...</span>
        </div>
      ) : error ? (
        <div className="flex items-center justify-between h-9 px-3 text-xs text-destructive bg-destructive/10 border border-destructive/20 rounded-md">
          <span className="truncate">
            {(error as any)?.message || "Erro ao carregar opções"}
          </span>
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={() => refetch()}
            className="h-6 px-2 text-[11px]"
          >
            Tentar de novo
          </Button>
        </div>
      ) : isExpression ? (
        <Input
          value={currentValue}
          onChange={(e) => onChange(e.target.value)}
          placeholder={property.placeholder ?? `{{ $json.id }}`}
          className="h-9 bg-muted/15 border-input/80 font-mono text-xs focus-visible:ring-1 focus-visible:ring-primary/40 focus-visible:border-primary"
        />
      ) : (
        <Select value={currentValue} onValueChange={onChange}>
          <SelectTrigger className="h-9 w-full bg-muted/15 border-input/80 text-sm focus:ring-1 focus:ring-primary/40 focus:border-primary">
            <SelectValue
              placeholder={
                property.placeholder ?? `Selecione ${property.displayName}`
              }
            />
          </SelectTrigger>
          <SelectContent>
            {options.length === 0 ? (
              <div className="py-3 px-2 text-center text-xs text-muted-foreground">
                Nenhum item encontrado nesta conta
              </div>
            ) : (
              options.map((opt) => (
                <SelectItem key={String(opt.value)} value={String(opt.value)}>
                  {opt.name}
                  {opt.description && (
                    <span className="ml-2 text-xs text-muted-foreground">
                      ({opt.description})
                    </span>
                  )}
                </SelectItem>
              ))
            )}
          </SelectContent>
        </Select>
      )}

      {property.description && (
        <p className="text-[11.5px] text-muted-foreground leading-relaxed">
          {property.description}
        </p>
      )}

      <ExpressionEditorModal
        open={editorOpen}
        onOpenChange={setEditorOpen}
        value={value ?? property.default ?? ""}
        onChange={onChange}
        title={`Expression for ${property.displayName}`}
      />
    </div>
  );
}

function AIContextField({
  property,
  baseDescription,
  value,
  onChange,
}: {
  property: NodeProperty;
  baseDescription?: string;
  value: any;
  onChange: (v: any) => void;
}) {
  const [editorOpen, setEditorOpen] = useState(false);

  return (
    <div className="flex flex-col gap-2.5 p-3.5 rounded-lg border border-border bg-muted/20 shadow-2xs transition-all">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-2">
          <div className="p-1 rounded bg-muted text-foreground">
            <BotIcon className="w-3.5 h-3.5" />
          </div>
          <span className="text-[12px] font-semibold text-foreground flex items-center gap-1.5">
            {property.displayName}
          </span>
          <span className="inline-flex items-center px-1.5 py-0.5 rounded text-[9.5px] font-mono font-medium bg-muted border border-border text-muted-foreground">
            AI Agent Tool
          </span>
        </div>
        <button
          type="button"
          onClick={() => setEditorOpen(true)}
          className="inline-flex items-center gap-1 px-1.5 py-0.5 text-[11px] font-mono font-medium rounded bg-background/80 hover:bg-background text-muted-foreground hover:text-foreground border border-border/50 transition-colors shadow-2xs"
          title="Open Expression Editor"
        >
          <BracesIcon className="w-3 h-3 text-muted-foreground/80" />
          <span>Expr</span>
        </button>
      </div>

      {baseDescription && (
        <div className="p-2.5 rounded-lg bg-background/70 border border-border/60 text-[11.5px] space-y-1">
          <span className="font-medium text-foreground/80 flex items-center gap-1 text-[11px]">
            <BotIcon className="w-3 h-3 text-primary" />
            Capacidade Padrão (Base Tool Description):
          </span>
          <p className="text-muted-foreground italic leading-relaxed pl-4">
            "{baseDescription}"
          </p>
        </div>
      )}

      <div className="space-y-1">
        <label className="text-[11.5px] font-medium text-foreground/90">
          Instruções e Regras de Negócio para o Agente:
        </label>
        <Textarea
          value={value ?? ""}
          onChange={(e) => onChange(e.target.value)}
          placeholder={
            property.placeholder ??
            "Ex: Use esta ferramenta apenas se o total do pedido for superior a 1000 Kz e o cliente for VIP..."
          }
          rows={3}
          className="font-mono text-xs bg-background/90 border-input/80 focus-visible:ring-1 focus-visible:ring-primary/50 focus-visible:border-primary placeholder:text-muted-foreground/60 p-2.5 min-h-20 resize-y transition-all"
        />
      </div>

      <p className="text-[11px] text-muted-foreground/90 leading-relaxed flex items-start gap-1.5">
        <BotIcon className="w-3.5 h-3.5 text-primary shrink-0 mt-0.5" />
        <span>
          O Agente de IA recebe a <strong>Capacidade Padrão</strong> combinada com as suas <strong>Instruções do Workflow</strong> para decidir com precisão quando acionar este nó.
        </span>
      </p>

      <ExpressionEditorModal
        open={editorOpen}
        onOpenChange={setEditorOpen}
        value={value ?? ""}
        onChange={onChange}
        title={`Expression for ${property.displayName}`}
      />
    </div>
  );
}


function JsonField({


  property,
  value,
  onChange,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
}) {
  const [editorOpen, setEditorOpen] = useState(false);

  return (
    <div className="flex flex-col gap-1.5">
      <div className="flex items-center justify-between">
        <label className="text-[12px] font-medium text-foreground/90 flex items-center gap-1.5">
          <span>{property.displayName}</span>
          {property.required && (
            <span className="text-destructive font-mono text-xs">*</span>
          )}
        </label>
        <button
          type="button"
          onClick={() => setEditorOpen(true)}
          className="inline-flex items-center gap-1 px-1.5 py-0.5 text-[11px] font-mono font-medium rounded bg-muted/40 hover:bg-muted text-muted-foreground hover:text-foreground border border-border/40 transition-colors"
          title="Open Expression Editor"
        >
          <BracesIcon className="w-3 h-3 text-muted-foreground/80" />
          <span>Expr</span>
        </button>
      </div>
      <Textarea
        value={value ?? property.default ?? ""}
        onChange={(e) => onChange(e.target.value)}
        placeholder={property.placeholder}
        className="font-mono text-xs bg-muted/15 border-input/80 focus-visible:ring-1 focus-visible:ring-primary/40 focus-visible:border-primary placeholder:text-muted-foreground/60 p-3 min-h-40 resize-y"
        rows={6}
      />
      {property.description && (
        <p className="text-[11.5px] text-muted-foreground leading-relaxed">
          {property.description}
        </p>
      )}
      <ExpressionEditorModal
        open={editorOpen}
        onOpenChange={setEditorOpen}
        value={value ?? property.default ?? ""}
        onChange={onChange}
        title={`Expression for ${property.displayName}`}
      />
    </div>
  );
}

function JavascriptField({
  property,
  value,
  onChange,
  inputData,
  outputData,
  nodeName,
  nodeId,
  onExecuteStep,
  isExecuting,
  isSuccess,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
  inputData?: any;
  outputData?: any;
  nodeName?: string;
  nodeId?: string;
  onExecuteStep?: (mode: "single" | "upto") => void;
  isExecuting?: boolean;
  isSuccess?: boolean;
}) {
  const [isFullscreen, setIsFullscreen] = useState(false);

  return (
    <div className="flex flex-col gap-1.5">
      <div className="flex items-center justify-between">
        <label className="text-[12px] font-medium text-foreground/90 flex items-center gap-1.5">
          <span>{property.displayName}</span>
        </label>
      </div>
      <CodeNodeEditor
        value={value || ""}
        onChange={onChange}
        height="300px"
        isFullscreen={isFullscreen}
        onToggleFullscreen={() => setIsFullscreen(!isFullscreen)}
        inputData={inputData}
        outputData={outputData}
        nodeName={nodeName}
        nodeId={nodeId}
        onExecuteStep={onExecuteStep}
        isExecuting={isExecuting}
        isSuccess={isSuccess}
      />
      {property.description && !isFullscreen && (
        <p className="text-[11.5px] text-muted-foreground leading-relaxed">
          {property.description}
        </p>
      )}
    </div>
  );
}

// ── Key-Value Pairs ────────────────────────────────────────────

interface KVPair {
  key: string;
  value: string;
}

function KeyValueField({
  property,
  value,
  onChange,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
}) {
  const pairs: KVPair[] = Array.isArray(value) ? value : [];

  const addPair = () => onChange([...pairs, { key: "", value: "" }]);
  const removePair = (index: number) =>
    onChange(pairs.filter((_, i) => i !== index));
  const updatePair = (index: number, field: "key" | "value", val: string) => {
    const updated = pairs.map((p, i) =>
      i === index ? { ...p, [field]: val } : p,
    );
    onChange(updated);
  };

  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center justify-between">
        <label className="text-[12px] font-medium text-foreground/90 flex items-center gap-1.5">
          <span>{property.displayName}</span>
        </label>
        <span className="text-[11px] font-mono text-muted-foreground">
          {pairs.length} {pairs.length === 1 ? "pair" : "pairs"}
        </span>
      </div>

      {pairs.length > 0 && (
        <div className="space-y-2">
          {pairs.map((pair, i) => (
            <div key={i} className="flex gap-2 items-center">
              <Input
                value={pair.key}
                onChange={(e) => updatePair(i, "key", e.target.value)}
                placeholder="Key"
                className="h-8.5 text-xs font-mono bg-muted/15 flex-1 border-input/80 focus-visible:ring-1 focus-visible:ring-primary/40 focus-visible:border-primary"
              />
              <Input
                value={pair.value}
                onChange={(e) => updatePair(i, "value", e.target.value)}
                placeholder="Value"
                className="h-8.5 text-xs font-mono bg-muted/15 flex-1 border-input/80 focus-visible:ring-1 focus-visible:ring-primary/40 focus-visible:border-primary"
              />
              <Button
                type="button"
                variant="ghost"
                size="icon"
                onClick={() => removePair(i)}
                className="h-8.5 w-8.5 shrink-0 text-muted-foreground hover:text-destructive hover:bg-destructive/10"
              >
                <TrashIcon className="h-3.5 w-3.5" />
              </Button>
            </div>
          ))}
        </div>
      )}

      <Button
        type="button"
        variant="outline"
        size="sm"
        onClick={addPair}
        className="w-full h-8 text-xs font-medium border-dashed border-border/80 hover:border-primary/60 hover:bg-primary/5 text-muted-foreground hover:text-primary transition-all"
      >
        <PlusIcon className="h-3.5 w-3.5 mr-1.5" />
        Add {property.displayName}
      </Button>

      {property.description && (
        <p className="text-[11.5px] text-muted-foreground leading-relaxed">
          {property.description}
        </p>
      )}
    </div>
  );
}

// ── Collection (Nested / Accordion) ────────────────────────────

function CollectionField({
  property,
  value,
  allValues,
  onChange,
  credentials,
  inputData,
}: {
  property: NodeProperty;
  value: any;
  allValues: Record<string, any>;
  onChange: (v: any) => void;
  credentials?: Credential[];
  inputData?: any;
}) {
  const [isOpen, setIsOpen] = useState(false);
  const isMultiple = property.typeOptions?.multipleValues === true;

  // Handle multiple values
  if (isMultiple) {
    const items = Array.isArray(value)
      ? value
      : Array.isArray(property.default)
        ? property.default
        : [];

    const handleItemChange = (index: number, name: string, val: any) => {
      const newItems = [...items];
      newItems[index] = { ...newItems[index], [name]: val };
      onChange(newItems);
    };

    const handleAddItem = () => {
      onChange([...items, {}]);
      setIsOpen(true);
    };

    const handleRemoveItem = (index: number) => {
      const newItems = [...items];
      newItems.splice(index, 1);
      onChange(newItems);
    };

    const singularName = property.displayName.endsWith("s")
      ? property.displayName.slice(0, -1)
      : property.displayName;

    return (
      <div className="border border-border/70 rounded-lg overflow-hidden bg-muted/5">
        <button
          type="button"
          onClick={() => setIsOpen(!isOpen)}
          className="flex items-center justify-between w-full px-3.5 py-2.5 text-xs font-medium hover:bg-muted/20 transition-colors cursor-pointer bg-muted/15"
        >
          <div className="flex items-center gap-2">
            <span className="font-semibold text-foreground/90">
              {property.displayName}
            </span>
            <span className="text-[10px] font-mono bg-muted/60 px-1.5 py-0.5 rounded text-muted-foreground border border-border/40">
              {items.length} {items.length !== 1 ? "items" : "item"}
            </span>
          </div>
          <ChevronDownIcon
            className={`h-4 w-4 text-muted-foreground transition-transform duration-200 ${
              isOpen ? "rotate-180" : ""
            }`}
          />
        </button>

        {isOpen && (
          <div className="p-3 space-y-3.5 border-t border-border/50 bg-background/50">
            {items.map((item, index) => {
              const mergedValues = { ...allValues, ...item };
              return (
                <div
                  key={index}
                  className="p-3 border border-border/60 rounded-md relative bg-muted/10 space-y-3"
                >
                  <div className="flex items-center justify-between pb-1.5 border-b border-border/40">
                    <span className="text-[11px] font-mono font-semibold text-primary uppercase tracking-wider">
                      {singularName} #{index + 1}
                    </span>
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon"
                      className="h-6 w-6 text-muted-foreground hover:text-destructive hover:bg-destructive/10"
                      onClick={() => handleRemoveItem(index)}
                    >
                      <TrashIcon className="h-3.5 w-3.5" />
                    </Button>
                  </div>
                  <div className="space-y-3">
                    {property.properties?.map((subProp) => (
                      <PropertyField
                        key={subProp.name}
                        property={subProp}
                        value={item[subProp.name]}
                        allValues={mergedValues}
                        onChange={(val) =>
                          handleItemChange(index, subProp.name, val)
                        }
                        credentials={credentials}
                        inputData={inputData}
                      />
                    ))}
                  </div>
                </div>
              );
            })}
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={handleAddItem}
              className="w-full h-8 text-xs font-medium border-dashed border-border/80 hover:border-primary/60 hover:bg-primary/5 text-muted-foreground hover:text-primary transition-all"
            >
              <PlusIcon className="h-3.5 w-3.5 mr-1.5" />
              Add {singularName}
            </Button>
          </div>
        )}
      </div>
    );
  }

  // Handle single value
  const collectionValues = (value ?? {}) as Record<string, any>;

  const handleSubChange = (name: string, val: any) => {
    onChange({ ...collectionValues, [name]: val });
  };

  const mergedValues = { ...allValues, ...collectionValues };

  return (
    <div className="border border-border/70 rounded-lg overflow-hidden bg-muted/5">
      <button
        type="button"
        onClick={() => setIsOpen(!isOpen)}
        className="flex items-center justify-between w-full px-3.5 py-2.5 text-xs font-medium hover:bg-muted/20 transition-colors cursor-pointer bg-muted/15"
      >
        <span className="font-semibold text-foreground/90">
          {property.displayName}
        </span>
        <ChevronDownIcon
          className={`h-4 w-4 text-muted-foreground transition-transform duration-200 ${
            isOpen ? "rotate-180" : ""
          }`}
        />
      </button>
      {isOpen && (
        <div className="p-3.5 space-y-3.5 border-t border-border/50 bg-background/50">
          {property.properties?.map((subProp) => (
            <PropertyField
              key={subProp.name}
              property={subProp}
              value={collectionValues[subProp.name]}
              allValues={mergedValues}
              onChange={(val) => handleSubChange(subProp.name, val)}
              credentials={credentials}
              inputData={inputData}
            />
          ))}
        </div>
      )}
    </div>
  );
}

// ── Credential Selector ────────────────────────────────────────

function CredentialField({
  property,
  value,
  onChange,
  credentials,
  onReloadCredentials,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
  credentials: Credential[];
  onReloadCredentials?: () => void;
}) {
  const [isReconnecting, setIsReconnecting] = useState(false);
  const selectedCred = credentials.find((c) => c.id === value);

  useEffect(() => {
    const handleMessage = (event: MessageEvent) => {
      if (event.data === "oauth_success" || event.data?.type === "oauth_success") {
        toast.success("Credencial OAuth2 reconectada e renovada com sucesso!");
        setIsReconnecting(false);
        onReloadCredentials?.();
      }
    };
    window.addEventListener("message", handleMessage);
    return () => window.removeEventListener("message", handleMessage);
  }, [onReloadCredentials]);

  const handleReconnect = async (cred: Credential) => {
    setIsReconnecting(true);
    const res = await reconnectOAuthCredentialAction(cred.id);
    if (res.success && res.auth_url) {
      const width = 600;
      const height = 700;
      const left = window.screen.width / 2 - width / 2;
      const top = window.screen.height / 2 - height / 2;

      const popup = window.open(
        res.auth_url,
        `Reconectar ${cred.name}`,
        `width=${width},height=${height},top=${top},left=${left},scrollbars=yes,status=yes`,
      );

      const timer = setInterval(() => {
        if (popup && popup.closed) {
          clearInterval(timer);
          setIsReconnecting(false);
          onReloadCredentials?.();
        }
      }, 1000);
    } else {
      toast.error(res.error || "Falha ao iniciar reconexão OAuth2");
      setIsReconnecting(false);
    }
  };

  return (
    <div className="flex flex-col gap-1.5">
      <div className="flex items-center justify-between">
        <label className="text-[12px] font-medium text-foreground/90 flex items-center gap-1.5">
          <span>{property.displayName}</span>
          {property.required && (
            <span className="text-destructive font-mono text-xs">*</span>
          )}
        </label>
        <CreateCredentialModal />
      </div>
      <Select
        value={value || ""}
        onValueChange={(v) => onChange(v === "none" ? "" : v)}
      >
        <SelectTrigger className="h-9 w-full bg-muted/15 border-input/80 text-sm focus:ring-1 focus:ring-primary/40 focus:border-primary">
          <SelectValue placeholder="Select a credential" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="none">None (No Auth)</SelectItem>
          {credentials.map((cred) => {
            const preset =
              cred.type === "oauth2"
                ? getOAuthPresetByApp(cred.provider || cred.name)
                : null;
            return (
              <SelectItem key={cred.id} value={cred.id}>
                <div className="flex items-center gap-2">
                  {preset && (
                    <div className="shrink-0">{preset.logo("w-3.5 h-3.5")}</div>
                  )}
                  <span>{cred.name}</span>
                  <span className="text-muted-foreground text-xs">
                    (
                    {cred.type === "oauth2" && cred.provider
                      ? `OAuth2: ${cred.provider}`
                      : cred.type}
                    )
                  </span>
                </div>
              </SelectItem>
            );
          })}
        </SelectContent>
      </Select>

      {/* OAuth Token Status and Reconnect button if an OAuth credential is selected */}
      {selectedCred && selectedCred.type === "oauth2" && (
        <div className="flex items-center justify-between p-2 rounded-lg bg-muted/30 border border-border/60 text-xs">
          <div className="flex items-center gap-1.5">
            {selectedCred.status === "expired" ? (
              <span className="inline-flex items-center gap-1.5 text-[11px] font-medium text-destructive">
                <span className="w-1.5 h-1.5 rounded-full bg-destructive shrink-0" />
                Token Expirado (+7 dias)
              </span>
            ) : selectedCred.status === "expiring_soon" ? (
              <span className="inline-flex items-center gap-1.5 text-[11px] font-medium text-amber-600 dark:text-amber-400">
                <span className="w-1.5 h-1.5 rounded-full bg-amber-500 shrink-0" />
                Expira em {selectedCred.expires_in_days}d
              </span>
            ) : (
              <span className="inline-flex items-center gap-1.5 text-[11px] font-medium text-emerald-600 dark:text-emerald-400">
                <span className="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse shrink-0" />
                Conectado (Token Ativo)
              </span>
            )}
          </div>
          <Button
            type="button"
            variant="outline"
            size="xs"
            onClick={() => handleReconnect(selectedCred)}
            disabled={isReconnecting}
            className="h-6 px-2 text-[10.5px] gap-1 text-primary hover:bg-primary/10 border-primary/30"
            title="Reconectar e renovar token OAuth2"
          >
            <RefreshCw
              className={cn("w-3 h-3", isReconnecting && "animate-spin")}
            />
            Reconectar
          </Button>
        </div>
      )}

      {property.description && (
        <p className="text-[11.5px] text-muted-foreground leading-relaxed">
          {property.description}
        </p>
      )}
    </div>
  );
}

// ── Display Options Evaluator ──────────────────────────────────

function isPropertyVisible(
  rule: DisplayRule | undefined | null,
  values: Record<string, any>,
): boolean {
  if (!rule) return true;

  if (rule.show) {
    for (const [key, allowedValues] of Object.entries(rule.show)) {
      const currentValue = values[key];
      const matches = allowedValues.some(
        (allowed) => String(allowed) === String(currentValue),
      );
      if (!matches) return false;
    }
  }

  if (rule.hide) {
    for (const [key, hiddenValues] of Object.entries(rule.hide)) {
      const currentValue = values[key];
      const matches = hiddenValues.some(
        (hidden) => String(hidden) === String(currentValue),
      );
      if (matches) return false;
    }
  }

  return true;
}
