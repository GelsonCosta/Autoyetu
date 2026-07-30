"use client";

import { useCustomNodes, useDeleteCustomNode } from "@/features/custom-nodes/hooks/use-custom-nodes";
import { Button, buttonVariants } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { PlusIcon, TrashIcon, EditIcon, CheckIcon, GlobeIcon, ShareIcon } from "lucide-react";
import Link from "next/link";
import { Badge } from "@/components/ui/badge";
import { toast } from "sonner";
import { formatDistanceToNow } from "date-fns";
import { useState } from "react";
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

export default function CustomNodesPage() {
  const { data: nodes, isLoading } = useCustomNodes();
  const deleteMutation = useDeleteCustomNode();

  const [nodeToDelete, setNodeToDelete] = useState<string | null>(null);

  const handleDelete = (id: string) => {
    setNodeToDelete(id);
  };

  const confirmDelete = () => {
    if (nodeToDelete) {
      deleteMutation.mutate(nodeToDelete, {
        onSuccess: () => {
          toast.success("Custom node eliminado com sucesso");
          setNodeToDelete(null);
        },
        onError: () => {
          toast.error("Erro ao eliminar custom node");
          setNodeToDelete(null);
        },
      });
    }
  };

  return (
    <div className="flex flex-col h-full overflow-auto bg-background/50 p-8">
      <div className="flex items-center justify-between mb-8 max-w-5xl mx-auto w-full">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">Custom Nodes</h1>
          <p className="text-muted-foreground mt-1">
            Crie e gira os seus próprios nós de integração sem código.
          </p>
        </div>
        <Link href="/custom-nodes/new" className={buttonVariants({ variant: "default", className: "gap-2" })}>
          <PlusIcon size={16} />
          Novo Custom Node
        </Link>
      </div>

      <div className="max-w-5xl mx-auto w-full">
        {isLoading ? (
          <div className="flex items-center justify-center py-12">
            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
          </div>
        ) : nodes?.length === 0 ? (
          <div className="text-center py-20 border rounded-xl bg-card border-dashed">
            <div className="bg-primary/10 w-16 h-16 rounded-full flex items-center justify-center mx-auto mb-4">
              <PlusIcon size={24} className="text-primary" />
            </div>
            <h3 className="text-lg font-semibold">Sem Custom Nodes</h3>
            <p className="text-muted-foreground mt-2 max-w-sm mx-auto">
              Ainda não criou nenhum nó personalizado. Pode criar integrações com qualquer API REST.
            </p>
            <Link href="/custom-nodes/new" className={buttonVariants({ variant: "outline", className: "mt-6" })}>Criar Primeiro Nó</Link>
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {nodes?.map((node) => (
              <Card key={node.id} className="flex flex-col hover:shadow-md transition-shadow">
                <CardHeader className="pb-3">
                  <div className="flex justify-between items-start">
                    <div className="flex items-center gap-3">
                      <div className="bg-primary/10 p-2 rounded-md shrink-0">
                        <GlobeIcon size={20} className="text-primary" />
                      </div>
                      <div>
                        <CardTitle className="text-lg">{node.name}</CardTitle>
                        <CardDescription className="line-clamp-1 mt-1">
                          {node.descriptor.description || "Sem descrição"}
                        </CardDescription>
                      </div>
                    </div>
                  </div>
                </CardHeader>
                <CardContent className="flex-1 pb-3">
                  <div className="flex flex-wrap gap-2 mt-2">
                    <Badge variant="outline">{node.type}</Badge>
                    {node.is_public && (
                      <Badge variant="secondary" className="gap-1 bg-green-500/10 text-green-600 hover:bg-green-500/20">
                        <ShareIcon size={10} />
                        Público
                      </Badge>
                    )}
                  </div>
                  <div className="text-xs text-muted-foreground mt-4">
                    Criado {formatDistanceToNow(new Date(node.created_at), { addSuffix: true })}
                  </div>
                </CardContent>
                <CardFooter className="pt-3 border-t bg-muted/20 gap-2">
                  <Link href={`/custom-nodes/${node.id}`} className={buttonVariants({ variant: "outline", size: "sm", className: "flex-1 gap-2" })}>
                    <EditIcon size={14} />
                    Editar
                  </Link>
                  <Button 
                    variant="ghost" 
                    size="icon" 
                    className="text-destructive hover:bg-destructive/10 shrink-0"
                    onClick={() => handleDelete(node.id)}
                  >
                    <TrashIcon size={16} />
                  </Button>
                </CardFooter>
              </Card>
            ))}
          </div>
        )}
      </div>

      <AlertDialog open={!!nodeToDelete} onOpenChange={(open) => !open && setNodeToDelete(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Eliminar Custom Node</AlertDialogTitle>
            <AlertDialogDescription>
              Tem a certeza que deseja eliminar este custom node?
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction onClick={confirmDelete} disabled={deleteMutation.isPending} className="bg-destructive hover:bg-destructive/90 text-destructive-foreground">
              Eliminar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
