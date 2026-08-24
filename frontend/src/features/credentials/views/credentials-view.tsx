import { useState } from "react";
import { fetchApi } from "@/lib/api";
import { SavedCredentialsTab } from "@/features/credentials/components/saved-credentials-tab";
import { ReadyConnectionsTab } from "@/features/credentials/components/ready-connections-tab";
import { SetupIntegrationsTab } from "@/features/credentials/components/setup-integrations-tab";
import { CredentialListResponse, OAuthApp } from "@/features/credentials/types/credential.types";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import { Link, useSearch } from "@tanstack/react-router";
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/components/ui/tabs";
import { useQuery } from "@tanstack/react-query";
import { useDocumentTitle } from "@/hooks/use-document-title";
import { KeyRound, ShieldCheck, Sparkles, Archive, Shield } from "lucide-react";

export function CredentialsView() {
  useDocumentTitle("Credenciais");
  const searchParams = (useSearch({ strict: false }) as Record<string, any>) || {};
  const isArchived = searchParams.archived === "true";

  const [activeMainTab, setActiveMainTab] = useState<string>("saved");

  // Query 1: Credentials (Saved Vault)
  const { data: credData, isLoading: isLoadingCreds } = useQuery<CredentialListResponse | null>({
    queryKey: ["credentials", isArchived],
    queryFn: () => fetchApi(isArchived ? "/credentials?archived=true" : "/credentials"),
  });

  // Query 2: OAuth Apps (Configured Integrations)
  const { data: oauthData, isLoading: isLoadingOAuth } = useQuery<{ apps: OAuthApp[] } | null>({
    queryKey: ["oauth-apps"],
    queryFn: () => fetchApi("/oauth-apps"),
  });

  const oauthApps = oauthData?.apps || [];
  const credentialsCount = credData?.credentials?.length || 0;

  return (
    <div className="p-4 md:p-8 max-w-6xl mx-auto w-full overflow-y-auto flex-1 space-y-6">
      <Breadcrumb className="mb-2">
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink render={<Link to="/dashboard" />}>Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbPage>Gestão de Credenciais</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <div className="flex flex-col space-y-6">
        <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 border-b pb-5">
          <div className="space-y-1">
            <h2 className="text-2xl font-bold tracking-tight flex items-center gap-2.5">
              <Shield className="w-6 h-6 text-primary" />
              Gestão de Credenciais & Conexões
            </h2>
            <p className="text-xs sm:text-sm text-muted-foreground">
              Gerencie chaves de API encriptadas (AES-256-GCM) e integrações OAuth2 de alta segurança.
            </p>
          </div>
        </div>

        {/* 3 TABS PRINCIPAIS */}
        <Tabs
          value={activeMainTab}
          onValueChange={setActiveMainTab}
          className="w-full space-y-6"
        >
          <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-3">
            <TabsList className="grid grid-cols-3 w-full sm:w-auto min-w-[340px] sm:min-w-[500px] h-11 p-1 bg-muted/60 border">
              <TabsTrigger
                value="saved"
                className="gap-2 text-xs font-semibold data-[state=active]:bg-background data-[state=active]:shadow-xs"
              >
                <KeyRound className="w-4 h-4" />
                <span className="hidden sm:inline">Credenciais</span> Guardadas
                <span className="text-[10px] font-mono px-1.5 py-0.5 rounded-full bg-muted border font-bold">
                  {credentialsCount}
                </span>
              </TabsTrigger>

              <TabsTrigger
                value="ready"
                className="gap-2 text-xs font-semibold data-[state=active]:bg-background data-[state=active]:shadow-xs"
              >
                <ShieldCheck className="w-4 h-4 text-emerald-500" />
                <span className="hidden sm:inline">Conexões</span> Prontas
                <span className="text-[10px] font-mono px-1.5 py-0.5 rounded-full bg-muted border font-bold">
                  {oauthApps.length}
                </span>
              </TabsTrigger>

              <TabsTrigger
                value="setup"
                className="gap-2 text-xs font-semibold data-[state=active]:bg-background data-[state=active]:shadow-xs"
              >
                <Sparkles className="w-4 h-4 text-amber-500" />
                Configurar <span className="hidden sm:inline">& Presets</span>
              </TabsTrigger>
            </TabsList>

            {/* Sub-filtro de Ativas / Arquivadas visível apenas na Tab 1 */}
            {activeMainTab === "saved" && (
              <div className="flex items-center gap-1.5 p-1 bg-muted/40 rounded-lg border text-xs shrink-0 self-end sm:self-auto">
                <Link to="/credentials">
                  <button
                    type="button"
                    className={`px-3 py-1 rounded-md text-xs font-medium transition-all ${
                      !isArchived
                        ? "bg-background text-foreground shadow-xs font-semibold"
                        : "text-muted-foreground hover:text-foreground"
                    }`}
                  >
                    Ativas
                  </button>
                </Link>
                <Link to="/credentials" search={{ archived: "true" }}>
                  <button
                    type="button"
                    className={`px-3 py-1 rounded-md text-xs font-medium transition-all flex items-center gap-1.5 ${
                      isArchived
                        ? "bg-background text-foreground shadow-xs font-semibold"
                        : "text-muted-foreground hover:text-foreground"
                    }`}
                  >
                    <Archive className="w-3.5 h-3.5" />
                    Arquivadas
                  </button>
                </Link>
              </div>
            )}
          </div>

          {/* TAB 1: Credenciais Guardadas */}
          <TabsContent value="saved" className="mt-0 focus-visible:outline-none">
            <SavedCredentialsTab
              data={credData || null}
              isLoading={isLoadingCreds}
              isArchived={isArchived}
              onNavigateToSetup={() => setActiveMainTab("setup")}
            />
          </TabsContent>

          {/* TAB 2: Conexões Prontas (Clicar e Conectar) */}
          <TabsContent value="ready" className="mt-0 focus-visible:outline-none">
            <ReadyConnectionsTab
              oauthApps={oauthApps}
              isLoading={isLoadingOAuth}
              onNavigateToSetup={() => setActiveMainTab("setup")}
            />
          </TabsContent>

          {/* TAB 3: Configurar Integrações & Presets (CRUD) */}
          <TabsContent value="setup" className="mt-0 focus-visible:outline-none">
            <SetupIntegrationsTab
              oauthApps={oauthApps}
              isLoading={isLoadingOAuth}
              onNavigateToReady={() => setActiveMainTab("ready")}
              onNavigateToSaved={() => setActiveMainTab("saved")}
            />
          </TabsContent>
        </Tabs>
      </div>
    </div>
  );
}
