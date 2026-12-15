import React from "react";
import {
  Zap,
  Box,
  Webhook,
  Globe,
  MousePointer,
  BrainCircuit,
  MessageCircle,
  MessageSquare,
  Hash,
  FileText,
  File,
  Folder,
  GitBranch,
  GitCommit,
  Repeat,
  GitMerge,
  GitPullRequest,
  Workflow,
  Bot,
  Code,
  Database,
  Mail,
  Clock,
  Calendar,
  Layers,
  Filter,
  Shield,
  User,
  Users,
  UserCheck,
  HelpCircle,
  Settings,
  CheckCircle,
  Play,
  Cpu,
  Terminal,
  RefreshCw,
  Boxes,
  Edit3,
  ArrowDownUp,
  Minimize2,
  CopySlash,
  PauseCircle,
  CornerUpLeft,
  PlusCircle,
  Wrench,
  Send,
  Briefcase,
  DollarSign,
  CheckSquare,
  Table,
  Columns,
  Lock,
  HardDrive,
  Search,
  Grid,
  Paperclip,
  Tag,
  MapPin,
  ShoppingBag,
  Smartphone,
  Sliders,
  Calculator,
  BookOpen,
  Binary,
  Archive,
  Shuffle,
  Puzzle,
  Split,
  ShieldCheck,
  FileSignature,
  KeyRound,
  CodeXml,
  FileCode,
  FileSpreadsheet,
  Server,
  Rss,
  type LucideIcon,
} from "lucide-react";
import { getCredentialLogo } from "@/features/credentials/config/credential-icons";

export const LUCIDE_ICON_MAP: Record<string, LucideIcon> = {
  zap: Zap,
  box: Box,
  webhook: Webhook,
  globe: Globe,
  "mouse-pointer": MousePointer,
  sparkles: BrainCircuit, // Strictly no sparkle glyphs: mapped to BrainCircuit
  "message-circle": MessageCircle,
  "message-square": MessageSquare,
  hash: Hash,
  "file-text": FileText,
  file: File,
  folder: Folder,
  "git-branch": GitBranch,
  "git-commit": GitCommit,
  repeat: Repeat,
  "git-merge": GitMerge,
  "git-pull-request": GitPullRequest,
  workflow: Workflow,
  bot: Bot,
  code: Code,
  database: Database,
  mail: Mail,
  clock: Clock,
  calendar: Calendar,
  layers: Layers,
  filter: Filter,
  shield: Shield,
  "shield-check": ShieldCheck,
  "file-signature": FileSignature,
  "key-round": KeyRound,
  "code-xml": CodeXml,
  "file-code": FileCode,
  "file-spreadsheet": FileSpreadsheet,
  server: Server,
  rss: Rss,
  user: User,
  users: Users,
  "user-check": UserCheck,
  "help-circle": HelpCircle,
  settings: Settings,
  "check-circle": CheckCircle,
  play: Play,
  cpu: Cpu,
  terminal: Terminal,
  "refresh-cw": RefreshCw,
  boxes: Boxes,
  "edit-3": Edit3,
  "arrow-down-up": ArrowDownUp,
  "minimize-2": Minimize2,
  "copy-slash": CopySlash,
  "pause-circle": PauseCircle,
  "corner-up-left": CornerUpLeft,
  "plus-circle": PlusCircle,
  wrench: Wrench,
  send: Send,
  briefcase: Briefcase,
  "dollar-sign": DollarSign,
  "check-square": CheckSquare,
  table: Table,
  columns: Columns,
  lock: Lock,
  "hard-drive": HardDrive,
  search: Search,
  grid: Grid,
  paperclip: Paperclip,
  tag: Tag,
  "map-pin": MapPin,
  "shopping-bag": ShoppingBag,
  smartphone: Smartphone,
  sliders: Sliders,
  calculator: Calculator,
  "book-open": BookOpen,
  binary: Binary,
  archive: Archive,
  shuffle: Shuffle,
  puzzle: Puzzle,
  split: Split,
};

/**
 * Matches any icon string (including external URLs like thesvg/openai/default.svg)
 * to its corresponding theme-adaptive brand component.
 */
export function matchBrandKey(iconStr?: string): string | null {
  if (!iconStr) return null;
  const s = iconStr.toLowerCase().trim();

  // If it's inline SVG XML markup, don't brand match
  if (s.includes("<svg")) return null;

  // OpenAI / ChatGPT
  if (
    s.includes("openai") ||
    s.includes("chatgpt") ||
    s.includes("dall-e") ||
    s.includes("gpt-4") ||
    s.includes("gpt-3")
  ) {
    return "openai";
  }
  // Anthropic / Claude
  if (s.includes("anthropic") || s.includes("claude")) {
    return "anthropic";
  }
  // DeepSeek
  if (s.includes("deepseek")) {
    return "deepseek";
  }
  // Gemini
  if (s.includes("gemini")) {
    return "gemini";
  }
  // ElevenLabs
  if (s.includes("elevenlabs") || s.includes("eleven_labs")) {
    return "elevenlabs";
  }
  // Notion
  if (s.includes("notion")) {
    return "notion";
  }
  // Pinecone
  if (s.includes("pinecone")) {
    return "pinecone";
  }
  // Ollama
  if (s.includes("ollama")) {
    return "ollama";
  }
  // Mistral
  if (s.includes("mistral")) {
    return "mistral";
  }
  // Nvidia
  if (s.includes("nvidia")) {
    return "nvidia";
  }
  // Resend
  if (s.includes("resend")) {
    return "resend";
  }
  // PostgreSQL
  if (s.includes("postgresql") || s.includes("postgres") || s.includes("pgvector")) {
    return "postgresql";
  }
  // MySQL
  if (s.includes("mysql") || s.includes("mariadb")) {
    return "mysql";
  }
  // Redis
  if (s.includes("redis")) {
    return "redis";
  }
  // Supabase
  if (s.includes("supabase")) {
    return "supabase";
  }
  // Amazon S3
  if (s.includes("aws-s3") || s.includes("amazons3") || s.includes("/s3") || s.includes("amazon-s3")) {
    return "s3";
  }
  // Shopify
  if (s.includes("shopify")) {
    return "shopify";
  }
  // Airtable
  if (s.includes("airtable")) {
    return "airtable";
  }
  // HubSpot
  if (s.includes("hubspot")) {
    return "hubspot";
  }
  // Jira
  if (s.includes("jira") || s.includes("atlassian")) {
    return "jira";
  }
  // Trello
  if (s.includes("trello")) {
    return "trello";
  }
  // Typeform
  if (s.includes("typeform")) {
    return "typeform";
  }
  // GitHub
  if (s.includes("github")) {
    return "github";
  }
  // Slack
  if (s.includes("slack")) {
    return "slack";
  }
  // Discord
  if (s.includes("discord")) {
    return "discord";
  }
  // Google & Google Workspace
  if (
    s.includes("google") ||
    s.includes("gmail") ||
    s.includes("drive") ||
    s.includes("sheets") ||
    s.includes("calendar")
  ) {
    return "google";
  }
  // Microsoft
  if (s.includes("microsoft") || s.includes("azure")) {
    return "microsoft";
  }
  // AppyPay
  if (s.includes("appypay") || s.includes("multicaixa")) {
    return "appypay";
  }
  // Kamba
  if (s.includes("kamba")) {
    return "kamba";
  }

  return null;
}

interface NodeIconProps {
  icon?: string;
  className?: string;
  alt?: string;
  fallbackIcon?: LucideIcon;
}

export function NodeIcon({
  icon,
  className = "size-5",
  alt = "icon",
  fallbackIcon = Box,
}: NodeIconProps) {
  if (!icon) {
    const Fallback = fallbackIcon;
    return <Fallback className={className} />;
  }

  // 1. Check brand matching FIRST (intercepts both plain brand keys and URLs like thesvg/openai/default.svg)
  const matchedBrand = matchBrandKey(icon);
  if (matchedBrand) {
    return (
      <div className={`${className} shrink-0 flex items-center justify-center`}>
        {getCredentialLogo(matchedBrand, className)}
      </div>
    );
  }

  // 2. Check if it's an inline SVG or external image/URL
  const isUrlOrPath =
    icon.startsWith("/") ||
    icon.startsWith("http://") ||
    icon.startsWith("https://") ||
    icon.startsWith("data:") ||
    icon.includes(".svg") ||
    icon.includes(".png") ||
    icon.includes(".jpg") ||
    icon.includes("<svg");

  if (isUrlOrPath) {
    if (icon.includes("<svg")) {
      return (
        <div
          className={`${className} shrink-0 flex items-center justify-center`}
          dangerouslySetInnerHTML={{ __html: icon }}
        />
      );
    }
    return (
      <img
        src={icon}
        alt={alt}
        className={`${className} object-contain rounded-xs shrink-0 drop-shadow-[0_1px_1px_rgba(0,0,0,0.18)] dark:drop-shadow-none`}
      />
    );
  }

  // 3. Fallback to Lucide icon
  const normalized = icon.toLowerCase().trim();
  const IconComponent = LUCIDE_ICON_MAP[normalized] || fallbackIcon;
  return <IconComponent className={`${className} shrink-0`} />;
}

/**
 * Helper to resolve node icon to a ReactNode (for panels, headers, dialogs)
 */
export function resolveNodeIcon(
  icon?: string,
  className = "w-5 h-5",
  fallbackIcon: LucideIcon = Box
): React.ReactNode {
  return <NodeIcon icon={icon} className={className} fallbackIcon={fallbackIcon} />;
}
