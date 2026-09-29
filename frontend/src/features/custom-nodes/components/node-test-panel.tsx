"use client";

import { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { toast } from "sonner";
import {
  AlertCircleIcon,
  CheckCircle2Icon,
  Loader2Icon,
  PlayIcon,
  TerminalIcon,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { cn } from "@/lib/utils";
import { DynamicNodeForm } from "@/features/editor/components/dynamic-node-form";
import { JsonView } from "@/features/executions/components/data-view-panels";
import type { NodeDescriptor } from "@/features/editor/types/node-descriptor.types";
import { testCustomNode } from "../actions/custom-node.actions";
import type { CustomNodeTestResult } from "../types/custom-node.types";

interface NodeTestPanelProps {
  descriptor: NodeDescriptor;
  type: string;
  /** The execution config as the editor currently holds it, unsaved. */
  executionConfig: any;
}

/**
 * Runs the node as it stands, without saving or publishing.
 *
 * The parameter form is the node's real form — the same `DynamicNodeForm` a workflow would render,
 * including its credential picker — so the values that reach the code here are the values that will
 * reach it in production. Anything hand-built would be a second implementation to keep in step.
 */
export function NodeTestPanel({ descriptor, type, executionConfig }: NodeTestPanelProps) {
  const [values, setValues] = useState<Record<string, any>>(() => defaultsOf(descriptor));
  const [inputJson, setInputJson] = useState('{\n  \n}');
  const [inputError, setInputError] = useState<string | null>(null);
  const [showRaw, setShowRaw] = useState(false);

  const test = useMutation({
    mutationFn: testCustomNode,
    onError: (err: any) => toast.error(err?.message || "Falha ao executar o nó"),
  });

  const run = () => {
    let parsedInput: any;
    try {
      parsedInput = inputJson.trim() ? JSON.parse(inputJson) : null;
    } catch (err: any) {
      setInputError(err?.message || "JSON inválido");
      return;
    }
    setInputError(null);
    test.mutate({
      type,
      executionConfig,
      descriptor,
      params: values,
      credentialId: pickCredentialId(values),
      input: parsedInput,
    });
  };

  const result = test.data as CustomNodeTestResult | undefined;

  return (
    <div className="space-y-4">
      <Card>
        <CardHeader className="pb-3">
          <CardTitle className="text-xs flex items-center gap-2">
            <PlayIcon className="size-3.5" />
            Parâmetros do nó
          </CardTitle>
        </CardHeader>
        <CardContent>
          <DynamicNodeForm
            descriptor={descriptor}
            values={values}
            onChange={(next: any) => setValues(next)}
            hideSubmitButton
            formId="node-test-form"
          />
        </CardContent>
      </Card>

      <Card>
        <CardHeader className="pb-3">
          <CardTitle className="text-xs">Entrada (JSON)</CardTitle>
        </CardHeader>
        <CardContent className="space-y-3">
          <textarea
            value={inputJson}
            onChange={(e) => setInputJson(e.target.value)}
            spellCheck={false}
            rows={5}
            className={cn(
              "w-full rounded-md border bg-background/90 p-2.5 font-mono text-xs resize-y",
              "focus-visible:ring-1 focus-visible:ring-primary/50 focus-visible:border-primary",
              inputError ? "border-destructive" : "border-input/80",
            )}
            placeholder='{ "invoiceId": "INV-001" }'
          />
          {inputError && <p className="text-xs text-destructive">{inputError}</p>}

          <div className="flex items-center gap-3">
            <Button
              type="button"
              size="sm"
              onClick={run}
              disabled={test.isPending}
              className="h-8 gap-1.5 text-xs"
            >
              {test.isPending ? (
                <Loader2Icon className="size-3.5 animate-spin" />
              ) : (
                <PlayIcon className="size-3.5 fill-current" />
              )}
              Testar
            </Button>
            {result && !test.isPending && (
              <span className="inline-flex items-center gap-1.5 text-xs text-muted-foreground font-mono tabular-nums">
                {result.error ? (
                  <AlertCircleIcon className="size-3.5 text-destructive" />
                ) : (
                  <CheckCircle2Icon className="size-3.5 text-emerald-600 dark:text-emerald-400" />
                )}
                {result.durationMs} ms
              </span>
            )}
          </div>

          {/* Not a footnote: this runs the real code against the real credential. A node that sends
              an invoice sends one. */}
          <p className="text-xs text-amber-700 dark:text-amber-400 leading-relaxed">
            Isto executa o código a sério, com a credencial escolhida acima. Um nó que envia, cria ou
            apaga algo fá-lo também durante o teste.
          </p>
        </CardContent>
      </Card>

      {result && (
        <Card>
          <CardHeader className="pb-3">
            <CardTitle className="text-xs flex items-center justify-between gap-2">
              <span>Resultado</span>
              {result.variableName && (
                <span className="font-mono text-[10px] font-normal text-muted-foreground">
                  {result.variableName}
                </span>
              )}
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            {result.error && (
              <div className="flex items-start gap-2 rounded border border-destructive/25 bg-destructive/10 p-3 text-xs text-destructive">
                <AlertCircleIcon className="size-4 shrink-0 mt-0.5" />
                <pre className="whitespace-pre-wrap font-mono flex-1">{result.error}</pre>
              </div>
            )}

            {/* JsonView renders Monaco at height:100%, so it needs a definite height to fill. A
                `max-h` gives it nothing to resolve against and it collapses to zero — width only. */}
            <div className="h-96 overflow-hidden rounded border border-border bg-background">
              <JsonView data={result.output} emptyMessage="O nó não devolveu nada" />
            </div>

            {/* When the resolved value is empty but the run produced something, say so and show it.
                "The node returned nothing" is a dead end to debug from, and this exact split — the
                output present under a key nobody looked for — is what made the first version of
                this panel report an empty result for a node that had run perfectly. */}
            {isEmptyValue(result.output) && hasContent(result.rawOutput) && (
              <div className="flex items-start gap-2 rounded border border-amber-500/25 bg-amber-500/10 p-2.5 text-xs text-amber-700 dark:text-amber-400">
                <AlertCircleIcon className="size-3.5 shrink-0 mt-0.5" />
                <span className="flex-1 leading-relaxed">
                  O nó correu e produziu dados, mas não sob a chave que o resultado usa. Vê o
                  contexto completo abaixo.
                </span>
              </div>
            )}

            <button
              type="button"
              onClick={() => setShowRaw((prev) => !prev)}
              className="cursor-pointer text-[11px] text-muted-foreground transition-colors hover:text-foreground"
            >
              {showRaw ? "Esconder" : "Ver"} contexto completo
            </button>

            {showRaw && (
              <div className="h-80 overflow-hidden rounded border border-border bg-muted/30">
                <JsonView data={result.rawOutput} emptyMessage="Sem contexto" />
              </div>
            )}

            {result.logs?.length > 0 && (
              <div className="space-y-1.5">
                <span className="text-[10px] uppercase font-bold text-muted-foreground flex items-center gap-1.5">
                  <TerminalIcon className="size-3" />
                  Consola
                </span>
                <pre className="max-h-52 overflow-auto rounded border border-border bg-muted/40 p-2.5 font-mono text-xs whitespace-pre-wrap">
                  {result.logs.join("\n")}
                </pre>
              </div>
            )}
          </CardContent>
        </Card>
      )}
    </div>
  );
}

/** The values the node's form would start with, so the test does not begin from empty fields. */
function defaultsOf(descriptor: NodeDescriptor): Record<string, any> {
  const values: Record<string, any> = {};
  for (const property of descriptor.properties ?? []) {
    if (property.default !== undefined) values[property.name] = property.default;
  }
  return values;
}

/**
 * The executors read the credential from the literal key `credentialId`, so whatever the form named
 * the field, that is the key it has to arrive under.
 */
function pickCredentialId(values: Record<string, any>): string | undefined {
  if (typeof values.credentialId === "string" && values.credentialId) return values.credentialId;
  for (const [key, value] of Object.entries(values)) {
    if (key.toLowerCase().includes("credential") && typeof value === "string" && value) return value;
  }
  return undefined;
}

/** An empty result in any of the shapes an empty result arrives in. */
function isEmptyValue(value: any): boolean {
  if (value === null || value === undefined) return true;
  if (Array.isArray(value)) return value.length === 0;
  if (typeof value === "object") return Object.keys(value).length === 0;
  return false;
}

/** Whether the executor's context holds anything other than its own bookkeeping. */
function hasContent(rawOutput: any): boolean {
  if (!rawOutput || typeof rawOutput !== "object") return false;
  return Object.keys(rawOutput).some(
    (key) => !key.startsWith("__") && key !== "count" && key !== "logs",
  );
}
