"use client";

import { useQuery } from "@tanstack/react-query";
import { clientFetchApi } from "@/lib/client-api";

/**
 * The descriptor's JSON Schema, owned by the backend.
 *
 * It used to live here as a hand-written copy, and it had already drifted: its property-type enum
 * rejected `credential`, a type the form has always rendered, so the JSON tab flagged a credential
 * field as invalid. The copilot needs the same contract server-side, so the backend is now the one
 * owner and this fetches it.
 *
 * While it is in flight — or if it never arrives — Monaco simply validates nothing. A missing
 * schema degrades the editor; it does not stop anyone from working.
 */
export function useDescriptorSchema() {
  const { data } = useQuery({
    queryKey: ["node-assistant", "descriptor-schema"],
    queryFn: () => clientFetchApi("/node-assistant/descriptor-schema"),
    // The contract changes only with a deploy, and it is the same for every workspace.
    staleTime: Infinity,
    gcTime: Infinity,
    retry: 1,
  });

  return data as Record<string, unknown> | undefined;
}
