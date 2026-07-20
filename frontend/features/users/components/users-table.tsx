"use client";

import { useTransition, useState } from "react";
import { toast } from "sonner";
import { Trash2 } from "lucide-react";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Button } from "@/components/ui/button";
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
import { deleteUserAction } from "../actions/user.actions";
import { UserListResponse } from "../types/user.types";
import { PaginationControls } from "./pagination-controls";
import { SearchInput } from "./search-input";

interface UsersTableProps {
  data: UserListResponse | null;
}

export function UsersTable({ data }: UsersTableProps) {
  const [isPending, startTransition] = useTransition();
  const [userToDelete, setUserToDelete] = useState<number | null>(null);

  const handleDelete = (id: number) => {
    startTransition(async () => {
      const res = await deleteUserAction(id);
      if (res.success) {
        toast.success("Utilizador eliminado com sucesso");
      } else {
        toast.error(res.error || "Erro ao eliminar utilizador");
      }
    });
  };

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-center gap-4">
        <SearchInput placeholder="Pesquisar por nome ou email..." />
      </div>

      <div className="border rounded-xl bg-card shadow-xs overflow-hidden">
        <Table>
          <TableHeader>
            <TableRow className="hover:bg-transparent">
              <TableHead className="py-4 px-6">ID</TableHead>
              <TableHead className="py-4 px-6">Nome</TableHead>
              <TableHead className="py-4 px-6">Email</TableHead>
              <TableHead className="py-4 px-6">Cargo</TableHead>
              <TableHead className="text-right py-4 px-6">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(!data || !data.users || data.users.length === 0) ? (
              <TableRow>
                <TableCell colSpan={5} className="text-center h-32 text-muted-foreground">
                  Nenhum utilizador encontrado.
                </TableCell>
              </TableRow>
            ) : (
              data.users.map((user) => (
                <TableRow key={user.id} className={`${isPending ? "opacity-50 pointer-events-none" : ""} hover:bg-muted/50 transition-colors`}>
                  <TableCell className="py-4 px-6">{user.id}</TableCell>
                  <TableCell className="font-medium py-4 px-6">{user.name}</TableCell>
                  <TableCell className="py-4 px-6 text-muted-foreground">{user.email}</TableCell>
                  <TableCell className="py-4 px-6">
                    <span className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-semibold ${
                      user.role === "admin" 
                        ? "bg-primary/10 text-primary" 
                        : "bg-muted text-muted-foreground"
                    }`}>
                      {user.role === "admin" ? "Administrador" : "Utilizador"}
                    </span>
                  </TableCell>
                  <TableCell className="text-right py-4 px-6">
                    <Button 
                      variant="ghost" 
                      size="icon"
                      onClick={() => setUserToDelete(user.id)}
                      disabled={isPending || user.role === "admin"}
                      className={`h-9 w-9 rounded-lg hover:bg-destructive/10 hover:text-destructive ${user.role === "admin" ? "invisible" : ""}`}
                    >
                      <Trash2 className="w-4.5 h-4.5" />
                      <span className="sr-only">Eliminar</span>
                    </Button>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>
      
      {data && data.pagination && (
        <div className="pt-2 border-t border-border/40 mt-4">
          <PaginationControls pagination={data.pagination} />
        </div>
      )}

      <AlertDialog open={userToDelete !== null} onOpenChange={(open) => !open && setUserToDelete(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Tem a certeza?</AlertDialogTitle>
            <AlertDialogDescription>
              Esta ação é permanente e não poderá ser anulada. O utilizador será totalmente eliminado do sistema.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction 
              variant="destructive"
              onClick={() => {
                if (userToDelete !== null) {
                  handleDelete(userToDelete);
                  setUserToDelete(null);
                }
              }}
            >
              Confirmar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
