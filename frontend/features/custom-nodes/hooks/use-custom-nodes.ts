import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { getCustomNodes, getCustomNode, createCustomNode, updateCustomNode, deleteCustomNode } from "../actions/custom-node.actions";
import { CustomNode } from "../types/custom-node.types";

export const useCustomNodes = () => {
  return useQuery({
    queryKey: ["custom-nodes"],
    queryFn: () => getCustomNodes(),
  });
};

export const useCustomNode = (id: string) => {
  return useQuery({
    queryKey: ["custom-nodes", id],
    queryFn: () => getCustomNode(id),
    enabled: !!id,
  });
};

export const useCreateCustomNode = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: Partial<CustomNode>) => createCustomNode(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["custom-nodes"] });
      queryClient.invalidateQueries({ queryKey: ["node-types"] });
      queryClient.invalidateQueries({ queryKey: ["node-types-grouped"] });
    },
  });
};

export const useUpdateCustomNode = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: Partial<CustomNode> }) => updateCustomNode(id, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["custom-nodes"] });
      queryClient.invalidateQueries({ queryKey: ["node-types"] });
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
      queryClient.invalidateQueries({ queryKey: ["node-types-grouped"] });
    },
  });
};
