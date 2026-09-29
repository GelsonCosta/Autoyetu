"use client";

import React from "react";
import { Check, AlertCircle } from "lucide-react";
import { getCredentialLogo } from "@/features/credentials/config/credential-icons";

export interface WorkspaceCredentialItem {
  id: string;
  name: string;
  type: string;
  provider?: string;
}

interface CredentialBindingDropdownProps {
  nodeId: string;
  nodeName: string;
  nodeType: string;
  currentCredentialId?: string;
  availableCredentials: WorkspaceCredentialItem[];
  onBind: (nodeId: string, credentialId: string) => void;
}

export const CredentialBindingDropdown: React.FC<CredentialBindingDropdownProps> = ({
  nodeId,
  nodeName,
  nodeType,
  currentCredentialId,
  availableCredentials,
  onBind,
}) => {
  const selectedCred = availableCredentials.find((c) => c.id === currentCredentialId);

  return (
    <div className="flex items-center justify-between gap-2 p-2 rounded-lg border border-border/60 bg-muted/30 text-xs">
      <div className="flex items-center gap-2 min-w-0">
        <div className="shrink-0 flex items-center justify-center p-0.5 rounded bg-muted/60 border border-border/40">
          {getCredentialLogo(selectedCred || { name: nodeName, type: nodeType }, "w-3.5 h-3.5")}
        </div>
        <span className="font-medium truncate">{nodeName}</span>
      </div>

      <select
        value={currentCredentialId || ""}
        onChange={(e) => onBind(nodeId, e.target.value)}
        className="text-[11px] bg-background border border-border rounded px-2 py-1 focus:outline-none focus:ring-1 focus:ring-primary max-w-[160px] truncate"
      >
        <option value="">-- Sem credencial --</option>
        {availableCredentials.map((c) => (
          <option key={c.id} value={c.id}>
            {c.name} ({c.type})
          </option>
        ))}
      </select>
    </div>
  );
};
