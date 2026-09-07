import { useState, useTransition, useRef } from "react";
import { toast } from "sonner";
import {
  Sparkles,
  Plus,
  Pencil,
  Trash2,
  KeyRound,
  Shield,
  Layers,
  Check,
  ChevronDown,
  ChevronUp,
  RotateCcw,
  Globe,
  Settings2,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/components/ui/tabs";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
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
  OAUTH_PRESETS,
  OAuthPreset,
  getOAuthPresetByApp,
} from "../config/oauth-presets";
import { OAuthApp } from "../types/credential.types";
import {
  registerOAuthAppAction,
  updateOAuthAppAction,
  deleteOAuthAppAction,
  createCredentialAction,
} from "../actions/credential.actions";
import { useQueryClient } from "@tanstack/react-query";

interface SetupIntegrationsTabProps {
  oauthApps: OAuthApp[];
  isLoading: boolean;
  onNavigateToReady: () => void;
  onNavigateToSaved: () => void;
}

export function SetupIntegrationsTab({
  oauthApps,
  isLoading,
  onNavigateToReady,
  onNavigateToSaved,
}: SetupIntegrationsTabProps) {
  const [isPending, startTransition] = useTransition();
  const [formType, setFormType] = useState<"oauth" | "manual">("oauth");
  const queryClient = useQueryClient();
  const formRef = useRef<HTMLDivElement>(null);

  // --- State for OAuth App Form ---
  const [editingAppId, setEditingAppId] = useState<string | null>(null);
  const [selectedPresetId, setSelectedPresetId] = useState<string>("google");
  const [showAdvancedUrls, setShowAdvancedUrls] = useState<boolean>(false);
  const [appToDelete, setAppToDelete] = useState<{ id: string; name: string } | null>(null);

  const [appName, setAppName] = useState("Google Workspace App");
  const [clientId, setClientId] = useState("");
  const [clientSecret, setClientSecret] = useState("");
  const [authUrl, setAuthUrl] = useState("https://accounts.google.com/o/oauth2/v2/auth");
  const [tokenUrl, setTokenUrl] = useState("https://oauth2.googleapis.com/token");
  const [scopes, setScopes] = useState(
    "https://www.googleapis.com/auth/gmail.readonly https://www.googleapis.com/auth/drive.readonly email profile"
  );

  // --- State for Manual Key Form ---
  const [manualName, setManualName] = useState("");
  const [manualValue, setManualValue] = useState("");
  const [manualType, setManualType] = useState("OPENAI");

  // AppyPay specific fields
  const [appypayEnv, setAppypayEnv] = useState("sandbox");
  const [appypayClientId, setAppypayClientId] = useState("");
  const [appypayClientSecret, setAppypayClientSecret] = useState("");
  const [appypayRefKey, setAppypayRefKey] = useState("");
  const [appypayGpoKey, setAppypayGpoKey] = useState("");

  const applyPreset = (preset: OAuthPreset) => {
    setSelectedPresetId(preset.id);
    if (preset.id !== "custom") {
      setAppName(`${preset.name.split("/")[0].trim()} App`);
      setAuthUrl(preset.auth_url);
      setTokenUrl(preset.token_url);
      setScopes(preset.default_scopes);
      setShowAdvancedUrls(false);
    } else {
      setAppName("Minha Aplicação OAuth2");
      setAuthUrl("");
      setTokenUrl("");
      setScopes("");
      setShowAdvancedUrls(true);
    }

    setFormType("oauth");
    if (formRef.current) {
      formRef.current.scrollIntoView({ behavior: "smooth", block: "start" });
    }
  };

  const handleStartEdit = (app: OAuthApp) => {
    setEditingAppId(app.id);
    setAppName(app.name);
    setClientId(app.client_id || "");
    setClientSecret(""); // Keep blank unless updating
    setAuthUrl(app.auth_url);
    setTokenUrl(app.token_url);
    setScopes(app.scopes || "");
    setShowAdvancedUrls(true);
    setFormType("oauth");

    const preset = getOAuthPresetByApp(app.name, app.auth_url);
    setSelectedPresetId(preset.id);

    if (formRef.current) {
      formRef.current.scrollIntoView({ behavior: "smooth", block: "start" });
    }
  };

  const handleCancelEdit = () => {
    setEditingAppId(null);
    const defaultPreset = OAUTH_PRESETS[0];
    applyPreset(defaultPreset);
    setClientId("");
    setClientSecret("");
  };

  const handleSubmitOAuth = (e: React.FormEvent) => {
    e.preventDefault();
    if (!appName || !clientId || (!clientSecret && !editingAppId) || !authUrl || !tokenUrl) {
      toast.error("Por favor preencha todos os campos obrigatórios");
      return;
    }

    startTransition(async () => {
      if (editingAppId) {
        const updateData: any = {
          name: appName,
          client_id: clientId,
          auth_url: authUrl,
          token_url: tokenUrl,
          scopes,
        };
        if (clientSecret) {
          updateData.client_secret = clientSecret;
        }

        const res = await updateOAuthAppAction(editingAppId, updateData);
        if (res.success) {
          toast.success("Aplicação OAuth2 atualizada com sucesso!");
          queryClient.invalidateQueries({ queryKey: ["oauth-apps"] });
          handleCancelEdit();
        } else {
          toast.error(res.error || "Erro ao atualizar aplicação");
        }
      } else {
        const res = await registerOAuthAppAction({
          name: appName,
          client_id: clientId,
          client_secret: clientSecret,
          auth_url: authUrl,
          token_url: tokenUrl,
          scopes,
        });

        if (res.success) {
          toast.success("Aplicação OAuth2 cadastrada com sucesso!");
          queryClient.invalidateQueries({ queryKey: ["oauth-apps"] });
          handleCancelEdit();
          onNavigateToReady();
        } else {
          toast.error(res.error || "Erro ao cadastrar aplicação");
        }
      }
    });
  };

  const handleDeleteApp = (id: string) => {
    startTransition(async () => {
      const res = await deleteOAuthAppAction(id);
      if (res.success) {
        toast.success("Aplicação OAuth2 eliminada com sucesso");
        queryClient.invalidateQueries({ queryKey: ["oauth-apps"] });
        if (editingAppId === id) {
          handleCancelEdit();
        }
      } else {
        toast.error(res.error || "Erro ao eliminar aplicação");
      }
      setAppToDelete(null);
    });
  };

  const handleSubmitManual = (e: React.FormEvent) => {
    e.preventDefault();

    let finalValue = manualValue;
    if (manualType === "APPYPAY") {
      if (!manualName || !appypayClientId || !appypayClientSecret) {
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
    } else if (!manualName || !manualValue) {
      toast.error("Preencha o nome e o valor da chave");
      return;
    }

    startTransition(async () => {
      const res = await createCredentialAction({
        name: manualName,
        value: finalValue,
        type: manualType,
      });

      if (res.success) {
        toast.success("Credencial encriptada (AES-256) e guardada com sucesso!");
        queryClient.invalidateQueries({ queryKey: ["credentials"] });
        setManualName("");
        setManualValue("");
        setManualType("OPENAI");
        setAppypayClientId("");
        setAppypayClientSecret("");
        setAppypayRefKey("");
        setAppypayGpoKey("");
        onNavigateToSaved();
      } else {
        toast.error(res.error || "Falha ao criar credencial");
      }
    });
  };

  const currentPreset =
    OAUTH_PRESETS.find((p) => p.id === selectedPresetId) || OAUTH_PRESETS[0];

  return (
    <div className="space-y-8">
      {/* SEÇÃO 1: Catálogo de Presets Oficiais */}
      <div className="space-y-3">
        <div className="flex items-center justify-between">
          <div className="space-y-0.5">
            <h3 className="text-base font-semibold flex items-center gap-2">
              <Sparkles className="w-4 h-4 text-amber-500" />
              Catálogo de Provedores Oficiais (Presets 1-Clique)
            </h3>
            <p className="text-xs text-muted-foreground">
              Clique em qualquer serviço abaixo para carregar as configurações recomendadas e URLs oficiais.
            </p>
          </div>
        </div>

        <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 gap-3">
          {/* Provedor Oficial AppyPay Angola (Multicaixa M2M) */}
          <button
            type="button"
            onClick={() => {
              setFormType("manual");
              setManualType("APPYPAY");
              if (!manualName) setManualName("AppyPay Angola");
              if (formRef.current) {
                formRef.current.scrollIntoView({ behavior: "smooth", block: "start" });
              }
            }}
            className={`flex items-center gap-2.5 p-3 rounded-xl border text-left transition-all relative overflow-hidden group ${
              formType === "manual" && manualType === "APPYPAY"
                ? "border-primary bg-primary/5 shadow-xs ring-1 ring-primary/40"
                : "border-border/80 bg-card hover:bg-muted/40 hover:border-border"
            }`}
          >
            <div className="p-2 rounded-lg bg-muted/60 border shrink-0 flex items-center justify-center">
              <img
                src="https://images.squarespace-cdn.com/content/v1/655c8b45c20c8d668149b530/7038b369-81e2-4df7-ad45-0859e4feb9d8/favicon.ico"
                alt="AppyPay"
                className="w-4 h-4 object-contain rounded-xs"
              />
            </div>
            <div className="min-w-0 flex-1">
              <div className="font-semibold text-xs truncate group-hover:text-primary transition-colors">
                AppyPay Angola
              </div>
              <div className="text-[10px] text-muted-foreground truncate">
                Multicaixa & GPO
              </div>
            </div>
            {formType === "manual" && manualType === "APPYPAY" && (
              <div className="w-2 h-2 rounded-full bg-primary absolute top-2 right-2" />
            )}
          </button>

          {/* Provedor Oficial ElevenLabs (AI Voice & Speech) */}
          <button
            type="button"
            onClick={() => {
              setFormType("manual");
              setManualType("ELEVENLABS");
              if (!manualName) setManualName("ElevenLabs Key");
              if (formRef.current) {
                formRef.current.scrollIntoView({ behavior: "smooth", block: "start" });
              }
            }}
            className={`flex items-center gap-2.5 p-3 rounded-xl border text-left transition-all relative overflow-hidden group ${
              formType === "manual" && manualType === "ELEVENLABS"
                ? "border-primary bg-primary/5 shadow-xs ring-1 ring-primary/40"
                : "border-border/80 bg-card hover:bg-muted/40 hover:border-border"
            }`}
          >
            <div className="p-2 rounded-lg bg-muted/60 border shrink-0 flex items-center justify-center">
              <img
                src="https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/elevenlabs/default.svg"
                alt="ElevenLabs"
                className="w-4 h-4 object-contain rounded-xs"
              />
            </div>
            <div className="min-w-0 flex-1">
              <div className="font-semibold text-xs truncate group-hover:text-primary transition-colors">
                ElevenLabs
              </div>
              <div className="text-[10px] text-muted-foreground truncate">
                AI Voice & Speech
              </div>
            </div>
            {formType === "manual" && manualType === "ELEVENLABS" && (
              <div className="w-2 h-2 rounded-full bg-primary absolute top-2 right-2" />
            )}
          </button>

          {OAUTH_PRESETS.map((p) => {
            const isSelected = formType === "oauth" && selectedPresetId === p.id;
            return (
              <button
                key={p.id}
                type="button"
                onClick={() => applyPreset(p)}
                className={`flex items-center gap-2.5 p-3 rounded-xl border text-left transition-all relative overflow-hidden group ${
                  isSelected
                    ? "border-primary bg-primary/5 shadow-xs ring-1 ring-primary/40"
                    : "border-border/80 bg-card hover:bg-muted/40 hover:border-border"
                }`}
              >
                <div className="p-2 rounded-lg bg-muted/60 border shrink-0 flex items-center justify-center">
                  {p.logo("w-4 h-4")}
                </div>
                <div className="min-w-0 flex-1">
                  <div className="font-semibold text-xs truncate group-hover:text-primary transition-colors">
                    {p.name.split("/")[0].trim()}
                  </div>
                  <div className="text-[10px] text-muted-foreground truncate">
                    {p.id === "custom" ? "Configuração Manual" : "Preset Oficial"}
                  </div>
                </div>
                {isSelected && (
                  <div className="w-2 h-2 rounded-full bg-primary absolute top-2 right-2" />
                )}
              </button>
            );
          })}
        </div>
      </div>

      {/* SEÇÃO 2: Formulário Integrado de Criação / Edição */}
      <div ref={formRef} className="space-y-4">
        <div className="flex items-center justify-between border-b pb-3">
          <div className="space-y-0.5">
            <h3 className="text-base font-semibold flex items-center gap-2">
              <Settings2 className="w-4 h-4 text-primary" />
              {editingAppId ? "Editar Aplicação OAuth2" : "Adicionar Nova Integração ou Chave"}
            </h3>
            <p className="text-xs text-muted-foreground">
              Configure credenciais para nós de IA, APIs REST ou autenticação OAuth2.
            </p>
          </div>
          {editingAppId && (
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={handleCancelEdit}
              className="gap-1.5 text-xs text-muted-foreground hover:text-foreground"
            >
              <RotateCcw className="w-3.5 h-3.5" />
              Cancelar Edição
            </Button>
          )}
        </div>

        <Tabs
          value={formType}
          onValueChange={(v) => setFormType(v as "oauth" | "manual")}
          className="w-full"
        >
          <TabsList className="grid w-full grid-cols-2 max-w-md mb-4">
            <TabsTrigger value="oauth" className="gap-2 text-xs">
              <Layers className="w-3.5 h-3.5" />
              Aplicação OAuth2
            </TabsTrigger>
            <TabsTrigger value="manual" className="gap-2 text-xs">
              <KeyRound className="w-3.5 h-3.5" />
              Chave de API / Token Manual
            </TabsTrigger>
          </TabsList>

          {/* SUB-ABA: Formulário OAuth2 */}
          <TabsContent value="oauth">
            <form
              onSubmit={handleSubmitOAuth}
              className="space-y-4 bg-card/50 border border-border/80 p-5 rounded-xl backdrop-blur-xs"
            >
              <div className="flex items-center gap-3 p-3 rounded-lg bg-muted/40 border text-xs">
                <div className="p-2 rounded-md bg-background border shrink-0">
                  {currentPreset.logo("w-5 h-5")}
                </div>
                <div className="space-y-0.5 flex-1 min-w-0">
                  <span className="font-semibold text-foreground block">
                    {editingAppId ? "A editar integração para:" : "Preset ativo:"}{" "}
                    {currentPreset.name}
                  </span>
                  <span className="text-[11px] text-muted-foreground">
                    Insira as credenciais do portal de desenvolvedores do provedor.
                  </span>
                </div>
              </div>

              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div className="space-y-1.5">
                  <Label htmlFor="appName" className="text-xs font-semibold">
                    Nome da Aplicação <span className="text-destructive">*</span>
                  </Label>
                  <Input
                    id="appName"
                    placeholder="Ex: Google Workspace Corporativo"
                    value={appName}
                    onChange={(e) => setAppName(e.target.value)}
                    required
                    className="text-xs h-9"
                  />
                </div>

                <div className="space-y-1.5">
                  <Label htmlFor="clientId" className="text-xs font-semibold">
                    Client ID / Chave da Aplicação <span className="text-destructive">*</span>
                  </Label>
                  <Input
                    id="clientId"
                    placeholder="ex: 123456789.apps.googleusercontent.com"
                    value={clientId}
                    onChange={(e) => setClientId(e.target.value)}
                    required
                    className="text-xs h-9 font-mono"
                  />
                </div>
              </div>

              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div className="space-y-1.5">
                  <Label htmlFor="clientSecret" className="text-xs font-semibold">
                    Client Secret / Segredo{" "}
                    {!editingAppId && <span className="text-destructive">*</span>}
                    {editingAppId && (
                      <span className="text-[10px] text-muted-foreground font-normal ml-1">
                        (deixe vazio para manter atual)
                      </span>
                    )}
                  </Label>
                  <Input
                    id="clientSecret"
                    type="password"
                    placeholder={
                      editingAppId
                        ? "•••••••••••••••• (Inalterado)"
                        : "ex: GOCSPX-abc123xyz..."
                    }
                    value={clientSecret}
                    onChange={(e) => setClientSecret(e.target.value)}
                    required={!editingAppId}
                    className="text-xs h-9 font-mono"
                  />
                </div>

                <div className="space-y-1.5">
                  <Label htmlFor="scopes" className="text-xs font-semibold">
                    Escopos / Permissões (Scopes)
                  </Label>
                  <Input
                    id="scopes"
                    placeholder="ex: read_orders,write_orders email profile"
                    value={scopes}
                    onChange={(e) => setScopes(e.target.value)}
                    className="text-xs h-9 font-mono"
                  />
                </div>
              </div>

              <div className="pt-1">
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  onClick={() => setShowAdvancedUrls(!showAdvancedUrls)}
                  className="gap-1 text-xs text-muted-foreground hover:text-foreground h-8 px-2"
                >
                  {showAdvancedUrls ? (
                    <ChevronUp className="w-3.5 h-3.5" />
                  ) : (
                    <ChevronDown className="w-3.5 h-3.5" />
                  )}
                  {showAdvancedUrls ? "Ocultar URLs de Endpoint" : "Personalizar URLs de Autorização e Token"}
                </Button>
              </div>

              {showAdvancedUrls && (
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4 p-3.5 rounded-lg bg-muted/20 border border-dashed">
                  <div className="space-y-1.5">
                    <Label htmlFor="authUrl" className="text-xs font-semibold">
                      Authorization Endpoint URL <span className="text-destructive">*</span>
                    </Label>
                    <Input
                      id="authUrl"
                      placeholder="https://..."
                      value={authUrl}
                      onChange={(e) => setAuthUrl(e.target.value)}
                      required
                      className="text-xs h-8 font-mono"
                    />
                  </div>

                  <div className="space-y-1.5">
                    <Label htmlFor="tokenUrl" className="text-xs font-semibold">
                      Token Endpoint URL <span className="text-destructive">*</span>
                    </Label>
                    <Input
                      id="tokenUrl"
                      placeholder="https://..."
                      value={tokenUrl}
                      onChange={(e) => setTokenUrl(e.target.value)}
                      required
                      className="text-xs h-8 font-mono"
                    />
                  </div>
                </div>
              )}

              <div className="flex justify-end gap-2 pt-2">
                {editingAppId && (
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onClick={handleCancelEdit}
                    disabled={isPending}
                    className="text-xs"
                  >
                    Cancelar
                  </Button>
                )}
                <Button
                  type="submit"
                  size="sm"
                  disabled={isPending}
                  className="gap-1.5 text-xs bg-primary hover:bg-primary/90 text-primary-foreground font-semibold px-4"
                >
                  {isPending ? (
                    <>
                      <div className="w-3.5 h-3.5 rounded-full border-2 border-primary-foreground border-t-transparent animate-spin" />
                      <span>A guardar...</span>
                    </>
                  ) : (
                    <>
                      <Check className="w-3.5 h-3.5" />
                      <span>
                        {editingAppId ? "Atualizar Aplicação" : "Guardar Integração OAuth2"}
                      </span>
                    </>
                  )}
                </Button>
              </div>
            </form>
          </TabsContent>

          {/* SUB-ABA: Chave Manual / API Key */}
          <TabsContent value="manual">
            <form
              onSubmit={handleSubmitManual}
              className="space-y-4 bg-card/50 border border-border/80 p-5 rounded-xl backdrop-blur-xs max-w-2xl"
            >
              <div className="space-y-1.5">
                <Label htmlFor="manualName" className="text-xs font-semibold">
                  Nome da Credencial <span className="text-destructive">*</span>
                </Label>
                <Input
                  id="manualName"
                  placeholder="Ex: Minha Chave OpenAI de Produção"
                  value={manualName}
                  onChange={(e) => setManualName(e.target.value)}
                  required
                  className="text-xs h-9"
                />
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="manualType" className="text-xs font-semibold">
                  Tipo / Serviço
                </Label>
                <select
                  id="manualType"
                  value={manualType}
                  onChange={(e) => setManualType(e.target.value)}
                  className="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1.5 text-xs ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                >
                  <option value="OPENAI">OpenAI API Key (sk-...)</option>
                  <option value="DEEPSEEK">DeepSeek API Key (sk-...)</option>
                  <option value="ELEVENLABS">ElevenLabs API Key (xi-api-key)</option>
                  <option value="APPYPAY">AppyPay Angola (Multicaixa & GPO Express)</option>
                  <option value="NVIDIA">NVIDIA NIM API Key (nvapi-...)</option>
                  <option value="GEMINI">Google Gemini API Key (AIzaSy...)</option>
                  <option value="ANTHROPIC">Anthropic Claude API Key (sk-ant-...)</option>
                  <option value="OPENAI_COMPATIBLE">
                    OpenAI-Compatible / Local LLM (Ollama, Groq, OpenRouter)
                  </option>
                  <option value="BEARER">Bearer Token</option>
                  <option value="BASIC">Basic Authentication</option>
                  <option value="API_KEY">API Key Genérica</option>
                </select>
              </div>

              {manualType === "APPYPAY" ? (
                <div className="space-y-3 p-3.5 rounded-lg border bg-muted/20">
                  <div className="space-y-1">
                    <Label htmlFor="setupAppypayEnv" className="text-xs font-semibold">
                      Ambiente AppyPay
                    </Label>
                    <select
                      id="setupAppypayEnv"
                      value={appypayEnv}
                      onChange={(e) => setAppypayEnv(e.target.value)}
                      className="flex h-8 w-full rounded-md border border-input bg-background px-3 py-1 text-xs"
                    >
                      <option value="sandbox">Sandbox (Ambiente de Testes)</option>
                      <option value="production">Produção (Live / Real)</option>
                    </select>
                  </div>

                  <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                    <div className="space-y-1">
                      <Label htmlFor="setupAppypayClientId" className="text-xs font-semibold">
                        Client ID <span className="text-destructive">*</span>
                      </Label>
                      <Input
                        id="setupAppypayClientId"
                        placeholder="GUID do Client ID"
                        value={appypayClientId}
                        onChange={(e) => setAppypayClientId(e.target.value)}
                        required
                        className="text-xs h-8 font-mono"
                      />
                    </div>
                    <div className="space-y-1">
                      <Label htmlFor="setupAppypayClientSecret" className="text-xs font-semibold">
                        Client Secret <span className="text-destructive">*</span>
                      </Label>
                      <Input
                        id="setupAppypayClientSecret"
                        type="password"
                        placeholder="Segredo da aplicação"
                        value={appypayClientSecret}
                        onChange={(e) => setAppypayClientSecret(e.target.value)}
                        required
                        className="text-xs h-8 font-mono"
                      />
                    </div>
                  </div>

                  <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                    <div className="space-y-1">
                      <Label htmlFor="setupAppypayRefKey" className="text-xs">
                        Chave Referência (Ref Key)
                      </Label>
                      <Input
                        id="setupAppypayRefKey"
                        placeholder="Chave do canal REF"
                        value={appypayRefKey}
                        onChange={(e) => setAppypayRefKey(e.target.value)}
                        className="text-xs h-8 font-mono"
                      />
                    </div>
                    <div className="space-y-1">
                      <Label htmlFor="setupAppypayGpoKey" className="text-xs">
                        Chave MCX (GPO Key)
                      </Label>
                      <Input
                        id="setupAppypayGpoKey"
                        placeholder="Chave do canal GPO"
                        value={appypayGpoKey}
                        onChange={(e) => setAppypayGpoKey(e.target.value)}
                        className="text-xs h-8 font-mono"
                      />
                    </div>
                  </div>
                </div>
              ) : (
                <div className="space-y-1.5">
                  <Label htmlFor="manualValue" className="text-xs font-semibold">
                    Segredo / Chave Secreta <span className="text-destructive">*</span>
                  </Label>
                  <Input
                    id="manualValue"
                    type="password"
                    placeholder={
                      manualType === "NVIDIA"
                        ? "nvapi-..."
                        : manualType === "GEMINI"
                        ? "AIzaSy..."
                        : manualType === "ANTHROPIC"
                        ? "sk-ant-..."
                        : "sk-..."
                    }
                    value={manualValue}
                    onChange={(e) => setManualValue(e.target.value)}
                    required
                    className="text-xs h-9 font-mono"
                  />
                </div>
              )}

              <div className="flex justify-end pt-2">
                <Button
                  type="submit"
                  size="sm"
                  disabled={isPending}
                  className="gap-1.5 text-xs bg-primary hover:bg-primary/90 text-primary-foreground font-semibold px-4"
                >
                  {isPending ? (
                    <>
                      <div className="w-3.5 h-3.5 rounded-full border-2 border-primary-foreground border-t-transparent animate-spin" />
                      <span>A guardar...</span>
                    </>
                  ) : (
                    <>
                      <Check className="w-3.5 h-3.5" />
                      <span>Guardar Chave no Cofre</span>
                    </>
                  )}
                </Button>
              </div>
            </form>
          </TabsContent>
        </Tabs>
      </div>

      {/* SEÇÃO 3: Gestão de Aplicações OAuth2 Cadastradas (Tabela CRUD) */}
      <div className="space-y-3 pt-4 border-t">
        <div className="space-y-0.5">
          <h3 className="text-base font-semibold flex items-center gap-2">
            <Layers className="w-4 h-4 text-primary" />
            Integrações OAuth2 Cadastradas ({oauthApps.length})
          </h3>
          <p className="text-xs text-muted-foreground">
            Gerencie, edite ou exclua os dados das aplicações cadastradas.
          </p>
        </div>

        <div className="border rounded-xl bg-card shadow-xs overflow-hidden">
          <Table>
            <TableHeader>
              <TableRow className="bg-muted/40 hover:bg-muted/40">
                <TableHead className="py-3 px-5 text-xs font-semibold text-muted-foreground uppercase">
                  Aplicação
                </TableHead>
                <TableHead className="py-3 px-5 text-xs font-semibold text-muted-foreground uppercase">
                  Client ID
                </TableHead>
                <TableHead className="py-3 px-5 text-xs font-semibold text-muted-foreground uppercase">
                  Endpoint de Autorização
                </TableHead>
                <TableHead className="text-right py-3 px-5 text-xs font-semibold text-muted-foreground uppercase">
                  Ações
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {isLoading ? (
                <TableRow>
                  <TableCell colSpan={4} className="text-center h-24 text-muted-foreground text-xs">
                    A carregar lista de integrações...
                  </TableCell>
                </TableRow>
              ) : oauthApps.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={4} className="text-center h-28 text-muted-foreground text-xs">
                    Nenhuma aplicação OAuth2 cadastrada. Use os presets acima para adicionar.
                  </TableCell>
                </TableRow>
              ) : (
                oauthApps.map((app) => {
                  const preset = getOAuthPresetByApp(app.name, app.auth_url);
                  const isBeingEdited = editingAppId === app.id;

                  return (
                    <TableRow
                      key={app.id}
                      className={`hover:bg-muted/40 transition-colors ${
                        isBeingEdited ? "bg-primary/5" : ""
                      }`}
                    >
                      <TableCell className="font-medium py-3 px-5">
                        <div className="flex items-center gap-2.5">
                          <div className="p-1.5 rounded-md bg-muted/60 border shrink-0">
                            {preset.logo("w-4 h-4")}
                          </div>
                          <span className="font-semibold text-xs">{app.name}</span>
                        </div>
                      </TableCell>
                      <TableCell className="py-3 px-5 font-mono text-xs text-muted-foreground max-w-xs truncate">
                        {app.client_id}
                      </TableCell>
                      <TableCell className="py-3 px-5 font-mono text-xs text-muted-foreground max-w-xs truncate">
                        {app.auth_url}
                      </TableCell>
                      <TableCell className="text-right py-3 px-5">
                        <div className="flex items-center justify-end gap-1">
                          <Button
                            variant="ghost"
                            size="icon"
                            className="h-7 w-7 text-muted-foreground hover:text-foreground"
                            onClick={() => handleStartEdit(app)}
                            title="Editar Aplicação"
                          >
                            <Pencil className="w-3.5 h-3.5" />
                          </Button>
                          <Button
                            variant="ghost"
                            size="icon"
                            className="h-7 w-7 text-muted-foreground hover:text-destructive hover:bg-destructive/10"
                            onClick={() => setAppToDelete({ id: app.id, name: app.name })}
                            title="Eliminar Aplicação"
                          >
                            <Trash2 className="w-3.5 h-3.5" />
                          </Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  );
                })
              )}
            </TableBody>
          </Table>
        </div>
      </div>

      {/* Delete Confirmation Modal for OAuth Apps */}
      <AlertDialog
        open={Boolean(appToDelete)}
        onOpenChange={(open) => !open && setAppToDelete(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Eliminar Aplicação OAuth2</AlertDialogTitle>
            <AlertDialogDescription>
              Tem a certeza que deseja eliminar a aplicação <strong>{appToDelete?.name}</strong>?
              As conexões criadas a partir desta aplicação poderão deixar de funcionar.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={isPending}>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              disabled={isPending}
              onClick={() => appToDelete && handleDeleteApp(appToDelete.id)}
            >
              {isPending ? "A eliminar..." : "Sim, eliminar"}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
