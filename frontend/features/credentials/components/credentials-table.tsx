"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";
import { KeyRound, Trash2, Eye, EyeOff } from "lucide-react";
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
import { deleteCredentialAction, getDecryptedCredentialAction } from "../actions/credential.actions";
import { getOAuthPresetByApp } from "../config/oauth-presets";
import { Credential, CredentialListResponse } from "../types/credential.types";
import { CreateCredentialModal } from "./create-credential-modal";

interface CredentialsTableProps {
  data: CredentialListResponse | null;
}

export function CredentialsTable({ data }: CredentialsTableProps) {
  const [isPending, startTransition] = useTransition();
  const [credToDelete, setCredToDelete] = useState<string | null>(null);
  const [revealedCreds, setRevealedCreds] = useState<Record<string, string>>({});
  const [loadingReveals, setLoadingReveals] = useState<Record<string, boolean>>({});

  const handleDelete = (id: string) => {
    startTransition(async () => {
      const res = await deleteCredentialAction(id);
      if (res.success) {
        toast.success("Credencial eliminada com sucesso");
      } else {
        toast.error(res.error || "Erro ao eliminar credencial");
      }
    });
  };

  const toggleReveal = async (id: string) => {
    if (revealedCreds[id]) {
      const copy = { ...revealedCreds };
      delete copy[id];
      setRevealedCreds(copy);
      return;
    }

    setLoadingReveals((prev) => ({ ...prev, [id]: true }));
    const res = await getDecryptedCredentialAction(id);
    setLoadingReveals((prev) => ({ ...prev, [id]: false }));

    if (res.success && res.data?.value) {
      setRevealedCreds((prev) => ({ ...prev, [id]: res.data.value }));
    } else {
      toast.error(res.error || "Não foi possível desencriptar a credencial");
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-center gap-4">
        <div>
          <h2 className="text-xl font-bold tracking-tight">As Minhas Credenciais</h2>
          <p className="text-sm text-muted-foreground">
            Gerencie chaves de API e segredos encriptados com segurança via AES-256-GCM.
          </p>
        </div>
        <CreateCredentialModal />
      </div>

      <div className="border rounded-xl bg-card shadow-xs overflow-hidden">
        <Table>
          <TableHeader>
            <TableRow className="hover:bg-transparent">
              <TableHead className="py-4 px-6">Nome</TableHead>
              <TableHead className="py-4 px-6">Tipo</TableHead>
              <TableHead className="py-4 px-6">Segredo / Valor</TableHead>
              <TableHead className="py-4 px-6">Data de Criação</TableHead>
              <TableHead className="text-right py-4 px-6">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(!data || !data.credentials || data.credentials.length === 0) ? (
              <TableRow>
                <TableCell colSpan={5} className="text-center h-32 text-muted-foreground">
                  Nenhuma credencial guardada. Clique em "Nova Credencial" para adicionar.
                </TableCell>
              </TableRow>
            ) : (
              data.credentials.map((cred: Credential) => (
                <TableRow key={cred.id} className="hover:bg-muted/50 transition-colors">
                  <TableCell className="font-medium py-4 px-6 flex items-center gap-2.5">
                    {cred.type === "oauth2" ? (
                      <div className="shrink-0">
                        {getOAuthPresetByApp(cred.provider || cred.name).logo("w-4 h-4")}
                      </div>
                    ) : (
                      <KeyRound className="w-4 h-4 text-primary shrink-0" />
                    )}
                    {cred.name}
                  </TableCell>
                  <TableCell className="py-4 px-6">
                    <span className="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-semibold bg-muted text-muted-foreground border uppercase">
                      {cred.type === "oauth2" && cred.provider
                        ? `OAuth2 (${cred.provider})`
                        : cred.type}
                    </span>
                  </TableCell>
                  <TableCell className="py-4 px-6 font-mono text-xs">
                    {cred.type === "oauth2" ? (
                      <span className="text-emerald-500 font-semibold bg-emerald-500/10 px-2 py-0.5 rounded border border-emerald-500/20">
                        Conectado (Token Activo)
                      </span>
                    ) : revealedCreds[cred.id] ? (
                      <span className="text-foreground font-semibold bg-muted/80 px-2 py-1 rounded">
                        {revealedCreds[cred.id]}
                      </span>
                    ) : (
                      <span className="text-muted-foreground font-bold tracking-widest">
                        ***
                      </span>
                    )}
                  </TableCell>
                  <TableCell className="py-4 px-6 text-sm text-muted-foreground">
                    {new Date(cred.created_at).toLocaleDateString("pt-PT")}
                  </TableCell>
                  <TableCell className="text-right py-4 px-6">
                    <div className="flex justify-end gap-1">
                      <Button
                        variant="ghost"
                        size="icon"
                        onClick={() => toggleReveal(cred.id)}
                        disabled={loadingReveals[cred.id]}
                        className="h-8 w-8 rounded-lg text-muted-foreground hover:text-foreground"
                      >
                        {revealedCreds[cred.id] ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                        <span className="sr-only">Revelar</span>
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon"
                        onClick={() => setCredToDelete(cred.id)}
                        disabled={isPending}
                        className="h-8 w-8 rounded-lg text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                      >
                        <Trash2 className="w-4 h-4" />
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

      <AlertDialog open={credToDelete !== null} onOpenChange={(open) => !open && setCredToDelete(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Eliminar Credencial?</AlertDialogTitle>
            <AlertDialogDescription>
              Esta ação removerá a chave encriptada permanentemente. Workflows que dependem desta credencial falharão.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              onClick={() => {
                if (credToDelete !== null) {
                  handleDelete(credToDelete);
                  setCredToDelete(null);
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
