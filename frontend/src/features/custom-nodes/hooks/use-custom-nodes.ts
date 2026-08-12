import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  getCustomNodes,
  getCustomNode,
  createCustomNode,
  updateCustomNode,
  deleteCustomNode,
  getCustomNodeVersions,
  publishCustomNodeVersion,
  restoreCustomNodeVersion,
  setPublishedCustomNodeVersion,
  getPublishedVersionDescriptors,
  importCustomNodes,
} from "../actions/custom-node.actions";
import { CustomNode, CustomNodeVersion, PublishedVersionDescriptor, ImportCustomNodesInput } from "../types/custom-node.types";

export const useCustomNodes = (folderId?: string) => {
  return useQuery({
    queryKey: ["custom-nodes", folderId || "all"],
    queryFn: () => getCustomNodes(folderId),
  });
};

export const useImportCustomNodes = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: ImportCustomNodesInput) => importCustomNodes(input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["custom-nodes"] });
      queryClient.invalidateQueries({ queryKey: ["folders"] });
      queryClient.invalidateQueries({ queryKey: ["node-types"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-hierarchy"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-search"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-grouped"] });
    },
  });
};

export const useCustomNode = (id: string) => {
  return useQuery({
    queryKey: ["custom-nodes", id],
    queryFn: () => getCustomNode(id),
    enabled: !!id,
  });
};

export const useCustomNodeVersions = (id: string) => {
  return useQuery<CustomNodeVersion[]>({
    queryKey: ["custom-nodes", id, "versions"],
    queryFn: () => getCustomNodeVersions(id),
    enabled: !!id,
  });
};

export const useCustomNodePublishedVersions = (type: string, enabled: boolean = true) => {
  return useQuery<PublishedVersionDescriptor[]>({
    queryKey: ["custom-nodes", "by-type", type, "published-versions"],
    queryFn: () => getPublishedVersionDescriptors(type),
    enabled: !!type && enabled,
  });
};

export const useCreateCustomNode = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: Partial<CustomNode>) => createCustomNode(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["custom-nodes"] });
      queryClient.invalidateQueries({ queryKey: ["node-types"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-hierarchy"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-search"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-grouped"] });
    },
  });
};

export const useUpdateCustomNode = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: Partial<CustomNode> }) => updateCustomNode(id, data),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ["custom-nodes"] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", variables.id] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", variables.id, "versions"] });
      queryClient.invalidateQueries({ queryKey: ["node-types"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-hierarchy"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-search"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-grouped"] });
    },
  });
};

export const usePublishCustomNodeVersion = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => publishCustomNodeVersion(id),
    onSuccess: (_, id) => {
      queryClient.invalidateQueries({ queryKey: ["custom-nodes"] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", id] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", id, "versions"] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", "by-type"] });
      queryClient.invalidateQueries({ queryKey: ["node-types"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-hierarchy"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-search"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-grouped"] });
    },
  });
};

export const useRestoreCustomNodeVersion = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, version }: { id: string; version: number }) => restoreCustomNodeVersion(id, version),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ["custom-nodes"] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", variables.id] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", variables.id, "versions"] });
      queryClient.invalidateQueries({ queryKey: ["node-types"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-hierarchy"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-search"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-grouped"] });
    },
  });
};

export const useSetPublishedCustomNodeVersion = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, version }: { id: string; version: number }) => setPublishedCustomNodeVersion(id, version),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ["custom-nodes"] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", variables.id] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", variables.id, "versions"] });
      queryClient.invalidateQueries({ queryKey: ["custom-nodes", "by-type"] });
      queryClient.invalidateQueries({ queryKey: ["node-types"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-hierarchy"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-search"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-grouped"] });
    },
  });
};

export const useDeleteCustomNode = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => deleteCustomNode(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["custom-nodes"] });
      queryClient.invalidateQueries({ queryKey: ["node-types"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-hierarchy"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-search"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-grouped"] });
    },
  });
};
