import { useState, useEffect, useTransition } from "react";
import { toast } from "sonner";
import {
  KeyRound,
  Plus,
  ShieldCheck,
  ExternalLink,
  Globe,
  ArrowLeft,
  Pencil,
  Trash2,
  ChevronDown,
  ChevronUp,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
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
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/components/ui/tabs";
import {
  createCredentialAction,
  listOAuthAppsAction,
  registerOAuthAppAction,
  updateOAuthAppAction,
  deleteOAuthAppAction,
  connectOAuthAppAction,
} from "../actions/credential.actions";
import { OAuthApp } from "../types/credential.types";
import {
  OAUTH_PRESETS,
  OAuthPreset,
  getOAuthPresetByApp,
} from "../config/oauth-presets";
import { useQueryClient } from "@tanstack/react-query";

export function CreateCredentialModal() {
  const [open, setOpen] = useState(false);
  const [isPending, startTransition] = useTransition();
  const queryClient = useQueryClient();

  // State for manual key
  const [name, setName] = useState("");
  const [value, setValue] = useState("");
  const [type, setType] = useState("OPENAI");

  // AppyPay specific fields
  const [appypayEnv, setAppypayEnv] = useState("sandbox");
  const [appypayClientId, setAppypayClientId] = useState("");
  const [appypayClientSecret, setAppypayClientSecret] = useState("");
  const [appypayRefKey, setAppypayRefKey] = useState("");
  const [appypayGpoKey, setAppypayGpoKey] = useState("");

  // State for OAuth Apps
  const [oauthApps, setOauthApps] = useState<OAuthApp[]>([]);
  const [showRegisterApp, setShowRegisterApp] = useState(false);
  const [editingAppId, setEditingAppId] = useState<string | null>(null);
  const [appToDelete, setAppToDelete] = useState<{ id: string; name: string } | null>(null);

  // Preset Selection & Form State
  const [selectedPresetId, setSelectedPresetId] = useState<string>("google");
  const [showAdvancedUrls, setShowAdvancedUrls] = useState<boolean>(false);

  const [appName, setAppName] = useState("");
  const [clientId, setClientId] = useState("");
  const [clientSecret, setClientSecret] = useState("");
  const [authUrl, setAuthUrl] = useState("");
  const [tokenUrl, setTokenUrl] = useState("");
  const [scopes, setScopes] = useState("");

  const loadOAuthApps = () => {
    listOAuthAppsAction().then((res) => {
      if (res.success) {
        setOauthApps(res.apps);
      }
    });
  };

  useEffect(() => {
    if (open) {
      loadOAuthApps();
    }
  }, [open]);

  // Listen for OAuth completion window message or popup closure
  useEffect(() => {
    const handleMessage = (event: MessageEvent) => {
      if (event.data === "oauth_success" || event.data?.type === "oauth_success") {
        toast.success("Conexão OAuth2 autorizada com sucesso!");
        queryClient.invalidateQueries({ queryKey: ["credentials"] });
      }
    };
    window.addEventListener("message", handleMessage);
    return () => window.removeEventListener("message", handleMessage);
  }, [queryClient]);

  const applyPreset = (preset: OAuthPreset) => {
    setSelectedPresetId(preset.id);
    if (preset.id !== "custom") {
      setAppName(preset.name.split("/")[0].trim() + " App");
      setAuthUrl(preset.auth_url);
      setTokenUrl(preset.token_url);
      setScopes(preset.default_scopes);
      setShowAdvancedUrls(false);
    } else {
      setShowAdvancedUrls(true);
    }
  };

  const resetOAuthForm = () => {
    setEditingAppId(null);
    setSelectedPresetId("google");
    const defaultPreset = OAUTH_PRESETS[0]; // Google
    setAppName(defaultPreset.name.split("/")[0].trim() + " App");
    setClientId("");
    setClientSecret("");
    setAuthUrl(defaultPreset.auth_url);
    setTokenUrl(defaultPreset.token_url);
    setScopes(defaultPreset.default_scopes);
    setShowAdvancedUrls(false);
  };

  const handleSelectPresetChange = (presetId: string) => {
    const found = OAUTH_PRESETS.find((p) => p.id === presetId);
    if (found) {
      applyPreset(found);
    }
  };

  const handleSubmitManual = (e: React.FormEvent) => {
    e.preventDefault();

    let finalValue = value;
    if (type === "APPYPAY") {
      if (!name || !appypayClientId || !appypayClientSecret) {
        toast.error("Preencha o Nome, Client ID e Client Secret do AppyPay");
        return;
      }
      finalValue = JSON.stringify({
        environment: appypayEnv,
        clientId: appypayClientId.trim(),
        clientSecret: appypayClientSecret.trim(),
        refKey: appypayRefKey.trim(),
        gpoKey: appypayGpoKey.trim(),
        resource:
          appypayEnv === "production"
            ? "bee57785-7a19-4f1c-9c8d-aa03f2f0e333"
            : "2aed7612-de64-46b5-9e59-1f48f8902d14",
      });
    } else if (!name || !value) {
      toast.error("Preencha o nome e o valor da credencial");
      return;
    }

    startTransition(async () => {
      const res = await createCredentialAction({ name, value: finalValue, type });
      if (res.success) {
        toast.success("Credencial encriptada (AES-256) e salva com sucesso");
        queryClient.invalidateQueries({ queryKey: ["credentials"] });
        setOpen(false);
        setName("");
        setValue("");
        setType("OPENAI");
        setAppypayClientId("");
        setAppypayClientSecret("");
        setAppypayRefKey("");
        setAppypayGpoKey("");
      } else {
        toast.error(res.error || "Falha ao criar credencial");
      }
    });
  };

  const handleSaveOAuthApp = (e: React.FormEvent) => {
    e.preventDefault();
    if (!appName || !clientId || !authUrl || !tokenUrl) {
      toast.error("Preencha os campos obrigatórios da aplicação OAuth2");
      return;
    }

    if (!editingAppId && !clientSecret) {
      toast.error("Preencha o Client Secret da nova aplicação");
      return;
    }

    startTransition(async () => {
      let res;
      if (editingAppId) {
        res = await updateOAuthAppAction(editingAppId, {
          name: appName,
          client_id: clientId,
          client_secret: clientSecret || undefined,
          auth_url: authUrl,
          token_url: tokenUrl,
          scopes: scopes || "",
        });
      } else {
        res = await registerOAuthAppAction({
          name: appName,
          client_id: clientId,
          client_secret: clientSecret,
          auth_url: authUrl,
          token_url: tokenUrl,
          scopes: scopes || undefined,
        });
      }

      if (res.success) {
        toast.success(
          editingAppId
            ? `Aplicação '${appName}' atualizada com sucesso!`
            : `Aplicação '${appName}' cadastrada com sucesso!`,
        );
        queryClient.invalidateQueries({ queryKey: ["oauth-apps"] });
        setShowRegisterApp(false);
        resetOAuthForm();
        loadOAuthApps();
      } else {
        toast.error(res.error || "Falha ao guardar aplicação OAuth2");
      }
    });
  };

  const handleStartEdit = (app: OAuthApp) => {
    setEditingAppId(app.id);
    const matched = getOAuthPresetByApp(app.name, app.auth_url);
    setSelectedPresetId(matched.id);
    setAppName(app.name);
    setClientId(app.client_id);
    setClientSecret("");
    setAuthUrl(app.auth_url);
    setTokenUrl(app.token_url);
    setScopes(app.scopes || "");
    setShowAdvancedUrls(matched.id === "custom");
    setShowRegisterApp(true);
  };

  const handleDeleteApp = (appId: string, appName: string) => {
    setAppToDelete({ id: appId, name: appName });
  };

  const confirmDeleteApp = () => {
    if (!appToDelete) return;
    const { id, name } = appToDelete;
    startTransition(async () => {
      const res = await deleteOAuthAppAction(id);
      if (res.success) {
        toast.success(`Aplicação '${name}' eliminada com sucesso.`);
        queryClient.invalidateQueries({ queryKey: ["oauth-apps"] });
        loadOAuthApps();
        setAppToDelete(null);
      } else {
        toast.error(res.error || "Falha ao eliminar aplicação OAuth2");
        setAppToDelete(null);
      }
    });
  };

  const handleConnectApp = (appId: string, appName: string) => {
    startTransition(async () => {
      const res = await connectOAuthAppAction(appId);
      if (res.success && res.auth_url) {
        toast.info(`A abrir janela de autorização para ${appName}...`);
        const width = 600;
        const height = 700;
        const left = window.screenX + (window.outerWidth - width) / 2;
        const top = window.screenY + (window.outerHeight - height) / 2;

        const popup = window.open(
          res.auth_url,
          `oauth_${appId}`,
          `width=${width},height=${height},left=${left},top=${top},status=no,toolbar=no,menubar=no`,
        );

        if (popup) {
          const timer = setInterval(() => {
            if (popup.closed) {
              clearInterval(timer);
              queryClient.invalidateQueries({ queryKey: ["credentials"] });
            }
          }, 800);
        }

        setOpen(false);
      } else {
        toast.error(res.error || "Falha ao gerar URL de autorização");
      }
    });
  };

  const currentPreset = OAUTH_PRESETS.find((p) => p.id === selectedPresetId) || OAUTH_PRESETS[0];

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <Button onClick={() => setOpen(true)} className="gap-2 font-medium">
        <Plus className="w-4 h-4" />
        Nova Credencial
      </Button>
      <DialogContent className="sm:max-w-[540px] max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <KeyRound className="w-5 h-5 text-primary" />
            Adicionar Credencial
          </DialogTitle>
          <DialogDescription>
            Credenciais manuais e conexões OAuth2 são encriptadas via AES-256 no servidor.
          </DialogDescription>
        </DialogHeader>

        <Tabs defaultValue="manual" className="w-full">
          <TabsList className="grid w-full grid-cols-2">
            <TabsTrigger value="manual">Chave / Token Manual</TabsTrigger>
            <TabsTrigger value="oauth2">Conexões OAuth2</TabsTrigger>
          </TabsList>

          {/* TAB 1: Manual Key/Token */}
          <TabsContent value="manual" className="mt-4">
            <form onSubmit={handleSubmitManual} className="space-y-4">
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
                  className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50"
                >
                  <option value="OPENAI">OpenAI API Key (sk-...)</option>
                  <option value="DEEPSEEK">DeepSeek API Key (sk-...)</option>
                  <option value="WHATSAPP">WhatsApp Cloud API (Meta Access Token EAA...)</option>
                  <option value="TELEGRAM">Telegram Bot Token (123456:ABC...)</option>
                  <option value="ELEVENLABS">ElevenLabs API Key (xi-api-key)</option>
                  <option value="APPYPAY">AppyPay Angola (Multicaixa & GPO Express)</option>
                  <option value="NVIDIA">NVIDIA NIM API Key (nvapi-...)</option>
                  <option value="GEMINI">Google Gemini API Key (AIzaSy...)</option>
                  <option value="ANTHROPIC">Anthropic Claude API Key (sk-ant-...)</option>
                  <option value="OPENAI_COMPATIBLE">OpenAI-Compatible / Local LLM (Ollama, Groq, OpenRouter)</option>
                  <option value="BEARER">Bearer Token</option>
                  <option value="BASIC">Basic Authentication</option>
                  <option value="API_KEY">API Key Genérica</option>
                </select>
              </div>

              {type === "APPYPAY" ? (
                <div className="space-y-3 p-3 rounded-lg border bg-muted/20">
                  <div className="grid gap-1.5">
                    <Label htmlFor="appypayEnv" className="text-xs font-semibold">
                      Ambiente AppyPay
                    </Label>
                    <select
                      id="appypayEnv"
                      value={appypayEnv}
                      onChange={(e) => setAppypayEnv(e.target.value)}
                      className="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-xs"
                    >
                      <option value="sandbox">Sandbox (Ambiente de Testes)</option>
                      <option value="production">Produção (Live / Real)</option>
                    </select>
                  </div>

                  <div className="grid grid-cols-2 gap-2">
                    <div className="grid gap-1">
                      <Label htmlFor="appypayClientId" className="text-xs font-semibold">
                        Client ID <span className="text-destructive">*</span>
                      </Label>
                      <Input
                        id="appypayClientId"
                        placeholder="GUID do Client ID"
                        value={appypayClientId}
                        onChange={(e) => setAppypayClientId(e.target.value)}
                        required
                        className="text-xs h-8 font-mono"
                      />
                    </div>
                    <div className="grid gap-1">
                      <Label htmlFor="appypayClientSecret" className="text-xs font-semibold">
                        Client Secret <span className="text-destructive">*</span>
                      </Label>
                      <Input
                        id="appypayClientSecret"
                        type="password"
                        placeholder="Segredo da aplicação"
                        value={appypayClientSecret}
                        onChange={(e) => setAppypayClientSecret(e.target.value)}
                        required
                        className="text-xs h-8 font-mono"
                      />
                    </div>
                  </div>

                  <div className="grid grid-cols-2 gap-2">
                    <div className="grid gap-1">
                      <Label htmlFor="appypayRefKey" className="text-xs">
                        Chave Referência (Ref Key)
                      </Label>
                      <Input
                        id="appypayRefKey"
                        placeholder="Chave do canal REF"
                        value={appypayRefKey}
                        onChange={(e) => setAppypayRefKey(e.target.value)}
                        className="text-xs h-8 font-mono"
                      />
                    </div>
                    <div className="grid gap-1">
                      <Label htmlFor="appypayGpoKey" className="text-xs">
                        Chave MCX (GPO Key)
                      </Label>
                      <Input
                        id="appypayGpoKey"
                        placeholder="Chave do canal GPO"
                        value={appypayGpoKey}
                        onChange={(e) => setAppypayGpoKey(e.target.value)}
                        className="text-xs h-8 font-mono"
                      />
                    </div>
                  </div>
                </div>
              ) : (
                <div className="grid gap-2">
                  <Label htmlFor="value">Segredo / Valor</Label>
                  <Input
                    id="value"
                    type="password"
                    placeholder={
                      type === "WHATSAPP"
                        ? "EAAW..."
                        : type === "TELEGRAM"
                        ? "123456:ABC-DEF1234ghIkl-zyx57W2v1u123ew11"
                        : type === "NVIDIA"
                        ? "nvapi-..."
                        : type === "GEMINI"
                        ? "AIzaSy..."
                        : type === "ANTHROPIC"
                        ? "sk-ant-..."
                        : "sk-..."
                    }
                    value={value}
                    onChange={(e) => setValue(e.target.value)}
                    required
                  />
                </div>
              )}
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

          {/* TAB 2: Dynamic OAuth2 Apps */}
          <TabsContent value="oauth2" className="mt-4 space-y-4">
            {!showRegisterApp ? (
              <div className="space-y-4">
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-1.5 text-xs text-muted-foreground font-medium">
                    <ShieldCheck className="w-4 h-4 text-emerald-500" />
                    Integrações Dinâmicas OAuth2
                  </div>
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    onClick={() => {
                      resetOAuthForm();
                      setShowRegisterApp(true);
                    }}
                    className="gap-1 text-xs"
                  >
                    <Plus className="w-3.5 h-3.5" />
                    Cadastrar Integração OAuth
                  </Button>
                </div>

                {oauthApps.length === 0 ? (
                  <div className="rounded-lg border border-dashed p-6 text-center space-y-2 bg-muted/10">
                    <Globe className="w-8 h-8 text-muted-foreground mx-auto" />
                    <div className="text-sm font-semibold">Nenhuma Integração OAuth2 cadastrada</div>
                    <p className="text-xs text-muted-foreground max-w-xs mx-auto">
                      Cadastre a sua primeira integração (ex: Google, GitHub, Notion, Slack, Discord) para conectar via OAuth2.
                    </p>
                    <Button
                      type="button"
                      size="sm"
                      onClick={() => {
                        resetOAuthForm();
                        setShowRegisterApp(true);
                      }}
                      className="mt-2 text-xs"
                    >
                      Cadastrar Integração OAuth
                    </Button>
                  </div>
                ) : (
                  <div className="grid gap-2.5">
                    {oauthApps.map((app) => {
                      const preset = getOAuthPresetByApp(app.name, app.auth_url);
                      return (
                        <div
                          key={app.id}
                          className="flex items-center justify-between p-3 rounded-lg border border-border bg-card hover:bg-muted/20 transition-all gap-2"
                        >
                          <div className="flex items-center gap-3 min-w-0 flex-1">
                            <div className="p-2 rounded-md bg-muted/50 border border-border shrink-0">
                              {preset.logo("w-5 h-5")}
                            </div>
                            <div className="space-y-0.5 min-w-0 flex-1">
                              <div className="font-semibold text-sm flex items-center gap-2 truncate">
                                {app.name}
                              </div>
                              <div className="text-[11px] text-muted-foreground font-mono truncate max-w-[200px]">
                                {app.auth_url}
                              </div>
                            </div>
                          </div>

                          <div className="flex items-center gap-1.5 shrink-0">
                            <Button
                              type="button"
                              size="icon"
                              variant="ghost"
                              onClick={() => handleStartEdit(app)}
                              className="h-8 w-8 text-muted-foreground hover:text-foreground"
                              title="Editar Aplicação"
                            >
                              <Pencil className="w-3.5 h-3.5" />
                            </Button>
                            <Button
                              type="button"
                              size="icon"
                              variant="ghost"
                              onClick={() => handleDeleteApp(app.id, app.name)}
                              disabled={isPending}
                              className="h-8 w-8 text-muted-foreground hover:text-red-500"
                              title="Eliminar Aplicação"
                            >
                              <Trash2 className="w-3.5 h-3.5" />
                            </Button>
                            <Button
                              type="button"
                              size="sm"
                              onClick={() => handleConnectApp(app.id, app.name)}
                              disabled={isPending}
                              className="gap-1 font-medium text-xs ml-1"
                            >
                              Conectar
                              <ExternalLink className="w-3.5 h-3.5" />
                            </Button>
                          </div>
                        </div>
                      );
                    })}
                  </div>
                )}

                <DialogFooter className="pt-2">
                  <Button type="button" variant="outline" onClick={() => setOpen(false)}>
                    Fechar
                  </Button>
                </DialogFooter>
              </div>
            ) : (
              /* Sub-form: Register or Edit OAuth2 Integration */
              <form onSubmit={handleSaveOAuthApp} className="space-y-3.5">
                <div className="flex items-center justify-between border-b pb-2">
                  <span className="font-bold text-sm flex items-center gap-2">
                    {currentPreset.logo("w-4 h-4")}
                    {editingAppId ? `Editar '${appName}'` : "Nova Integração OAuth2"}
                  </span>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onClick={() => {
                      setShowRegisterApp(false);
                      resetOAuthForm();
                    }}
                    className="gap-1 text-xs"
                  >
                    <ArrowLeft className="w-3.5 h-3.5" />
                    Voltar
                  </Button>
                </div>

                {/* Preset Dropdown Selector */}
                <div className="grid gap-1.5">
                  <Label htmlFor="presetSelect" className="text-xs font-semibold">
                    Selecionar Serviço / Aplicação Popular
                  </Label>
                  <div className="relative">
                    <select
                      id="presetSelect"
                      value={selectedPresetId}
                      onChange={(e) => handleSelectPresetChange(e.target.value)}
                      className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring font-medium"
                    >
                      {OAUTH_PRESETS.map((p) => (
                        <option key={p.id} value={p.id}>
                          {p.name}
                        </option>
                      ))}
                    </select>
                  </div>
                </div>

                {/* Redirect URI helper alert box */}
                <div className="p-2.5 rounded-md bg-muted/40 border border-border space-y-1">
                  <div className="text-[11px] font-semibold text-muted-foreground flex items-center gap-1.5">
                    <ShieldCheck className="w-3.5 h-3.5 text-blue-500 shrink-0" />
                    Redirect URI Autorizada (Copie para cadastrar no provedor):
                  </div>
                  <div className="flex items-center justify-between bg-background px-2.5 py-1.5 rounded border border-border">
                    <code className="text-[11px] font-mono text-foreground select-all">
                      http://localhost:8080/api/oauth/callback
                    </code>
                    <Button
                      type="button"
                      size="sm"
                      variant="ghost"
                      className="h-6 px-2 text-[10px] font-semibold"
                      onClick={() => {
                        navigator.clipboard.writeText("http://localhost:8080/api/oauth/callback");
                        toast.success("Redirect URI copiada para a área de transferência!");
                      }}
                    >
                      Copiar
                    </Button>
                  </div>
                </div>

                <div className="grid gap-2">
                  <Label htmlFor="appName" className="text-xs">Nome da Aplicação</Label>
                  <Input
                    id="appName"
                    placeholder="Ex: Google Drive, Notion App, Slack"
                    value={appName}
                    onChange={(e) => setAppName(e.target.value)}
                    required
                  />
                </div>

                <div className="grid grid-cols-2 gap-2">
                  <div className="grid gap-1">
                    <Label htmlFor="clientId" className="text-xs">Client ID</Label>
                    <Input
                      id="clientId"
                      placeholder="Client ID da App"
                      value={clientId}
                      onChange={(e) => setClientId(e.target.value)}
                      required
                    />
                  </div>
                  <div className="grid gap-1">
                    <Label htmlFor="clientSecret" className="text-xs">
                      Client Secret {editingAppId && "(opcional ao editar)"}
                    </Label>
                    <Input
                      id="clientSecret"
                      type="password"
                      placeholder={editingAppId ? "Manter atual" : "Client Secret"}
                      value={clientSecret}
                      onChange={(e) => setClientSecret(e.target.value)}
                      required={!editingAppId}
                    />
                  </div>
                </div>

                <div className="grid gap-2">
                  <Label htmlFor="scopes" className="text-xs">
                    Scopes / Permissões (opcional)
                  </Label>
                  <Input
                    id="scopes"
                    placeholder="Separados por espaço (ex: email profile)"
                    value={scopes}
                    onChange={(e) => setScopes(e.target.value)}
                  />
                </div>

                {/* Advanced URLs Toggle */}
                <div className="pt-1">
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onClick={() => setShowAdvancedUrls(!showAdvancedUrls)}
                    className="text-xs text-muted-foreground p-0 h-auto gap-1 hover:text-foreground"
                  >
                    {showAdvancedUrls ? <ChevronUp className="w-3.5 h-3.5" /> : <ChevronDown className="w-3.5 h-3.5" />}
                    {showAdvancedUrls ? "Ocultar URLs de Autenticação Técnicas" : "Configurações Avançadas de URL (Auth & Token URL)"}
                  </Button>

                  {showAdvancedUrls && (
                    <div className="mt-2.5 p-3 rounded-md border border-border bg-muted/20 space-y-2.5">
                      <div className="grid gap-1">
                        <Label htmlFor="authUrl" className="text-[11px]">Authorization URL (Auth URL)</Label>
                        <Input
                          id="authUrl"
                          placeholder="https://provider.com/oauth/authorize"
                          value={authUrl}
                          onChange={(e) => setAuthUrl(e.target.value)}
                          required
                          className="h-8 text-xs font-mono"
                        />
                      </div>
                      <div className="grid gap-1">
                        <Label htmlFor="tokenUrl" className="text-[11px]">Access Token URL (Token URL)</Label>
                        <Input
                          id="tokenUrl"
                          placeholder="https://provider.com/oauth/token"
                          value={tokenUrl}
                          onChange={(e) => setTokenUrl(e.target.value)}
                          required
                          className="h-8 text-xs font-mono"
                        />
                      </div>
                    </div>
                  )}
                </div>

                <DialogFooter className="pt-2">
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => {
                      setShowRegisterApp(false);
                      resetOAuthForm();
                    }}
                  >
                    Cancelar
                  </Button>
                  <Button type="submit" disabled={isPending}>
                    {isPending
                      ? "A guardar..."
                      : editingAppId
                      ? "Atualizar Integração"
                      : "Cadastrar Aplicação"}
                  </Button>
                </DialogFooter>
              </form>
            )}
          </TabsContent>
        </Tabs>
      </DialogContent>
      <AlertDialog open={!!appToDelete} onOpenChange={(open) => !open && setAppToDelete(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Eliminar Aplicação</AlertDialogTitle>
            <AlertDialogDescription>
              Tem a certeza que deseja eliminar a aplicação '{appToDelete?.name}'? Esta ação não pode ser desfeita e pode quebrar conexões ativas.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction onClick={confirmDeleteApp} disabled={isPending} className="bg-destructive hover:bg-destructive/90 text-destructive-foreground">
              Eliminar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </Dialog>
  );
}
