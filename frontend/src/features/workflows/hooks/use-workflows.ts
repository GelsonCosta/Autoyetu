"use client";

import { useSuspenseQuery, useMutation, useQueryClient, useQuery } from "@tanstack/react-query";
import { clientFetchApi } from "@/lib/client-api";
import { Workflow } from "../types/workflow.types";
import { Node, Edge } from "@xyflow/react";
import {
  mapReactFlowNodesToDBNodes,
  mapReactFlowEdgesToDBConnections,
} from "@/features/editor/config/node-types";
import { executeWorkflowAction, updateWorkflowAction, publishWorkflowAction, testWebhookAction } from "../actions/workflow.actions";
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
      const res = await updateWorkflowAction(id, { name });
      if (!res.success) {
        throw new Error(res.error || "Erro ao atualizar nome do workflow");
      }
      return res.data as Workflow;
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
      const idMap = new Map<string, string>();
      const dbNodes = nodes ? mapReactFlowNodesToDBNodes(nodes, id, idMap) : undefined;
      const dbConnections = edges ? mapReactFlowEdgesToDBConnections(edges, id, idMap) : undefined;

      const payload: Record<string, any> = {};
      if (name !== undefined) payload.name = name;
      if (dbNodes !== undefined) payload.nodes = dbNodes;
      if (dbConnections !== undefined) payload.connections = dbConnections;

      const res = await updateWorkflowAction(id, payload);
      if (!res.success) {
        throw new Error(res.error || "Erro ao salvar o workflow");
      }
      return res.data;
    },
    onSuccess: (data: any, variables) => {
      toast.success("Workflow salvo com sucesso!");
      
      if (data.warnings && data.warnings.length > 0) {
        data.warnings.forEach((warning: string) => {
           toast.warning(warning, { duration: 8000 });
        });
      }

      const updatedWorkflow = data.workflow || data;

      queryClient.setQueryData(["workflow", variables.id], updatedWorkflow);
      queryClient.invalidateQueries({ queryKey: ["workflow", variables.id] });
    },
    onError: (err: any) => {
      toast.error(err?.message || "Erro ao salvar o workflow");
    },
  });
}

export function useExecuteWorkflow() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ id, options }: { id: string; options?: any }) => {
      const res = await executeWorkflowAction(id, options);
      if (!res.success) {
        throw new Error(res.error || "Erro ao executar workflow");
      }
      return res.data;
    },
    onSuccess: () => {
      toast.success("Execução iniciada em segundo plano!");
      queryClient.invalidateQueries({ queryKey: ["executions"] });
    },
    onError: (err: any) => {
      toast.error(err?.message || "Erro ao executar workflow");
    },
  });
}

export function useTestWebhook() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ id, payload }: { id: string; payload?: any }) => {
      const res = await testWebhookAction(id, payload);
      if (!res.success) {
        throw new Error(res.error || "Erro ao disparar webhook de teste");
      }
      return res.data;
    },
    onSuccess: () => {
      toast.success("Webhook de teste disparado com sucesso!");
      queryClient.invalidateQueries({ queryKey: ["executions"] });
    },
    onError: (err: any) => {
      toast.error(err?.message || "Erro ao disparar webhook de teste");
    },
  });
}

export function usePublishWorkflow() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ id, version }: { id: string; version?: number }) => {
      const res = await publishWorkflowAction(id, version);
      if (!res.success) {
        throw new Error(res.error || "Erro ao publicar workflow");
      }
      return res.data;
    },
    onSuccess: (_, variables) => {
      toast.success("Workflow publicado com sucesso!");
      queryClient.invalidateQueries({ queryKey: ["workflow", variables.id] });
      queryClient.invalidateQueries({ queryKey: ["workflows"] });
    },
    onError: (err: any) => {
      toast.error(err?.message || "Erro ao publicar workflow");
    },
  });
}

export function useWorkflows({
  page = 1,
  limit = 10,
  all = false,
  folderId = "",
  triggerType = "",
}: {
  page?: number;
  limit?: number;
  all?: boolean;
  folderId?: string;
  /** Only return workflows whose trigger matches this node type (e.g. CALLED_BY_AGENT_TRIGGER). */
  triggerType?: string;
} = {}) {
  return useQuery({
    queryKey: ["workflows", page, limit, all, folderId, triggerType],
    queryFn: async () => {
      const query = new URLSearchParams({
        page: page.toString(),
        limit: limit.toString(),
      });
      if (all) query.append("all", "true");
      if (folderId) query.append("folder_id", folderId);
      if (triggerType) query.append("trigger_type", triggerType);

      const res = await clientFetchApi(`/workflows?${query.toString()}`);
      if (!res) {
        throw new Error("Falha ao buscar workflows");
      }
      return res;
    },
  });
}

export function useWorkflowVersions(workflowId: string) {
  return useQuery({
    queryKey: ["workflow", workflowId, "versions"],
    queryFn: async () => {
      const res = await clientFetchApi(`/workflows/${workflowId}/versions`);
      if (!res) {
        throw new Error("Falha ao buscar versões do workflow");
      }
      return res as { versions: import("../types/workflow.types").WorkflowVersion[] };
    },
  });
}

export function useRestoreWorkflowVersion() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ id, versionId }: { id: string; versionId: string }) => {
      const { restoreWorkflowVersionAction } = await import("../actions/workflow.actions");
      const res = await restoreWorkflowVersionAction(id, versionId);
      if (!res.success) {
        throw new Error(res.error || "Erro ao restaurar versão");
      }
      return res.data;
    },
    onSuccess: (_, variables) => {
      toast.success("Versão restaurada com sucesso!");
      queryClient.invalidateQueries({ queryKey: ["workflow", variables.id] });
      queryClient.invalidateQueries({ queryKey: ["workflow", variables.id, "versions"] });
    },
    onError: (err: any) => {
      toast.error(err?.message || "Erro ao restaurar versão");
    },
  });
}
