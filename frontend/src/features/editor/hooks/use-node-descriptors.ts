"use client";

import { useQuery } from "@tanstack/react-query";
import { clientFetchApi } from "@/lib/client-api";
import type {
  HierarchyTree,
  NodeDescriptor,
  NodeTypesResponse,
} from "../types/node-descriptor.types";

/**
 * Fetches all node type descriptors from the backend.
 * Uses React Query with a staleTime since descriptors rarely change at runtime.
 */
export function useNodeDescriptors() {
  return useQuery<NodeDescriptor[]>({
    queryKey: ["node-types"],
    queryFn: async () => {
      const res = (await clientFetchApi("/node-types")) as NodeTypesResponse;
      return res.nodeTypes ?? [];
    },
    staleTime: 0,
  });
}

/**
 * Fetches the 4-level node hierarchy tree from the backend.
 */
export function useNodeHierarchy() {
  return useQuery<{ hierarchy?: HierarchyTree; nodeTypes: NodeDescriptor[] }>({
    queryKey: ["node-types-hierarchy"],
    queryFn: async () => {
      const res = (await clientFetchApi("/node-types")) as NodeTypesResponse;
      return {
        hierarchy: res.hierarchy,
        nodeTypes: res.nodeTypes ?? [],
      };
    },
    staleTime: 0,
  });
}

/**
 * Searches node types via GET /api/node-types?search=...
 */
export function useSearchNodeTypes(searchQuery: string) {
  const trimmed = searchQuery.trim();
  return useQuery<NodeDescriptor[]>({
    queryKey: ["node-types-search", trimmed],
    queryFn: async () => {
      if (!trimmed) return [];
      const res = (await clientFetchApi(
        `/node-types?search=${encodeURIComponent(trimmed)}`,
      )) as NodeTypesResponse;
      return res.nodeTypes ?? [];
    },
    enabled: trimmed.length > 0,
    staleTime: 0,
  });
}

/**
 * Helper to find a descriptor by node type from a list.
 */
export function findDescriptor(
  descriptors: NodeDescriptor[],
  nodeType: string,
): NodeDescriptor | undefined {
  const targetType = nodeType === "IF_CONDITION" ? "IF" : nodeType;
  return descriptors.find((d) => d.type === targetType);
}
