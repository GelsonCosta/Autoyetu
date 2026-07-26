"use client";

import { useSuspenseQuery } from "@tanstack/react-query";
import { clientFetchApi } from "@/lib/client-api";
import type {
  NodeDescriptor,
  NodeTypesResponse,
} from "../types/node-descriptor.types";

/**
 * Fetches all node type descriptors from the backend.
 * Uses React Query with a long staleTime since descriptors rarely change at runtime.
 */
export function useNodeDescriptors() {
  return useSuspenseQuery<NodeDescriptor[]>({
    queryKey: ["node-types"],
    queryFn: async () => {
      const res = (await clientFetchApi("/node-types")) as NodeTypesResponse;
      return res.nodeTypes ?? [];
    },
    staleTime: 5 * 60 * 1000, // 5 minutes — descriptors don't change at runtime
  });
}

/**
 * Returns descriptors grouped by category: { trigger: [...], action: [...], transform: [...] }
 */
export function useNodeDescriptorsGrouped() {
  return useSuspenseQuery<Record<string, NodeDescriptor[]>>({
    queryKey: ["node-types-grouped"],
    queryFn: async () => {
      const res = (await clientFetchApi("/node-types")) as NodeTypesResponse;
      return res.grouped ?? {};
    },
    staleTime: 5 * 60 * 1000,
  });
}

/**
 * Helper to find a descriptor by node type from a list.
 */
export function findDescriptor(
  descriptors: NodeDescriptor[],
  nodeType: string,
): NodeDescriptor | undefined {
  return descriptors.find((d) => d.type === nodeType);
}
