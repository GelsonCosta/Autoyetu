import { useState } from "react";
import { NodeProperty, OptionValue } from "@/features/editor/types/node-descriptor.types";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Card, CardContent } from "@/components/ui/card";
import { PlusIcon, Trash2Icon, GripVerticalIcon, Settings2Icon } from "lucide-react";

interface VisualPropertyBuilderProps {
  properties: NodeProperty[];
  onChange: (properties: NodeProperty[]) => void;
}

export function VisualPropertyBuilder({ properties, onChange }: VisualPropertyBuilderProps) {
  const [editingIdx, setEditingIdx] = useState<number | null>(null);

  const handleAddProperty = () => {
    const newProp: NodeProperty = {
      displayName: `Campo ${properties.length + 1}`,
      name: `field_${properties.length + 1}`,
      type: "string",
      required: false,
      placeholder: "",
      description: "",
      group: "parameter",
    };
    const updated = [...properties, newProp];
    onChange(updated);
    setEditingIdx(updated.length - 1);
  };

  const handleRemoveProperty = (idx: number) => {
    const updated = properties.filter((_, i) => i !== idx);
    onChange(updated);
    if (editingIdx === idx) setEditingIdx(null);
    else if (editingIdx !== null && editingIdx > idx) setEditingIdx(editingIdx - 1);
  };

  const handleUpdateProperty = (idx: number, patch: Partial<NodeProperty>) => {
    const updated = properties.map((p, i) => (i === idx ? { ...p, ...patch } : p));
    onChange(updated);
  };

  const handleAddOption = (propIdx: number) => {
    const currentOptions = properties[propIdx].options || [];
    const newOption: OptionValue = {
      name: `Opção ${currentOptions.length + 1}`,
      value: `option_${currentOptions.length + 1}`,
    };
    handleUpdateProperty(propIdx, { options: [...currentOptions, newOption] });
  };

  const handleUpdateOption = (propIdx: number, optIdx: number, patch: Partial<OptionValue>) => {
    const currentOptions = [...(properties[propIdx].options || [])];
    currentOptions[optIdx] = { ...currentOptions[optIdx], ...patch };
    handleUpdateProperty(propIdx, { options: currentOptions });
  };

  const handleRemoveOption = (propIdx: number, optIdx: number) => {
    const currentOptions = (properties[propIdx].options || []).filter((_, i) => i !== optIdx);
    handleUpdateProperty(propIdx, { options: currentOptions });
  };

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h3 className="text-sm font-semibold text-foreground">Campos & Parâmetros do Nó</h3>
          <p className="text-xs text-muted-foreground">Configure os campos visuais que serão exibidos no formulário do nó.</p>
        </div>
        <Button onClick={handleAddProperty} size="sm" className="gap-1.5 text-xs">
          <PlusIcon className="size-3.5" />
          Adicionar Campo
        </Button>
      </div>

      {properties.length === 0 ? (
        <div className="p-8 border rounded-lg text-center space-y-2 bg-muted/10">
          <p className="text-sm text-muted-foreground">Nenhum campo configurado ainda.</p>
          <Button onClick={handleAddProperty} variant="outline" size="sm" className="gap-1 text-xs">
            <PlusIcon className="size-3.5" />
            Adicionar o primeiro campo
          </Button>
        </div>
      ) : (
        <div className="space-y-3">
          {properties.map((prop, idx) => {
            const isEditing = editingIdx === idx;
            return (
              <Card key={idx} className={`border transition-all ${isEditing ? "border-primary ring-1 ring-primary/20" : "hover:border-border/80"}`}>
                <CardContent className="p-3 space-y-3">
                  <div className="flex items-center justify-between gap-2">
                    <div className="flex items-center gap-2 min-w-0 flex-1">
                      <GripVerticalIcon className="size-4 text-muted-foreground shrink-0 cursor-grab" />
                      <span className="font-semibold text-sm truncate">{prop.displayName || "Campo sem nome"}</span>
                      <code className="text-[11px] bg-muted px-1.5 py-0.5 rounded text-muted-foreground font-mono truncate">
                        {prop.name}
                      </code>
                      <span className="text-[10px] uppercase font-mono px-2 py-0.5 rounded bg-primary/10 text-primary shrink-0">
                        {prop.type}
                      </span>
                    </div>

                    <div className="flex items-center gap-1 shrink-0">
                      <Button
                        variant={isEditing ? "secondary" : "ghost"}
                        size="icon"
                        className="size-8"
                        onClick={() => setEditingIdx(isEditing ? null : idx)}
                      >
                        <Settings2Icon className="size-4" />
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon"
                        className="size-8 text-destructive hover:text-destructive hover:bg-destructive/10"
                        onClick={() => handleRemoveProperty(idx)}
                      >
                        <Trash2Icon className="size-4" />
                      </Button>
                    </div>
                  </div>

                  {/* Expanded Property Detail Editor */}
                  {isEditing && (
                    <div className="pt-3 border-t space-y-3 animate-in fade-in duration-200">
                      <div className="grid grid-cols-2 gap-3">
                        <div className="space-y-1">
                          <Label className="text-xs">Rótulo Visual (displayName)</Label>
                          <Input
                            className="h-8 text-xs font-sans"
                            value={prop.displayName}
                            onChange={(e) => handleUpdateProperty(idx, { displayName: e.target.value })}
                            placeholder="Ex: Token de Acesso"
                          />
                        </div>
                        <div className="space-y-1">
                          <Label className="text-xs">Chave do Parâmetro (name)</Label>
                          <Input
                            className="h-8 text-xs font-mono"
                            value={prop.name}
                            onChange={(e) => handleUpdateProperty(idx, { name: e.target.value })}
                            placeholder="Ex: accessToken"
                          />
                        </div>
                      </div>

                      <div className="grid grid-cols-2 gap-3">
                        <div className="space-y-1">
                          <Label className="text-xs">Tipo de Dados</Label>
                          <Select
                            value={prop.type}
                            onValueChange={(val: any) => {
                              // The executors look the credential up under the literal key
                              // "credentialId" (see http_request.go / custom_code.go), so a field
                              // named anything else renders, saves, and is then silently ignored at
                              // run time. Naming it here is the only place the user can get it wrong.
                              const patch: Partial<NodeProperty> =
                                val === "credential" && !prop.name.toLowerCase().includes("credential")
                                  ? { type: val, name: "credentialId" }
                                  : { type: val };
                              handleUpdateProperty(idx, patch);
                            }}
                          >
                            <SelectTrigger className="h-8 text-xs">
                              <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                              <SelectItem value="string">Texto (string)</SelectItem>
                              <SelectItem value="number">Número (number)</SelectItem>
                              <SelectItem value="boolean">Boleano (boolean)</SelectItem>
                              <SelectItem value="options">Lista de Opções (options)</SelectItem>
                              <SelectItem value="json">Objeto JSON (json)</SelectItem>
                              <SelectItem value="keyValuePairs">Chave/Valor (keyValuePairs)</SelectItem>
                              <SelectItem value="collection">Coleção (collection)</SelectItem>
                              {/* These two are rendered by DynamicNodeForm but were missing here, so
                                  the only way to declare them was to hand-edit the descriptor JSON —
                                  and the JSON schema went as far as rejecting them. */}
                              <SelectItem value="credential">Credencial do Workspace</SelectItem>
                              <SelectItem value="resourceLocator">Recurso Externo (resourceLocator)</SelectItem>
                            </SelectContent>
                          </Select>
                        </div>

                        <div className="space-y-1">
                          <Label className="text-xs">Aba / Grupo</Label>
                          <Select
                            value={prop.group || "parameter"}
                            onValueChange={(val: any) => handleUpdateProperty(idx, { group: val })}
                          >
                            <SelectTrigger className="h-8 text-xs">
                              <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                              <SelectItem value="parameter">Parâmetro Principal</SelectItem>
                              <SelectItem value="setting">Definições / Config</SelectItem>
                            </SelectContent>
                          </Select>
                        </div>
                      </div>

                      <div className="space-y-1">
                        <Label className="text-xs">Texto de Ajuda (description)</Label>
                        <Input
                          className="h-8 text-xs font-sans"
                          value={prop.description || ""}
                          onChange={(e) => handleUpdateProperty(idx, { description: e.target.value })}
                          placeholder="Ex: Introduza o token fornecido pela API"
                        />
                      </div>

                      <div className="flex items-center gap-6 pt-1">
                        <div className="flex items-center gap-2">
                          <Switch
                            id={`req-${idx}`}
                            checked={!!prop.required}
                            onCheckedChange={(checked) => handleUpdateProperty(idx, { required: checked })}
                          />
                          <Label htmlFor={`req-${idx}`} className="text-xs cursor-pointer">Campo Obrigatório</Label>
                        </div>
                      </div>

                      {/* Options Editor for type="options" */}
                      {prop.type === "options" && (
                        <div className="pt-2 border-t space-y-2">
                          <div className="flex items-center justify-between">
                            <Label className="text-xs font-semibold">Opções do Dropdown</Label>
                            <Button
                              type="button"
                              variant="outline"
                              size="sm"
                              className="h-7 text-[11px] gap-1"
                              onClick={() => handleAddOption(idx)}
                            >
                              <PlusIcon className="size-3" />
                              Nova Opção
                            </Button>
                          </div>

                          <div className="space-y-1.5">
                            {(prop.options || []).map((opt, optIdx) => (
                              <div key={optIdx} className="flex items-center gap-2">
                                <Input
                                  className="h-7 text-xs font-sans flex-1"
                                  placeholder="Nome visual"
                                  value={opt.name}
                                  onChange={(e) => handleUpdateOption(idx, optIdx, { name: e.target.value })}
                                />
                                <Input
                                  className="h-7 text-xs font-mono flex-1"
                                  placeholder="Valor"
                                  value={String(opt.value)}
                                  onChange={(e) => handleUpdateOption(idx, optIdx, { value: e.target.value })}
                                />
                                <Button
                                  type="button"
                                  variant="ghost"
                                  size="icon"
                                  className="size-7 text-destructive"
                                  onClick={() => handleRemoveOption(idx, optIdx)}
                                >
                                  <Trash2Icon className="size-3.5" />
                                </Button>
                              </div>
                            ))}
                          </div>
                        </div>
                      )}
                    </div>
                  )}
                </CardContent>
              </Card>
            );
          })}
        </div>
      )}
    </div>
  );
}
