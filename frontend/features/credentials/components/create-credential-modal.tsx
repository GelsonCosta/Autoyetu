"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";
import { KeyRound, Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { createCredentialAction } from "../actions/credential.actions";

export function CreateCredentialModal() {
  const [open, setOpen] = useState(false);
  const [isPending, startTransition] = useTransition();

  const [name, setName] = useState("");
  const [value, setValue] = useState("");
  const [type, setType] = useState("OPENAI");

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!name || !value) {
      toast.error("Preencha o nome e o valor da credencial");
      return;
    }

    startTransition(async () => {
      const res = await createCredentialAction({ name, value, type });
      if (res.success) {
        toast.success("Credencial armazenada e encriptada (AES-256) com sucesso");
        setOpen(false);
        setName("");
        setValue("");
        setType("OPENAI");
      } else {
        toast.error(res.error || "Falha ao criar credencial");
      }
    });
  };

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <Button onClick={() => setOpen(true)} className="gap-2 font-medium">
        <Plus className="w-4 h-4" />
        Nova Credencial
      </Button>
      <DialogContent className="sm:max-w-[425px]">
        <form onSubmit={handleSubmit}>
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <KeyRound className="w-5 h-5 text-primary" />
              Adicionar Credencial Encriptada
            </DialogTitle>
            <DialogDescription>
              As suas credenciais são encriptadas no servidor via AES-256-GCM.
            </DialogDescription>
          </DialogHeader>
          <div className="grid gap-4 py-4">
            <div className="grid gap-2">
              <Label htmlFor="name">Nome da Credencial</Label>
              <Input
                id="name"
                placeholder="Ex: Minha Chave OpenAI"
                value={name}
                onChange={(e) => setName(e.target.value)}
                required
              />
            </div>
            <div className="grid gap-2">
              <Label htmlFor="type">Tipo / Serviço</Label>
              <select
                id="type"
                value={type}
                onChange={(e) => setType(e.target.value)}
                className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
              >
                <option value="OPENAI">OpenAI API Key</option>
                <option value="BEARER">Bearer Token</option>
                <option value="BASIC">Basic Authentication</option>
                <option value="API_KEY">API Key Genérica</option>
              </select>
            </div>
            <div className="grid gap-2">
              <Label htmlFor="value">Segredo / Valor</Label>
              <Input
                id="value"
                type="password"
                placeholder="sk-..."
                value={value}
                onChange={(e) => setValue(e.target.value)}
                required
              />
            </div>
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setOpen(false)}>
              Cancelar
            </Button>
            <Button type="submit" disabled={isPending}>
              {isPending ? "A encriptar..." : "Guardar Credencial"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
