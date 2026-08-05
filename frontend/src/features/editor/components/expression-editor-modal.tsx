"use client";

import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { useAtomValue } from "jotai";
import { nodeIODataAtom, nodesAtom } from "../store/atoms";
import { Badge } from "@/components/ui/badge";
import { ScrollArea } from "@/components/ui/scroll-area";
import { ChevronRight, ChevronDown } from "lucide-react";
import { useState, useRef, useEffect, useMemo } from "react";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import Editor from "@monaco-editor/react";
import { setupAutoyetuMonaco, COMMON_MONACO_OPTIONS } from "@/lib/monaco-theme";
import { useAppTheme } from "@/lib/theme-store";

interface ExpressionEditorModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  value: string;
  onChange: (value: string) => void;
  title?: string;
}

// Client-side evaluator to render live Result Preview
function evaluatePreview(templateStr: string, nodes: any[], ioData: Record<string, any>): string {
  if (!templateStr) return "";
  if (!templateStr.includes("{{")) return templateStr;

  // Build context object map from current canvas nodes
  const context: Record<string, any> = {};
  nodes.forEach((n) => {
    const varName = (n.data?.variableName as string) || n.data?.name || n.type;
    const rawOutput = ioData[n.id]?.output;
    let nodeOutput = rawOutput && varName && rawOutput[varName] ? rawOutput[varName] : rawOutput;
    
    if (!nodeOutput) {
      // Mock data fallback for preview if workflow hasn't executed yet
      nodeOutput = {
        httpResponse: { statusCode: 200, data: { id: 1, title: "Sample Item" } },
        body: { id: 1, status: "success" },
        statusCode: 200,
        status: "success",
        data: { example: "value" },
      };
    }
    context[varName] = nodeOutput;
  });

  const getByPath = (obj: any, pathStr: string) => {
    const parts = pathStr.trim().split(".").filter(Boolean);
    let curr = obj;
    for (const p of parts) {
      if (curr && typeof curr === "object" && p in curr) {
        curr = curr[p];
      } else {
        return undefined;
      }
    }
    return curr;
  };

  try {
    return templateStr.replace(/\{\{\s*([\s\S]*?)\s*\}\}/g, (_, rawExpr) => {
      const expr = rawExpr.trim();
      if (!expr) return "";

      if (expr.startsWith("add ") || expr.startsWith("sub ") || expr.startsWith("mul ") || expr.startsWith("div ")) {
        const parts = expr.split(/\s+/);
        const op = parts[0];
        const arg1Str = parts[1] || "";
        const arg2Str = parts[2] || "";

        const val1 = !isNaN(Number(arg1Str)) ? Number(arg1Str) : Number(getByPath(context, arg1Str) ?? 0);
        const val2 = !isNaN(Number(arg2Str)) ? Number(arg2Str) : Number(getByPath(context, arg2Str) ?? 0);

        let res = 0;
        if (op === "add") res = val1 + val2;
        else if (op === "sub") res = val1 - val2;
        else if (op === "mul") res = val1 * val2;
        else if (op === "div") res = val2 !== 0 ? val1 / val2 : 0;

        return String(res);
      }

      if (expr.startsWith("json ")) {
        const targetPath = expr.slice(5).trim();
        const val = getByPath(context, targetPath);
        return val !== undefined ? JSON.stringify(val, null, 2) : `[undefined: ${targetPath}]`;
      }
      if (expr.startsWith("toUpper ") || expr.startsWith("upper ")) {
        const targetPath = expr.replace(/^(toUpper|upper)\s+/, "").trim();
        const val = getByPath(context, targetPath);
        return val !== undefined ? String(val).toUpperCase() : "";
      }
      if (expr.startsWith("toLower ") || expr.startsWith("lower ")) {
        const targetPath = expr.replace(/^(toLower|lower)\s+/, "").trim();
        const val = getByPath(context, targetPath);
        return val !== undefined ? String(val).toLowerCase() : "";
      }

      const val = getByPath(context, expr);
      if (val === undefined) {
        return `{{${expr}}}`;
      }
      if (typeof val === "object" && val !== null) {
        return JSON.stringify(val);
      }
      return String(val);
    });
  } catch (err) {
    return "[Error evaluating expression]";
  }
}

// Helper to extract nested properties from node output or default fallback schema
function getNodeProperties(targetNode: any, subpath: string[], ioDataRecord: any) {
  const props: { key: string; type?: string }[] = [];
  const added = new Set<string>();

  const addProp = (key: string, type?: string) => {
    if (!added.has(key)) {
      added.add(key);
      props.push({ key, type });
    }
  };

  // 1. Check if ioData has output for this node
  let output = ioDataRecord[targetNode.id]?.output;
  const varName = targetNode.data?.variableName as string;

  // Unwrap outer variableName object wrapper if present
  if (output && typeof output === "object" && varName && output[varName]) {
    output = output[varName];
  }

  if (output && typeof output === "object") {
    let current: any = output;
    for (const p of subpath) {
      if (current && typeof current === "object" && p in current) {
        current = current[p];
      } else {
        current = null;
        break;
      }
    }
    if (current && typeof current === "object" && !Array.isArray(current)) {
      Object.keys(current).forEach((k) => {
        const val = current[k];
        const valType = Array.isArray(val) ? "array" : typeof val;
        addProp(k, valType);
      });
    }
  }

  // 2. Default fallback schema properties if no props added from live output
  if (props.length === 0) {
    const nodeType = targetNode.type;
    const subpathStr = subpath.join(".");

    if (nodeType === "HTTP_REQUEST") {
      if (subpathStr === "" || subpathStr === "httpResponse") {
        addProp("data", "object");
        addProp("statusCode", "number");
        addProp("headers", "object");
        addProp("body", "object");
        addProp("error", "boolean");
        addProp("errorMessage", "string");
        if (subpathStr === "") addProp("httpResponse", "object");
      }
    } else if (nodeType === "WEBHOOK_TRIGGER") {
      if (subpathStr === "") {
        addProp("body", "object");
        addProp("headers", "object");
        addProp("query", "object");
        addProp("method", "string");
      }
    } else if (nodeType === "POLLING_TRIGGER" || nodeType === "CRON_TRIGGER") {
      if (subpathStr === "") {
        addProp("timestamp", "string");
        addProp("data", "object");
      }
    } else {
      if (subpathStr === "") {
        addProp("data", "object");
        addProp("status", "string");
        addProp("error", "boolean");
      }
    }
  }

  return props;
}

// Recursive component to render a tree of variables
const VariableNode = ({
  label,
  value,
  onSelect,
  depth = 0,
}: {
  label: string;
  value: any;
  onSelect: (path: string) => void;
  depth?: number;
}) => {
  const [expanded, setExpanded] = useState(false);
  const isObject =
    value !== null && typeof value === "object" && !Array.isArray(value);
  const isArray = Array.isArray(value);
  const isExpandable = isObject || isArray;

  const handleSelect = (e: React.MouseEvent) => {
    e.stopPropagation();
    onSelect(label);
  };

  return (
    <div
      className="flex flex-col w-full text-sm font-mono"
      style={{ paddingLeft: `${depth * 12}px` }}
    >
      <div
        className="flex items-center group py-1 px-2 hover:bg-muted/50 rounded-md cursor-pointer"
        onClick={() => isExpandable && setExpanded(!expanded)}
      >
        <span className="w-4 h-4 mr-1 flex items-center justify-center text-muted-foreground">
          {isExpandable &&
            (expanded ? <ChevronDown size={14} /> : <ChevronRight size={14} />)}
        </span>
        <span className="text-primary truncate flex-1">{label.split(".").pop()}</span>
        <Button
          variant="ghost"
          size="sm"
          className="h-6 px-2 text-xs opacity-0 group-hover:opacity-100 transition-opacity"
          onClick={handleSelect}
        >
          Add
        </Button>
      </div>

      {expanded && isObject && (
        <div className="flex flex-col mt-1">
          {Object.entries(value).map(([k, v]) => (
            <VariableNode
              key={k}
              label={`${label}.${k}`}
              value={v}
              onSelect={onSelect}
              depth={depth + 1}
            />
          ))}
        </div>
      )}

      {expanded && isArray && value.length > 0 && (
        <div className="flex flex-col mt-1">
          <VariableNode
            label={`${label}[0]`}
            value={value[0]}
            onSelect={onSelect}
            depth={depth + 1}
          />
          {value.length > 1 && (
            <div className="px-2 py-1 text-xs text-muted-foreground ml-4">
              ... and {value.length - 1} more items
            </div>
          )}
        </div>
      )}
    </div>
  );
};

export const ExpressionEditorModal = ({
  open,
  onOpenChange,
  value,
  onChange,
  title = "Expression Editor",
}: ExpressionEditorModalProps) => {
  const ioData = useAtomValue(nodeIODataAtom);
  const nodes = useAtomValue(nodesAtom);
  const { monacoThemeName } = useAppTheme();

  const editorRef = useRef<any>(null);
  const providerRef = useRef<any>(null);
  const nodesRef = useRef(nodes);
  const ioDataRef = useRef(ioData);

  useEffect(() => {
    nodesRef.current = nodes;
  }, [nodes]);

  useEffect(() => {
    ioDataRef.current = ioData;
  }, [ioData]);

  useEffect(() => {
    return () => {
      if (providerRef.current) {
        providerRef.current.dispose();
      }
    };
  }, []);

  const previewResult = useMemo(
    () => evaluatePreview(value, nodes, ioData),
    [value, nodes, ioData]
  );

  const handleAddVariable = (path: string) => {
    const expr = `{{ ${path} }}`;
    if (editorRef.current) {
      const selection = editorRef.current.getSelection();
      const id = { major: 1, minor: 1 };
      const op = { identifier: id, range: selection, text: expr, forceMoveMarkers: true };
      editorRef.current.executeEdits("my-source", [op]);
      editorRef.current.focus();
    } else {
      const newValue = value ? `${value} ${expr}` : expr;
      onChange(newValue);
    }
  };

  const handleEditorDidMount = (editor: any, monaco: any) => {
    editorRef.current = editor;

    if (!providerRef.current) {
      const completionProvider = {
        triggerCharacters: ["{", ".", "$", " ", "(", "["],
        provideCompletionItems: async function (model: any, position: any) {
          const textUntilPosition = model.getValueInRange({
            startLineNumber: position.lineNumber,
            startColumn: 1,
            endLineNumber: position.lineNumber,
            endColumn: position.column,
          });

          const currentLang = model.getLanguageId();
          const inTemplateMatch = textUntilPosition.match(/\{\{([^{}]*)$/);
          
          // In expr mode, allow completions anywhere; in go mode, allow inside {{ ... }}
          if (currentLang !== "expr" && !inTemplateMatch) {
            return { suggestions: [] };
          }

          const exprText = inTemplateMatch ? inTemplateMatch[1] : textUntilPosition;
          const word = model.getWordUntilPosition(position);
          const range = {
            startLineNumber: position.lineNumber,
            endLineNumber: position.lineNumber,
            startColumn: word.startColumn,
            endColumn: word.endColumn,
          };

          const suggestions: any[] = [];

          // Check if user typed a dot '.' to access properties
          const lastDotIndex = exprText.lastIndexOf(".");
          if (lastDotIndex !== -1) {
            const textBeforeDot = exprText.slice(0, lastDotIndex).trim();
            const tokens = textBeforeDot.split(/\s+/);
            const targetPath = tokens[tokens.length - 1] || "";
            const parts = targetPath.split(".").map((p: string) => p.trim());

            let targetNode: any = null;
            let subpath: string[] = [];

            if (parts[0] === "node" && parts.length >= 2) {
              const uuid = parts[1];
              targetNode = nodesRef.current.find((n) => n.id === uuid);
              subpath = parts.slice(2);
            } else if (parts.length >= 1) {
              const varName = parts[0];
              targetNode = nodesRef.current.find((n) => n.data?.variableName === varName);
              subpath = parts.slice(1);
            }

            if (targetNode) {
              const properties = getNodeProperties(targetNode, subpath, ioDataRef.current);
              properties.forEach((p) => {
                suggestions.push({
                  label: p.key,
                  kind: monaco.languages.CompletionItemKind.Property,
                  insertText: p.key,
                  detail: `Property (${p.type || "property"})`,
                  range,
                });
              });

              return { suggestions };
            }
          }

          // Root completions (no dot yet) - Promotes variableName exclusively
          nodesRef.current.forEach((n) => {
            const varName = n.data?.variableName as string;
            if (varName) {
              suggestions.push({
                label: varName,
                kind: monaco.languages.CompletionItemKind.Variable,
                insertText: varName,
                detail: `Node Variable (${n.type})`,
                range,
              });
            }
          });

          // Fetch from backend /api/template-suggestions
          try {
            const res = await fetch("/api/template-suggestions");
            if (res.ok) {
              const data = await res.json();
              const addBackendVars = (items: any[]) => {
                items?.forEach((v) => {
                  if (v.path) {
                    suggestions.push({
                      label: v.path,
                      kind: monaco.languages.CompletionItemKind.Variable,
                      insertText: v.path,
                      detail: `Variable (${v.type || "object"})`,
                      range,
                    });
                  }
                  if (v.children && v.children.length > 0) {
                    addBackendVars(v.children);
                  }
                });
              };
              addBackendVars(data.variables || []);

              data.functions?.forEach((fn: any) => {
                const name = fn.Name || fn.name;
                if (name) {
                  suggestions.push({
                    label: name,
                    kind: monaco.languages.CompletionItemKind.Function,
                    insertText: name,
                    detail: fn.Signature || fn.signature || "Function",
                    documentation: fn.Description || fn.description || "",
                    range,
                  });
                }
              });
            }
          } catch (e) {
            console.error("Failed to fetch template suggestions", e);
          }

          // Fallback helper functions
          const fallbackFns = [
            { name: "json", sig: "json .data", desc: "Converts data to JSON string" },
            { name: "toUpper", sig: "toUpper .str", desc: "Converts string to uppercase" },
            { name: "toLower", sig: "toLower .str", desc: "Converts string to lowercase" },
            { name: "default", sig: "default \"fallback\" .val", desc: "Provides fallback if value is empty" },
            { name: "len", sig: "len .listOrString", desc: "Returns length of string or array" },
            { name: "now", sig: "now", desc: "Returns current timestamp" },
          ];

          fallbackFns.forEach((fn) => {
            if (!suggestions.some((s) => s.label === fn.name)) {
              suggestions.push({
                label: fn.name,
                kind: monaco.languages.CompletionItemKind.Function,
                insertText: fn.name,
                detail: fn.sig,
                documentation: fn.desc,
                range,
              });
            }
          });

          return { suggestions };
        },
      };

      const p1 = monaco.languages.registerCompletionItemProvider("expr", completionProvider);
      const p2 = monaco.languages.registerCompletionItemProvider("go", completionProvider);
      providerRef.current = {
        dispose: () => {
          p1.dispose();
          p2.dispose();
        },
      };
    }
  };

  // Only stop propagation for Space key to prevent canvas panning while preserving Enter/Backspace Monaco actions
  const handleStopSpaceOnly = (e: React.KeyboardEvent) => {
    if (e.key === " " || e.code === "Space") {
      e.stopPropagation();
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        className="w-[95vw] md:max-w-4xl h-[90vh] md:h-[80vh] flex flex-col p-0 overflow-hidden gap-0"
        onKeyDown={handleStopSpaceOnly}
      >
        <DialogHeader className="p-4 border-b shrink-0">
          <DialogTitle className="flex items-center gap-2">
            {title}
            <Badge variant="secondary">Go Template</Badge>
          </DialogTitle>
        </DialogHeader>

        <div className="flex flex-col md:flex-row flex-1 overflow-hidden">
          {/* Left Sidebar: Variable Tree Grouped by Node */}
          <div className="w-full md:w-1/3 border-b md:border-b-0 md:border-r bg-muted/20 flex flex-col h-[35%] md:h-full shrink-0">
            <div className="p-3 border-b text-xs font-semibold text-muted-foreground uppercase tracking-wider">
              Available Node Variables
            </div>
            <ScrollArea className="flex-1">
              <div className="p-2 flex flex-col gap-3">
                {nodes.length === 0 ? (
                  <div className="text-sm text-muted-foreground p-4 text-center">
                    No nodes available in workflow.
                  </div>
                ) : (
                  nodes.map((n) => {
                    const varName: string = String(
                      (n.data?.variableName as string) || (n.data?.name as string) || n.type,
                    );
                    const rawOutput = (ioData as Record<string, any>)[n.id]?.output;
                    const nodeOutput =
                      rawOutput && typeof rawOutput === "object" && varName in rawOutput
                        ? (rawOutput as Record<string, any>)[varName]
                        : rawOutput || {
                            httpResponse: { data: {}, statusCode: 200 },
                          };

                    return (
                      <div
                        key={n.id}
                        className="border rounded-md p-2 bg-background/50 space-y-1"
                      >
                        <div className="flex items-center justify-between text-xs font-semibold text-primary px-1">
                          <span>{varName}</span>
                          <span className="font-mono text-[10px] text-muted-foreground">
                            {n.id.slice(0, 8)}...
                          </span>
                        </div>
                        <VariableNode
                          label={varName}
                          value={nodeOutput}
                          onSelect={handleAddVariable}
                        />
                      </div>
                    );
                  })
                )}
              </div>
            </ScrollArea>
          </div>

          {/* Right Area: Code Editor */}
          <div className="w-full md:w-2/3 flex flex-col p-4 bg-background flex-1 md:h-full min-h-0 overflow-y-auto">
            <div className="flex-1 flex flex-col gap-2">
              <label className="text-sm font-medium">Expression Code</label>
              <div
                className="flex-1 border rounded-md overflow-hidden"
                onKeyDown={handleStopSpaceOnly}
              >
                <Editor
                  height="100%"
                  defaultLanguage="expr"
                  value={value}
                  onChange={(val) => onChange(val || "")}
                  beforeMount={setupAutoyetuMonaco}
                  onMount={handleEditorDidMount}
                  theme={monacoThemeName}
                  options={{
                    ...COMMON_MONACO_OPTIONS,
                    minimap: { enabled: false },
                    wordWrap: "on",
                    formatOnPaste: true,
                    suggestOnTriggerCharacters: true,
                    quickSuggestions: { other: true, comments: true, strings: true },
                    acceptSuggestionOnEnter: "on",
                    tabCompletion: "on",
                  }}
                />
              </div>
            </div>

            {/* Live Result Preview */}
            <div className="mt-4 shrink-0 bg-muted/30 p-4 rounded-lg border">
              <label className="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-2 flex items-center justify-between">
                <span>Result Preview</span>
                <Badge variant="outline" className="text-[10px] bg-emerald-500/10 text-emerald-500 border-emerald-500/20">
                  Live
                </Badge>
              </label>
              <div className="font-mono text-sm min-h-[50px] max-h-[120px] overflow-y-auto p-3 bg-background/80 rounded border text-foreground whitespace-pre-wrap break-all">
                {previewResult || (
                  <span className="text-muted-foreground italic text-xs">
                    Insira uma expressão (ex: {"{{ httpRequest1.httpResponse.statusCode }}"}) para ver o resultado em tempo real.
                  </span>
                )}
              </div>
            </div>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  );
};
