"use client";

import { useSuspenseQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { clientFetchApi } from "@/lib/client-api";
import { Workflow } from "../types/workflow.types";
import { Node, Edge } from "@xyflow/react";
import {
  mapReactFlowNodesToDBNodes,
  mapReactFlowEdgesToDBConnections,
} from "@/features/editor/config/node-types";
import { toast } from "sonner";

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
      toast.success("Nome do workflow atualizado!");
      queryClient.setQueryData(["workflow", variables.id], data);
      queryClient.invalidateQueries({ queryKey: ["workflow", variables.id] });
    },
    onError: (err: any) => {
      toast.error(err?.message || "Erro ao atualizar o nome do workflow");
    },
  });
}

export function useUpdateWorkflow() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({
      id,
      name,
      nodes,
      edges,
    }: {
      id: string;
      name?: string;
      nodes?: Node[];
      edges?: Edge[];
    }) => {
      const dbNodes = nodes ? mapReactFlowNodesToDBNodes(nodes, id) : undefined;
      const dbConnections = edges ? mapReactFlowEdgesToDBConnections(edges, id) : undefined;

      const payload: Record<string, any> = {};
      if (name !== undefined) payload.name = name;
      if (dbNodes !== undefined) payload.nodes = dbNodes;
      if (dbConnections !== undefined) payload.connections = dbConnections;

      const res = await clientFetchApi(`/workflows/${id}`, {
        method: "PUT",
        body: JSON.stringify(payload),
      });
      return res as Workflow;
    },
    onSuccess: (data, variables) => {
      toast.success("Workflow salvo com sucesso!");
      queryClient.setQueryData(["workflow", variables.id], data);
      queryClient.invalidateQueries({ queryKey: ["workflow", variables.id] });
    },
    onError: (err: any) => {
      toast.error(err?.message || "Erro ao salvar o workflow");
    },
  });
}
