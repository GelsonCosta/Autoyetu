"use client";

import { useState, useEffect, useMemo, useRef, useCallback } from "react";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useAtomValue } from "jotai";
import { nodeIODataAtom, nodesAtom } from "@/features/editor/store/atoms";
import {
  evalExpressionAction,
  type EvalExpressionResponse,
} from "@/features/workflows/actions/workflow.actions";
import Editor from "@monaco-editor/react";
import { setupAutoyetuMonaco, COMMON_MONACO_OPTIONS } from "@/lib/monaco-theme";
import { useAppTheme } from "@/lib/theme-store";
import {
  ChevronRight,
  ChevronDown,
  Sparkles,
  Play,
  CheckCircle2,
  AlertCircle,
  Copy,
  Check,
  Search,
  Zap,
  Code2,
  Cpu,
  Layers,
  Braces,
} from "lucide-react";

export interface ExpressionModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  value: string;
  onChange: (value: string) => void;
  title?: string;
  activeNodeId?: string;
}

// Tree node component for variables
function VariableTreeNode({
  label,
  value,
  fullPath,
  onInsert,
  depth = 0,
}: {
  label: string;
  value: any;
  fullPath: string;
  onInsert: (path: string) => void;
  depth?: number;
}) {
  const [expanded, setExpanded] = useState(false);
  const isObject = value !== null && typeof value === "object" && !Array.isArray(value);
  const isArray = Array.isArray(value);
  const isExpandable = isObject || isArray;

  const valueType = useMemo(() => {
    if (value === null) return "null";
    if (Array.isArray(value)) return `array[${value.length}]`;
    return typeof value;
  }, [value]);

  return (
    <div className="flex flex-col text-xs font-mono select-none" style={{ paddingLeft: `${depth * 10}px` }}>
      <div
        className="flex items-center group py-1 px-1.5 hover:bg-primary/10 rounded cursor-pointer transition-colors"
        onClick={() => isExpandable && setExpanded(!expanded)}
      >
        <span className="w-3.5 h-3.5 mr-1 flex items-center justify-center text-muted-foreground">
          {isExpandable ? (
            expanded ? <ChevronDown size={13} /> : <ChevronRight size={13} />
          ) : (
            <span className="w-1 h-1 rounded-full bg-muted-foreground/50" />
          )}
        </span>
        <span className="text-foreground font-semibold truncate flex-1">{label}</span>
        <span className="text-[10px] text-muted-foreground mr-1.5 opacity-60 group-hover:opacity-100">
          {valueType}
        </span>
        <button
          type="button"
          onClick={(e) => {
            e.stopPropagation();
            onInsert(fullPath);
          }}
          className="px-1.5 py-0.5 text-[10px] rounded bg-primary/20 hover:bg-primary text-primary hover:text-primary-foreground font-sans font-semibold opacity-0 group-hover:opacity-100 transition-all"
        >
          Inserir
        </button>
      </div>

      {expanded && isObject && (
        <div className="flex flex-col mt-0.5">
          {Object.entries(value).map(([k, v]) => (
            <VariableTreeNode
              key={k}
              label={k}
              value={v}
              fullPath={`${fullPath}.${k}`}
              onInsert={onInsert}
              depth={depth + 1}
            />
          ))}
        </div>
      )}

      {expanded && isArray && value.length > 0 && (
        <div className="flex flex-col mt-0.5">
          <VariableTreeNode
            label="[0]"
            value={value[0]}
            fullPath={`${fullPath}[0]`}
            onInsert={onInsert}
            depth={depth + 1}
          />
          {value.length > 1 && (
            <div className="px-2 py-0.5 text-[10px] text-muted-foreground ml-3 italic">
              + {value.length - 1} outros itens
            </div>
          )}
        </div>
      )}
    </div>
  );
}

export function ExpressionModal({
  open,
  onOpenChange,
  value,
  onChange,
  title = "Sandbox & Playground de Expressões",
  activeNodeId,
}: ExpressionModalProps) {
  const ioData = useAtomValue(nodeIODataAtom);
  const nodes = useAtomValue(nodesAtom);
  const { monacoThemeName } = useAppTheme();

  const [draftExpr, setDraftExpr] = useState(value || "");
  const [copied, setCopied] = useState(false);
  const [searchTerm, setSearchTerm] = useState("");
  const [evaluating, setEvaluating] = useState(false);
  const [evalResponse, setEvalResponse] = useState<EvalExpressionResponse | null>(null);

  const editorRef = useRef<any>(null);

  useEffect(() => {
    if (open) {
      setDraftExpr(value || "");
    }
  }, [open, value]);

  // Aggregate current workflow context for the evaluator
  const evalContext = useMemo(() => {
    const ctx: Record<string, any> = {};

    nodes.forEach((n) => {
      const varName = String(n.data?.variableName || n.data?.name || n.type || n.id);
      const rawOutput = (ioData as Record<string, any>)[n.id]?.output ?? n.data?.pinnedData;
      if (rawOutput !== undefined && rawOutput !== null) {
        ctx[varName] = rawOutput;
        ctx[n.id] = rawOutput;
      }
    });

    // Provide default fallback variables if canvas is empty
    if (Object.keys(ctx).length === 0) {
      ctx["$json"] = { total: 100, status: "completed", user: { id: 1, name: "Maria Costa" } };
      ctx["total"] = 100;
    } else {
      // Expose latest node output or first node output as $json
      const entries = Object.entries(ctx);
      if (entries.length > 0) {
        const lastVal = entries[entries.length - 1][1];
        ctx["$json"] = lastVal;
        if (typeof lastVal === "object" && lastVal !== null) {
          for (const k in lastVal) {
            if (!(k in ctx)) {
              ctx[k] = lastVal[k];
            }
          }
        }
      }
    }

    return ctx;
  }, [nodes, ioData]);

  // Debounced evaluation
  useEffect(() => {
    if (!open) return;
    if (!draftExpr.trim()) {
      setEvalResponse({ success: true, result: "", type: "string" });
      setEvaluating(false);
      return;
    }

    setEvaluating(true);
    const timer = setTimeout(async () => {
      try {
        const res = await evalExpressionAction(draftExpr, evalContext);
        setEvalResponse(res);
      } catch (err: any) {
        setEvalResponse({ success: false, error: err.message || "Erro de avaliação" });
      } finally {
        setEvaluating(false);
      }
    }, 250);

    return () => clearTimeout(timer);
  }, [draftExpr, evalContext, open]);

  const handleInsertVariable = useCallback((path: string) => {
    const token = `{{ ${path} }}`;
    if (editorRef.current) {
      const selection = editorRef.current.getSelection();
      const id = { major: 1, minor: 1 };
      const op = { identifier: id, range: selection, text: token, forceMoveMarkers: true };
      editorRef.current.executeEdits("expression-modal", [op]);
      editorRef.current.focus();
    } else {
      setDraftExpr((prev) => (prev ? `${prev} ${token}` : token));
    }
  }, []);

  const handleApply = () => {
    onChange(draftExpr);
    onOpenChange(false);
  };

  const handleCopyResult = () => {
    if (!evalResponse?.result) return;
    const str =
      typeof evalResponse.result === "object"
        ? JSON.stringify(evalResponse.result, null, 2)
        : String(evalResponse.result);
    navigator.clipboard.writeText(str);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  // Quick helper snippets
  const snippets = [
    { label: "$json.total * 1.14", code: "{{ $json.total * 1.14 }}" },
    { label: "Data e Hora ($now)", code: "{{ $now() }}" },
    { label: "Gerar UUID", code: "{{ $uuid() }}" },
    { label: "Texto em Maiúsculas", code: "{{ upper $json.name }}" },
  ];

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-[95vw] lg:max-w-6xl h-[88vh] flex flex-col p-0 overflow-hidden gap-0 bg-background border-border">
        {/* Header */}
        <DialogHeader className="p-4 border-b border-border bg-muted/20 shrink-0 flex flex-row items-center justify-between">
          <div className="flex items-center gap-3">
            <div className="w-9 h-9 rounded-lg bg-linear-to-tr from-indigo-500 to-purple-600 flex items-center justify-center text-white shadow-xs">
              <Sparkles className="w-5 h-5" />
            </div>
            <div>
              <DialogTitle className="text-sm font-bold flex items-center gap-2">
                {title}
                <Badge variant="outline" className="text-[10px] font-mono border-primary/30 text-primary">
                  QuickJS & Template Sandbox
                </Badge>
              </DialogTitle>
              <p className="text-[11px] text-muted-foreground">
                Inspecione valores de nós ancestrais e teste expressões em tempo real com tipagem estrita
              </p>
            </div>
          </div>

          <div className="flex items-center gap-2 pr-6">
            <Button variant="ghost" size="sm" onClick={() => onOpenChange(false)} className="text-xs">
              Cancelar
            </Button>
            <Button size="sm" onClick={handleApply} className="text-xs font-semibold gap-1.5">
              <Check className="w-3.5 h-3.5" />
              Aplicar Expressão
            </Button>
          </div>
        </DialogHeader>

        {/* Main 3-Column Layout */}
        <div className="flex-1 flex flex-col md:flex-row min-h-0 overflow-hidden">
          {/* Column 1: Variable Tree Explorer (30%) */}
          <aside className="w-full md:w-[28%] border-r border-border bg-muted/10 flex flex-col min-h-0">
            <div className="p-3 border-b border-border space-y-2 shrink-0">
              <div className="flex items-center justify-between">
                <span className="text-[11px] font-bold text-muted-foreground uppercase tracking-wider flex items-center gap-1.5">
                  <Layers className="w-3.5 h-3.5 text-primary" />
                  Variáveis Disponíveis
                </span>
                <span className="text-[10px] font-mono text-muted-foreground">
                  {nodes.length} nós
                </span>
              </div>
              <div className="relative">
                <Search className="w-3.5 h-3.5 text-muted-foreground absolute left-2.5 top-2.5" />
                <Input
                  placeholder="Pesquisar campos..."
                  value={searchTerm}
                  onChange={(e) => setSearchTerm(e.target.value)}
                  className="h-8 pl-8 text-xs bg-background/70 border-border/60"
                />
              </div>
            </div>

            <div className="flex-1 overflow-y-auto p-2 space-y-2.5">
              {/* Context shortcuts */}
              <div className="p-2 rounded-lg border border-border/60 bg-card/60 space-y-1">
                <span className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground px-1">
                  Atalhos Rápidos
                </span>
                <VariableTreeNode
                  label="$json (Entrada Atual)"
                  value={evalContext["$json"]}
                  fullPath="$json"
                  onInsert={handleInsertVariable}
                />
              </div>

              {/* Node entries */}
              {nodes.map((node) => {
                const varName = String(node.data?.variableName || node.data?.name || node.type || node.id);
                const nodeOutput =
                  (ioData as Record<string, any>)[node.id]?.output ??
                  node.data?.pinnedData ??
                  evalContext[varName];

                if (searchTerm && !varName.toLowerCase().includes(searchTerm.toLowerCase())) {
                  return null;
                }

                return (
                  <div
                    key={node.id}
                    className="p-2 rounded-lg border border-border/60 bg-card/40 hover:bg-card/80 transition-colors space-y-1"
                  >
                    <div className="flex items-center justify-between px-1 text-xs">
                      <span className="font-semibold text-primary">{varName}</span>
                      <span className="text-[10px] font-mono text-muted-foreground uppercase">
                        {node.type}
                      </span>
                    </div>
                    {nodeOutput !== undefined && nodeOutput !== null ? (
                      <VariableTreeNode
                        label={varName}
                        value={nodeOutput}
                        fullPath={varName}
                        onInsert={handleInsertVariable}
                      />
                    ) : (
                      <p className="text-[10px] text-muted-foreground/70 italic px-1">
                        Sem dados executados ainda
                      </p>
                    )}
                  </div>
                );
              })}
            </div>
          </aside>

          {/* Column 2: Expression Editor (42%) */}
          <main className="w-full md:w-[42%] flex flex-col min-h-0 border-r border-border bg-background">
            <div className="p-3 border-b border-border flex items-center justify-between shrink-0 bg-muted/5">
              <div className="flex items-center gap-2">
                <Code2 className="w-4 h-4 text-primary" />
                <span className="text-[11px] font-bold text-muted-foreground uppercase tracking-wider">
                  Editor de Expressão
                </span>
              </div>
              <div className="flex items-center gap-1.5">
                {snippets.map((snip, i) => (
                  <button
                    key={i}
                    type="button"
                    onClick={() => handleInsertVariable(snip.code.replace(/^\{\{\s*|\s*\}\}$/g, ""))}
                    className="text-[10px] px-2 py-0.5 rounded bg-muted hover:bg-primary/15 text-muted-foreground hover:text-primary font-mono transition-colors"
                  >
                    {snip.label}
                  </button>
                ))}
              </div>
            </div>

            <div className="flex-1 min-h-0 relative">
              <Editor
                height="100%"
                defaultLanguage="expr"
                value={draftExpr}
                onChange={(val) => setDraftExpr(val || "")}
                beforeMount={setupAutoyetuMonaco}
                onMount={(editor) => {
                  editorRef.current = editor;
                }}
                theme={monacoThemeName}
                options={{
                  ...COMMON_MONACO_OPTIONS,
                  minimap: { enabled: false },
                  wordWrap: "on",
                  lineNumbers: "on",
                  fontSize: 13,
                  formatOnPaste: true,
                  suggestOnTriggerCharacters: true,
                }}
              />
            </div>

            <div className="p-2 border-t border-border bg-muted/10 text-[11px] text-muted-foreground flex items-center justify-between">
              <span>Sintaxe: Go Template <code className="text-foreground">{"{{ .var }}"}</code> ou JS <code className="text-foreground">{"{{ $json.total * 1.14 }}"}</code></span>
              <button
                type="button"
                onClick={() => setDraftExpr("")}
                className="hover:text-destructive transition-colors text-[10px]"
              >
                Limpar
              </button>
            </div>
          </main>

          {/* Column 3: Live Evaluation & Diagnostics (30%) */}
          <section className="w-full md:w-[30%] flex flex-col min-h-0 bg-muted/15">
            <div className="p-3 border-b border-border flex items-center justify-between shrink-0">
              <div className="flex items-center gap-2">
                <Cpu className="w-4 h-4 text-primary" />
                <span className="text-[11px] font-bold text-muted-foreground uppercase tracking-wider">
                  Resultado em Tempo Real
                </span>
              </div>
              <div className="flex items-center gap-1.5">
                {evaluating ? (
                  <Badge variant="outline" className="text-[10px] gap-1 animate-pulse">
                    <span className="w-1.5 h-1.5 rounded-full bg-amber-500 animate-ping" />
                    A avaliar...
                  </Badge>
                ) : evalResponse?.success ? (
                  <Badge className="text-[10px] bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20 font-mono">
                    {evalResponse.type || "resultado"}
                  </Badge>
                ) : evalResponse?.error ? (
                  <Badge variant="destructive" className="text-[10px]">
                    Erro Sintaxe
                  </Badge>
                ) : null}
              </div>
            </div>

            <div className="flex-1 p-3 overflow-y-auto flex flex-col gap-3">
              {evalResponse?.error ? (
                <div className="p-3 rounded-lg bg-destructive/10 border border-destructive/20 text-destructive text-xs space-y-2">
                  <div className="flex items-center gap-1.5 font-semibold">
                    <AlertCircle className="w-4 h-4" />
                    <span>Erro na Expressão</span>
                  </div>
                  <pre className="font-mono text-[11px] whitespace-pre-wrap break-all bg-destructive/5 p-2 rounded">
                    {evalResponse.error}
                  </pre>
                  <p className="text-[10px] text-muted-foreground">
                    Dica: Certifique-se de que os campos existem no contexto ou use <code className="text-foreground font-mono">get . "caminho"</code> para navegação segura.
                  </p>
                </div>
              ) : (
                <div className="flex-1 flex flex-col space-y-2">
                  <div className="flex items-center justify-between text-xs text-muted-foreground">
                    <span>Pré-visualização:</span>
                    {evalResponse?.result !== undefined && (
                      <button
                        type="button"
                        onClick={handleCopyResult}
                        className="flex items-center gap-1 text-[10px] hover:text-foreground transition-colors"
                      >
                        {copied ? <Check className="w-3 h-3 text-emerald-500" /> : <Copy className="w-3 h-3" />}
                        <span>{copied ? "Copiado" : "Copiar"}</span>
                      </button>
                    )}
                  </div>

                  <div className="flex-1 min-h-36 p-3 rounded-lg border border-border/80 bg-background font-mono text-xs overflow-auto">
                    {evalResponse?.result === undefined || evalResponse?.result === "" ? (
                      <span className="text-muted-foreground/60 italic">
                        Insira uma expressão para avaliar o resultado aqui...
                      </span>
                    ) : typeof evalResponse.result === "object" ? (
                      <pre className="text-[11px] whitespace-pre-wrap break-all">
                        {JSON.stringify(evalResponse.result, null, 2)}
                      </pre>
                    ) : (
                      <span className="font-bold text-foreground">
                        {String(evalResponse.result)}
                      </span>
                    )}
                  </div>

                  {evalResponse?.type && (
                    <div className="p-2.5 rounded-lg border border-border/60 bg-background/50 flex items-center justify-between text-[11px]">
                      <span className="text-muted-foreground">Tipo de Retorno:</span>
                      <span className="font-mono font-semibold text-primary">{evalResponse.type}</span>
                    </div>
                  )}
                </div>
              )}
            </div>
          </section>
        </div>
      </DialogContent>
    </Dialog>
  );
}
