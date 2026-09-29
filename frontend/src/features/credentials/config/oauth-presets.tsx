import React from "react";
import { Globe } from "lucide-react";
import { getCredentialLogo } from "./credential-icons";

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
    logo: (className = "w-4 h-4") => getCredentialLogo("google", className),
  },
  {
    id: "github",
    name: "GitHub",
    auth_url: "https://github.com/login/oauth/authorize",
    token_url: "https://github.com/login/oauth/access_token",
    default_scopes: "repo user",
    logo: (className = "w-4 h-4") => getCredentialLogo("github", className),
  },
  {
    id: "notion",
    name: "Notion",
    auth_url: "https://api.notion.com/v1/oauth/authorize",
    token_url: "https://api.notion.com/v1/oauth/token",
    default_scopes: "",
    logo: (className = "w-4 h-4") => getCredentialLogo("notion", className),
  },
  {
    id: "slack",
    name: "Slack",
    auth_url: "https://slack.com/oauth/v2/authorize",
    token_url: "https://slack.com/api/oauth.v2.access",
    default_scopes: "channels:read chat:write",
    logo: (className = "w-4 h-4") => getCredentialLogo("slack", className),
  },
  {
    id: "discord",
    name: "Discord",
    auth_url: "https://discord.com/api/oauth2/authorize",
    token_url: "https://discord.com/api/oauth2/token",
    default_scopes: "identify email guilds",
    logo: (className = "w-4 h-4") => getCredentialLogo("discord", className),
  },
  {
    id: "microsoft",
    name: "Microsoft / Azure AD",
    auth_url: "https://login.microsoftonline.com/common/oauth2/v2.0/authorize",
    token_url: "https://login.microsoftonline.com/common/oauth2/v2.0/token",
    default_scopes: "User.Read Files.Read",
    logo: (className = "w-4 h-4") => getCredentialLogo("microsoft", className),
  },
  {
    id: "shopify",
    name: "Shopify Store",
    auth_url: "https://{shop}.myshopify.com/admin/oauth/authorize",
    token_url: "https://{shop}.myshopify.com/admin/oauth/access_token",
    default_scopes: "read_orders,write_orders,read_products,write_products,read_customers,write_customers",
    logo: (className = "w-4 h-4") => getCredentialLogo("shopify", className),
  },
  {
    id: "hubspot",
    name: "HubSpot CRM",
    auth_url: "https://app.hubspot.com/oauth/authorize",
    token_url: "https://api.hubapi.com/oauth/v1/token",
    default_scopes: "crm.objects.contacts.read crm.objects.contacts.write crm.objects.companies.read crm.objects.companies.write crm.objects.deals.read crm.objects.deals.write tickets",
    logo: (className = "w-4 h-4") => getCredentialLogo("hubspot", className),
  },
  {
    id: "airtable",
    name: "Airtable",
    auth_url: "https://airtable.com/oauth2/v1/authorize",
    token_url: "https://airtable.com/oauth2/v1/token",
    default_scopes: "data.records:read data.records:write schema.bases:read",
    logo: (className = "w-4 h-4") => getCredentialLogo("airtable", className),
  },
  {
    id: "jira",
    name: "Jira / Atlassian Cloud",
    auth_url: "https://auth.atlassian.com/authorize",
    token_url: "https://auth.atlassian.com/oauth/token",
    default_scopes: "read:jira-work write:jira-work read:jira-user offline_access",
    logo: (className = "w-4 h-4") => getCredentialLogo("jira", className),
  },
  {
    id: "typeform",
    name: "Typeform",
    auth_url: "https://api.typeform.com/oauth/authorize",
    token_url: "https://api.typeform.com/oauth/token",
    default_scopes: "forms:read forms:write responses:read",
    logo: (className = "w-4 h-4") => getCredentialLogo("typeform", className),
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
