"use client";

import { useCallback, useEffect, useState } from "react";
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
import { PlusIcon, TrashIcon, ChevronDownIcon, BracesIcon } from "lucide-react";
import { Separator } from "@/components/ui/separator";
import { Credential } from "@/features/credentials/types/credential.types";
import { listCredentialsAction } from "@/features/credentials/actions/credential.actions";
import { CreateCredentialModal } from "@/features/credentials/components/create-credential-modal";
import { getOAuthPresetByApp } from "@/features/credentials/config/oauth-presets";
import { ExpressionEditorModal } from "./expression-editor-modal";
import { CodeNodeEditor } from "./code-node-editor";
import { useWorkflows } from "@/features/workflows/hooks/use-workflows";
import { Workflow } from "@/features/workflows/types/workflow.types";
import { toast } from "sonner";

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
    (p) => p.name === "credentialId",
  );

  useEffect(() => {
    if (hasCredentialField) {
      listCredentialsAction().then((result) => {
        if (result.success) setCredentials(result.credentials);
      });
    }
  }, [hasCredentialField]);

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
      {filteredProperties.map((prop) => (
        <PropertyField
          key={prop.name}
          property={prop}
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

// ── Property Field Router ──────────────────────────────────────

interface PropertyFieldProps {
  property: NodeProperty;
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
}

function PropertyField({
  property,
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
}: PropertyFieldProps) {
  // Check displayOptions visibility
  if (!isPropertyVisible(property.displayOptions, allValues)) {
    return null;
  }

  // Special case: credentialId renders a credential selector
  if (property.name === "credentialId") {
    return (
      <CredentialField
        property={property}
        value={value}
        onChange={onChange}
        credentials={credentials ?? []}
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

  switch (property.type) {
    case "string":
      return (
        <StringField property={property} value={value} onChange={onChange} />
      );
    case "number":
      return (
        <NumberField property={property} value={value} onChange={onChange} />
      );
    case "boolean":
      return (
        <BooleanField property={property} value={value} onChange={onChange} />
      );
    case "options":
      return (
        <OptionsField property={property} value={value} onChange={onChange} />
      );
    case "javascript":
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
    case "json":
      return (
        <JsonField property={property} value={value} onChange={onChange} />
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
        />
      );
    default:
      return (
        <StringField property={property} value={value} onChange={onChange} />
      );
  }
}

// ── Field Components ───────────────────────────────────────────

function StringField({
  property,
  value,
  onChange,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
}) {
  const [editorOpen, setEditorOpen] = useState(false);
  const isVariableField = property.name === "variableName";
  const hasInvalidPrefix = isVariableField && /^__/.test(value ?? "");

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

      {property.typeOptions?.rows ? (
        <Textarea
          value={value ?? property.default ?? ""}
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
          value={value ?? property.default ?? ""}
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

function NumberField({
  property,
  value,
  onChange,
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
}) {
  return (
    <div className="flex flex-col gap-1.5">
      <label className="text-[12px] font-medium text-foreground/90 flex items-center gap-1.5">
        <span>{property.displayName}</span>
        {property.required && (
          <span className="text-destructive font-mono text-xs">*</span>
        )}
      </label>
      <Input
        type="number"
        value={value ?? property.default ?? 0}
        onChange={(e) => onChange(Number(e.target.value))}
        placeholder={property.placeholder}
        className="h-9 bg-muted/15 border-input/80 font-mono text-sm focus-visible:ring-1 focus-visible:ring-primary/40 focus-visible:border-primary placeholder:text-muted-foreground/60"
      />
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
  const { data } = useWorkflows({ page: 1, limit: 100, all: true });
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
            placeholder={property.placeholder ?? "Select a workflow"}
          />
        </SelectTrigger>
        <SelectContent>
          {workflows.map((wf: Workflow) => {
            const isPublished = wf.active_version > 0;
            const folderPath = wf.folder_id ? folderPaths[wf.folder_id] : null;
            return (
              <SelectItem key={wf.id} value={wf.id} disabled={!isPublished}>
                {wf.name}
                {folderPath ? ` (${folderPath})` : ""}
                {` (v${isPublished ? wf.active_version : wf.draft_version})`}
                {!isPublished && " - Not published"}
              </SelectItem>
            );
          })}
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
}: {
  property: NodeProperty;
  value: any;
  allValues: Record<string, any>;
  onChange: (v: any) => void;
  credentials?: Credential[];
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
}: {
  property: NodeProperty;
  value: any;
  onChange: (v: any) => void;
  credentials: Credential[];
}) {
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
