"use client";

import { ReactFlowProvider } from "@xyflow/react";

export function EditorProvider({ children }: { children: React.ReactNode }) {
  return <ReactFlowProvider>{children}</ReactFlowProvider>;
}
