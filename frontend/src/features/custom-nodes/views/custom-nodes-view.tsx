import { useCustomNodes } from "@/features/custom-nodes/hooks/use-custom-nodes";
import { Link } from "@tanstack/react-router";
import { Button } from "@/components/ui/button";
import { Plus, Code2 } from "lucide-react";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { useDocumentTitle } from "@/hooks/use-document-title";

export function CustomNodesView() {
  useDocumentTitle("Nós Personalizados");
  const { data: customNodes = [], isLoading } = useCustomNodes();

  return (
    <div className="p-4 md:p-8 max-w-6xl mx-auto w-full overflow-y-auto flex-1 space-y-6">
      <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight flex items-center gap-2">
            <Code2 className="w-6 h-6 text-primary" />
            Nós Personalizados
          </h1>
          <p className="text-sm text-muted-foreground">
            Crie e gerencie nós com código JavaScript/TypeScript para estender os seus workflows.
          </p>
        </div>

        <Link to="/custom-nodes/new">
          <Button className="gap-2">
            <Plus className="w-4 h-4" />
            Novo Nó Personalizado
          </Button>
        </Link>
      </div>

      {isLoading ? (
        <div className="h-64 flex items-center justify-center border rounded-xl animate-pulse bg-muted/20">
          A carregar nós personalizados...
        </div>
      ) : customNodes.length === 0 ? (
        <div className="border rounded-xl p-12 text-center flex flex-col items-center justify-center space-y-4">
          <Code2 className="w-12 h-12 text-muted-foreground" />
          <h3 className="font-semibold text-lg">Nenhum nó personalizado encontrado</h3>
          <p className="text-sm text-muted-foreground max-w-sm">
            Crie o seu primeiro nó personalizado para reutilizar lógica em múltiplos workflows.
          </p>
          <Link to="/custom-nodes/new">
            <Button className="gap-2">
              <Plus className="w-4 h-4" />
              Criar Nó
            </Button>
          </Link>
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {customNodes.map((node) => (
            <Card key={node.id} className="border shadow-xs hover:border-primary transition-colors">
              <CardHeader>
                <CardTitle className="text-lg">{node.name}</CardTitle>
                <CardDescription className="line-clamp-2">
                  {node.descriptor?.description || "Sem descrição"}
                </CardDescription>
              </CardHeader>
              <CardContent className="flex justify-between items-center">
                <span className="text-xs font-mono text-muted-foreground bg-muted px-2 py-1 rounded">
                  {node.type}
                </span>
                <Link to="/custom-nodes/$id" params={{ id: node.id }}>
                  <Button variant="outline" size="sm">
                    Editar
                  </Button>
                </Link>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
