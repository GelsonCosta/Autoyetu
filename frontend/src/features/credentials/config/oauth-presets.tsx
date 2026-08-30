import React from "react";
import { Globe } from "lucide-react";

export interface OAuthPreset {
  id: string;
  name: string;
  auth_url: string;
  token_url: string;
  default_scopes: string;
  logo: (className?: string) => React.ReactNode;
}

export const OAUTH_PRESETS: OAuthPreset[] = [
  {
    id: "google",
    name: "Google Workspace / Drive / Gmail",
    auth_url: "https://accounts.google.com/o/oauth2/v2/auth",
    token_url: "https://oauth2.googleapis.com/token",
    default_scopes: "https://www.googleapis.com/auth/gmail.readonly https://www.googleapis.com/auth/drive.readonly email profile",
    logo: (className = "w-4 h-4") => (
      <svg className={className} viewBox="0 0 24 24">
        <path
          fill="#4285F4"
          d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"
        />
        <path
          fill="#34A853"
          d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"
        />
        <path
          fill="#FBBC05"
          d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.06H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.94l2.85-2.22.81-.63z"
        />
        <path
          fill="#EA4335"
          d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.06l3.66 2.84c.87-2.6 3.3-4.52 6.16-4.52z"
        />
      </svg>
    ),
  },
  {
    id: "github",
    name: "GitHub",
    auth_url: "https://github.com/login/oauth/authorize",
    token_url: "https://github.com/login/oauth/access_token",
    default_scopes: "repo user",
    logo: (className = "w-4 h-4") => (
      <svg className={className} fill="currentColor" viewBox="0 0 24 24">
        <path
          fillRule="evenodd"
          clipRule="evenodd"
          d="M12 2C6.477 2 2 6.484 2 12.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.53 1.032 1.53 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0112 6.844c.85.004 1.705.115 2.504.337 1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.202 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.943.359.309.678.92.678 1.855 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.019 10.019 0 0022 12.017C22 6.484 17.522 2 12 2z"
        />
      </svg>
    ),
  },
  {
    id: "notion",
    name: "Notion",
    auth_url: "https://api.notion.com/v1/oauth/authorize",
    token_url: "https://api.notion.com/v1/oauth/token",
    default_scopes: "",
    logo: (className = "w-4 h-4") => (
      <svg className={className} fill="currentColor" viewBox="0 0 24 24">
        <path d="M4.459 4.208c.746.606 1.026.56 2.428.466l11.413-.746c.326 0 .093-.326-.047-.42L16.2.853c-.513-.373-.746-.466-1.96-.373L2.873 1.366c-.373.047-.466.233-.28.466l1.866 2.376zm.56 3.127v14.498c0 .84.42 1.167 1.353 1.12l12.723-.746c.933-.047 1.167-.56 1.167-1.353V6.262c0-.746-.28-1.026-.98-1.026l-13.283.84c-.7.047-.98.373-.98.98l.001.28zm11.834 1.587c.14 0 .28.093.28.326v10.593c0 .28-.233.42-.42.42-.14 0-.233-.047-.326-.14l-4.527-6.067v5.553c.326.047.56.14.56.466 0 .28-.28.42-.56.42l-2.427.14c-.14 0-.28-.093-.28-.326 0-.233.14-.373.42-.42v-8.493c-.326-.047-.56-.14-.56-.466 0-.28.28-.42.56-.42l2.613-.14 4.574 6.253V9.387c-.326-.047-.56-.14-.56-.466 0-.28.28-.42.56-.42l2.333-.14h.142z" />
      </svg>
    ),
  },
  {
    id: "slack",
    name: "Slack",
    auth_url: "https://slack.com/oauth/v2/authorize",
    token_url: "https://slack.com/api/oauth.v2.access",
    default_scopes: "channels:read chat:write",
    logo: (className = "w-4 h-4") => (
      <svg className={className} viewBox="0 0 24 24">
        <path
          fill="#E01E5A"
          d="M6 15a2.5 2.5 0 1 0-2.5-2.5A2.5 2.5 0 0 0 6 15zm0 1.5a2.5 2.5 0 1 0 2.5 2.5A2.5 2.5 0 0 0 6 16.5z"
        />
        <path
          fill="#36C5F0"
          d="M9 6a2.5 2.5 0 1 0 2.5-2.5A2.5 2.5 0 0 0 9 6zm-1.5 0a2.5 2.5 0 1 0-2.5 2.5A2.5 2.5 0 0 0 7.5 6z"
        />
        <path
          fill="#2EB67D"
          d="M18 9a2.5 2.5 0 1 0 2.5 2.5A2.5 2.5 0 0 0 18 9zm0-1.5a2.5 2.5 0 1 0-2.5-2.5A2.5 2.5 0 0 0 18 7.5z"
        />
        <path
          fill="#ECB22E"
          d="M15 18a2.5 2.5 0 1 0-2.5 2.5A2.5 2.5 0 0 0 15 18zm1.5 0a2.5 2.5 0 1 0 2.5-2.5 2.5 2.5 0 0 0-2.5 2.5z"
        />
      </svg>
    ),
  },
  {
    id: "discord",
    name: "Discord",
    auth_url: "https://discord.com/api/oauth2/authorize",
    token_url: "https://discord.com/api/oauth2/token",
    default_scopes: "identify email guilds",
    logo: (className = "w-4 h-4") => (
      <svg className={className} fill="#5865F2" viewBox="0 0 24 24">
        <path d="M20.317 4.37a19.791 19.791 0 0 0-4.885-1.515.074.074 0 0 0-.079.037c-.21.375-.444.864-.608 1.25a18.27 18.27 0 0 0-5.487 0 12.64 12.64 0 0 0-.617-1.25.077.077 0 0 0-.079-.037A19.736 19.736 0 0 0 3.677 4.37a.07.07 0 0 0-.032.027C.533 9.046-.32 13.58.099 18.057a.082.082 0 0 0 .031.057 19.9 19.9 0 0 0 5.993 3.03.078.078 0 0 0 .084-.028c.462-.63.874-1.295 1.226-1.994.021-.041.001-.09-.041-.106a13.107 13.107 0 0 1-1.872-.892.077.077 0 0 1-.008-.128c.126-.093.252-.19.372-.287a.075.075 0 0 1 .078-.01 14.28 14.28 0 0 0 12.28 0 .075.075 0 0 1 .079.009c.12.098.245.195.372.288a.077.077 0 0 1-.006.127 12.299 12.299 0 0 1-1.873.893.077.077 0 0 0-.041.107c.36.698.772 1.362 1.225 1.993a.076.076 0 0 0 .084.028 19.839 19.839 0 0 0 6.002-3.03.077.077 0 0 0 .032-.054c.5-5.177-.838-9.674-3.549-13.66a.061.061 0 0 0-.031-.028zM8.02 15.33c-1.183 0-2.157-1.085-2.157-2.419 0-1.333.956-2.419 2.157-2.419 1.21 0 2.176 1.096 2.157 2.42 0 1.333-.956 2.418-2.157 2.418zm7.975 0c-1.183 0-2.157-1.085-2.157-2.419 0-1.333.955-2.419 2.157-2.419 1.21 0 2.176 1.096 2.157 2.42 0 1.333-.946 2.418-2.157 2.418z" />
      </svg>
    ),
  },
  {
    id: "microsoft",
    name: "Microsoft / Azure AD",
    auth_url: "https://login.microsoftonline.com/common/oauth2/v2.0/authorize",
    token_url: "https://login.microsoftonline.com/common/oauth2/v2.0/token",
    default_scopes: "User.Read Files.Read",
    logo: (className = "w-4 h-4") => (
      <svg className={className} viewBox="0 0 24 24">
        <path fill="#F25022" d="M1 1h10v10H1z" />
        <path fill="#7FBA00" d="M13 1h10v10H13z" />
        <path fill="#00A4EF" d="M1 13h10v10H1z" />
        <path fill="#FFB900" d="M13 13h10v10H13z" />
      </svg>
    ),
  },
  {
    id: "appypay",
    name: "AppyPay Angola (Multicaixa / EMIS)",
    auth_url: "https://auth.appypay.co.ao/connect/token",
    token_url: "https://auth.appypay.co.ao/connect/token",
    default_scopes: "",
    logo: (className = "w-4 h-4") => (
      <img
        src="https://images.squarespace-cdn.com/content/v1/655c8b45c20c8d668149b530/7038b369-81e2-4df7-ad45-0859e4feb9d8/favicon.ico"
        alt="AppyPay"
        className={`${className} object-contain rounded-sm`}
      />
    ),
  },
  {
    id: "shopify",
    name: "Shopify Store",
    auth_url: "https://{shop}.myshopify.com/admin/oauth/authorize",
    token_url: "https://{shop}.myshopify.com/admin/oauth/access_token",
    default_scopes: "read_orders,write_orders,read_products,write_products,read_customers,write_customers",
    logo: (className = "w-4 h-4") => (
      <img
        src="https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/shopify/default.svg"
        alt="Shopify"
        className={`${className} object-contain`}
      />
    ),
  },
  {
    id: "hubspot",
    name: "HubSpot CRM",
    auth_url: "https://app.hubspot.com/oauth/authorize",
    token_url: "https://api.hubapi.com/oauth/v1/token",
    default_scopes: "crm.objects.contacts.read crm.objects.contacts.write crm.objects.companies.read crm.objects.companies.write crm.objects.deals.read crm.objects.deals.write tickets",
    logo: (className = "w-4 h-4") => (
      <svg className={className} viewBox="0 0 24 24" fill="#FF7A59">
        <path d="M18.8 6.94V4.18c.84-.36 1.43-1.2 1.43-2.18 0-1.3-.96-2-2.26-2s-2.26.7-2.26 2c0 .98.59 1.82 1.43 2.18v2.76A7.054 7.054 0 0 0 13.06 8.5L7.25 4.07c.07-.31.12-.64.12-.97 0-2.26-1.74-4.1-4-4.1S-.63 0-.63 2.26s1.74 4.1 4 4.1c.96 0 1.85-.34 2.54-.91l5.72 4.36a7.126 7.126 0 0 0-.25 1.84c0 .64.09 1.25.25 1.83l-5.72 4.36c-.69-.57-1.58-.91-2.54-.91-2.26 0-4 1.84-4 4.1S.74 25 3 25s4-1.84 4-4.1c0-.33-.05-.66-.12-.97l5.81-4.43c1.17 1.02 2.65 1.69 4.28 1.88v2.76c-.84.36-1.43 1.2-1.43 2.18 0 1.3.96 2 2.26 2s2.26-.7 2.26-2c0-.98-.59-1.82-1.43-2.18v-2.76A7.058 7.058 0 0 0 24 13.65c0-3.9-3.16-7.05-7.2-7.05-.72 0-1.4.11-2 .34z" />
      </svg>
    ),
  },
  {
    id: "airtable",
    name: "Airtable",
    auth_url: "https://airtable.com/oauth2/v1/authorize",
    token_url: "https://airtable.com/oauth2/v1/token",
    default_scopes: "data.records:read data.records:write schema.bases:read",
    logo: (className = "w-4 h-4") => (
      <img
        src="https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/airtable/default.svg"
        alt="Airtable"
        className={`${className} object-contain`}
      />
    ),
  },
  {
    id: "jira",
    name: "Jira / Atlassian Cloud",
    auth_url: "https://auth.atlassian.com/authorize",
    token_url: "https://auth.atlassian.com/oauth/token",
    default_scopes: "read:jira-work write:jira-work read:jira-user offline_access",
    logo: (className = "w-4 h-4") => (
      <img
        src="https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/jira/default.svg"
        alt="Jira"
        className={`${className} object-contain`}
      />
    ),
  },
  {
    id: "typeform",
    name: "Typeform",
    auth_url: "https://api.typeform.com/oauth/authorize",
    token_url: "https://api.typeform.com/oauth/token",
    default_scopes: "forms:read forms:write responses:read",
    logo: (className = "w-4 h-4") => (
      <img
        src="https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/typeform/default.svg"
        alt="Typeform"
        className={`${className} object-contain`}
      />
    ),
  },
  {
    id: "custom",
    name: "Custom OAuth2 (Manual)",
    auth_url: "",
    token_url: "",
    default_scopes: "",
    logo: (className = "w-4 h-4") => (
      <Globe className={`${className} text-primary`} />
    ),
  },
];

export function getOAuthPresetByApp(appName: string, authUrl?: string): OAuthPreset {
  const normalizedName = appName.toLowerCase();
  const normalizedUrl = (authUrl || "").toLowerCase();

  for (const preset of OAUTH_PRESETS) {
    if (preset.id === "custom") continue;
    if (
      normalizedName.includes(preset.id) ||
      (normalizedUrl && normalizedUrl.includes(preset.id))
    ) {
      return preset;
    }
  }

  // Fallback to custom/generic globe
  return OAUTH_PRESETS.find((p) => p.id === "custom")!;
}
