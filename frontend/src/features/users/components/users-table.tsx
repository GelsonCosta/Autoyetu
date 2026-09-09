import { useTransition, useState } from "react";
import { toast } from "sonner";
import { Trash2, Edit } from "lucide-react";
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
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { deleteUserAction, updateUserAction } from "../actions/user.actions";
import { User, UserListResponse } from "../types/user.types";
import { PaginationControls } from "./pagination-controls";
import { SearchInput } from "./search-input";
import { CreateUserModal } from "./create-user-modal";
import { useQueryClient } from "@tanstack/react-query";

interface UsersTableProps {
  data: UserListResponse | null;
}

export function UsersTable({ data }: UsersTableProps) {
  const [isPending, startTransition] = useTransition();
  const [userToDelete, setUserToDelete] = useState<number | null>(null);
  const queryClient = useQueryClient();

  const [userToEdit, setUserToEdit] = useState<User | null>(null);
  const [editName, setEditName] = useState("");
  const [editEmail, setEditEmail] = useState("");
  const [editPassword, setEditPassword] = useState("");
  const [editRole, setEditRole] = useState("user");

  const handleDelete = (id: number) => {
    startTransition(async () => {
      const res = await deleteUserAction(id);
      if (res.success) {
        toast.success("Utilizador eliminado com sucesso");
        queryClient.invalidateQueries({ queryKey: ["admin-users"] });
        queryClient.invalidateQueries({ queryKey: ["metrics"] });
      } else {
        toast.error(res.error || "Erro ao eliminar utilizador");
      }
    });
  };

  const handleOpenEdit = (user: User) => {
    setUserToEdit(user);
    setEditName(user.name);
    setEditEmail(user.email);
    setEditPassword("");
    setEditRole(user.role);
  };

  const handleSaveEdit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!userToEdit) return;

    startTransition(async () => {
      const updateData: { name?: string; email?: string; password?: string; role?: string } = {
        name: editName,
        email: editEmail,
        role: editRole,
      };
      if (editPassword.trim()) {
        updateData.password = editPassword;
      }

      const res = await updateUserAction(userToEdit.id, updateData);
      if (res.success) {
        toast.success("Utilizador atualizado com sucesso");
        queryClient.invalidateQueries({ queryKey: ["admin-users"] });
        queryClient.invalidateQueries({ queryKey: ["metrics"] });
        setUserToEdit(null);
      } else {
        toast.error(res.error || "Erro ao atualizar utilizador");
      }
    });
  };

  const page = data?.page || data?.pagination?.current_page || 1;
  const totalPages = data?.totalPages || data?.pagination?.total_pages || 1;
  const total = data?.total !== undefined ? data.total : (data?.pagination?.total_items || 0);

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row justify-between items-stretch sm:items-center gap-4">
        <SearchInput placeholder="Pesquisar por nome ou email..." />
        <CreateUserModal />
      </div>

      <div className="border border-border rounded-lg bg-card shadow-xs overflow-hidden">
        <Table>
          <TableHeader>
            <TableRow className="hover:bg-transparent bg-muted/40 border-b border-border">
              <TableHead className="py-2.5 px-4 text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">ID</TableHead>
              <TableHead className="py-2.5 px-4 text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">Nome</TableHead>
              <TableHead className="py-2.5 px-4 text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">Email</TableHead>
              <TableHead className="py-2.5 px-4 text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">Cargo</TableHead>
              <TableHead className="text-right py-2.5 px-4 text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(!data || !data.users || data.users.length === 0) ? (
              <TableRow>
                <TableCell colSpan={5} className="text-center h-28 text-muted-foreground text-xs">
                  Nenhum utilizador encontrado.
                </TableCell>
              </TableRow>
            ) : (
              data.users.map((user) => (
                <TableRow key={user.id} className={`${isPending ? "opacity-50 pointer-events-none" : ""} hover:bg-muted/40 transition-colors border-b border-border/50`}>
                  <TableCell className="py-2.5 px-4 font-mono text-xs text-muted-foreground">#{user.id}</TableCell>
                  <TableCell className="font-medium py-2.5 px-4 text-xs">{user.name}</TableCell>
                  <TableCell className="py-2.5 px-4 text-xs text-muted-foreground font-mono">{user.email}</TableCell>
                  <TableCell className="py-2.5 px-4">
                    <span className={`inline-flex items-center px-2 py-0.5 rounded text-[11px] font-mono font-medium border ${
                      user.role === "admin" 
                        ? "bg-primary/10 text-primary border-primary/20" 
                        : "bg-muted/70 text-muted-foreground border-border"
                    }`}>
                      {user.role === "admin" ? "Administrador" : "Utilizador"}
                    </span>
                  </TableCell>
                  <TableCell className="text-right py-2.5 px-4">
                    <div className="flex justify-end gap-1">
                      <Button
                        variant="ghost"
                        size="icon"
                        onClick={() => handleOpenEdit(user)}
                        disabled={isPending}
                        className="h-7 w-7 rounded text-muted-foreground hover:text-foreground hover:bg-muted"
                      >
                        <Edit className="w-3.5 h-3.5" />
                        <span className="sr-only">Editar</span>
                      </Button>
                      <Button 
                        variant="ghost" 
                        size="icon"
                        onClick={() => setUserToDelete(user.id)}
                        disabled={isPending || user.role === "admin"}
                        className={`h-7 w-7 rounded text-muted-foreground hover:bg-destructive/10 hover:text-destructive ${user.role === "admin" ? "invisible" : ""}`}
                      >
                        <Trash2 className="w-3.5 h-3.5" />
                        <span className="sr-only">Eliminar</span>
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>
      
      <div className="pt-2 border-t border-border/40 mt-4">
        <PaginationControls page={page} totalPages={totalPages} total={total} pagination={data?.pagination} />
      </div>

      {/* Modal de Editar Utilizador */}
      <Dialog open={userToEdit !== null} onOpenChange={(open) => !open && setUserToEdit(null)}>
        <DialogContent className="sm:max-w-[425px]">
          <form onSubmit={handleSaveEdit}>
            <DialogHeader>
              <DialogTitle>Editar Utilizador</DialogTitle>
              <DialogDescription>
                Atualize as informações do utilizador #{userToEdit?.id}.
              </DialogDescription>
            </DialogHeader>
            <div className="grid gap-4 py-4">
              <div className="grid gap-2">
                <Label htmlFor="editName">Nome Completo</Label>
                <Input
                  id="editName"
                  value={editName}
                  onChange={(e) => setEditName(e.target.value)}
                  required
                />
              </div>
              <div className="grid gap-2">
                <Label htmlFor="editEmail">Endereço de E-mail</Label>
                <Input
                  id="editEmail"
                  type="email"
                  value={editEmail}
                  onChange={(e) => setEditEmail(e.target.value)}
                  required
                />
              </div>
              <div className="grid gap-2">
                <Label htmlFor="editPassword">Nova Palavra-passe (opcional)</Label>
                <Input
                  id="editPassword"
                  type="password"
                  placeholder="Deixar em branco para não alterar"
                  value={editPassword}
                  onChange={(e) => setEditPassword(e.target.value)}
                />
              </div>
              <div className="grid gap-2">
                <Label htmlFor="editRole">Cargo / Role</Label>
                <select
                  id="editRole"
                  value={editRole}
                  onChange={(e) => setEditRole(e.target.value)}
                  className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
                >
                  <option value="user">Utilizador Normal (user)</option>
                  <option value="admin">Administrador (admin)</option>
                </select>
              </div>
            </div>
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setUserToEdit(null)}>
                Cancelar
              </Button>
              <Button type="submit" disabled={isPending}>
                {isPending ? "A guardar..." : "Guardar Alterações"}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* Dialog de Confirmação de Eliminação */}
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
