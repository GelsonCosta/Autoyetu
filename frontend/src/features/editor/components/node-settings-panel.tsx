"use client";

import { useCallback, useMemo, useEffect, useRef, useState } from "react";
import { getApiOrigin } from "@/lib/api";
import { useReactFlow } from "@xyflow/react";
import { useAtomValue, useAtom, useSetAtom } from "jotai";
import { DynamicNodeForm } from "./dynamic-node-form";
import type { NodeDescriptor, NodeProperty } from "../types/node-descriptor.types";
import { nodeIODataAtom, activeExecutionIdAtom, editorModeAtom, nodesAtom, edgesAtom } from "../store/atoms";
import { ExecutionNodeDialog } from "@/features/executions/components/execution-node-dialog";
import { useParams } from "@tanstack/react-router";
import { useExecuteWorkflow, useUpdateWorkflow } from "@/features/workflows/hooks/use-workflows";
import { PinDataModal } from "./pin-data-modal";
import { resolveNodeIcon } from "./node-icon-helper";
import {
  testSingleNodeAction,
  testWebhookAction,
  getWebhookInspectionsAction,
  clearWebhookInspectionsAction,
  type CapturedWebhookEvent,
} from "@/features/workflows/actions/workflow.actions";
import {
  WebhookIcon,
  CopyIcon,
  ClipboardIcon,
  FileTextIcon,
  CheckIcon,
  PlayIcon,
  SendIcon,
  Loader2Icon,
  RadioIcon,
  Trash2Icon,
  ClockIcon,
  RefreshCwIcon,
  ZapIcon,
  ChevronRightIcon,
  ChevronDownIcon,
  PinIcon,
  PauseCircleIcon,
  EyeOffIcon,
  Bot,
} from "lucide-react";
import { Switch } from "@/components/ui/switch";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { useCustomNodePublishedVersions } from "@/features/custom-nodes/hooks/use-custom-nodes";
import { toast } from "sonner";

// Helper to extract the actual payload from the full context, to make visualization cleaner like n8n
function extractPayload(
  contextData: any,
  variableName: string,
  nodeType: string,
) {
  if (!contextData || typeof contextData !== "object") return contextData;

  // Resolve target variable key, checking variableName or "httpRequest" fallback
  let targetKey = variableName;
  if (contextData[targetKey] === undefined && contextData["httpRequest"] !== undefined) {
    targetKey = "httpRequest";
  }

  // If the output contains targetKey, inspect it
  if (contextData[targetKey] !== undefined) {
    const nodeOutput = contextData[targetKey];
    if (!nodeOutput || typeof nodeOutput !== "object") return nodeOutput;

    // Unpack HTTP response structure (.httpResponse.data)
    if ((nodeOutput as any).httpResponse) {
      return (nodeOutput as any).httpResponse?.data !== undefined
        ? (nodeOutput as any).httpResponse.data
        : (nodeOutput as any).httpResponse;
    }

    return nodeOutput;
  }

  // Unpack HTTP response structure from top-level context
  if (contextData.httpResponse) {
    return contextData.httpResponse?.data !== undefined
      ? contextData.httpResponse.data
      : contextData.httpResponse;
  }

  // Unpack EXPR_TRANSFORM result structure
  if (nodeType === "EXPR_TRANSFORM" && contextData.result !== undefined) {
    return contextData.result;
  }

  // For CODE nodes, show items directly if present, stripping internal metadata
  if ("items" in contextData || "count" in contextData) {
    const { __activePorts, logs, count, items, ...rest } = contextData as any;
    if (items !== undefined) return items;
    if (Object.keys(rest).length > 0) return rest;
  }

  // Strip internal metadata keys and return the rest
  const {
    __activePorts,
    __parallel,
    __pause,
    __byNode,
    $isTest,
    $runIndex,
    $executionID,
    $resumeApproved,
    $childExecutionID,
    __callStack,
    ...clean
  } = contextData as any;
  return Object.keys(clean).length > 0 ? clean : contextData;
}

function resolveIcon(iconName?: string): React.ReactNode {
  return resolveNodeIcon(iconName, "w-6 h-6");
}

interface NodeSettingsPanelProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  nodeId: string;
  descriptor: NodeDescriptor;
}

export function NodeSettingsPanel({
  open,
  onOpenChange,
  nodeId,
  descriptor,
}: NodeSettingsPanelProps) {
  const { workflowId } = useParams({ strict: false }) as { workflowId?: string };
  const executeWorkflow = useExecuteWorkflow();
  const saveWorkflow = useUpdateWorkflow();
  const setActiveExecutionId = useSetAtom(activeExecutionIdAtom);
  const setEditorMode = useSetAtom(editorModeAtom);
  const { setNodes, getNode, getEdges } = useReactFlow();
  const [nodeIOData, setNodeIOData] = useAtom(nodeIODataAtom);
  const [isTestingSingle, setIsTestingSingle] = useState(false);
  const nodeData = (getNode(nodeId)?.data as Record<string, any>) || {};
  const nodes = useAtomValue(nodesAtom);
  const edges = useAtomValue(edgesAtom);

  const [isPinDataModalOpen, setIsPinDataModalOpen] = useState(false);
  const [draftValues, setDraftValues] = useState<Record<string, any>>(() => ({
    cleanedOutput: true,
    ...nodeData,
  }));

  // `nodeData` comes from the React Flow store, so its identity changes on every canvas update. Using
  // it as an effect dependency re-ran the sync on each render: setDraftValues -> render -> new
  // reference -> effect again, which is what made the panel stop rendering while typing. A ref keeps
  // the latest value available without feeding the render loop.
  const nodeDataRef = useRef(nodeData);
  nodeDataRef.current = nodeData;

  useEffect(() => {
    if (open) {
      setDraftValues({ cleanedOutput: true, ...nodeDataRef.current });
    }
  }, [open, nodeId]);

  const handleValuesChange = useCallback(
    (newValues: Record<string, any>) => {
      // State updaters must be pure: calling setNodes inside the setDraftValues updater ran a side
      // effect during render (twice under StrictMode), which React reports as "cannot update a
      // component while rendering a different component" and breaks the tree.
      setDraftValues((prev) => ({ ...prev, ...newValues }));

      setNodes((currentNodes) =>
        currentNodes.map((n) =>
          n.id === nodeId ? { ...n, data: { ...n.data, ...newValues } } : n,
        ),
      );
    },
    [nodeId, setNodes],
  );

  const handleDiscard = useCallback(() => {
    setDraftValues(nodeData);
    onOpenChange(false);
  }, [nodeData, onOpenChange]);

  const handleSubmit = useCallback(() => {
    const oldName = nodeData.variableName as string;
    const newName = draftValues.variableName as string;

    setNodes((nodes) => {
      let updatedNodes = nodes.map((n) => {
        if (n.id === nodeId) {
          return {
            ...n,
            data: { ...n.data, ...draftValues },
          };
        }
        return n;
      });

      // Check if variableName changed to propagate rename
      if (oldName && newName && oldName !== newName && newName.trim() !== "") {
        let replacedCount = 0;
        const replaceInString = (str: string) => {
          if (!str || typeof str !== "string" || !str.includes(oldName)) {
            return str;
          }
          return str.replace(
            /\{\{([\s\S]*?)\}\}/g,
            (match, templateContent) => {
              const wordRegex = new RegExp(`\\b${oldName}\\b`);
              if (wordRegex.test(templateContent)) {
                replacedCount++;
                const updatedContent = templateContent.replace(
                  new RegExp(`\\b${oldName}\\b`, "g"),
                  newName,
                );
                return `{{${updatedContent}}}`;
              }
              return match;
            },
          );
        };

        const traverse = (obj: any): any => {
          if (typeof obj === "string") return replaceInString(obj);
          if (Array.isArray(obj)) return obj.map(traverse);
          if (obj !== null && typeof obj === "object") {
            const newObj: any = {};
            for (const key in obj) {
              if (key === "variableName") {
                newObj[key] = obj[key];
              } else {
                newObj[key] = traverse(obj[key]);
              }
            }
            return newObj;
          }
          return obj;
        };

        updatedNodes = updatedNodes.map((n) => {
          if (n.id === nodeId) return n;
          return { ...n, data: traverse(n.data) };
        });

        if (replacedCount > 0) {
          toast.success(
            `${replacedCount} referências de '${oldName}' atualizadas para '${newName}'.`,
          );
        }
      }

      return updatedNodes;
    });

    onOpenChange(false);
  }, [nodeId, nodeData, draftValues, setNodes, onOpenChange]);

  const ioData = nodeIOData[nodeId];

  // Process Output & Input Data based on Cleaned Output toggle (ON by default)
  const isCleaned = draftValues.cleanedOutput !== false;
  const nodeType = descriptor.type;
  const isCustomOrHttp = nodeType === "HTTP_REQUEST" || nodeType.startsWith("CUSTOM_") || descriptor.isCustom;
  const variableName =
    (nodeData?.variableName as string) ||
    (isCustomOrHttp ? "httpRequest" : nodeType);

  const isPinned = Boolean(draftValues.pinnedData !== undefined && draftValues.pinnedData !== null);
  const effectiveOutputData = ioData?.output !== undefined ? ioData.output : (draftValues.pinnedData ?? nodeData.pinnedData);

  const visualOutputData = isCleaned
    ? extractPayload(effectiveOutputData, variableName, nodeType)
    : effectiveOutputData;

  let visualInputData = ioData?.input;
  if (Array.isArray(ioData?.input) && ioData.input.length > 0) {
    const edges = getEdges();
    const incomingEdges = edges.filter((e) => e.target === nodeId);

    visualInputData = incomingEdges.map((edge, index) => {
      const sourceNode = getNode(edge.source);
      if (!sourceNode) return ioData.input[index];

      const isSourceHttp = sourceNode.type === "HTTP_REQUEST" || sourceNode.type?.startsWith("CUSTOM_");
      const sourceVarName =
        (sourceNode.data?.variableName as string) ||
        (isSourceHttp ? "httpRequest" : sourceNode.type);
      const sourceContext = ioData.input[index] || ioData.input[0];
      return isCleaned
        ? extractPayload(
            sourceContext,
            sourceVarName as string,
            sourceNode.type as string,
          )
        : sourceContext;
    });

    if (visualInputData.length === 1) {
      visualInputData = visualInputData[0];
    }
  }

  const { data: publishedVersions } = useCustomNodePublishedVersions(
    descriptor.type || "",
    !!descriptor.type,
  );

  const activeDescriptor = useMemo(() => {
    const selectedVersion = draftValues.version || descriptor.version;
    let desc = descriptor;
    if (publishedVersions && publishedVersions.length > 0 && selectedVersion) {
      const match = publishedVersions.find(
        (pv) => pv.version === Number(selectedVersion),
      );
      if (match) desc = match.descriptor;
    }

    const hasCleaned = desc.properties?.some((p) => p.name === "cleanedOutput");
    if (!hasCleaned) {
      const cleanedProp: NodeProperty = {
        displayName: "Cleaned Output",
        name: "cleanedOutput",
        type: "boolean",
        default: true,
        description:
          "Simplify output visualization by stripping internal system keys and unpacking responses. Turn off for debugging.",
        group: "setting",
      };
      return {
        ...desc,
        properties: [...(desc.properties || []), cleanedProp],
      };
    }

    return desc;
  }, [descriptor, draftValues.version, publishedVersions]);

  const hasSettings = activeDescriptor.properties.some(
    (p) => (p.group || "parameter") === "setting",
  );

  const versionSelectorElement =
    publishedVersions && publishedVersions.length > 1 ? (
      <div className="mb-4 p-2.5 bg-muted/40 rounded-lg border border-border flex items-center justify-between">
        <div className="flex flex-col">
          <span className="text-xs font-semibold text-foreground uppercase tracking-wider">
            Versão do Nó
          </span>
          <span className="text-[11px] text-muted-foreground">
            Escolha a versão específica para este nó no workflow
          </span>
        </div>
        <Select
          value={String(
            draftValues.version ||
              descriptor.version ||
              publishedVersions[0].version,
          )}
          onValueChange={(val) => handleValuesChange({ version: Number(val) })}
        >
          <SelectTrigger className="w-40 h-8 text-xs bg-background border-border">
            <SelectValue placeholder="Selecione versão" />
          </SelectTrigger>
          <SelectContent>
            {publishedVersions.map((pv) => (
              <SelectItem
                key={pv.version}
                value={String(pv.version)}
                className="text-xs"
              >
                Versão {pv.version} {pv.is_active ? "(Ativa Default)" : ""}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
    ) : null;

  return (
    <ExecutionNodeDialog
      open={open}
      onOpenChange={onOpenChange}
      nodeName={activeDescriptor.displayName}
      nodeIcon={resolveIcon(activeDescriptor.icon)}
      nodeId={nodeId}
      nodeVersion={String(activeDescriptor.version || 1)}
      formId={`form-${nodeId}`}
      inputData={visualInputData}
      outputData={visualOutputData}
      hasError={nodeData?.status === "error"}
      isExecuting={isTestingSingle || nodeData?.status === "running"}
      isSuccess={nodeData?.status === "success"}
      errorData={nodeData?.error}
      onExecuteStep={async (mode) => {
        if (!workflowId) {
          toast.error("Erro: Workflow ID não encontrado.");
          return;
        }

        if (mode === "single") {
          setIsTestingSingle(true);
          const toastId = toast.loading("A executar este nó isoladamente...");
          try {
            await saveWorkflow.mutateAsync({
              id: workflowId,
              nodes,
              edges,
            });

            const res = await testSingleNodeAction(workflowId, nodeId, {
              nodeData: draftValues,
            });

            if (res.success && res.data) {
              if (res.data.output !== undefined) {
                setNodeIOData((prev) => ({
                  ...prev,
                  [nodeId]: {
                    input: res.data.input ?? prev[nodeId]?.input,
                    output: res.data.output,
                  },
                }));
              }

              setNodes((nds) =>
                nds.map((n) =>
                  n.id === nodeId
                    ? {
                        ...n,
                        data: {
                          ...n.data,
                          status: res.data.success ? "success" : "error",
                          error: res.data.error,
                        },
                      }
                    : n
                )
              );

              if (res.data.success) {
                toast.success(`Nó executado com sucesso em ${res.data.durationMs}ms!`, { id: toastId });
              } else {
                toast.error(`Falha no nó: ${res.data.error || "Erro desconhecido"}`, { id: toastId });
              }
            } else {
              toast.error(res.error || "Falha ao executar teste do nó.", { id: toastId });
            }
          } catch (err: any) {
            console.error("Test single node failed", err);
            toast.error(err.message || "Falha ao testar nó.");
          } finally {
            setIsTestingSingle(false);
          }
          return;
        }

        try {
          const toastId = toast.loading("A iniciar execução...");
          await saveWorkflow.mutateAsync({
            id: workflowId,
            nodes,
            edges,
          });

          const pinnedDataMap: Record<string, any> = {};
          nodes.forEach((n) => {
            const pData = n.id === nodeId ? draftValues.pinnedData : n.data?.pinnedData;
            if (pData !== undefined && pData !== null) {
              pinnedDataMap[n.id] = pData;
            }
          });

          const res = await executeWorkflow.mutateAsync({
            id: workflowId,
            options: {
              mode,
              nodeId,
              pinnedData: Object.keys(pinnedDataMap).length > 0 ? pinnedDataMap : undefined,
            },
          });
          if (res?.execution_id) {
            setActiveExecutionId(res.execution_id);
            setEditorMode("EXECUTION_MODE");
            toast.success("Execução iniciada", { id: toastId });
          } else {
            toast.dismiss(toastId);
          }
        } catch (err: any) {
          console.error("Execute step failed", err);
          toast.error(err.message || "Falha ao iniciar a execução");
        }
      }}
      onPinData={() => setIsPinDataModalOpen(true)}
      isPinned={isPinned}
      onDiscard={handleDiscard}
      headerContent={
        <div className="flex items-center gap-3">
          <label
            htmlFor={`node-label-${nodeId}`}
            className="text-[11px] font-semibold text-muted-foreground uppercase tracking-wider shrink-0"
          >
            Nome do nó
          </label>
          <Input
            id={`node-label-${nodeId}`}
            value={String(draftValues.label ?? "")}
            onChange={(e) => handleValuesChange({ label: e.target.value })}
            placeholder={activeDescriptor.displayName}
            className="h-8 max-w-md text-xs"
          />
        </div>
      }
      hideInput={
        activeDescriptor.type === "WEBHOOK_TRIGGER" ||
        activeDescriptor.type === "SCHEDULE_TRIGGER" ||
        activeDescriptor.type === "INITIAL"
      }
      settingsContent={
        <div className="space-y-4">
          {versionSelectorElement}
          {activeDescriptor.type === "WEBHOOK_TRIGGER" && (
            <WebhookNodeHeader 
              workflowId={workflowId} 
              nodeId={nodeId}
              path={draftValues["webhookPath"]} 
              onListen={async () => {
                if (!workflowId) return;
                try {
                  await saveWorkflow.mutateAsync({ id: workflowId, nodes, edges });
                  toast.success("Workflow guardado. À escuta de eventos de teste...");
                } catch (err: any) {
                  toast.error(err.message || "Falha ao guardar antes de escutar.");
                  throw err;
                }
              }}
              onUseAsMock={(mock) => {
                handleValuesChange({ pinnedData: mock });
                toast.success("Dados de webhook fixados como Mock de Teste!");
              }}
            />
          )}
          {activeDescriptor.type === "AI_AGENT" && (
            <div className="p-3 rounded-lg border border-amber-500/30 bg-amber-500/5 space-y-2">
              <div className="flex items-center gap-2 text-xs font-semibold text-foreground">
                <Bot className="w-4 h-4 text-amber-500" />
                <span>Sub-Agente de IA (Multi-Agent)</span>
              </div>
              <p className="text-xs text-muted-foreground leading-relaxed">
                Este agente pode atuar como especialista de outro agente: ligue a sua porta{" "}
                <strong>Tool</strong> (topo do nó) à porta <strong>Tool</strong> do agente
                supervisor. A ligação fica no mesmo canvas e o supervisor chama-o quando a
                descrição acima se aplicar.
              </p>
              <p className="text-xs text-muted-foreground leading-relaxed">
                <strong>Alt+clique</strong> no nó para o colapsar num badge compacto, mantendo o
                canvas limpo. É apenas visual — nada é removido do workflow.
              </p>
            </div>
          )}
          {hasSettings ? (
            <div className="space-y-4">
              <DynamicNodeForm
                descriptor={activeDescriptor}
                values={draftValues}
                onChange={handleValuesChange}
                onSubmit={handleSubmit}
                formId={`form-settings-${nodeId}`}
                hideSubmitButton={true}
                filterGroup="setting"
              />
            </div>
          ) : !versionSelectorElement ? (
            <div className="text-sm text-muted-foreground flex items-center justify-center h-20 bg-muted/10 rounded-lg border border-dashed border-border/50">
              No settings available for this node.
            </div>
          ) : null}

          {/* Universal Checkpoint / Pause Setting */}
          <div className="pt-3 border-t border-border/40 space-y-2">
            <div className="text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
              Ponto de Verificação (Checkpoint)
            </div>
            <div className="flex items-center justify-between p-3 rounded-lg border border-border/60 bg-muted/20">
              <div className="space-y-0.5 pr-4">
                <div className="text-xs font-medium text-foreground flex items-center gap-1.5">
                  <PauseCircleIcon className="w-4 h-4 text-amber-500" />
                  <span>Pausar antes deste nó</span>
                </div>
                <p className="text-xs text-muted-foreground leading-relaxed">
                  Interrompe o fluxo para que possa conferir os dados antes de executar este passo.
                </p>
              </div>
              <Switch
                checked={Boolean(draftValues.pauseBeforeExecution)}
                onCheckedChange={(checked) => handleValuesChange({ pauseBeforeExecution: checked })}
              />
            </div>
          </div>

          {/* Universal Active / Disabled Setting */}
          <div className="pt-3 border-t border-border/40 space-y-2">
            <div className="text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
              Estado do Nó na Execução
            </div>
            <div className="flex items-center justify-between p-3 rounded-lg border border-border/60 bg-muted/20">
              <div className="space-y-0.5 pr-4">
                <div className="text-xs font-medium text-foreground flex items-center gap-1.5">
                  <EyeOffIcon className="w-4 h-4 text-muted-foreground" />
                  <span>Desativar este nó</span>
                </div>
                <p className="text-xs text-muted-foreground leading-relaxed">
                  Quando desativado, o motor ignora a execução deste nó e repassa os dados de entrada diretamente para os nós seguintes.
                </p>
              </div>
              <Switch
                checked={Boolean(draftValues.disabled)}
                onCheckedChange={(checked) => handleValuesChange({ disabled: checked })}
              />
            </div>
          </div>
        </div>
      }
    >
      <PinDataModal
        open={isPinDataModalOpen}
        onOpenChange={setIsPinDataModalOpen}
        nodeId={nodeId}
        isPinned={isPinned}
        initialData={draftValues.pinnedData ?? nodeData.pinnedData ?? visualOutputData}
        onSave={(data) => {
          handleValuesChange({ pinnedData: data });
          if (data !== undefined && data !== null) {
            toast.success("Dados fixados (Pinned) com sucesso!");
          } else {
            toast.info("Dados desafixados (Unpinned).");
          }
        }}
      />

      {/* Parameters form — only shows properties with group="parameter" (or no group) */}
      <div className="space-y-5">
        {activeDescriptor.type === "WEBHOOK_TRIGGER" && !hasSettings && (
          <WebhookNodeHeader
            workflowId={workflowId}
            nodeId={nodeId}
            path={draftValues.webhookPath}
            onUseAsMock={(mock) => {
              handleValuesChange({ pinnedData: mock });
              toast.success("Dados de webhook fixados como Mock de Teste!");
            }}
          />
        )}
        <DynamicNodeForm
          descriptor={activeDescriptor}
          values={draftValues}
          onChange={handleValuesChange}
          onSubmit={handleSubmit}
          formId={`form-${nodeId}`}
          hideSubmitButton={true}
          filterGroup="parameter"
        />
      </div>
    </ExecutionNodeDialog>
  );
}

function WebhookNodeHeader({
  workflowId,
  nodeId,
  path,
  onListen,
  onUseAsMock,
}: {
  workflowId?: string;
  nodeId?: string;
  path?: string;
  onListen?: () => Promise<void>;
  onUseAsMock?: (mockData: any) => void;
}) {
  const [copied, setCopied] = useState(false);
  const [activeTab, setActiveTab] = useState<"test" | "prod">("test");
  const [listening, setListening] = useState(false);
  const [timeLeft, setTimeLeft] = useState(120);
  const [events, setEvents] = useState<CapturedWebhookEvent[]>([]);
  const [loadingEvents, setLoadingEvents] = useState(false);
  const [expandedEventId, setExpandedEventId] = useState<string | null>(null);
  const [sendingSample, setSendingSample] = useState(false);

  const fetchEvents = useCallback(async () => {
    if (!workflowId || !nodeId) return;
    setLoadingEvents(true);
    const res = await getWebhookInspectionsAction(workflowId, nodeId);
    if (res.success && res.data) {
      setEvents(res.data);
    }
    setLoadingEvents(false);
  }, [workflowId, nodeId]);

  const handleClearEvents = async () => {
    if (!workflowId || !nodeId) return;
    await clearWebhookInspectionsAction(workflowId, nodeId);
    setEvents([]);
    toast.success("Histórico de eventos limpo!");
  };

  // Envia um payload de exemplo para o URL de teste.
  //
  // Esta função não existia em lado nenhum. Vivia no diálogo do nó — que é código morto, nada o
  // renderiza — e no painel de informação do webhook, de onde foi removida com um toast a dizer
  // que "o teste foi movido para as definições do nó Webhook". Nunca chegou cá.
  //
  // Sem ela, experimentar um webhook obrigava a montar um pedido à mão, e o botão "Escutar Teste"
  // ficava à espera de um evento que nada ali sabia enviar.
  const handleSendSample = async () => {
    if (!workflowId) return;
    setSendingSample(true);
    try {
      const res = await testWebhookAction(workflowId, {
        event: "test_webhook",
        data: { sample: true },
      });
      if (res.success) {
        toast.success("Payload de exemplo enviado — o evento deve aparecer abaixo.");
      } else {
        toast.error(res.error || "Falha ao enviar o payload de exemplo.");
      }
    } finally {
      setSendingSample(false);
      // A lista é alimentada por polling de 3 em 3 segundos; forçar uma leitura agora faz o evento
      // aparecer no momento em vez de no próximo ciclo.
      fetchEvents();
    }
  };

  useEffect(() => {
    fetchEvents();
    const interval = setInterval(fetchEvents, 3000);
    return () => clearInterval(interval);
  }, [fetchEvents]);

  useEffect(() => {
    let interval: NodeJS.Timeout;
    if (listening && timeLeft > 0) {
      interval = setInterval(() => {
        setTimeLeft((prev) => prev - 1);
      }, 1000);
    } else if (timeLeft === 0) {
      setListening(false);
    }
    return () => clearInterval(interval);
  }, [listening, timeLeft]);

  if (!workflowId) return null;

  const API_BASE = getApiOrigin();
  const cleanPath = path ? String(path).replace(/^\//, "") : "";

  const testUrl = cleanPath
    ? `${API_BASE}/api/webhook-test/${workflowId}/${cleanPath}`
    : `${API_BASE}/api/webhook-test/${workflowId}`;

  const prodUrl = cleanPath
    ? `${API_BASE}/api/webhooks/${workflowId}/${cleanPath}`
    : `${API_BASE}/api/webhooks/${workflowId}`;

  const currentUrl = activeTab === "test" ? testUrl : prodUrl;

  const handleCopy = () => {
    navigator.clipboard.writeText(currentUrl);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
    toast.success("Webhook URL copiada!");
  };

  const handleListen = async () => {
    if (onListen) {
      setListening(true);
      setTimeLeft(120);
      try {
        await onListen();
      } catch {
        setListening(false);
      }
    }
  };

  return (
    <div className="space-y-4 mb-4">
      {/* URL & Listening Card */}
      <div className="p-4 rounded-lg bg-card border border-border shadow-xs space-y-4">
        <div className="space-y-4">
          {/* Header Tabs */}
          <div className="flex items-center justify-between border-b border-border pb-2">
            <div className="flex items-center gap-4">
              <button
                type="button"
                onClick={() => setActiveTab("test")}
                className={`text-xs font-semibold uppercase tracking-wider pb-2 -mb-2.25 transition-all border-b-2 ${
                  activeTab === "test"
                    ? "text-primary border-primary"
                    : "text-muted-foreground border-transparent hover:text-foreground"
                }`}
              >
                Test URL
              </button>
              <button
                type="button"
                onClick={() => setActiveTab("prod")}
                className={`text-xs font-semibold uppercase tracking-wider pb-2 -mb-2.25 transition-all border-b-2 ${
                  activeTab === "prod"
                    ? "text-primary border-primary"
                    : "text-muted-foreground border-transparent hover:text-foreground"
                }`}
              >
                Production URL
              </button>
            </div>
            <div className="flex items-center gap-2">
              <div className="flex items-center gap-1.5 text-xs text-emerald-600 dark:text-emerald-400 font-medium">
                <span className="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse shrink-0" />
                <span>Radar Ativo</span>
              </div>
              <div className="p-1 bg-muted rounded border border-border text-muted-foreground">
                <WebhookIcon className="w-3.5 h-3.5" />
              </div>
            </div>
          </div>

          {/* URL Area */}
          <div className="space-y-3">
            <div className="flex gap-2">
              <Input
                readOnly
                value={currentUrl}
                className="font-mono text-xs bg-muted/30 border-border h-8"
              />
              <Button
                type="button"
                variant="outline"
                size="icon"
                onClick={handleCopy}
                className="shrink-0 h-8 w-8 text-muted-foreground hover:text-foreground"
              >
                {copied ? <CheckIcon className="w-4 h-4 text-emerald-500" /> : <CopyIcon className="w-4 h-4" />}
              </Button>
            </div>

            {activeTab === "test" ? (
              <div className="flex items-center justify-between bg-muted/40 p-3 rounded-lg border border-border">
                <div className="space-y-0.5">
                  <p className="text-xs font-semibold text-foreground">
                    {listening ? `À escuta de eventos... (${timeLeft}s)` : "A aguardar teste..."}
                  </p>
                  <p className="text-xs text-muted-foreground">
                    Envia um request HTTP para a URL acima para simular a execução.
                  </p>
                </div>
                <div className="flex shrink-0 items-center gap-2">
                  <Button
                    type="button"
                    size="sm"
                    onClick={handleListen}
                    disabled={listening}
                    className="h-8 px-3 text-xs font-medium"
                  >
                    {listening ? (
                      <>
                        <Loader2Icon className="w-3.5 h-3.5 animate-spin" /> Escutando
                      </>
                    ) : (
                      <>
                        <PlayIcon className="w-3.5 h-3.5" /> Escutar Teste
                      </>
                    )}
                  </Button>
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    onClick={handleSendSample}
                    disabled={sendingSample}
                    title="Envia um payload de exemplo para o URL de teste e executa o rascunho"
                    className="h-8 px-3 text-xs font-medium"
                  >
                    {sendingSample ? (
                      <Loader2Icon className="w-3.5 h-3.5 animate-spin" />
                    ) : (
                      <SendIcon className="w-3.5 h-3.5" />
                    )}
                    Enviar Exemplo
                  </Button>
                </div>
              </div>
            ) : (
              <div className="bg-amber-500/10 p-3 rounded-lg border border-amber-500/20">
                <p className="text-xs text-amber-700 dark:text-amber-400 leading-relaxed">
                  Esta URL executará a <strong>versão publicada</strong> do workflow em background. Apenas funcionará se o workflow estiver <strong>Ativo</strong>.
                </p>
              </div>
            )}
          </div>

          {/* Variáveis Injetadas */}
          <div className="pt-2 mt-2 border-t border-border">
            <p className="text-[10px] font-semibold text-muted-foreground uppercase tracking-wider mb-2">
              Variáveis Injetadas no Contexto
            </p>
            <div className="grid grid-cols-2 gap-2 text-[11px]">
              <div className="flex items-center gap-1.5">
                <code className="bg-muted px-1.5 py-0.5 rounded font-mono border border-border text-foreground">
                  {"{{webhook.body}}"}
                </code>
                <span className="text-muted-foreground text-xs">Payload</span>
              </div>
              <div className="flex items-center gap-1.5">
                <code className="bg-muted px-1.5 py-0.5 rounded font-mono border border-border text-foreground">
                  {"{{webhook.headers}}"}
                </code>
                <span className="text-muted-foreground text-xs">Cabeçalhos</span>
              </div>
              <div className="flex items-center gap-1.5">
                <code className="bg-muted px-1.5 py-0.5 rounded font-mono border border-border text-foreground">
                  {"{{webhook.method}}"}
                </code>
                <span className="text-muted-foreground text-xs">Método</span>
              </div>
              <div className="flex items-center gap-1.5">
                <code className="bg-muted px-1.5 py-0.5 rounded font-mono border border-border text-foreground">
                  {"{{webhook.path}}"}
                </code>
                <span className="text-muted-foreground text-xs">Caminho</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Live Event Recorder & Inspection Panel */}
      <div className="p-4 rounded-lg bg-card border border-border shadow-xs space-y-3">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-2">
            <RadioIcon className="w-4 h-4 text-primary" />
            <h4 className="text-xs font-semibold uppercase tracking-wider text-foreground">
              Eventos Capturados em Tempo Real
            </h4>
            <span className="px-1.5 py-0.2 rounded text-[10px] font-mono font-medium bg-muted border border-border text-muted-foreground">
              {events.length}/10
            </span>
          </div>
          <div className="flex items-center gap-1.5">
            <button
              type="button"
              onClick={fetchEvents}
              title="Atualizar lista de eventos"
              className="p-1 text-muted-foreground hover:text-foreground transition-colors"
            >
              <RefreshCwIcon className={`w-3.5 h-3.5 ${loadingEvents ? "animate-spin" : ""}`} />
            </button>
            {events.length > 0 && (
              <button
                type="button"
                onClick={handleClearEvents}
                title="Limpar histórico gravado"
                className="p-1 text-muted-foreground hover:text-destructive transition-colors"
              >
                <Trash2Icon className="w-3.5 h-3.5" />
              </button>
            )}
          </div>
        </div>

        {events.length === 0 ? (
          <div className="p-6 rounded-lg border border-dashed border-border/60 bg-muted/5 flex flex-col items-center justify-center text-center gap-2">
            <RadioIcon className="w-6 h-6 text-muted-foreground/40 animate-pulse" />
            <div className="text-xs font-semibold text-muted-foreground">
              A aguardar requisições no Webhook
            </div>
            <p className="text-xs text-muted-foreground/70 max-w-sm">
              Faça uma chamada HTTP (ex: cURL, Postman ou frontend) para a URL de Teste para inspecionar o payload aqui em tempo real.
            </p>
          </div>
        ) : (
          <div className="space-y-2 max-h-72 overflow-y-auto pr-1">
            {events.map((ev) => {
              const isExpanded = expandedEventId === ev.id;
              const formattedTime = new Date(ev.timestamp).toLocaleTimeString();
              return (
                <div
                  key={ev.id}
                  className="p-2.5 rounded-lg border border-border/70 bg-card hover:bg-muted/10 transition-colors space-y-2"
                >
                  <div className="flex items-center justify-between gap-2">
                    <div className="flex items-center gap-2 min-w-0">
                      <span
                        className={`text-[10px] font-bold px-1.5 py-0.5 rounded uppercase font-mono ${
                          ev.method === "POST"
                            ? "bg-purple-500/10 text-purple-600 dark:text-purple-400 border border-purple-500/20"
                            : ev.method === "GET"
                            ? "bg-blue-500/10 text-blue-600 dark:text-blue-400 border border-blue-500/20"
                            : "bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20"
                        }`}
                      >
                        {ev.method}
                      </span>
                      <div className="flex items-center gap-1 text-[11px] text-muted-foreground font-mono">
                        <ClockIcon className="w-3 h-3" />
                        {formattedTime}
                      </div>
                      {ev.clientIp && (
                        <span className="text-[10px] text-muted-foreground/70 font-mono hidden sm:inline">
                          ({ev.clientIp})
                        </span>
                      )}
                    </div>

                    <div className="flex items-center gap-1.5 shrink-0">
                      {onUseAsMock && ev.body && (
                        <button
                          type="button"
                          onClick={() => onUseAsMock(ev.body)}
                          className="h-7 px-2 flex items-center gap-1 rounded bg-primary/10 hover:bg-primary/20 text-primary text-[11px] font-semibold transition-colors"
                          title="Injetar este payload nos dados fixados (pinnedData) do nó"
                        >
                          <PinIcon className="w-3 h-3" />
                          <span>Usar como Mock</span>
                        </button>
                      )}
                      <button
                        type="button"
                        onClick={() => setExpandedEventId(isExpanded ? null : ev.id)}
                        className="p-1 text-muted-foreground hover:text-foreground"
                      >
                        {isExpanded ? (
                          <ChevronDownIcon className="w-3.5 h-3.5" />
                        ) : (
                          <ChevronRightIcon className="w-3.5 h-3.5" />
                        )}
                      </button>
                    </div>
                  </div>

                  {/* Body preview */}
                  <div className="text-[11px] font-mono bg-muted/30 p-2 rounded border border-border/40 overflow-x-auto">
                    {isExpanded ? (
                      <pre className="text-[10px] whitespace-pre-wrap break-all">
                        {JSON.stringify(
                          {
                            headers: ev.headers,
                            query: ev.query,
                            body: ev.body,
                          },
                          null,
                          2
                        )}
                      </pre>
                    ) : (
                      <div className="truncate text-muted-foreground">
                        {typeof ev.body === "object" && ev.body !== null
                          ? JSON.stringify(ev.body)
                          : String(ev.body || "Sem body")}
                      </div>
                    )}
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
}
