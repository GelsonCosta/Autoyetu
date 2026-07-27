"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { CustomNode, CustomNodeType } from "../types/custom-node.types";
import { useCreateCustomNode, useUpdateCustomNode } from "../hooks/use-custom-nodes";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { toast } from "sonner";
import { ArrowLeftIcon, SaveIcon } from "lucide-react";
import { NodeDescriptor } from "@/features/editor/types/node-descriptor.types";
import Editor from "@monaco-editor/react";

interface CustomNodeEditorProps {
  initialData?: CustomNode;
  isNew?: boolean;
}

const DEFAULT_DESCRIPTOR: NodeDescriptor = {
  type: "CUSTOM_NODE",
  displayName: "My Custom Node",
  description: "A custom integration",
  icon: "globe",
  category: "action",
  version: 1,
  inputs: [{ name: "main", type: "main" }],
  outputs: [{ name: "main", type: "main" }],
  credentials: [],
  properties: [],
  defaults: {},
};

export const CustomNodeEditor = ({ initialData, isNew = false }: CustomNodeEditorProps) => {
  const router = useRouter();
  const createMutation = useCreateCustomNode();
  const updateMutation = useUpdateCustomNode();

  const [name, setName] = useState(initialData?.name || "");
  const [type, setType] = useState<CustomNodeType>(initialData?.type || "HTTP");
  const [isPublic, setIsPublic] = useState(initialData?.is_public || false);
  
  // JSON state for raw editing of descriptor and config for now
  // In a full visual builder, these would be managed by a drag&drop UI
  const [descriptorJson, setDescriptorJson] = useState(
    JSON.stringify(initialData?.descriptor || DEFAULT_DESCRIPTOR, null, 2)
  );
  
  const [configJson, setConfigJson] = useState(
    JSON.stringify(initialData?.execution_config || { url: "https://api.example.com", method: "GET" }, null, 2)
  );

  const handleSave = () => {
    if (!name) {
      toast.error("O nome é obrigatório");
      return;
    }

    let parsedDescriptor, parsedConfig;
    try {
      parsedDescriptor = JSON.parse(descriptorJson);
      // Ensure type matches for registry uniqueness
      if (isNew && parsedDescriptor.type === "CUSTOM_NODE") {
        parsedDescriptor.type = `CUSTOM_${name.toUpperCase().replace(/\s+/g, "_")}`;
      }
    } catch (e) {
      toast.error("Descriptor JSON inválido");
      return;
    }

    try {
      parsedConfig = JSON.parse(configJson);
    } catch (e) {
      toast.error("Execution Config JSON inválido");
      return;
    }

    const payload = {
      name,
      type,
      is_public: isPublic,
      descriptor: parsedDescriptor,
      execution_config: parsedConfig,
    };

    if (isNew) {
      createMutation.mutate(payload, {
        onSuccess: () => {
          toast.success("Custom node criado com sucesso");
          router.push("/custom-nodes");
        },
        onError: (err) => toast.error(`Erro: ${err.message}`),
      });
    } else {
      updateMutation.mutate(
        { id: initialData!.id, data: payload },
        {
          onSuccess: () => {
            toast.success("Custom node guardado com sucesso");
            router.push("/custom-nodes");
          },
          onError: (err) => toast.error(`Erro: ${err.message}`),
        }
      );
    }
  };

  return (
    <div className="flex flex-col h-full overflow-hidden bg-background">
      <div className="flex items-center justify-between p-4 border-b shrink-0 bg-card">
        <div className="flex items-center gap-4">
          <Button variant="ghost" size="icon" onClick={() => router.push("/custom-nodes")}>
            <ArrowLeftIcon size={18} />
          </Button>
          <h1 className="text-xl font-semibold">
            {isNew ? "Novo Custom Node" : `Editar ${initialData?.name}`}
          </h1>
        </div>
        <div className="flex items-center gap-4">
          <div className="flex items-center gap-2">
            <Label htmlFor="public-toggle" className="text-sm">Público</Label>
            <Switch id="public-toggle" checked={isPublic} onCheckedChange={setIsPublic} />
          </div>
          <Button onClick={handleSave} disabled={createMutation.isPending || updateMutation.isPending} className="gap-2">
            <SaveIcon size={16} />
            Guardar
          </Button>
        </div>
      </div>

      <div className="flex-1 overflow-auto p-6">
        <div className="max-w-5xl mx-auto space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>Detalhes Básicos</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-2">
                <Label>Nome da Integração</Label>
                <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="Ex: GitHub Get Repo" />
              </div>
              <div className="space-y-2">
                <Label>Tipo de Execução</Label>
                <div className="flex gap-4">
                  <div
                    className={`border rounded-lg p-4 cursor-pointer flex-1 flex flex-col gap-1 ${type === "HTTP" ? "border-primary bg-primary/5" : "hover:border-primary/50"}`}
                    onClick={() => setType("HTTP")}
                  >
                    <div className="font-semibold text-sm">HTTP Request</div>
                    <div className="text-xs text-muted-foreground">Mapeia propriedades para uma chamada API.</div>
                  </div>
                  <div
                    className={`border rounded-lg p-4 cursor-pointer flex-1 flex flex-col gap-1 ${type === "EXPR" ? "border-primary bg-primary/5" : "hover:border-primary/50"}`}
                    onClick={() => setType("EXPR")}
                  >
                    <div className="font-semibold text-sm">Expressão Go (expr)</div>
                    <div className="text-xs text-muted-foreground">Executa script expr para transformação.</div>
                  </div>
                </div>
              </div>
            </CardContent>
          </Card>

          <Tabs defaultValue="descriptor" className="w-full">
            <TabsList className="grid w-full grid-cols-2">
              <TabsTrigger value="descriptor">Node Descriptor (UI)</TabsTrigger>
              <TabsTrigger value="config">Execution Config</TabsTrigger>
            </TabsList>
            
            <TabsContent value="descriptor" className="mt-4">
              <Card>
                <CardHeader>
                  <CardTitle className="text-base">Configuração do Formulário</CardTitle>
                  <p className="text-sm text-muted-foreground">
                    Defina como este nó aparece no editor visual (JSON format).
                  </p>
                </CardHeader>
                <CardContent>
                  <div className="h-[400px] border rounded-md overflow-hidden">
                    <Editor
                      height="100%"
                      defaultLanguage="json"
                      value={descriptorJson}
                      onChange={(value) => setDescriptorJson(value || "")}
                      theme="vs-dark"
                      options={{ minimap: { enabled: false }, formatOnPaste: true }}
                    />
                  </div>
                </CardContent>
              </Card>
            </TabsContent>
            
            <TabsContent value="config" className="mt-4">
              <Card>
                <CardHeader>
                  <CardTitle className="text-base">Configuração Base</CardTitle>
                  <p className="text-sm text-muted-foreground">
                    {type === "HTTP" 
                      ? "Variáveis base para o HTTP request (fundidas com o input do utilizador)." 
                      : "Script de expressão a executar."}
                  </p>
                </CardHeader>
                <CardContent>
                  <div className="h-[400px] border rounded-md overflow-hidden">
                    <Editor
                      height="100%"
                      defaultLanguage="json"
                      value={configJson}
                      onChange={(value) => setConfigJson(value || "")}
                      theme="vs-dark"
                      options={{ minimap: { enabled: false }, formatOnPaste: true }}
                    />
                  </div>
                </CardContent>
              </Card>
            </TabsContent>
          </Tabs>
        </div>
      </div>
    </div>
  );
};
