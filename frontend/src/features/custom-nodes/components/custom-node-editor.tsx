import { useState } from "react";
import { useNavigate } from "@tanstack/react-router";
import { CustomNode, CustomNodeType } from "../types/custom-node.types";
import {
  useCreateCustomNode,
  useUpdateCustomNode,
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
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { usePublishCustomNodeVersion } from "../hooks/use-custom-nodes";
import { VersionHistoryDialog } from "./version-history-dialog";
import {
  NodeDescriptor,
  NodeProperty,
} from "@/features/editor/types/node-descriptor.types";
import Editor from "@monaco-editor/react";
import { setupAutoyetuMonaco, AUTOYETU_LIGHT_THEME_NAME, COMMON_MONACO_OPTIONS } from "@/lib/monaco-theme";
import { useAppTheme } from "@/lib/theme-store";
import { NODE_DESCRIPTOR_SCHEMA } from "../utils/descriptor-schema";
import { VisualPropertyBuilder } from "./visual-property-builder";
import { CustomNodePreview } from "./custom-node-preview";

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
  const { monacoThemeName } = useAppTheme();
  const [maximizedEditor, setMaximizedEditor] = useState<"descriptor" | "config" | null>(null);
  const [showHistory, setShowHistory] = useState(false);

  const [name, setName] = useState(initialData?.name || "");
  const [integrationName, setIntegrationName] = useState(
    initialData?.descriptor?.integrationId?.replace(/^custom_/, "") || "",
  );
  const [groupName, setGroupName] = useState(
    initialData?.descriptor?.groupId?.split("_").pop() || "",
  );
  const [type, setType] = useState<CustomNodeType>(initialData?.type || "HTTP");
  const [isPublic, setIsPublic] = useState(initialData?.is_public || false);
  const [activeTab, setActiveTab] = useState<
    "visual" | "json_descriptor" | "config"
  >("visual");

  const [descriptorObj, setDescriptorObj] = useState<NodeDescriptor>(
    initialData?.descriptor || DEFAULT_DESCRIPTOR,
  );

  const [descriptorJson, setDescriptorJson] = useState(
    JSON.stringify(initialData?.descriptor || DEFAULT_DESCRIPTOR, null, 2),
  );

  const [configJson, setConfigJson] = useState(
    JSON.stringify(
      initialData?.execution_config ||
        (type === "HTTP"
          ? {
              url: "https://api.example.com/data",
              method: "GET",
              headers: { "Content-Type": "application/json" },
            }
          : { script: 'output := {"result": $json.input * 2}' }),
      null,
      2,
    ),
  );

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

  // Sync Descriptor JSON -> Descriptor Object
  const handleDescriptorJsonChange = (jsonStr: string) => {
    setDescriptorJson(jsonStr);
    try {
      const parsed = JSON.parse(jsonStr);
      if (typeof parsed === "object" && parsed !== null) {
        setDescriptorObj(parsed);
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

    const slugInteg = integrationName.trim()
      ? "custom_" +
        integrationName
          .trim()
          .toLowerCase()
          .replace(/[^a-z0-9]/g, "_")
      : "custom_" +
        name
          .trim()
          .toLowerCase()
          .replace(/[^a-z0-9]/g, "_");

    const slugGroup = groupName.trim()
      ? slugInteg +
        "_" +
        groupName
          .trim()
          .toLowerCase()
          .replace(/[^a-z0-9]/g, "_")
      : slugInteg + "_actions";

    try {
      parsedDescriptor = JSON.parse(descriptorJson);
      let rawSlug = parsedDescriptor.type || name;
      if (isNew || !rawSlug || rawSlug === "CUSTOM_MY_NODE" || rawSlug === "CUSTOM_NODE") {
        const slug = name.trim().toUpperCase().replace(/[^A-Z0-9]/g, "_");
        const uniqueId = Math.random().toString(36).substring(2, 7).toUpperCase();
        rawSlug = `CUSTOM_${slug}_${uniqueId}`;
      } else if (!rawSlug.startsWith("CUSTOM_")) {
        rawSlug = `CUSTOM_${rawSlug.toUpperCase().replace(/[^A-Z0-9]/g, "_")}`;
      }
      parsedDescriptor.type = rawSlug;
      parsedDescriptor.isCustom = true;
      parsedDescriptor.rootCategoryId = "custom";
      parsedDescriptor.displayName = name;
      parsedDescriptor.integrationId = slugInteg;
      parsedDescriptor.groupId = slugGroup;
    } catch (e) {
      toast.error("JSON do Node Descriptor inválido");
      return;
    }

    try {
      parsedConfig = JSON.parse(configJson);
    } catch (e) {
      toast.error("JSON da Configuração de Execução inválido");
      return;
    }

    const payload = {
      name,
      type,
      is_public: isPublic,
      descriptor: parsedDescriptor,
      execution_config: parsedConfig,
      integration_id: slugInteg,
      group_id: slugGroup,
    };

    if (isNew) {
      createMutation.mutate(payload, {
        onSuccess: () => {
          toast.success("Custom node criado com sucesso!");
          navigate({ to: "/custom-nodes" });
        },
        onError: (err) => toast.error(`Erro ao criar node: ${err.message}`),
      });
    } else {
      updateMutation.mutate(
        { id: initialData!.id, data: payload },
        {
          onSuccess: () => {
            toast.success("Custom node guardado com sucesso!");
            navigate({ to: "/custom-nodes" });
          },
          onError: (err) =>
            toast.error(`Erro ao atualizar node: ${err.message}`),
        },
      );
    }
  };

  const handlePublish = async () => {
    if (isNew || !initialData?.id) {
      toast.error("Guarde primeiro o nó antes de publicar uma versão.");
      return;
    }
    try {
      await publishMutation.mutateAsync(initialData.id);
      toast.success("Nova versão publicada com sucesso!");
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
                  ? "Criar Novo Custom Node"
                  : `Editar: ${initialData?.name}`}
                <SparklesIcon className="size-4 text-primary" />
              </h1>
              {!isNew && initialData && (
                <div className="flex items-center gap-1.5 ml-2">
                  <Badge variant="secondary" className="text-[10px] font-mono">
                    Rascunho v{initialData.draft_version || 1}
                  </Badge>
                  {initialData.active_version && initialData.active_version > 0 ? (
                    <Badge className="bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border-emerald-500/30 text-[10px] font-mono">
                      Publicada v{initialData.active_version}
                    </Badge>
                  ) : (
                    <Badge variant="outline" className="text-amber-600 dark:text-amber-400 border-amber-500/30 text-[10px]">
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
          <div className="flex items-center gap-2 mr-2">
            <Label htmlFor="public-toggle" className="text-xs cursor-pointer">
              Público
            </Label>
            <Switch
              id="public-toggle"
              checked={isPublic}
              onCheckedChange={setIsPublic}
            />
          </div>

          {!isNew && initialData?.id && (
            <>
              <Button
                variant="outline"
                size="sm"
                onClick={() => setShowHistory(true)}
                className="gap-1.5 text-xs h-9"
              >
                <History className="size-3.5 text-muted-foreground" />
                Histórico
              </Button>

              <Button
                variant="secondary"
                size="sm"
                onClick={handlePublish}
                disabled={publishMutation.isPending}
                className="gap-1.5 text-xs h-9 text-emerald-600 dark:text-emerald-400 bg-emerald-500/10 hover:bg-emerald-500/20 border-emerald-500/20"
              >
                <Send className="size-3.5" />
                Publicar Versão
              </Button>
            </>
          )}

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
              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1">
                  <Label className="text-xs font-medium">
                    Nome da Ação / Nó
                  </Label>
                  <Input
                    value={name}
                    onChange={(e) => {
                      setName(e.target.value);
                      handleUpdateDescriptorObj({
                        displayName: e.target.value,
                      });
                    }}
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
                    onChange={(e) => setIntegrationName(e.target.value)}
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
                    onChange={(e) => setGroupName(e.target.value)}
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
                <div className="grid grid-cols-2 gap-3">
                  <div
                    className={`border rounded-lg p-3 cursor-pointer transition-all flex flex-col gap-1 ${
                      type === "HTTP"
                        ? "border-primary bg-primary/5 ring-1 ring-primary/20"
                        : "hover:border-border/80 bg-card"
                    }`}
                    onClick={() => setType("HTTP")}
                  >
                    <div className="font-semibold text-xs text-foreground">
                      HTTP Request
                    </div>
                    <div className="text-[11px] text-muted-foreground">
                      Mapeia parâmetros do formulário para chamadas REST / API.
                    </div>
                  </div>
                  <div
                    className={`border rounded-lg p-3 cursor-pointer transition-all flex flex-col gap-1 ${
                      type === "EXPR"
                        ? "border-primary bg-primary/5 ring-1 ring-primary/20"
                        : "hover:border-border/80 bg-card"
                    }`}
                    onClick={() => setType("EXPR")}
                  >
                    <div className="font-semibold text-xs text-foreground">
                      Expressão Go (expr)
                    </div>
                    <div className="text-[11px] text-muted-foreground">
                      Executa um script de expressão Go em memória.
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
                <CardHeader className="p-3 border-b bg-muted/20 flex flex-row items-center justify-between">
                  <CardTitle className="text-xs font-semibold text-muted-foreground uppercase">
                    Configuração de Execução Backend ({type})
                  </CardTitle>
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
                </CardHeader>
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
                      defaultLanguage={type === "EXPR" ? "expr" : "json"}
                      value={configJson}
                      onChange={(value) => setConfigJson(value || "")}
                      theme={monacoThemeName}
                      beforeMount={setupAutoyetuMonaco}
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
        <VersionHistoryDialog
          customNodeId={initialData.id}
          activeVersion={initialData.active_version}
          open={showHistory}
          onOpenChange={setShowHistory}
        />
      )}
    </div>
  );
};
