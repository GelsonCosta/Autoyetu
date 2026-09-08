"use client";

import { useMemo, useState } from "react";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Badge } from "@/components/ui/badge";
import {
  Plus,
  Search,
  Type,
  Hash,
  ToggleLeft,
  Braces,
  List,
  Sparkles,
  Clock,
  Globe,
  Database,
} from "lucide-react";

interface FlattenedField {
  path: string;
  tag: string;
  value: any;
  type: string;
  source: "input" | "env" | "helper";
}

interface DataPillPickerProps {
  inputData?: any;
  onSelect: (tag: string) => void;
  trigger?: React.ReactNode;
}

function extractFields(data: any, prefix = ""): FlattenedField[] {
  if (data === null || data === undefined) return [];

  const fields: FlattenedField[] = [];

  // Se o dado for um array de itens (muito comum no n8n)
  if (Array.isArray(data)) {
    if (data.length > 0 && typeof data[0] === "object" && data[0] !== null) {
      // Extrai campos do primeiro item como referência
      return extractFields(data[0], prefix ? `${prefix}[0]` : "items[0]");
    }
    return [
      {
        path: prefix || "items",
        tag: `{{ $json.${prefix || "items"} }}`,
        value: `Array (${data.length} itens)`,
        type: "array",
        source: "input",
      },
    ];
  }

  if (typeof data !== "object") {
    return [
      {
        path: prefix || "valor",
        tag: `{{ $json.${prefix || "valor"} }}`,
        value: String(data),
        type: typeof data,
        source: "input",
      },
    ];
  }

  // Objeto
  for (const [key, val] of Object.entries(data)) {
    if (key.startsWith("__")) continue; // Ignora metadados internos do motor

    const currentPath = prefix ? `${prefix}.${key}` : key;
    const tag = `{{ $json.${currentPath} }}`;

    if (val === null) {
      fields.push({ path: currentPath, tag, value: "null", type: "null", source: "input" });
    } else if (Array.isArray(val)) {
      fields.push({
        path: currentPath,
        tag,
        value: `Array[${val.length}]`,
        type: "array",
        source: "input",
      });
      // Se for array de objetos, também oferece o primeiro elemento
      if (val.length > 0 && typeof val[0] === "object" && val[0] !== null) {
        fields.push(...extractFields(val[0], `${currentPath}[0]`));
      }
    } else if (typeof val === "object") {
      fields.push({
        path: currentPath,
        tag,
        value: "{ ... }",
        type: "object",
        source: "input",
      });
      fields.push(...extractFields(val, currentPath));
    } else {
      fields.push({
        path: currentPath,
        tag,
        value: String(val),
        type: typeof val,
        source: "input",
      });
    }
  }

  return fields;
}

export function DataPillPicker({
  inputData,
  onSelect,
  trigger,
}: DataPillPickerProps) {
  const [open, setOpen] = useState(false);
  const [search, setSearch] = useState("");
  const [activeTab, setActiveTab] = useState<"input" | "helpers">("input");

  const inputFields = useMemo(() => {
    return extractFields(inputData);
  }, [inputData]);

  const helperFields: FlattenedField[] = [
    {
      path: "$now",
      tag: "{{ $now }}",
      value: "Data e hora atual ISO (ex: 2026-09-08T...)",
      type: "string",
      source: "helper",
    },
    {
      path: "$today",
      tag: "{{ $today }}",
      value: "Data de hoje (AAAA-MM-DD)",
      type: "string",
      source: "helper",
    },
    {
      path: "$execution.id",
      tag: "{{ $execution.id }}",
      value: "ID único da execução atual",
      type: "string",
      source: "helper",
    },
    {
      path: "$env.WEBHOOK_URL",
      tag: "{{ $env.WEBHOOK_URL }}",
      value: "URL base configurada do ambiente",
      type: "string",
      source: "helper",
    },
  ];

  const filteredFields = useMemo(() => {
    const list = activeTab === "input" ? inputFields : helperFields;
    if (!search.trim()) return list;
    const q = search.toLowerCase();
    return list.filter(
      (f) =>
        f.path.toLowerCase().includes(q) ||
        String(f.value).toLowerCase().includes(q) ||
        f.type.toLowerCase().includes(q)
    );
  }, [inputFields, helperFields, activeTab, search]);

  const renderTypeIcon = (type: string) => {
    switch (type) {
      case "number":
        return <Hash className="w-3.5 h-3.5 text-blue-500 shrink-0" />;
      case "boolean":
        return <ToggleLeft className="w-3.5 h-3.5 text-purple-500 shrink-0" />;
      case "array":
        return <List className="w-3.5 h-3.5 text-amber-500 shrink-0" />;
      case "object":
        return <Braces className="w-3.5 h-3.5 text-indigo-500 shrink-0" />;
      default:
        return <Type className="w-3.5 h-3.5 text-emerald-500 shrink-0" />;
    }
  };

  const handleFieldClick = (tag: string) => {
    onSelect(tag);
    setOpen(false);
  };

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger
        className="inline-flex items-center h-6 px-1.5 text-[11px] font-semibold text-primary hover:bg-primary/10 gap-1 rounded-md transition-colors cursor-pointer border border-transparent hover:border-primary/20"
        title="Inserir dado do nó anterior"
      >
        {trigger ? (
          trigger
        ) : (
          <>
            <Plus className="w-3 h-3" />
            <span>Dado</span>
          </>
        )}
      </PopoverTrigger>

      <PopoverContent
        align="end"
        side="bottom"
        className="w-80 p-0 shadow-xl border border-border/80 bg-popover/95 backdrop-blur-md rounded-xl overflow-hidden"
      >
        {/* Header do Seletor */}
        <div className="p-3 border-b bg-muted/20 space-y-2">
          <div className="flex items-center justify-between">
            <span className="text-xs font-bold text-foreground flex items-center gap-1.5">
              <Database className="w-3.5 h-3.5 text-primary" />
              Inserir Dados Disponíveis
            </span>
            <span className="text-[10px] text-muted-foreground font-mono">
              {inputFields.length} campo{inputFields.length !== 1 ? "s" : ""}
            </span>
          </div>

          <div className="relative">
            <Search className="w-3.5 h-3.5 absolute left-2.5 top-2.5 text-muted-foreground" />
            <Input
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="Pesquisar campo ou valor..."
              className="h-8 pl-8 text-xs bg-background/80 border-input/60 rounded-lg"
              autoFocus
            />
          </div>

          {/* Abas */}
          <div className="flex items-center gap-1 pt-1">
            <button
              type="button"
              onClick={() => setActiveTab("input")}
              className={`text-[11px] font-semibold px-2.5 py-0.5 rounded-full transition-colors ${
                activeTab === "input"
                  ? "bg-primary text-primary-foreground"
                  : "bg-muted text-muted-foreground hover:text-foreground"
              }`}
            >
              Nó Anterior ({inputFields.length})
            </button>
            <button
              type="button"
              onClick={() => setActiveTab("helpers")}
              className={`text-[11px] font-semibold px-2.5 py-0.5 rounded-full transition-colors ${
                activeTab === "helpers"
                  ? "bg-primary text-primary-foreground"
                  : "bg-muted text-muted-foreground hover:text-foreground"
              }`}
            >
              Variáveis / Funções
            </button>
          </div>
        </div>

        {/* Lista de Campos com Prévia de Valores Reais */}
        <div className="max-h-64 overflow-y-auto p-1.5 space-y-1">
          {filteredFields.length === 0 ? (
            <div className="p-6 text-center text-xs text-muted-foreground">
              {activeTab === "input" && inputFields.length === 0 ? (
                <div className="space-y-1">
                  <p className="font-semibold text-foreground">Sem dados do nó anterior</p>
                  <p className="text-[11px] opacity-80">
                    Execute os passos anteriores para carregar valores reais de exemplo.
                  </p>
                </div>
              ) : (
                "Nenhum campo encontrado para a busca."
              )}
            </div>
          ) : (
            filteredFields.map((field) => (
              <button
                key={field.path}
                type="button"
                onClick={() => handleFieldClick(field.tag)}
                className="w-full text-left p-2 rounded-lg hover:bg-primary/10 transition-colors flex items-center justify-between gap-2 group"
              >
                <div className="min-w-0 flex-1">
                  <div className="flex items-center gap-1.5">
                    {renderTypeIcon(field.type)}
                    <span className="font-mono text-xs font-semibold text-foreground truncate group-hover:text-primary">
                      {field.path}
                    </span>
                  </div>
                  <p className="text-[11px] text-muted-foreground truncate pl-5 mt-0.5 font-sans">
                    Ex:{" "}
                    <span className="text-foreground/90 font-mono font-medium">
                      {String(field.value)}
                    </span>
                  </p>
                </div>

                <Badge
                  variant="outline"
                  className="text-[10px] font-mono shrink-0 opacity-80 group-hover:opacity-100 group-hover:border-primary/40 group-hover:bg-primary/5"
                >
                  {field.type}
                </Badge>
              </button>
            ))
          )}
        </div>
      </PopoverContent>
    </Popover>
  );
}
