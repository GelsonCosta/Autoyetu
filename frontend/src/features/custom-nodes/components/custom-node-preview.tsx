import { NodeDescriptor } from "@/features/editor/types/node-descriptor.types";
import { DynamicNodeForm } from "@/features/editor/components/dynamic-node-form";
import { NodeIcon } from "@/features/editor/components/node-icon-helper";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { EyeIcon } from "lucide-react";

interface CustomNodePreviewProps {
  descriptor: NodeDescriptor;
}

export function CustomNodePreview({ descriptor }: CustomNodePreviewProps) {
  return (
    <div className="space-y-4 h-full flex flex-col">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-2">
          <EyeIcon className="size-4 text-primary" />
          <h3 className="text-sm font-semibold text-foreground">Pré-visualização em Tempo Real</h3>
        </div>
        <Badge variant="outline" className="text-[10px] uppercase font-mono">
          Live Preview
        </Badge>
      </div>

      <div className="space-y-4 flex-1 overflow-y-auto pr-1">
        {/* 1. Canvas Card Mockup */}
        <Card className="border shadow-xs bg-card overflow-hidden">
          <CardHeader className="p-3 bg-muted/20 border-b flex flex-row items-center justify-between space-y-0">
            <span className="text-xs font-semibold text-muted-foreground uppercase tracking-wider">
              No Canvas de Workflow
            </span>
            <span className="text-[11px] text-muted-foreground font-mono">
              v{descriptor.version || 1}
            </span>
          </CardHeader>
          <CardContent className="p-4 flex items-center gap-3">
            <div className="p-2.5 rounded-lg bg-primary/10 border border-primary/20 shrink-0">
              <NodeIcon icon={descriptor.icon || "globe"} className="size-5 text-primary" />
            </div>
            <div className="min-w-0 flex-1">
              <h4 className="font-semibold text-sm text-foreground truncate">
                {descriptor.displayName || "Custom Node"}
              </h4>
              <p className="text-xs text-muted-foreground line-clamp-1">
                {descriptor.description || "Sem descrição..."}
              </p>
            </div>
          </CardContent>
        </Card>

        {/* 2. Interactive Form Preview */}
        <Card className="border shadow-xs bg-card flex-1">
          <CardHeader className="p-3 bg-muted/20 border-b">
            <CardTitle className="text-xs font-semibold text-muted-foreground uppercase tracking-wider">
              Painel de Propriedades (Formulário)
            </CardTitle>
          </CardHeader>
          <CardContent className="p-4">
            {descriptor.properties && descriptor.properties.length > 0 ? (
              <DynamicNodeForm
                descriptor={descriptor}
                values={descriptor.defaults || {}}
                onChange={() => {}}
                onExecute={() => {}}
                isExecuting={false}
              />
            ) : (
              <div className="p-6 text-center text-xs text-muted-foreground border border-dashed rounded-lg">
                Adicione propriedades visualmente ou via JSON para ver o formulário a ser gerado.
              </div>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
