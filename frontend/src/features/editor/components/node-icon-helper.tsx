import React from "react";
import {
  Zap,
  Box,
  Webhook,
  Globe,
  MousePointer,
  BrainCircuit,
  MessageCircle,
  Hash,
  FileText,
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
  HelpCircle,
  Settings,
  CheckCircle,
  Play,
  Cpu,
  Terminal,
  type LucideIcon,
} from "lucide-react";

const LUCIDE_ICON_MAP: Record<string, LucideIcon> = {
  zap: Zap,
  box: Box,
  webhook: Webhook,
  globe: Globe,
  "mouse-pointer": MousePointer,
  sparkles: BrainCircuit,
  "message-circle": MessageCircle,
  hash: Hash,
  "file-text": FileText,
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
  user: User,
  users: Users,
  "help-circle": HelpCircle,
  settings: Settings,
  "check-circle": CheckCircle,
  play: Play,
  cpu: Cpu,
  terminal: Terminal,
};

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
        className={`${className} object-contain rounded-xs shrink-0`}
      />
    );
  }

  // Otherwise assume Lucide icon
  const IconComponent = LUCIDE_ICON_MAP[icon.toLowerCase()] || fallbackIcon;
  return <IconComponent className={`${className} shrink-0`} />;
}
