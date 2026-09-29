import { useState, useEffect, useTransition } from "react";
import { toast } from "sonner";
import {
  Layers,
  Info,
  KeyRound,
  Shield,
  Search,
  Eye,
  EyeOff,
  ChevronDown,
  ChevronUp,
  ExternalLink,
  Check,
  Loader2,
  Lock,
  Globe,
  Plus,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
  SheetFooter,
} from "@/components/ui/sheet";
import {
  OAUTH_PRESETS,
  OAuthPreset,
  getOAuthPresetByApp,
} from "../config/oauth-presets";
import {
  GoogleLogo,
  OpenAILogo,
  DeepSeekLogo,
  GeminiLogo,
  AnthropicLogo,
  ElevenLabsLogo,
  GitHubLogo,
  MicrosoftLogo,
  NotionLogo,
  SlackLogo,
  DiscordLogo,
  AppyPayLogo,
  PostgreSQLLogo,
  MySQLLogo,
  RedisLogo,
  getCredentialLogo,
} from "../config/credential-icons";
import { OAuthApp } from "../types/credential.types";
import {
  registerOAuthAppAction,
  updateOAuthAppAction,
  createCredentialAction,
  connectOAuthAppAction,
} from "../actions/credential.actions";
import { useQueryClient } from "@tanstack/react-query";
import { cn } from "@/lib/utils";

export interface CredentialDrawerProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  initialMode?: "preset" | "manual";
  initialPresetId?: string;
  editingApp?: OAuthApp | null;
  onSuccess?: () => void;
}

interface ProviderItem {
  id: string;
  name: string;
  category: string;
  subtitle: string;
  type: "oauth" | "appypay" | "manual";
  presetId?: string;
  manualType?: string;
  logo: (className?: string) => React.ReactNode;
  helpUrl?: string;
  helpText?: string;
}

export function CredentialDrawer({
  open,
  onOpenChange,
  initialMode = "preset",
  initialPresetId = "google",
  editingApp,
  onSuccess,
}: CredentialDrawerProps) {
  const [isPending, startTransition] = useTransition();
  const queryClient = useQueryClient();

  const [mode, setMode] = useState<"preset" | "manual">(initialMode);
  const [searchQuery, setSearchQuery] = useState("");
  const [selectedProviderId, setSelectedProviderId] = useState(initialPresetId);
  const [showAdvancedUrls, setShowAdvancedUrls] = useState(false);
  const [showSecret, setShowSecret] = useState(false);

  // --- State for OAuth Apps ---
  const [appName, setAppName] = useState("Google Workspace App");
  const [clientId, setClientId] = useState("");
  const [clientSecret, setClientSecret] = useState("");
  const [authUrl, setAuthUrl] = useState("https://accounts.google.com/o/oauth2/v2/auth");
  const [tokenUrl, setTokenUrl] = useState("https://oauth2.googleapis.com/token");
  const [scopes, setScopes] = useState(
    "https://www.googleapis.com/auth/gmail.readonly https://www.googleapis.com/auth/drive.readonly email profile"
  );

  // --- State for AppyPay Angola ---
  const [appypayName, setAppypayName] = useState("AppyPay Multicaixa");
  const [appypayEnv, setAppypayEnv] = useState("sandbox");
  const [appypayClientId, setAppypayClientId] = useState("");
  const [appypayClientSecret, setAppypayClientSecret] = useState("");
  const [appypayRefKey, setAppypayRefKey] = useState("");
  const [appypayGpoKey, setAppypayGpoKey] = useState("");

  // --- State for Manual Key Form ---
  const [manualName, setManualName] = useState("");
  const [manualValue, setManualValue] = useState("");
  const [manualType, setManualType] = useState("OPENAI");

  // Providers catalog list combining presets + regional/AI providers
  const providers: ProviderItem[] = [
    {
      id: "google",
      name: "Google Workspace",
      subtitle: "Preset Oficial (Gmail, Drive)",
      category: "Produtividade",
      type: "oauth",
      presetId: "google",
      logo: (cn = "w-4 h-4") => <GoogleLogo className={cn} />,
      helpUrl: "https://console.cloud.google.com/apis/credentials",
      helpText: "Insira o Client ID e Client Secret obtidos no Google Cloud Console com acesso a Google Drive e Gmail APIs.",
    },
    {
      id: "appypay",
      name: "AppyPay Angola",
      subtitle: "Multicaixa & GPO Oficial",
      category: "Pagamentos",
      type: "appypay",
      logo: (cn = "w-4 h-4") => <AppyPayLogo className={cn} />,
      helpUrl: "https://appypay.ao/developer",
      helpText: "Credenciais de API e GPO obtidas no portal de desenvolvedores da AppyPay Angola.",
    },
    {
      id: "github",
      name: "GitHub",
      subtitle: "Preset Oficial (Repo, Issues)",
      category: "Desenvolvimento",
      type: "oauth",
      presetId: "github",
      logo: (cn = "w-4 h-4") => <GitHubLogo className={cn} />,
      helpUrl: "https://github.com/settings/developers",
      helpText: "Crie um OAuth App no GitHub Developer Settings para autorizar operações de repositório e utilizador.",
    },
    {
      id: "openai",
      name: "OpenAI",
      subtitle: "GPT-4o & Embeddings",
      category: "IA & Modelos",
      type: "manual",
      manualType: "OPENAI",
      logo: (cn = "w-4 h-4") => <OpenAILogo className={cn} />,
      helpUrl: "https://platform.openai.com/api-keys",
      helpText: "Chave secreta obtida na plataforma OpenAI (sk-...).",
    },
    {
      id: "deepseek",
      name: "DeepSeek",
      subtitle: "Chave de API LLM Oficial",
      category: "IA & Modelos",
      type: "manual",
      manualType: "DEEPSEEK",
      logo: (cn = "w-4 h-4") => <DeepSeekLogo className={cn} />,
      helpUrl: "https://platform.deepseek.com/api_keys",
      helpText: "Chave de API obtida no painel de desenvolvedor da DeepSeek (sk-...).",
    },
    {
      id: "gemini",
      name: "Google Gemini",
      subtitle: "Gemini 1.5 Flash / Pro API",
      category: "IA & Modelos",
      type: "manual",
      manualType: "GOOGLE_GEMINI",
      logo: (cn = "w-4 h-4") => <GeminiLogo className={cn} />,
      helpUrl: "https://aistudio.google.com/app/apikey",
      helpText: "Chave de API obtida no Google AI Studio (AIza...).",
    },
    {
      id: "anthropic",
      name: "Anthropic Claude",
      subtitle: "Claude 3.5 Sonnet & Haiku",
      category: "IA & Modelos",
      type: "manual",
      manualType: "ANTHROPIC",
      logo: (cn = "w-4 h-4") => <AnthropicLogo className={cn} />,
      helpUrl: "https://console.anthropic.com/settings/keys",
      helpText: "Chave de API obtida no console da Anthropic (sk-ant-...).",
    },
    {
      id: "elevenlabs",
      name: "ElevenLabs",
      subtitle: "AI Voice & Speech",
      category: "IA & Modelos",
      type: "manual",
      manualType: "ELEVENLABS",
      logo: (cn = "w-4 h-4") => <ElevenLabsLogo className={cn} />,
      helpUrl: "https://elevenlabs.io/app/speech-synthesis",
      helpText: "Chave de API obtida nas definições de perfil da ElevenLabs.",
    },
    {
      id: "notion",
      name: "Notion",
      subtitle: "Preset Oficial (Pages, DB)",
      category: "Produtividade",
      type: "oauth",
      presetId: "notion",
      logo: (cn = "w-4 h-4") => <NotionLogo className={cn} />,
      helpUrl: "https://www.notion.so/my-integrations",
      helpText: "OAuth Client ID e Client Secret obtidos no Notion Developer Portal.",
    },
    {
      id: "slack",
      name: "Slack",
      subtitle: "Preset Oficial (Canais, Mensagens)",
      category: "Comunicação",
      type: "oauth",
      presetId: "slack",
      logo: (cn = "w-4 h-4") => <SlackLogo className={cn} />,
      helpUrl: "https://api.slack.com/apps",
      helpText: "Crie um Slack App com permissões de chat:write e canais públicos.",
    },
    {
      id: "microsoft",
      name: "Microsoft",
      subtitle: "Outlook, OneDrive & Graph",
      category: "Produtividade",
      type: "oauth",
      presetId: "microsoft",
      logo: (cn = "w-4 h-4") => <MicrosoftLogo className={cn} />,
      helpUrl: "https://portal.azure.com/#view/Microsoft_AAD_RegisteredApps",
      helpText: "Aplicação registada no Microsoft Entra ID (Azure AD).",
    },
    {
      id: "postgresql",
      name: "PostgreSQL",
      subtitle: "Base de Dados Relacional",
      category: "Bancos de Dados",
      type: "manual",
      manualType: "POSTGRESQL",
      logo: (cn = "w-4 h-4") => <PostgreSQLLogo className={cn} />,
      helpText: "String de conexão ou credenciais de acesso ao PostgreSQL.",
    },
    {
      id: "mysql",
      name: "MySQL",
      subtitle: "Base de Dados Relacional",
      category: "Bancos de Dados",
      type: "manual",
      manualType: "MYSQL",
      logo: (cn = "w-4 h-4") => <MySQLLogo className={cn} />,
      helpText: "String de conexão ou credenciais de acesso ao MySQL.",
    },
    {
      id: "redis",
      name: "Redis",
      subtitle: "Cache & In-Memory Store",
      category: "Bancos de Dados",
      type: "manual",
      manualType: "REDIS",
      logo: (cn = "w-4 h-4") => <RedisLogo className={cn} />,
      helpText: "URL de conexão ou password do servidor Redis.",
    },
    {
      id: "custom-oauth",
      name: "Custom OAuth2",
      subtitle: "Qualquer Provedor OAuth2",
      category: "Personalizado",
      type: "oauth",
      presetId: "custom",
      logo: (cn = "w-4 h-4") => <Globe className={cn} />,
      helpText: "Configure qualquer serviço compatível com o padrão OAuth2 RFC 6749.",
    },
  ];

  // Select provider and prefill
  const handleSelectProvider = (provider: ProviderItem) => {
    setSelectedProviderId(provider.id);

    if (provider.type === "oauth") {
      const preset = OAUTH_PRESETS.find((p) => p.id === provider.presetId);
      if (preset && preset.id !== "custom") {
        setAppName(`${provider.name} App`);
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
    } else if (provider.type === "manual") {
      setManualName(`${provider.name} API Key`);
      setManualType(provider.manualType || "GENERIC");
      setManualValue("");
    } else if (provider.type === "appypay") {
      setAppypayName("AppyPay Angola Produção");
    }
  };

  // Sync editing mode
  useEffect(() => {
    if (editingApp) {
      setMode("preset");
      const matchedPreset = OAUTH_PRESETS.find(
        (p) => p.auth_url === editingApp.auth_url
      );
      if (matchedPreset) {
        setSelectedProviderId(matchedPreset.id);
      } else {
        setSelectedProviderId("custom-oauth");
      }
      setAppName(editingApp.name);
      setClientId(editingApp.client_id);
      setClientSecret("");
      setAuthUrl(editingApp.auth_url);
      setTokenUrl(editingApp.token_url);
      setScopes(editingApp.scopes || "");
      setShowAdvancedUrls(true);
    } else {
      // Reset defaults
      const defaultProvider = providers.find((p) => p.id === initialPresetId) || providers[0];
      handleSelectProvider(defaultProvider);
      setClientId("");
      setClientSecret("");
      setManualName("");
      setManualValue("");
      setShowAdvancedUrls(false);
    }
  }, [editingApp, open, initialPresetId]);

  const filteredProviders = providers.filter(
    (p) =>
      p.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
      p.subtitle.toLowerCase().includes(searchQuery.toLowerCase()) ||
      p.category.toLowerCase().includes(searchQuery.toLowerCase())
  );

  const selectedProvider =
    providers.find((p) => p.id === selectedProviderId) || providers[0];

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();

    if (mode === "manual") {
      if (!manualName.trim() || !manualValue.trim()) {
        toast.error("Por favor, preencha o nome e o valor da chave");
        return;
      }

      startTransition(async () => {
        const res = await createCredentialAction({
          name: manualName.trim(),
          type: manualType,
          value: manualValue.trim(),
        });

        if (res.success) {
          toast.success("Credencial guardada no cofre com encriptação AES-256-GCM!");
          queryClient.invalidateQueries({ queryKey: ["credentials"] });
          onSuccess?.();
          onOpenChange(false);
        } else {
          toast.error(res.error || "Erro ao guardar credencial");
        }
      });
      return;
    }

    // Mode is preset:
    if (selectedProvider.type === "appypay") {
      if (!appypayName.trim() || !appypayClientId.trim() || !appypayClientSecret.trim()) {
        toast.error("Por favor, preencha o Client ID e Client Secret da AppyPay");
        return;
      }

      const payload = {
        name: appypayName.trim(),
        type: "APPYPAY",
        value: JSON.stringify({
          environment: appypayEnv,
          client_id: appypayClientId.trim(),
          client_secret: appypayClientSecret.trim(),
          ref_key: appypayRefKey.trim(),
          gpo_key: appypayGpoKey.trim(),
        }),
      };

      startTransition(async () => {
        const res = await createCredentialAction(payload);
        if (res.success) {
          toast.success("Credencial AppyPay Angola guardada com sucesso!");
          queryClient.invalidateQueries({ queryKey: ["credentials"] });
          onSuccess?.();
          onOpenChange(false);
        } else {
          toast.error(res.error || "Erro ao guardar credencial");
        }
      });
      return;
    }

    if (selectedProvider.type === "manual") {
      if (!manualName.trim() || !manualValue.trim()) {
        toast.error("Por favor, preencha o valor da chave de API");
        return;
      }

      startTransition(async () => {
        const res = await createCredentialAction({
          name: manualName.trim(),
          type: selectedProvider.manualType || "API_KEY",
          value: manualValue.trim(),
        });

        if (res.success) {
          toast.success(`Chave '${manualName}' guardada com encriptação AES-256-GCM!`);
          queryClient.invalidateQueries({ queryKey: ["credentials"] });
          onSuccess?.();
          onOpenChange(false);
        } else {
          toast.error(res.error || "Erro ao guardar credencial");
        }
      });
      return;
    }

    // OAuth App
    if (!appName.trim() || !clientId.trim() || !clientSecret.trim()) {
      toast.error("Por favor, preencha o Client ID e Client Secret da aplicação");
      return;
    }

    if (!authUrl.trim() || !tokenUrl.trim()) {
      toast.error("URLs de autorização e token são obrigatórias");
      return;
    }

    const payload = {
      name: appName.trim(),
      client_id: clientId.trim(),
      client_secret: clientSecret.trim(),
      auth_url: authUrl.trim(),
      token_url: tokenUrl.trim(),
      scopes: scopes.trim(),
    };

    startTransition(async () => {
      let res;
      if (editingApp) {
        res = await updateOAuthAppAction(editingApp.id, payload);
      } else {
        res = await registerOAuthAppAction(payload);
      }

      if (res.success) {
        toast.success(
          editingApp
            ? "Integração OAuth2 atualizada com sucesso!"
            : "Integração OAuth2 configurada com sucesso!"
        );
        queryClient.invalidateQueries({ queryKey: ["oauth-apps"] });
        queryClient.invalidateQueries({ queryKey: ["credentials"] });
        onSuccess?.();
        onOpenChange(false);
      } else {
        toast.error(res.error || "Erro ao salvar integração OAuth2");
      }
    });
  };

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent
        side="right"
        className="w-full sm:!max-w-[560px] p-0 flex flex-col gap-0 bg-background border-l border-border shadow-2xl z-50 overflow-hidden"
      >
        {/* Drawer Header (Stitch style) */}
        <SheetHeader className="px-6 py-4 border-b border-border/80 bg-card/50 flex flex-col gap-1 text-left shrink-0">
          <div className="flex items-center gap-2">
            <span className="w-2 h-2 rounded-full bg-primary animate-pulse" />
            <SheetTitle className="text-base font-bold text-foreground tracking-tight">
              {editingApp
                ? "Editar Integração OAuth2"
                : "Nova Credencial ou Integração"}
            </SheetTitle>
          </div>
          <SheetDescription className="text-xs text-muted-foreground leading-relaxed">
            Selecione um provedor oficial com configurações recomendadas ou insira chaves manualmente.
          </SheetDescription>
        </SheetHeader>

        {/* Scrollable Form Body */}
        <div className="flex-1 overflow-y-auto p-6 space-y-6">
          {/* Mode Switcher */}
          {!editingApp && (
            <div className="p-1 bg-muted/60 rounded-lg flex items-center text-xs font-medium text-muted-foreground border border-border/60">
              <button
                type="button"
                onClick={() => setMode("preset")}
                className={cn(
                  "flex-1 py-1.5 px-3 rounded-md font-semibold flex items-center justify-center gap-1.5 transition-all cursor-pointer",
                  mode === "preset"
                    ? "bg-background text-foreground shadow-xs border border-border/60"
                    : "hover:text-foreground"
                )}
              >
                <Layers className="w-3.5 h-3.5 text-primary" />
                Provedores Oficiais (Presets)
              </button>
              <button
                type="button"
                onClick={() => setMode("manual")}
                className={cn(
                  "flex-1 py-1.5 px-3 rounded-md font-semibold flex items-center justify-center gap-1.5 transition-all cursor-pointer",
                  mode === "manual"
                    ? "bg-background text-foreground shadow-xs border border-border/60"
                    : "hover:text-foreground"
                )}
              >
                <KeyRound className="w-3.5 h-3.5 text-muted-foreground" />
                Chave Manual / Custom API
              </button>
            </div>
          )}

          {/* MODE 1: PROVEDORES OFICIAIS (PRESETS) */}
          {mode === "preset" && (
            <>
              {/* STEP 1: Provider Picker */}
              {!editingApp && (
                <div className="space-y-3">
                  <div className="flex items-center justify-between">
                    <label className="text-xs font-bold uppercase tracking-wider text-muted-foreground flex items-center gap-1.5">
                      <span className="w-4 h-4 rounded-full bg-primary/10 text-primary text-[10px] font-bold flex items-center justify-center">
                        1
                      </span>
                      Escolha o Provedor ou Serviço
                    </label>
                    <span className="text-[11px] text-muted-foreground font-mono">
                      {filteredProviders.length} disponíveis
                    </span>
                  </div>

                  {/* Search box */}
                  <div className="relative">
                    <Search className="absolute left-3 top-1/2 -translate-y-1/2 size-3.5 text-muted-foreground" />
                    <Input
                      type="text"
                      value={searchQuery}
                      onChange={(e) => setSearchQuery(e.target.value)}
                      placeholder="Pesquisar provedor ou API..."
                      className="text-xs pl-8 pr-4 py-2 h-9 rounded-lg bg-background"
                    />
                  </div>

                  {/* Compact Providers Grid (2 columns like Stitch) */}
                  <div className="grid grid-cols-2 gap-2 max-h-56 overflow-y-auto p-0.5">
                    {filteredProviders.map((provider) => {
                      const isSelected = selectedProviderId === provider.id;
                      return (
                        <div
                          key={provider.id}
                          onClick={() => handleSelectProvider(provider)}
                          className={cn(
                            "relative flex items-center gap-2.5 p-2.5 rounded-lg border cursor-pointer transition-all select-none",
                            isSelected
                              ? "border-2 border-primary bg-primary/5 shadow-2xs"
                              : "border-border/80 bg-card hover:border-border hover:bg-muted/30"
                          )}
                        >
                          <div className="w-7 h-7 rounded-md bg-background border border-border/60 flex items-center justify-center shrink-0 shadow-2xs">
                            {provider.logo("w-4 h-4")}
                          </div>
                          <div className="min-w-0 flex-1">
                            <p className="text-xs font-bold text-foreground truncate">
                              {provider.name}
                            </p>
                            <p className="text-[10px] text-muted-foreground truncate">
                              {provider.subtitle}
                            </p>
                          </div>
                          {isSelected && (
                            <span className="w-2 h-2 rounded-full bg-primary shrink-0" />
                          )}
                        </div>
                      );
                    })}
                  </div>
                </div>
              )}

              <hr className="border-border/60" />

              {/* STEP 2: Configuration Form */}
              <div className="space-y-4">
                <div className="flex items-center justify-between">
                  <label className="text-xs font-bold uppercase tracking-wider text-muted-foreground flex items-center gap-1.5">
                    <span className="w-4 h-4 rounded-full bg-primary/10 text-primary text-[10px] font-bold flex items-center justify-center">
                      2
                    </span>
                    Configurar {selectedProvider.name}
                  </label>
                  <span className="inline-flex items-center gap-1 text-[11px] font-semibold text-primary bg-primary/10 px-2 py-0.5 rounded-full border border-primary/20">
                    <span className="w-1.5 h-1.5 rounded-full bg-primary" />
                    {selectedProvider.type === "oauth"
                      ? "OAuth2 Oficial"
                      : selectedProvider.type === "appypay"
                      ? "GPO & Multicaixa"
                      : "API Key"}
                  </span>
                </div>

                {/* Contextual Info Banner */}
                {selectedProvider.helpText && (
                  <div className="p-3 bg-primary/5 border border-primary/20 rounded-lg flex items-start gap-2.5">
                    <div className="w-5 h-5 rounded bg-primary/10 text-primary flex items-center justify-center shrink-0 mt-0.5">
                      <Info className="w-3.5 h-3.5" />
                    </div>
                    <p className="text-[11px] text-foreground/90 leading-relaxed">
                      {selectedProvider.helpText}
                    </p>
                  </div>
                )}

                {/* Specific Form: AppyPay Angola */}
                {selectedProvider.type === "appypay" ? (
                  <div className="space-y-3">
                    <div>
                      <Label className="text-xs font-semibold">Nome da Conexão *</Label>
                      <Input
                        value={appypayName}
                        onChange={(e) => setAppypayName(e.target.value)}
                        placeholder="AppyPay Angola Produção"
                        className="text-xs mt-1"
                      />
                    </div>
                    <div className="grid grid-cols-2 gap-3">
                      <div>
                        <Label className="text-xs font-semibold">Ambiente</Label>
                        <select
                          value={appypayEnv}
                          onChange={(e) => setAppypayEnv(e.target.value)}
                          className="w-full text-xs mt-1 px-3 py-2 rounded-lg border border-border bg-background"
                        >
                          <option value="sandbox">Sandbox (Testes)</option>
                          <option value="production">Produção</option>
                        </select>
                      </div>
                      <div>
                        <Label className="text-xs font-semibold">Client ID *</Label>
                        <Input
                          value={appypayClientId}
                          onChange={(e) => setAppypayClientId(e.target.value)}
                          placeholder="client_id_..."
                          className="text-xs mt-1 font-mono"
                        />
                      </div>
                    </div>
                    <div>
                      <Label className="text-xs font-semibold">Client Secret *</Label>
                      <div className="relative mt-1">
                        <Input
                          type={showSecret ? "text" : "password"}
                          value={appypayClientSecret}
                          onChange={(e) => setAppypayClientSecret(e.target.value)}
                          placeholder="client_secret_..."
                          className="text-xs font-mono pr-9"
                        />
                        <button
                          type="button"
                          onClick={() => setShowSecret(!showSecret)}
                          className="absolute inset-y-0 right-0 pr-3 flex items-center text-muted-foreground hover:text-foreground"
                        >
                          {showSecret ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                        </button>
                      </div>
                    </div>
                    <div className="grid grid-cols-2 gap-3">
                      <div>
                        <Label className="text-xs font-semibold">Merchant / Ref Key</Label>
                        <Input
                          value={appypayRefKey}
                          onChange={(e) => setAppypayRefKey(e.target.value)}
                          placeholder="opcional"
                          className="text-xs mt-1 font-mono"
                        />
                      </div>
                      <div>
                        <Label className="text-xs font-semibold">Chave GPO / Webhook</Label>
                        <Input
                          value={appypayGpoKey}
                          onChange={(e) => setAppypayGpoKey(e.target.value)}
                          placeholder="opcional"
                          className="text-xs mt-1 font-mono"
                        />
                      </div>
                    </div>
                  </div>
                ) : selectedProvider.type === "manual" ? (
                  /* Manual Provider Form (DeepSeek, OpenAI, ElevenLabs) */
                  <div className="space-y-3">
                    <div>
                      <Label className="text-xs font-semibold">Nome da Credencial *</Label>
                      <Input
                        value={manualName}
                        onChange={(e) => setManualName(e.target.value)}
                        placeholder={`${selectedProvider.name} Produção`}
                        className="text-xs mt-1"
                      />
                    </div>
                    <div>
                      <div className="flex items-center justify-between mb-1">
                        <Label className="text-xs font-semibold">Chave de API / Segredo *</Label>
                        {selectedProvider.helpUrl && (
                          <a
                            href={selectedProvider.helpUrl}
                            target="_blank"
                            rel="noreferrer"
                            className="text-[11px] text-primary hover:underline flex items-center gap-1"
                          >
                            Onde encontrar? <ExternalLink className="w-2.5 h-2.5" />
                          </a>
                        )}
                      </div>
                      <div className="relative">
                        <Input
                          type={showSecret ? "text" : "password"}
                          value={manualValue}
                          onChange={(e) => setManualValue(e.target.value)}
                          placeholder="sk-..."
                          className="text-xs font-mono pr-9"
                        />
                        <button
                          type="button"
                          onClick={() => setShowSecret(!showSecret)}
                          className="absolute inset-y-0 right-0 pr-3 flex items-center text-muted-foreground hover:text-foreground"
                        >
                          {showSecret ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                        </button>
                      </div>
                    </div>
                  </div>
                ) : (
                  /* Standard OAuth2 Form (Google, GitHub, Slack, Notion, etc.) */
                  <div className="space-y-3">
                    <div>
                      <Label className="text-xs font-semibold">
                        Nome da Aplicação / Conexão *
                      </Label>
                      <Input
                        value={appName}
                        onChange={(e) => setAppName(e.target.value)}
                        placeholder="Google Workspace App"
                        className="text-xs mt-1 font-medium"
                      />
                    </div>

                    <div>
                      <div className="flex items-center justify-between mb-1">
                        <Label className="text-xs font-semibold">
                          Client ID / Chave da Aplicação *
                        </Label>
                        {selectedProvider.helpUrl && (
                          <a
                            href={selectedProvider.helpUrl}
                            target="_blank"
                            rel="noreferrer"
                            className="text-[11px] text-primary hover:underline flex items-center gap-1"
                          >
                            Onde encontrar? <ExternalLink className="w-2.5 h-2.5" />
                          </a>
                        )}
                      </div>
                      <Input
                        value={clientId}
                        onChange={(e) => setClientId(e.target.value)}
                        placeholder="503426102906-..."
                        className="text-xs font-mono"
                      />
                    </div>

                    <div>
                      <Label className="text-xs font-semibold">
                        Client Secret / Segredo da Aplicação *
                      </Label>
                      <div className="relative mt-1">
                        <Input
                          type={showSecret ? "text" : "password"}
                          value={clientSecret}
                          onChange={(e) => setClientSecret(e.target.value)}
                          placeholder="GOCSPX-..."
                          className="text-xs font-mono pr-9"
                        />
                        <button
                          type="button"
                          onClick={() => setShowSecret(!showSecret)}
                          className="absolute inset-y-0 right-0 pr-3 flex items-center text-muted-foreground hover:text-foreground"
                        >
                          {showSecret ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                        </button>
                      </div>
                    </div>

                    <div>
                      <Label className="text-xs font-semibold">
                        Escopos / Permissões (Scopes OAuth2)
                      </Label>
                      <Textarea
                        rows={2}
                        value={scopes}
                        onChange={(e) => setScopes(e.target.value)}
                        placeholder="https://www.googleapis.com/auth/..."
                        className="text-xs font-mono mt-1 leading-relaxed bg-muted/30"
                      />
                      <p className="text-[10px] text-muted-foreground mt-1">
                        Separe múltiplos escopos utilizando espaço ou quebra de linha.
                      </p>
                    </div>

                    {/* Collapsible Advanced URLs */}
                    <div className="border border-border/80 rounded-lg p-3 bg-card">
                      <button
                        type="button"
                        onClick={() => setShowAdvancedUrls(!showAdvancedUrls)}
                        className="w-full flex items-center justify-between text-xs font-medium text-foreground transition-colors cursor-pointer"
                      >
                        <span className="flex items-center gap-1.5">
                          <Globe className="w-3.5 h-3.5 text-muted-foreground" />
                          Configurações Avançadas de URLs (Autorização & Token)
                        </span>
                        {showAdvancedUrls ? (
                          <ChevronUp className="w-3.5 h-3.5 text-muted-foreground" />
                        ) : (
                          <ChevronDown className="w-3.5 h-3.5 text-muted-foreground" />
                        )}
                      </button>

                      {showAdvancedUrls && (
                        <div className="mt-3 pt-3 border-t border-border/60 space-y-3">
                          <div>
                            <Label className="text-[11px] font-semibold text-muted-foreground">
                              URL de Autorização (Auth URL)
                            </Label>
                            <Input
                              value={authUrl}
                              onChange={(e) => setAuthUrl(e.target.value)}
                              className="text-xs font-mono mt-1"
                            />
                          </div>
                          <div>
                            <Label className="text-[11px] font-semibold text-muted-foreground">
                              URL do Token (Token URL)
                            </Label>
                            <Input
                              value={tokenUrl}
                              onChange={(e) => setTokenUrl(e.target.value)}
                              className="text-xs font-mono mt-1"
                            />
                          </div>
                        </div>
                      )}
                    </div>
                  </div>
                )}
              </div>
            </>
          )}

          {/* MODE 2: CHAVE MANUAL / CUSTOM API */}
          {mode === "manual" && (
            <div className="space-y-4">
              <div className="flex items-center justify-between">
                <label className="text-xs font-bold uppercase tracking-wider text-muted-foreground flex items-center gap-1.5">
                  <KeyRound className="w-3.5 h-3.5 text-primary" />
                  Configurar Chave ou Token
                </label>
              </div>

              <div>
                <Label className="text-xs font-semibold">Nome da Credencial *</Label>
                <Input
                  value={manualName}
                  onChange={(e) => setManualName(e.target.value)}
                  placeholder="Ex: Minha Chave de Produção"
                  className="text-xs mt-1"
                />
              </div>

              <div>
                <Label className="text-xs font-semibold">Tipo de Provedor / Serviço *</Label>
                <select
                  value={manualType}
                  onChange={(e) => setManualType(e.target.value)}
                  className="w-full text-xs mt-1 px-3 py-2 rounded-lg border border-border bg-background"
                >
                  <option value="OPENAI">OpenAI (sk-...)</option>
                  <option value="DEEPSEEK">DeepSeek (sk-...)</option>
                  <option value="ANTHROPIC">Anthropic Claude</option>
                  <option value="ELEVENLABS">ElevenLabs Voice</option>
                  <option value="BEARER">Bearer Token Genérico</option>
                  <option value="API_KEY">API Key Personalizada</option>
                  <option value="CUSTOM">Chave Customizada</option>
                </select>
              </div>

              <div>
                <Label className="text-xs font-semibold">Segredo / Chave de API / Token *</Label>
                <div className="relative mt-1">
                  <Input
                    type={showSecret ? "text" : "password"}
                    value={manualValue}
                    onChange={(e) => setManualValue(e.target.value)}
                    placeholder="Cole aqui o valor do token secreto..."
                    className="text-xs font-mono pr-9"
                  />
                  <button
                    type="button"
                    onClick={() => setShowSecret(!showSecret)}
                    className="absolute inset-y-0 right-0 pr-3 flex items-center text-muted-foreground hover:text-foreground"
                  >
                    {showSecret ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                  </button>
                </div>
              </div>
            </div>
          )}
        </div>

        {/* Drawer Fixed Footer (Stitch style) */}
        <SheetFooter className="p-4 px-6 border-t border-border/80 bg-card/60 shrink-0 flex flex-col gap-3">
          <div className="flex items-center justify-end gap-3 w-full">
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={isPending}
              onClick={() => onOpenChange(false)}
              className="px-4 text-xs font-semibold shadow-2xs"
            >
              Cancelar
            </Button>

            <Button
              type="button"
              onClick={handleSubmit}
              disabled={isPending}
              size="sm"
              className="gap-2 bg-primary hover:bg-primary/90 text-primary-foreground text-xs font-semibold px-5 shadow-sm"
            >
              {isPending ? (
                <>
                  <Loader2 className="w-3.5 h-3.5 animate-spin" />
                  Guardando...
                </>
              ) : (
                <>
                  <Check className="w-3.5 h-3.5 stroke-[2.5]" />
                  Guardar & Conectar Integração
                </>
              )}
            </Button>
          </div>

          <div className="flex items-center justify-center gap-1.5 text-[11px] text-muted-foreground pt-1">
            <Lock className="w-3 h-3 text-emerald-600 dark:text-emerald-400" />
            <span>Chaves encriptadas com AES-256-GCM antes de serem guardadas.</span>
          </div>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
