import { useEffect, useRef, useMemo, useState } from "react";
import Editor, { useMonaco } from "@monaco-editor/react";
import { useReactFlow, type Node, type Edge } from "@xyflow/react";
import { Maximize2, Minimize2, Play, Code, ArrowRight, PinIcon, ChevronDownIcon, PlaySquareIcon, StepForwardIcon, Loader2, CheckCircle2 } from "lucide-react";
import { Button, buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { useAppTheme } from "@/lib/theme-store";
import { setupAutoyetuMonaco, COMMON_MONACO_OPTIONS } from "@/lib/monaco-theme";
import { JsonView, SchemaView, TableView, BinaryView, extractBinaryObjects } from "@/features/executions/components/data-view-panels";
import { useAtomValue } from "jotai";
import { nodeIODataAtom } from "../store/atoms";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";

interface CodeNodeEditorProps {
  value: string;
  onChange: (value: string) => void;
  height?: string;
  className?: string;
  isFullscreen?: boolean;
  onToggleFullscreen?: () => void;
  inputData?: any;
  outputData?: any;
  nodeName?: string;
  nodeId?: string;
  onExecuteStep?: (mode: "single" | "upto") => void;
  onPinData?: () => void;
  isExecuting?: boolean;
  isSuccess?: boolean;
}

const STATIC_TYPES = `
/** The data of the current item when run in "Each Item" mode. */
declare const $input: {
    /** Returns all items received as input */
    all(): any[];
    /** Returns the first item received as input */
    first(): any;
    /** Returns the last item received as input */
    last(): any;
    /** The current item being processed (only valid in Each Item mode) */
    item: any;
    /** Total number of items received */
    length: number;
};

/** Makes an HTTP request via the backend sandbox proxy */
declare const $http: {
    /** Perform an HTTP request */
    request(config: {
        method?: string;
        url: string;
        headers?: Record<string, string>;
        body?: any;
        timeout?: number;
    }): any;
};

/** Returns the current ISO timestamp */
declare function $now(): string;

/** Returns a generated UUID v4 */
declare function $uuid(): string;

/** Workflow metadata */
declare const $workflow: {
    id: string;
};

/** Execution metadata */
declare const $execution: {
    id: string;
};

/** Standard console API provided by the engine */
declare const console: {
    log(...args: any[]): void;
    info(...args: any[]): void;
    warn(...args: any[]): void;
    error(...args: any[]): void;
};
`;

function sanitizeVarName(name: string): string {
  if (!name) return "";
  if (/^[a-zA-Z_$][a-zA-Z0-9_$]*$/.test(name)) {
    return name;
  }
  const sanitized = name.replace(/[^a-zA-Z0-9_$]/g, "_").replace(/^[^a-zA-Z_$]/, "_$&");
  return /^[a-zA-Z_$][a-zA-Z0-9_$]*$/.test(sanitized) ? sanitized : "";
}

function jsonToTsType(val: any, depth = 0): string {
  if (depth > 3) return "any";
  if (val === null || val === undefined) return "any";
  if (typeof val === "boolean") return "boolean";
  if (typeof val === "number") return "number";
  if (typeof val === "string") return "string";
  if (Array.isArray(val)) {
    if (val.length === 0) return "any[]";
    const elemType = jsonToTsType(val[0], depth + 1);
    return `${elemType}[]`;
  }
  if (typeof val === "object") {
    const keys = Object.keys(val).slice(0, 20);
    if (keys.length === 0) return "Record<string, any>";
    const fields = keys.map((k) => {
      const safeKey = /^[a-zA-Z_$][a-zA-Z0-9_$]*$/.test(k) ? k : JSON.stringify(k);
      return `${safeKey}?: ${jsonToTsType(val[k], depth + 1)}`;
    });
    return `{ ${fields.join("; ")} }`;
  }
  return "any";
}

function generateNodeTypes(nodes: Node[], nodeIOData: Record<string, { input: any; output: any }>): string {
  let declarations = "";
  const validVarNames: string[] = [];

  for (const node of nodes) {
    const rawVarName = node.data?.variableName as string;
    const varName = sanitizeVarName(rawVarName);
    if (!varName) continue;

    validVarNames.push(varName);

    const io = nodeIOData[node.id];
    const output = io?.output;

    if (output) {
      const tsType = jsonToTsType(output);
      declarations += `\n/** Output of node ${node.data.label || node.data.name || node.type} (${node.id}) */\ndeclare const ${varName}: ${tsType};\n`;
    } else if (node.type === "HTTP_REQUEST") {
      declarations += `\n/** Output of node ${node.data.label || node.data.name || node.type} */\ndeclare const ${varName}: {\n    httpResponse?: {\n        statusCode: number;\n        statusText: string;\n        headers: Record<string, string>;\n        data: any;\n    };\n    error?: boolean;\n};\n`;
    } else {
      declarations += `\n/** Output of node ${node.data.label || node.data.name || node.type} */\ndeclare const ${varName}: any;\n`;
    }
  }

  declarations += `\n/** Access outputs of any node by its variable name or ID */\ndeclare const $node: {\n  [key: string]: any;\n${validVarNames.map((vn) => `  ${vn}?: typeof ${vn};`).join("\n")}\n};\n`;
  declarations += `\ndeclare const $context: Record<string, any>;\n`;

  return declarations;
}

export function CodeNodeEditor({
  value,
  onChange,
  height = "300px",
  className,
  isFullscreen,
  onToggleFullscreen,
  inputData,
  outputData,
  nodeName,
  nodeId,
  onExecuteStep,
  onPinData,
  isExecuting,
  isSuccess,
}: CodeNodeEditorProps) {
  const monaco = useMonaco();
  const editorRef = useRef<any>(null);
  const { monacoThemeName } = useAppTheme();
  const { getNodes } = useReactFlow();
  const libUri = "ts:filename/sandbox-context.d.ts";
  const disposableRef = useRef<any>(null);

  const hasInputBinary = extractBinaryObjects(inputData).length > 0;
  const hasOutputBinary = extractBinaryObjects(outputData).length > 0;

  const [leftTab, setLeftTab] = useState<"schema" | "table" | "json" | "binary">(hasInputBinary ? "binary" : "json");
  const [rightTab, setRightTab] = useState<"schema" | "table" | "json" | "binary">(hasOutputBinary ? "binary" : "json");

  const leftTabs = hasInputBinary
    ? (["binary", "schema", "table", "json"] as const)
    : (["schema", "table", "json"] as const);

  const rightTabs = hasOutputBinary
    ? (["binary", "schema", "table", "json"] as const)
    : (["schema", "table", "json"] as const);

  // Re-generate types ONLY when node names or graph structure actually change,
  // preventing addExtraLib from firing on every keystroke which resets the cursor position.
  const nodeIOData = useAtomValue(nodeIODataAtom);
  const nodes = getNodes();
  const nodeSignature = useMemo(() => {
    const nodesSig = nodes.map((n) => `${n.id}:${n.type}:${n.data?.variableName || ""}`).join("|");
    const ioKeys = Object.keys(nodeIOData).join("|");
    return `${nodesSig}#${ioKeys}`;
  }, [nodes, nodeIOData]);

  const dynamicTypes = useMemo(() => {
    return generateNodeTypes(nodes, nodeIOData);
  }, [nodeSignature]);

  // Update the editor value only if the change came from OUTSIDE (e.g. node switch or undo).
  // If the editor is focused, the user is typing, so we ignore React state updates to prevent cursor jumps.
  const lastNodeIdRef = useRef(nodeId);

  useEffect(() => {
    if (editorRef.current) {
      const currentValue = editorRef.current.getValue();
      if (value !== currentValue) {
        if (lastNodeIdRef.current !== nodeId) {
          editorRef.current.setValue(value);
          lastNodeIdRef.current = nodeId;
        } else if (!editorRef.current.hasTextFocus()) {
          editorRef.current.setValue(value);
        }
      }
    }
  }, [value, nodeId]);

  useEffect(() => {
    if (monaco) {
      setupAutoyetuMonaco(monaco);

      const ts = (monaco.languages as any).typescript;
      if (ts) {
        // Configurar o compilador TypeScript/JavaScript do Monaco
        ts.javascriptDefaults.setDiagnosticsOptions({
          noSemanticValidation: false,
          noSyntaxValidation: false,
        });

        ts.javascriptDefaults.setCompilerOptions({
          target: ts.ScriptTarget?.ES2020 || 7,
          allowNonTsExtensions: true,
          allowJs: true,
          lib: ["es2020"],
        });

        // Limpar typings antigos antes de injetar os novos
        if (disposableRef.current) {
          disposableRef.current.dispose();
        }

        const fullDeclarations = STATIC_TYPES + "\n" + dynamicTypes;
        
        disposableRef.current = ts.javascriptDefaults.addExtraLib(
          fullDeclarations,
          libUri
        );
      }
    }

    return () => {
      if (disposableRef.current) {
        disposableRef.current.dispose();
      }
    };
  }, [monaco, dynamicTypes]);

  const handleEditorMount = (editor: any) => {
    editorRef.current = editor;
  };

  // Fullscreen IDE Mode Layout
  if (isFullscreen) {
    return (
      <div className="fixed inset-0 z-50 bg-background flex flex-col overflow-hidden text-foreground">
        {/* Top Header / IDE Toolbar */}
        <header className="h-14 border-b border-border bg-card px-4 flex items-center justify-between shrink-0">
          <div className="flex items-center gap-3">
            <div className="w-8 h-8 rounded bg-primary/20 flex items-center justify-center text-primary">
              <Code className="w-4 h-4" />
            </div>
            <div>
              <div className="flex items-center gap-2">
                <span className="font-semibold text-sm">{nodeName || "Code in JavaScript"}</span>
                <span className="text-[10px] bg-primary/15 text-primary px-2 py-0.5 rounded font-mono font-semibold">
                  IDE Mode
                </span>
              </div>
              {nodeId && <span className="text-[11px] text-muted-foreground font-mono">Node ID: {nodeId}</span>}
            </div>
          </div>

          {/* Center: Play Button / Execute Step */}
          <div className="flex items-center gap-2">
            <Button
              variant="outline"
              size="sm"
              onClick={onPinData}
              className="flex items-center gap-2 border-emerald-600/30 text-emerald-600 hover:bg-emerald-600/10 hover:text-emerald-700 bg-emerald-600/5"
              type="button"
              title="Pin Data for this node"
            >
              <PinIcon className="w-4 h-4" />
              Pin Data
            </Button>
            <div className="flex items-center">
              <Button
                type="button"
                onClick={() => !isExecuting && onExecuteStep?.("single")}
                disabled={isExecuting}
                className={cn(
                  "font-bold gap-2 text-xs px-4 h-9 shadow-sm rounded-r-none transition-colors",
                  isSuccess && !isExecuting ? "bg-emerald-600 hover:bg-emerald-700 text-white" : "bg-emerald-600 hover:bg-emerald-700 text-white"
                )}
              >
                {isExecuting ? (
                  <Loader2 className="w-4 h-4 animate-spin text-white" />
                ) : isSuccess ? (
                  <CheckCircle2 className="w-4 h-4 text-white" />
                ) : (
                  <Play className="w-4 h-4 fill-white" />
                )}
                Execute Step
              </Button>
              <DropdownMenu>
                <DropdownMenuTrigger
                  disabled={isExecuting}
                  className={cn(
                    buttonVariants({ size: "sm" }),
                    "bg-emerald-600 hover:bg-emerald-700 text-white px-2 h-9 rounded-l-none border-l border-emerald-500"
                  )}
                >
                  <ChevronDownIcon className="w-4 h-4" />
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem onClick={() => onExecuteStep?.("single")}>
                    <PlaySquareIcon className="w-4 h-4 mr-2" />
                    Execute this node
                  </DropdownMenuItem>
                  <DropdownMenuItem onClick={() => onExecuteStep?.("upto")}>
                    <StepForwardIcon className="w-4 h-4 mr-2" />
                    Execute up to here
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </div>

          {/* Right: Exit IDE View */}
          <div className="flex items-center gap-2">
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={onToggleFullscreen}
              className="gap-1 text-xs"
            >
              <Minimize2 className="w-3.5 h-3.5" />
              Sair do Modo IDE
            </Button>
          </div>
        </header>

        {/* 3-Column IDE Layout */}
        <div className="flex-1 flex overflow-hidden min-h-0">
          {/* Left Column: Input (24%) */}
          <aside className="w-[24%] shrink-0 border-r border-border flex flex-col bg-muted/10">
            <div className="p-3 border-b border-border flex items-center justify-between bg-muted/20">
              <span className="text-[11px] font-bold text-muted-foreground uppercase tracking-widest flex items-center gap-1.5">
                Input <ArrowRight className="w-3 h-3 text-muted-foreground" />
              </span>
              <div className="flex gap-1">
                {leftTabs.map((tab) => (
                  <button
                    key={tab}
                    type="button"
                    onClick={() => setLeftTab(tab as any)}
                    className={`text-[10px] uppercase font-bold px-2 py-0.5 rounded transition-all ${
                      leftTab === tab
                        ? tab === "binary"
                          ? "bg-emerald-500/20 text-emerald-600 dark:text-emerald-400"
                          : "bg-primary/20 text-primary"
                        : "text-muted-foreground hover:text-foreground"
                    }`}
                  >
                    {tab === "binary" ? "$binary" : tab}
                  </button>
                ))}
              </div>
            </div>
            <div className="flex-1 relative overflow-hidden bg-background">
              {leftTab === "binary" && <BinaryView data={inputData} emptyMessage="No input binary files" />}
              {leftTab === "json" && <JsonView data={inputData} emptyMessage="No input data" />}
              {leftTab === "schema" && (
                <div className="p-3 overflow-y-auto h-full">
                  <SchemaView data={inputData} emptyMessage="No input data" />
                </div>
              )}
              {leftTab === "table" && (
                <div className="p-3 overflow-y-auto h-full">
                  <TableView data={inputData} emptyMessage="No input data" />
                </div>
              )}
            </div>
          </aside>

          {/* Center Column: Monaco Editor (Main Workspace) */}
          <main className="flex-1 flex flex-col min-w-0 bg-background relative">
            <div className="flex-1 w-full h-full min-h-0">
              <Editor
                height="100%"
                width="100%"
                defaultLanguage="javascript"
                theme={monacoThemeName}
                defaultValue={value}
                onChange={(v) => onChange(v || "")}
                onMount={handleEditorMount}
                options={{
                  ...COMMON_MONACO_OPTIONS,
                  minimap: { enabled: false },
                  fontSize: 13.5,
                  lineNumbers: "on",
                  scrollBeyondLastLine: false,
                  wordWrap: "on",
                  automaticLayout: true,
                  padding: { top: 16, bottom: 16 },
                  suggestOnTriggerCharacters: true,
                  quickSuggestions: { other: true, comments: true, strings: true },
                  acceptSuggestionOnCommitCharacter: true,
                  acceptSuggestionOnEnter: "on",
                  tabCompletion: "on",
                  formatOnPaste: false,
                }}
              />
            </div>
            <div className="p-2.5 border-t border-border bg-muted/20 text-[11px] text-muted-foreground font-mono flex items-center justify-between shrink-0">
              <span>Dica: Digite <code className="text-primary font-bold">$</code> para autocompletar variáveis especiais ($input, $http, $now, etc).</span>
              <span>JavaScript (ES2020)</span>
            </div>
          </main>

          {/* Right Column: Output (24%) */}
          <section className="w-[24%] shrink-0 border-l border-border flex flex-col bg-muted/10">
            <div className="p-3 border-b border-border flex items-center justify-between bg-muted/20">
              <span className="text-[11px] font-bold text-muted-foreground uppercase tracking-widest flex items-center gap-1.5">
                Output <ArrowRight className="w-3 h-3 text-muted-foreground rotate-180" />
              </span>
              <div className="flex gap-1">
                {rightTabs.map((tab) => (
                  <button
                    key={tab}
                    type="button"
                    onClick={() => setRightTab(tab as any)}
                    className={`text-[10px] uppercase font-bold px-2 py-0.5 rounded transition-all ${
                      rightTab === tab
                        ? tab === "binary"
                          ? "bg-emerald-500/20 text-emerald-600 dark:text-emerald-400"
                          : "bg-primary/20 text-primary"
                        : "text-muted-foreground hover:text-foreground"
                    }`}
                  >
                    {tab === "binary" ? "$binary" : tab}
                  </button>
                ))}
              </div>
            </div>
            <div className="flex-1 relative overflow-hidden bg-background">
              {rightTab === "binary" && <BinaryView data={outputData} emptyMessage="No output binary files" />}
              {rightTab === "json" && <JsonView data={outputData} emptyMessage="No output data yet" />}
              {rightTab === "schema" && (
                <div className="p-3 overflow-y-auto h-full">
                  <SchemaView data={outputData} emptyMessage="No output data yet" />
                </div>
              )}
              {rightTab === "table" && (
                <div className="p-3 overflow-y-auto h-full">
                  <TableView data={outputData} emptyMessage="No output data yet" />
                </div>
              )}
            </div>
          </section>
        </div>
      </div>
    );
  }

  // Normal Inline Form Mode
  return (
    <div className={`relative border rounded-md overflow-hidden ${className || ""}`}>
      {onToggleFullscreen && (
        <div className="absolute top-2 right-4 z-10 flex gap-2">
          <Button
            variant="ghost"
            size="icon"
            className="h-6 w-6 text-muted-foreground hover:text-foreground bg-background/50 hover:bg-background/80 backdrop-blur-sm"
            onClick={onToggleFullscreen}
            type="button"
            title="Expandir para o Modo IDE"
          >
            <Maximize2 size={14} />
          </Button>
        </div>
      )}
      <Editor
        height={height}
        defaultLanguage="javascript"
        theme={monacoThemeName}
        defaultValue={value}
        onChange={(v) => onChange(v || "")}
        onMount={handleEditorMount}
        options={{
          ...COMMON_MONACO_OPTIONS,
          minimap: { enabled: false },
          fontSize: 13,
          lineNumbers: "on",
          scrollBeyondLastLine: false,
          wordWrap: "on",
          automaticLayout: true,
          padding: { top: 12, bottom: 12 },
          suggestOnTriggerCharacters: true,
          quickSuggestions: { other: true, comments: true, strings: true },
          acceptSuggestionOnCommitCharacter: true,
          acceptSuggestionOnEnter: "on",
          tabCompletion: "on",
          formatOnPaste: false,
        }}
      />
    </div>
  );
}
