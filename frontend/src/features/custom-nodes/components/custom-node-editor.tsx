import { useState, useRef, useEffect } from "react";
import { useNavigate } from "@tanstack/react-router";
import { CustomNode, CustomNodeType } from "../types/custom-node.types";
import {
  useCreateCustomNode,
  useUpdateCustomNode,
  usePublishCustomNodeVersion,
  useDeleteCustomNode,
} from "../hooks/use-custom-nodes";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { toast } from "sonner";
import {
  ArrowLeftIcon,
  SaveIcon,
  SparklesIcon,
  Code2Icon,
  SlidersIcon,
  LayersIcon,
  Maximize2,
  Minimize2,
  History,
  Send,
  Trash2,
  Wand2Icon,
  PlusIcon,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { VersionHistoryDialog } from "./version-history-dialog";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import {
  NodeDescriptor,
  NodeProperty,
} from "@/features/editor/types/node-descriptor.types";
import Editor from "@monaco-editor/react";
import {
  setupAutoyetuMonaco,
  AUTOYETU_LIGHT_THEME_NAME,
  COMMON_MONACO_OPTIONS,
} from "@/lib/monaco-theme";
import { useAppTheme } from "@/lib/theme-store";
import { useQuery } from "@tanstack/react-query";
import { clientFetchApi } from "@/lib/client-api";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { NODE_DESCRIPTOR_SCHEMA } from "../utils/descriptor-schema";
import { VisualPropertyBuilder } from "./visual-property-builder";
import { CustomNodePreview } from "./custom-node-preview";
import {
  registerTemplateIntellisense,
  EXECUTION_PRESETS,
} from "../utils/template-intellisense";
import {
  registerJsTemplateIntellisense,
  setupJsMonacoCompiler,
  JS_EXECUTION_PRESETS,
} from "../utils/js-intellisense";

interface CustomNodeEditorProps {
  initialData?: CustomNode;
  isNew?: boolean;
}

const DEFAULT_DESCRIPTOR: NodeDescriptor = {
  type: "CUSTOM_MY_NODE",
  displayName: "Minha Integração Custom",
  description: "Descrição da nova integração customizada",
  icon: "globe",
  category: "action",
  rootCategoryId: "custom",
  integrationId: "custom_integration",
  groupId: "custom_actions",
  version: 1,
  isCustom: true,
  inputs: [{ name: "main", type: "main" }],
  outputs: [{ name: "main", type: "main" }],
  credentials: [],
  properties: [],
  defaults: {},
};

export const CustomNodeEditor = ({
  initialData,
  isNew = false,
}: CustomNodeEditorProps) => {
  const navigate = useNavigate();
  const createMutation = useCreateCustomNode();
  const updateMutation = useUpdateCustomNode();
  const publishMutation = usePublishCustomNodeVersion();
  const deleteMutation = useDeleteCustomNode();
  const { monacoThemeName } = useAppTheme();
  const [showDeleteModal, setShowDeleteModal] = useState(false);

  const handleDeleteNode = async () => {
    if (isNew || !initialData?.id) return;
    try {
      await deleteMutation.mutateAsync(initialData.id);
      toast.success(`Nó "${name}" eliminado com sucesso!`);
      navigate({ to: "/custom-nodes" });
    } catch (err: any) {
      toast.error(err?.message || "Erro ao eliminar nó personalizado");
    } finally {
      setShowDeleteModal(false);
    }
  };
  const [maximizedEditor, setMaximizedEditor] = useState<
    "descriptor" | "config" | null
  >(null);
  const [showHistory, setShowHistory] = useState(false);
  const configEditorRef = useRef<any>(null);

  const insertSnippet = (snippet: string) => {
    if (!configEditorRef.current) return;
    const editor = configEditorRef.current;
    const selection = editor.getSelection();
    const id = { major: 1, minor: 1 };
    const op = {
      identifier: id,
      range: selection,
      text: snippet,
      forceMoveMarkers: true,
    };
    editor.executeEdits("quick-insert", [op]);
    editor.focus();
  };

  const handleApplyPreset = (presetId: string) => {
    const preset =
      EXECUTION_PRESETS.find((p) => p.id === presetId) ||
      JS_EXECUTION_PRESETS.find((p) => p.id === presetId);
    if (!preset) return;

    if (preset.type === "CODE") {
      if (
        preset.config &&
        typeof preset.config === "object" &&
        "code" in preset.config &&
        typeof preset.config.code === "string"
      ) {
        setConfigJson(preset.config.code);
      } else if (typeof preset.config === "string") {
        setConfigJson(preset.config);
      } else {
        setConfigJson(JSON.stringify(preset.config, null, 2));
      }
    } else {
      setConfigJson(JSON.stringify(preset.config, null, 2));
    }

    if (preset.type && preset.type !== type) {
      setType(preset.type as CustomNodeType);
    }
    toast.success(`Modelo "${preset.name}" aplicado!`);
  };

  const { data: currentUser } = useQuery({
    queryKey: ["auth-me"],
    queryFn: () =>
      clientFetchApi("/auth/me").then((res: any) => res?.user || res),
    staleTime: 300000,
  });
  const isAdmin = currentUser?.role === "admin";

  const [rootCategory, setRootCategory] = useState<"action" | "app_trigger">(
    (initialData?.descriptor?.rootCategoryId as any) === "app_trigger"
      ? "app_trigger"
      : "action",
  );

  const [name, setName] = useState(initialData?.name || "");
  const [integrationName, setIntegrationName] = useState(
    initialData?.descriptor?.integrationId?.replace(/^custom_/, "") || "",
  );
  const [groupName, setGroupName] = useState(
    initialData?.descriptor?.groupId?.split("_").pop() || "",
  );
  const [type, setType] = useState<CustomNodeType>(initialData?.type || "HTTP");

  useEffect(() => {
    if (initialData?.type) {
      setType(initialData.type);
    }
  }, [initialData?.type]);

  const [activeTab, setActiveTab] = useState<
    "visual" | "json_descriptor" | "config"
  >("visual");

  const [descriptorObj, setDescriptorObj] = useState<NodeDescriptor>(
    initialData?.descriptor || DEFAULT_DESCRIPTOR,
  );

  const [descriptorJson, setDescriptorJson] = useState(
    JSON.stringify(initialData?.descriptor || DEFAULT_DESCRIPTOR, null, 2),
  );

  const getInitialConfig = () => {
    if (!initialData?.execution_config) {
      if (type === "CODE") {
        return `// Código JavaScript executado no Sandbox QuickJS\nconst inputData = $json.input || $json;\n\nreturn {\n  result: inputData,\n  status: "success"\n};`;
      }
      if (type === "HTTP") {
        return JSON.stringify(
          {
            url: "https://api.example.com/data",
            method: "GET",
            headers: { "Content-Type": "application/json" },
          },
          null,
          2,
        );
      }
      return JSON.stringify(
        { script: 'output := {"result": $json.input * 2}' },
        null,
        2,
      );
    }

    if (initialData.type === "CODE" || type === "CODE") {
      if (typeof initialData.execution_config === "string") {
        return initialData.execution_config;
      }
      if (
        initialData.execution_config &&
        typeof initialData.execution_config.code === "string"
      ) {
        return initialData.execution_config.code;
      }
    }
    return JSON.stringify(initialData.execution_config, null, 2);
  };

  const [configJson, setConfigJson] = useState(getInitialConfig());

  // Sync Descriptor Object -> Descriptor JSON
  const handleUpdateDescriptorObj = (patch: Partial<NodeDescriptor>) => {
    const updated = { ...descriptorObj, ...patch };
    setDescriptorObj(updated);
    setDescriptorJson(JSON.stringify(updated, null, 2));
  };

  // Sync Visual Properties -> Descriptor Object & JSON
  const handlePropertiesChange = (properties: NodeProperty[]) => {
    handleUpdateDescriptorObj({ properties });
  };

  // Bidirectional Handlers for Form Builder -> Descriptor Object & JSON
  const handleNameChange = (val: string) => {
    setName(val);
    handleUpdateDescriptorObj({ displayName: val });
  };

  const handleIntegrationNameChange = (val: string) => {
    setIntegrationName(val);
    const slugInteg = isAdmin
      ? val
          .trim()
          .toLowerCase()
          .replace(/[^a-z0-9]/g, "_")
      : val.trim()
        ? "custom_" +
          val
            .trim()
            .toLowerCase()
            .replace(/[^a-z0-9]/g, "_")
        : "";
    handleUpdateDescriptorObj({ integrationId: slugInteg });
  };

  const handleGroupNameChange = (val: string) => {
    setGroupName(val);
    const currentInteg =
      descriptorObj.integrationId ||
      (isAdmin ? "integration" : "custom_integration");
    const slugGroup = val.trim()
      ? currentInteg +
        "_" +
        val
          .trim()
          .toLowerCase()
          .replace(/[^a-z0-9]/g, "_")
      : "";
    handleUpdateDescriptorObj({ groupId: slugGroup });
  };

  // Sync Descriptor JSON -> Form Builder & Descriptor Object
  const handleDescriptorJsonChange = (jsonStr: string) => {
    setDescriptorJson(jsonStr);
    try {
      const parsed = JSON.parse(jsonStr);
      if (typeof parsed === "object" && parsed !== null) {
        setDescriptorObj(parsed);

        if (parsed.displayName && parsed.displayName !== name) {
          setName(parsed.displayName);
        }
        if (parsed.integrationId !== undefined) {
          const cleanInteg = parsed.integrationId.replace(/^custom_/, "");
          if (cleanInteg !== integrationName) {
            setIntegrationName(cleanInteg);
          }
        }
        if (parsed.groupId !== undefined) {
          const parts = parsed.groupId.split("_");
          const lastGroup =
            parts.length > 1 ? parts[parts.length - 1] : parsed.groupId;
          if (lastGroup !== groupName) {
            setGroupName(lastGroup);
          }
        }
        if (
          parsed.rootCategoryId === "app_trigger" ||
          parsed.rootCategoryId === "action"
        ) {
          setRootCategory(parsed.rootCategoryId);
        }
      }
    } catch (e) {
      // Invalid JSON typing in progress, don't crash
    }
  };

  const handleSave = () => {
    if (!name.trim()) {
      toast.error("O nome da ação é obrigatório");
      return;
    }

    let parsedDescriptor: NodeDescriptor;
    let parsedConfig: Record<string, any>;
    let slugInteg = "";
    let slugGroup = "";

    try {
      parsedDescriptor = JSON.parse(descriptorJson);

      slugInteg =
        parsedDescriptor.integrationId ||
        (isAdmin
          ? integrationName.trim()
            ? integrationName
                .trim()
                .toLowerCase()
                .replace(/[^a-z0-9]/g, "_")
            : name
                .trim()
                .toLowerCase()
                .replace(/[^a-z0-9]/g, "_")
          : integrationName.trim()
            ? "custom_" +
              integrationName
                .trim()
                .toLowerCase()
                .replace(/[^a-z0-9]/g, "_")
            : "custom_" +
              name
                .trim()
                .toLowerCase()
                .replace(/[^a-z0-9]/g, "_"));

      slugGroup =
        parsedDescriptor.groupId ||
        (groupName.trim()
          ? slugInteg +
            "_" +
            groupName
              .trim()
              .toLowerCase()
              .replace(/[^a-z0-9]/g, "_")
          : slugInteg + "_actions");

      let rawSlug = parsedDescriptor.type || name;
      if (isAdmin) {
        if (
          isNew ||
          !rawSlug ||
          rawSlug === "CUSTOM_MY_NODE" ||
          rawSlug === "CUSTOM_NODE"
        ) {
          const slug = name
            .trim()
            .toUpperCase()
            .replace(/[^A-Z0-9]/g, "_");
          const uniqueId = Math.random()
            .toString(36)
            .substring(2, 7)
            .toUpperCase();
          rawSlug = `${slug}_${uniqueId}`;
        } else {
          rawSlug = rawSlug.toUpperCase().replace(/[^A-Z0-9]/g, "_");
        }
        parsedDescriptor.isCustom = false;
        parsedDescriptor.rootCategoryId = rootCategory;
      } else {
        if (
          isNew ||
          !rawSlug ||
          rawSlug === "CUSTOM_MY_NODE" ||
          rawSlug === "CUSTOM_NODE"
        ) {
          const slug = name
            .trim()
            .toUpperCase()
            .replace(/[^A-Z0-9]/g, "_");
          const uniqueId = Math.random()
            .toString(36)
            .substring(2, 7)
            .toUpperCase();
          rawSlug = `CUSTOM_${slug}_${uniqueId}`;
        } else if (!rawSlug.startsWith("CUSTOM_")) {
          rawSlug = `CUSTOM_${rawSlug.toUpperCase().replace(/[^A-Z0-9]/g, "_")}`;
        }
        parsedDescriptor.isCustom = true;
        parsedDescriptor.rootCategoryId = "custom";
      }
      parsedDescriptor.type = rawSlug;
      parsedDescriptor.displayName = name;
      parsedDescriptor.integrationId = slugInteg;
      parsedDescriptor.groupId = slugGroup;
    } catch (e) {
      toast.error("JSON do Node Descriptor inválido");
      return;
    }

    if (type === "CODE") {
      try {
        const obj = JSON.parse(configJson);
        if (obj && typeof obj === "object" && typeof obj.code === "string") {
          parsedConfig = obj;
        } else {
          parsedConfig = { code: configJson };
        }
      } catch (e) {
        parsedConfig = { code: configJson };
      }
    } else {
      try {
        parsedConfig = JSON.parse(configJson);
      } catch (e) {
        toast.error("JSON da Configuração de Execução inválido");
        return;
      }
    }

    const payload = {
      name,
      type,
      descriptor: parsedDescriptor,
      execution_config: parsedConfig,
      integration_id: slugInteg,
      group_id: slugGroup,
    };

    if (isNew) {
      createMutation.mutate(payload, {
        onSuccess: (res: any) => {
          toast.success("Rascunho guardado com sucesso!");
          if (res?.id) {
            navigate({ to: "/custom-nodes/$id", params: { id: res.id } });
          }
        },
        onError: (err) => toast.error(`Erro ao criar node: ${err.message}`),
      });
    } else {
      updateMutation.mutate(
        { id: initialData!.id, data: payload },
        {
          onSuccess: () => {
            toast.success("Rascunho guardado com sucesso!");
          },
          onError: (err) =>
            toast.error(`Erro ao atualizar node: ${err.message}`),
        },
      );
    }
  };

  const handlePublish = async () => {
    if (isNew || !initialData?.id) {
      toast.error("Guarde primeiro o rascunho antes de publicar uma versão.");
      return;
    }
    try {
      await publishMutation.mutateAsync(initialData.id);
      toast.success("Nova versão publicada com sucesso!");
      navigate({ to: "/custom-nodes" });
    } catch (err: any) {
      toast.error(err?.message || "Erro ao publicar versão");
    }
  };

  return (
    <div className="flex flex-col h-full overflow-hidden bg-background">
      {/* Header Bar */}
      <div className="flex items-center justify-between p-4 border-b shrink-0 bg-card shadow-2xs">
        <div className="flex items-center gap-3">
          <Button
            variant="ghost"
            size="icon"
            onClick={() => navigate({ to: "/custom-nodes" })}
            className="size-8"
          >
            <ArrowLeftIcon className="size-4" />
          </Button>
          <div>
            <div className="flex items-center gap-2">
              <h1 className="text-base font-bold flex items-center gap-2">
                {isNew
                  ? isAdmin
                    ? "Criar Novo Nó Nativo"
                    : "Criar Novo Custom Node"
                  : `Editar: ${initialData?.name}`}
                <SparklesIcon className="size-4 text-primary" />
              </h1>
              {!isNew && initialData && (
                <div className="flex items-center gap-1.5 ml-2">
                  <Badge variant="secondary" className="text-[10px] font-mono">
                    Rascunho v{initialData.draft_version || 1}
                  </Badge>
                  {initialData.active_version &&
                  initialData.active_version > 0 ? (
                    <Badge className="bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border-emerald-500/30 text-[10px] font-mono">
                      Publicada v{initialData.active_version}
                    </Badge>
                  ) : (
                    <Badge
                      variant="outline"
                      className="text-amber-600 dark:text-amber-400 border-amber-500/30 text-[10px]"
                    >
                      Sem Versão Publicada
                    </Badge>
                  )}
                </div>
              )}
            </div>
            <p className="text-xs text-muted-foreground">
              Configure metadados, formulário visual e regras de execução.
            </p>
          </div>
        </div>

        <div className="flex items-center gap-3">
          {!isNew && initialData?.id && (
            <>
              <Button
                variant="outline"
                size="sm"
                onClick={() => setShowDeleteModal(true)}
                className="gap-1.5 text-xs h-9 text-destructive hover:bg-destructive/10 border-destructive/30"
              >
                <Trash2 className="size-3.5" />
                Eliminar
              </Button>

              <Button
                variant="outline"
                size="sm"
                onClick={() => setShowHistory(true)}
                className="gap-1.5 text-xs h-9"
              >
                <History className="size-3.5 text-muted-foreground" />
                Histórico
              </Button>
            </>
          )}

          <Button
            variant="secondary"
            size="sm"
            onClick={handlePublish}
            disabled={isNew || !initialData?.id || publishMutation.isPending}
            title={
              isNew
                ? "Guarde o rascunho primeiro para ativar a publicação"
                : "Publicar esta versão e voltar à listagem"
            }
            className="gap-1.5 text-xs h-9 text-emerald-600 dark:text-emerald-400 bg-emerald-500/10 hover:bg-emerald-500/20 border-emerald-500/20 disabled:opacity-50"
          >
            <Send className="size-3.5" />
            Publicar Versão
          </Button>

          <Button
            onClick={handleSave}
            disabled={createMutation.isPending || updateMutation.isPending}
            className="gap-2 text-xs h-9"
          >
            <SaveIcon className="size-4" />
            Guardar Rascunho
          </Button>
        </div>
      </div>

      {/* Main Split-Screen Content */}
      <div className="flex-1 overflow-hidden grid grid-cols-1 lg:grid-cols-12 gap-0">
        {/* Left Column: Form Builder & Editors */}
        <div className="lg:col-span-7 border-r overflow-y-auto p-5 space-y-5">
          {/* Metadata Card */}
          <Card className="border shadow-xs">
            <CardHeader className="p-4 border-b bg-muted/20">
              <CardTitle className="text-xs font-semibold uppercase tracking-wider text-muted-foreground flex items-center gap-2">
                <LayersIcon className="size-3.5 text-primary" />
                Configuração Básica & Categorização
              </CardTitle>
            </CardHeader>
            <CardContent className="p-4 space-y-4">
              {isAdmin && (
                <div className="space-y-1 p-3 bg-primary/5 rounded-lg border border-primary/20">
                  <Label className="text-xs font-semibold text-primary">
                    Categoria Raiz Nativa do Sistema (Nível 0)
                  </Label>
                  <Select
                    value={rootCategory}
                    onValueChange={(val: any) => {
                      setRootCategory(val);
                      handleUpdateDescriptorObj({ rootCategoryId: val });
                    }}
                  >
                    <SelectTrigger className="h-8 text-xs font-sans bg-card">
                      <SelectValue placeholder="Selecione a Categoria Raiz" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="action">
                        Action (Ação Nao-Gatilho)
                      </SelectItem>
                      <SelectItem value="app_trigger">
                        App Trigger (Gatilho de Aplicação)
                      </SelectItem>
                    </SelectContent>
                  </Select>
                  <p className="text-[10px] text-muted-foreground">
                    Modo Administrador: este nó será publicado como{" "}
                    <strong>Nó Nativo Global</strong> para todos os workspaces.
                  </p>
                </div>
              )}

              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1">
                  <Label className="text-xs font-medium">
                    Nome da Ação / Nó
                  </Label>
                  <Input
                    value={name}
                    onChange={(e) => handleNameChange(e.target.value)}
                    placeholder="Ex: Obter Repositório"
                    className="h-8 text-xs font-sans"
                  />
                </div>

                <div className="space-y-1">
                  <Label className="text-xs font-medium">
                    Ícone (Lucide ou SVG)
                  </Label>
                  <Input
                    value={descriptorObj.icon || "globe"}
                    onChange={(e) =>
                      handleUpdateDescriptorObj({ icon: e.target.value })
                    }
                    placeholder="Ex: globe, bot, zap ou /logos/gemini.svg"
                    className="h-8 text-xs font-sans"
                  />
                </div>
              </div>

              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1">
                  <Label className="text-xs font-medium">
                    Aplicação / Integração (Nível 1)
                  </Label>
                  <Input
                    value={integrationName}
                    onChange={(e) =>
                      handleIntegrationNameChange(e.target.value)
                    }
                    placeholder="Ex: GitHub Custom (ou deixe vazio para nó direto)"
                    className="h-8 text-xs font-sans"
                  />
                  <p className="text-[10px] text-muted-foreground">
                    Nós com o mesmo nome ficam agrupados na mesma app.
                  </p>
                </div>

                <div className="space-y-1">
                  <Label className="text-xs font-medium">
                    Subcategoria / Grupo de Ações (Nível 2)
                  </Label>
                  <Input
                    value={groupName}
                    onChange={(e) => handleGroupNameChange(e.target.value)}
                    placeholder="Ex: Repositórios, Utilizadores, etc."
                    className="h-8 text-xs font-sans"
                  />
                  <p className="text-[10px] text-muted-foreground">
                    Agrupa ações dentro da integração no Nível 2.
                  </p>
                </div>
              </div>

              <div className="space-y-1">
                <Label className="text-xs font-medium">Descrição</Label>
                <Input
                  value={descriptorObj.description || ""}
                  onChange={(e) =>
                    handleUpdateDescriptorObj({ description: e.target.value })
                  }
                  placeholder="Ex: Obtém detalhes de um repositório público do GitHub"
                  className="h-8 text-xs font-sans"
                />
              </div>

              {/* Execution Engine Selector */}
              <div className="space-y-1 pt-1">
                <Label className="text-xs font-medium">
                  Tipo de Execução Backend
                </Label>
                <div className="grid grid-cols-3 gap-2.5">
                  <div
                    className={`border rounded-lg p-2.5 cursor-pointer transition-all flex flex-col gap-1 ${
                      type === "HTTP"
                        ? "border-primary bg-primary/5 ring-1 ring-primary/20"
                        : "hover:border-border/80 bg-card"
                    }`}
                    onClick={() => setType("HTTP")}
                  >
                    <div className="font-semibold text-xs text-foreground">
                      HTTP Request
                    </div>
                    <div className="text-[10px] text-muted-foreground leading-tight">
                      Mapeia parâmetros do formulário para chamadas REST / API.
                    </div>
                  </div>

                  <div
                    className={`border rounded-lg p-2.5 cursor-pointer transition-all flex flex-col gap-1 ${
                      type === "CODE"
                        ? "border-primary bg-primary/5 ring-1 ring-primary/20"
                        : "hover:border-border/80 bg-card"
                    }`}
                    onClick={() => {
                      setType("CODE");
                      if (
                        !configJson ||
                        configJson.includes("url") ||
                        configJson.includes("script")
                      ) {
                        setConfigJson(
                          JSON.stringify(
                            {
                              code: `// Código JavaScript executado no Sandbox QuickJS\nconst inputData = $json.input || $json;\n\nreturn {\n  result: inputData,\n  status: "success"\n};`,
                            },
                            null,
                            2,
                          ),
                        );
                      }
                    }}
                  >
                    <div className="font-semibold text-xs text-foreground flex items-center justify-between">
                      <span>Código JS</span>
                      <Badge
                        variant="secondary"
                        className="text-[9px] px-1 py-0 uppercase"
                      >
                        JS
                      </Badge>
                    </div>
                    <div className="text-[10px] text-muted-foreground leading-tight">
                      Executa código JavaScript nativo com $json, $credentials e
                      $http.
                    </div>
                  </div>

                  <div
                    className={`border rounded-lg p-2.5 cursor-pointer transition-all flex flex-col gap-1 ${
                      type === "EXPR"
                        ? "border-primary bg-primary/5 ring-1 ring-primary/20"
                        : "hover:border-border/80 bg-card"
                    }`}
                    onClick={() => setType("EXPR")}
                  >
                    <div className="font-semibold text-xs text-foreground">
                      Expressão Go
                    </div>
                    <div className="text-[10px] text-muted-foreground leading-tight">
                      Executa um script de expressão Go simples em memória.
                    </div>
                  </div>
                </div>
              </div>
            </CardContent>
          </Card>

          {/* Form Builder & Code Tabs */}
          <Tabs
            value={activeTab}
            onValueChange={(val: any) => setActiveTab(val)}
            className="w-full"
          >
            <TabsList className="grid w-full grid-cols-3 h-9">
              <TabsTrigger value="visual" className="text-xs gap-1.5">
                <SlidersIcon className="size-3.5" />
                Visual Builder
              </TabsTrigger>
              <TabsTrigger value="json_descriptor" className="text-xs gap-1.5">
                <Code2Icon className="size-3.5" />
                Node Descriptor JSON
              </TabsTrigger>
              <TabsTrigger value="config" className="text-xs gap-1.5">
                <Code2Icon className="size-3.5" />
                Execution Config
              </TabsTrigger>
            </TabsList>

            <TabsContent value="visual" className="mt-4">
              <VisualPropertyBuilder
                properties={descriptorObj.properties || []}
                onChange={handlePropertiesChange}
              />
            </TabsContent>

            <TabsContent value="json_descriptor" className="mt-4">
              <Card
                className={
                  maximizedEditor === "descriptor"
                    ? "fixed inset-4 z-50 bg-background border shadow-2xl flex flex-col p-0 rounded-xl overflow-hidden"
                    : "border shadow-xs"
                }
              >
                <CardHeader className="p-3 border-b bg-muted/20 flex flex-row items-center justify-between">
                  <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">
                    Edição Direta do Node Descriptor (JSON)
                  </CardTitle>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    onClick={() =>
                      setMaximizedEditor((prev) =>
                        prev === "descriptor" ? null : "descriptor",
                      )
                    }
                    className="h-7 w-7"
                    title={
                      maximizedEditor === "descriptor"
                        ? "Minimizar Editor"
                        : "Maximizar Editor"
                    }
                  >
                    {maximizedEditor === "descriptor" ? (
                      <Minimize2 className="h-4 w-4" />
                    ) : (
                      <Maximize2 className="h-4 w-4" />
                    )}
                  </Button>
                </CardHeader>
                <CardContent className="p-0 flex-1 min-h-0">
                  <div
                    className={
                      maximizedEditor === "descriptor"
                        ? "h-full w-full"
                        : "h-[420px] overflow-hidden"
                    }
                  >
                    <Editor
                      height="100%"
                      defaultLanguage="json"
                      value={descriptorJson}
                      onChange={(value) =>
                        handleDescriptorJsonChange(value || "")
                      }
                      theme={monacoThemeName}
                      beforeMount={setupAutoyetuMonaco}
                      onMount={(editor, monaco) => {
                        monaco.languages.json.jsonDefaults.setDiagnosticsOptions(
                          {
                            validate: true,
                            schemas: [
                              {
                                uri: "http://autoyetu/node-descriptor-schema.json",
                                fileMatch: ["*"],
                                schema: NODE_DESCRIPTOR_SCHEMA,
                              },
                            ],
                          },
                        );
                      }}
                      options={{
                        ...COMMON_MONACO_OPTIONS,
                        minimap: { enabled: false },
                        formatOnPaste: true,
                      }}
                    />
                  </div>
                </CardContent>
              </Card>
            </TabsContent>

            <TabsContent value="config" className="mt-4">
              <Card
                className={
                  maximizedEditor === "config"
                    ? "fixed inset-4 z-50 bg-background border shadow-2xl flex flex-col p-0 rounded-xl overflow-hidden"
                    : "border shadow-xs"
                }
              >
                <CardHeader className="p-3 border-b bg-muted/20 flex flex-wrap items-center justify-between gap-2">
                  <div className="flex items-center gap-2">
                    <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">
                      Configuração de Execução Backend ({type})
                    </CardTitle>
                    <Badge
                      variant="outline"
                      className="text-[10px] uppercase font-mono"
                    >
                      IntelliSense Ativo
                    </Badge>
                  </div>

                  <div className="flex items-center gap-2">
                    <Select
                      onValueChange={(val: any) => {
                        if (val) handleApplyPreset(val);
                      }}
                    >
                      <SelectTrigger className="h-7 text-xs bg-card border-border/80 min-w-44">
                        <SelectValue placeholder="Carregar Modelo Pronto..." />
                      </SelectTrigger>
                      <SelectContent>
                        {(type === "CODE"
                          ? JS_EXECUTION_PRESETS
                          : EXECUTION_PRESETS
                        ).map((p) => (
                          <SelectItem
                            key={p.id}
                            value={p.id}
                            className="text-xs"
                          >
                            {p.name}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>

                    <Button
                      type="button"
                      variant="ghost"
                      size="icon"
                      onClick={() =>
                        setMaximizedEditor((prev) =>
                          prev === "config" ? null : "config",
                        )
                      }
                      className="h-7 w-7"
                      title={
                        maximizedEditor === "config"
                          ? "Minimizar Editor"
                          : "Maximizar Editor"
                      }
                    >
                      {maximizedEditor === "config" ? (
                        <Minimize2 className="h-4 w-4" />
                      ) : (
                        <Maximize2 className="h-4 w-4" />
                      )}
                    </Button>
                  </div>
                </CardHeader>

                {/* Quick-Insert Toolbar */}
                <div className="p-2 border-b bg-muted/10 flex flex-wrap items-center gap-1.5 text-xs">
                  <span className="text-[10px] font-semibold text-muted-foreground uppercase tracking-wider px-1">
                    Inserção Rápida:
                  </span>
                  {type === "CODE" ? (
                    <>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() => insertSnippet("$json.")}
                        className="h-6 text-[11px] px-2 bg-card hover:bg-accent text-primary font-mono"
                        title="Dados do Nó Anterior"
                      >
                        $json
                      </Button>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() => insertSnippet("$credentials.")}
                        className="h-6 text-[11px] px-2 bg-card hover:bg-accent text-primary font-mono"
                        title="Credencial Autenticada"
                      >
                        $credentials
                      </Button>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() =>
                          insertSnippet(
                            'await $http({\n  url: "https://api.example.com",\n  method: "GET",\n  headers: {\n    "Authorization": "Bearer " + $credentials.access_token\n  }\n});',
                          )
                        }
                        className="h-6 text-[11px] px-2 bg-amber-500/10 hover:bg-amber-500/20 text-amber-600 dark:text-amber-400 border-amber-500/30 font-semibold font-mono gap-1"
                        title="Requisição HTTP Nativa dentro do JS"
                      >
                        <Wand2Icon className="size-3" />
                        $http()
                      </Button>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() =>
                          insertSnippet("return {\n  result: $json.input\n};")
                        }
                        className="h-6 text-[11px] px-2 bg-card hover:bg-accent font-mono"
                        title="Retornar Objeto de Saída"
                      >
                        return
                      </Button>
                    </>
                  ) : (
                    <>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() => insertSnippet("base64UrlEncode()")}
                        className="h-6 text-[11px] px-2 bg-card hover:bg-accent font-mono"
                        title="Codificar Base64 URL-Safe"
                      >
                        base64UrlEncode()
                      </Button>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() =>
                          insertSnippet(
                            'sprintf("To: %s\\r\\nSubject: %s\\r\\n\\r\\n%s", $json.to, $json.subject, $json.body)',
                          )
                        }
                        className="h-6 text-[11px] px-2 bg-card hover:bg-accent font-mono"
                        title="Formatar String com Sprintf"
                      >
                        sprintf()
                      </Button>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() => insertSnippet("urlEncode()")}
                        className="h-6 text-[11px] px-2 bg-card hover:bg-accent font-mono"
                        title="Escapar URL"
                      >
                        urlEncode()
                      </Button>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() =>
                          insertSnippet("{{$credentials.access_token}}")
                        }
                        className="h-6 text-[11px] px-2 bg-card hover:bg-accent text-primary font-mono"
                        title="Token de Acesso da Credencial"
                      >
                        {"{{$credentials.access_token}}"}
                      </Button>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() => insertSnippet("{{$json.input}}")}
                        className="h-6 text-[11px] px-2 bg-card hover:bg-accent text-primary font-mono"
                        title="Entrada do Nó Anterior"
                      >
                        {"{{$json.input}}"}
                      </Button>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() =>
                          insertSnippet(
                            '{{base64UrlEncode (sprintf "To: %s\\r\\nSubject: %s\\r\\n\\r\\n%s" $json.to $json.subject $json.body)}}',
                          )
                        }
                        className="h-6 text-[11px] px-2 bg-amber-500/10 hover:bg-amber-500/20 text-amber-600 dark:text-amber-400 border-amber-500/30 font-semibold gap-1"
                        title="Mensagem Completa para API Gmail"
                      >
                        <Wand2Icon className="size-3" />
                        Gmail RFC 2822
                      </Button>
                    </>
                  )}
                </div>

                <CardContent className="p-0 flex-1 min-h-0">
                  <div
                    className={
                      maximizedEditor === "config"
                        ? "h-full w-full"
                        : "h-[420px] overflow-hidden"
                    }
                  >
                    <Editor
                      height="100%"
                      defaultLanguage={
                        type === "CODE"
                          ? "javascript"
                          : type === "EXPR"
                            ? "expr"
                            : "json"
                      }
                      language={
                        type === "CODE"
                          ? "javascript"
                          : type === "EXPR"
                            ? "expr"
                            : "json"
                      }
                      value={configJson}
                      onChange={(value) => setConfigJson(value || "")}
                      theme={monacoThemeName}
                      beforeMount={setupAutoyetuMonaco}
                      onMount={(editor, monaco) => {
                        configEditorRef.current = editor;
                        if (type === "CODE") {
                          registerJsTemplateIntellisense(monaco);
                          setupJsMonacoCompiler(monaco);
                        } else {
                          registerTemplateIntellisense(monaco);
                        }
                      }}
                      options={{
                        ...COMMON_MONACO_OPTIONS,
                        minimap: { enabled: false },
                        formatOnPaste: true,
                      }}
                    />
                  </div>
                </CardContent>
              </Card>
            </TabsContent>
          </Tabs>
        </div>

        {/* Right Column: Live Interactive Preview */}
        <div className="lg:col-span-5 bg-muted/10 p-5 border-l overflow-y-auto">
          <CustomNodePreview descriptor={descriptorObj} />
        </div>
      </div>

      {!isNew && initialData?.id && (
        <>
          <VersionHistoryDialog
            customNodeId={initialData.id}
            activeVersion={initialData.active_version}
            open={showHistory}
            onOpenChange={setShowHistory}
          />

          <AlertDialog open={showDeleteModal} onOpenChange={setShowDeleteModal}>
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>
                  {isAdmin
                    ? "Eliminar Nó Nativo?"
                    : "Eliminar Nó Personalizado?"}
                </AlertDialogTitle>
                <AlertDialogDescription>
                  Tem a certeza que deseja eliminar o nó{" "}
                  <strong>"{name}"</strong>?
                  <br />
                  <br />
                  Se este nó estiver em uso por workflows existentes, ele
                  deixará de estar disponível para novos workflows, mas os
                  workflows ativos continuarão a funcionar normalmente.
                </AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel>Cancelar</AlertDialogCancel>
                <AlertDialogAction
                  onClick={handleDeleteNode}
                  className="bg-destructive hover:bg-destructive/90 text-destructive-foreground"
                >
                  Eliminar Nó
                </AlertDialogAction>
              </AlertDialogFooter>
            </AlertDialogContent>
          </AlertDialog>
        </>
      )}
    </div>
  );
};
