"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";
import { KeyRound, Plus, ShieldCheck, ExternalLink } from "lucide-react";
import { Button } from "@/components/ui/button";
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
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/components/ui/tabs";
import { createCredentialAction, connectOAuthAction } from "../actions/credential.actions";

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

  const handleOAuthConnect = (provider: string) => {
    startTransition(async () => {
      const res = await connectOAuthAction(provider);
      if (res.success && res.auth_url) {
        toast.info(`A abrir autenticação ${provider.toUpperCase()}...`);
        const width = 600;
        const height = 700;
        const left = window.screenX + (window.outerWidth - width) / 2;
        const top = window.screenY + (window.outerHeight - height) / 2;
        
        window.open(
          res.auth_url,
          `oauth_${provider}`,
          `width=${width},height=${height},left=${left},top=${top},status=no,toolbar=no,menubar=no`
        );
        setOpen(false);
      } else {
        toast.error(res.error || "Falha ao conectar via OAuth2");
      }
    });
  };

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <Button onClick={() => setOpen(true)} className="gap-2 font-medium">
        <Plus className="w-4 h-4" />
        Nova Credencial
      </Button>
      <DialogContent className="sm:max-w-[450px]">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <KeyRound className="w-5 h-5 text-primary" />
            Adicionar Credencial
          </DialogTitle>
          <DialogDescription>
            Credenciais manuais e de sessão OAuth2 são encriptadas no servidor via AES-256-GCM.
          </DialogDescription>
        </DialogHeader>

        <Tabs defaultValue="manual" className="w-full">
          <TabsList className="grid w-full grid-cols-2">
            <TabsTrigger value="manual">Chave / Token</TabsTrigger>
            <TabsTrigger value="oauth2">Conexão OAuth2</TabsTrigger>
          </TabsList>

          <TabsContent value="manual" className="mt-4">
            <form onSubmit={handleSubmit} className="space-y-4">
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
                  className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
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
              <DialogFooter className="pt-2">
                <Button type="button" variant="outline" onClick={() => setOpen(false)}>
                  Cancelar
                </Button>
                <Button type="submit" disabled={isPending}>
                  {isPending ? "A encriptar..." : "Guardar Credencial"}
                </Button>
              </DialogFooter>
            </form>
          </TabsContent>

          <TabsContent value="oauth2" className="mt-4 space-y-4">
            <div className="rounded-lg border border-border p-4 space-y-3 bg-muted/20">
              <div className="flex items-center gap-2 text-xs text-muted-foreground font-medium">
                <ShieldCheck className="w-4 h-4 text-emerald-500" />
                Autenticação direta e segura via SSO OAuth2.
              </div>
              
              <div className="grid gap-2 pt-2">
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => handleOAuthConnect("google")}
                  disabled={isPending}
                  className="w-full justify-between font-semibold"
                >
                  <span className="flex items-center gap-2">
                    <svg className="w-4 h-4" viewBox="0 0 24 24">
                      <path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"/>
                      <path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"/>
                      <path fill="#FBBC05" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.06H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.94l2.85-2.22.81-.63z"/>
                      <path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.06l3.66 2.84c.87-2.6 3.3-4.52 6.16-4.52z"/>
                    </svg>
                    Conectar Google Workspace
                  </span>
                  <ExternalLink className="w-3.5 h-3.5 text-muted-foreground" />
                </Button>

                <Button
                  type="button"
                  variant="outline"
                  onClick={() => handleOAuthConnect("github")}
                  disabled={isPending}
                  className="w-full justify-between font-semibold"
                >
                  <span className="flex items-center gap-2">
                    <svg className="w-4 h-4 fill-current" viewBox="0 0 24 24">
                      <path d="M12 0C5.37 0 0 5.37 0 12c0 5.31 3.435 9.795 8.205 11.385.6.105.825-.255.825-.57 0-.285-.015-1.23-.015-2.235-3.015.555-3.795-.735-4.035-1.41-.135-.345-.72-1.41-1.23-1.695-.42-.225-1.02-.78-.015-.795.945-.015 1.62.87 1.845 1.23 1.08 1.815 2.805 1.305 3.495.99.105-.78.42-1.305.765-1.605-2.67-.3-5.46-1.335-5.46-5.925 0-1.305.465-2.385 1.23-3.225-.12-.3-.54-1.53.12-3.18 0 0 1.005-.315 3.3 1.23.96-.27 1.98-.405 3-.405s2.04.135 3 .405c2.295-1.56 3.3-1.23 3.3-1.23.66 1.65.24 2.88.12 3.18.765.84 1.23 1.905 1.23 3.225 0 4.605-2.805 5.625-5.475 5.925.435.375.81 1.095.81 2.22 0 1.605-.015 2.895-.015 3.3 0 .315.225.69.825.57A12.02 12.02 0 0024 12c0-6.63-5.37-12-12-12z"/>
                    </svg>
                    Conectar GitHub Account
                  </span>
                  <ExternalLink className="w-3.5 h-3.5 text-muted-foreground" />
                </Button>
              </div>
            </div>
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setOpen(false)}>
                Fechar
              </Button>
            </DialogFooter>
          </TabsContent>
        </Tabs>
      </DialogContent>
    </Dialog>
  );
}
