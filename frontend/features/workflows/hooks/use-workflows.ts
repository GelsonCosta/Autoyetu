"use client";

import { useSuspenseQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { clientFetchApi } from "@/lib/client-api";
import { Workflow } from "../types/workflow.types";

export function useSuspenseWorkflow(workflowId: string, initialData?: Workflow) {
  return useSuspenseQuery<Workflow>({
    queryKey: ["workflow", workflowId],
    queryFn: async () => {
      const res = await clientFetchApi(`/workflows/${workflowId}`);
      if (!res) {
        throw new Error("Workflow não encontrado");
      }
      return res as Workflow;
    },
    initialData,
  });
}

export function useUpdateWorkflowName() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ id, name }: { id: string; name: string }) => {
      const res = await clientFetchApi(`/workflows/${id}`, {
        method: "PUT",
        body: JSON.stringify({ name }),
      });
      return res as Workflow;
    },
    onSuccess: (data, variables) => {
      queryClient.setQueryData(["workflow", variables.id], data);
      queryClient.invalidateQueries({ queryKey: ["workflow", variables.id] });
    },
  });
}

export function useUpdateWorkflow() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ id }: { id: string; nodes?: any[]; edges?: any[] }) => {
      return { success: true };
    },
    onSuccess: (data, variables) => {
      queryClient.invalidateQueries({ queryKey: ["workflow", variables.id] });
    },
  });
}
