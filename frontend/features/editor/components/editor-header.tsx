"use client";

import { Button } from "@/components/ui/button";
import { SaveIcon, Loader2Icon } from "lucide-react";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import { Input } from "@/components/ui/input";
import { useEffect, useMemo, useRef, useState } from "react";
import Link from "next/link";
import {
  useSuspenseWorkflow,
  useUpdateWorkflow,
  useUpdateWorkflowName,
} from "@/features/workflows/hooks/use-workflows";
import { useAtomValue } from "jotai";
import { editorAtom, nodesAtom, edgesAtom } from "../store/atoms";
import { Workflow, NodeType } from "@/features/workflows/types/workflow.types";
import { ExecuteWorkflowButton } from "./execute-workflow-button";

export const EditorSaveButton = ({ workflowId }: { workflowId: string }) => {
  const editor = useAtomValue(editorAtom);
  const nodes = useAtomValue(nodesAtom);
  const edges = useAtomValue(edgesAtom);
  const saveWorkflow = useUpdateWorkflow();

  const hasManualTrigger = useMemo(() => {
    return nodes.some((node) => node.type === NodeType.MANUAL_TRIGGER);
  }, [nodes]);

  const isTriggerConnected = useMemo(() => {
    const triggerNode = nodes.find(
      (node) => node.type === NodeType.MANUAL_TRIGGER || node.type === NodeType.WEBHOOK_TRIGGER
    );
    if (!triggerNode) return false;
    return edges.some((edge) => edge.source === triggerNode.id);
  }, [nodes, edges]);

  const handleSave = () => {
    const currentNodes = editor?.getNodes() || nodes;
    const currentEdges = editor?.getEdges() || edges;

    saveWorkflow.mutate({
      id: workflowId,
      nodes: currentNodes,
      edges: currentEdges,
    });
  };

  const getDisabledReason = () => {
    if (!hasManualTrigger) {
      return "Este workflow não tem um trigger manual. Adicione um Manual Trigger para executar.";
    }
    if (!isTriggerConnected) {
      return "O trigger não está conectado a nenhum node. Conecte o trigger a um node para executar.";
    }
    return undefined;
  };

  const isDisabled = !hasManualTrigger || !isTriggerConnected;

  return (
    <div className="ml-auto flex items-center gap-2">
      <ExecuteWorkflowButton
        workflowId={workflowId}
        disabled={isDisabled}
        disabledReason={getDisabledReason()}
      />
      <Button
        size="sm"
        onClick={handleSave}
        disabled={saveWorkflow.isPending}
        className="cursor-pointer"
      >
        {saveWorkflow.isPending ? (
          <Loader2Icon className="size-4 animate-spin" />
        ) : (
          <SaveIcon className="size-4" />
        )}
        Guardar
      </Button>
    </div>
  );
};

export const EditorNameInput = ({
  workflowId,
  initialData,
}: {
  workflowId: string;
  initialData?: Workflow;
}) => {
  const { data: workflow } = useSuspenseWorkflow(workflowId, initialData);
  const updateWorkflow = useUpdateWorkflowName();

  const [isEditing, setIsEditing] = useState(false);
  const [name, setName] = useState(workflow.name);

  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (workflow?.name) {
      setName(workflow.name);
    }
  }, [workflow?.name]);

  useEffect(() => {
    if (isEditing && inputRef.current) {
      inputRef.current.focus();
      inputRef.current.select();
    }
  }, [isEditing]);

  const handleSave = async () => {
    if (name === workflow.name) {
      setIsEditing(false);
      return;
    }

    try {
      await updateWorkflow.mutateAsync({
        id: workflowId,
        name,
      });
    } catch {
      setName(workflow.name);
    } finally {
      setIsEditing(false);
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === "Enter") {
      handleSave();
    } else if (e.key === "Escape") {
      setName(workflow.name);
      setIsEditing(false);
    }
  };

  if (isEditing) {
    return (
      <Input
        disabled={updateWorkflow.isPending}
        ref={inputRef}
        value={name}
        onChange={(e) => setName(e.target.value)}
        onBlur={handleSave}
        onKeyDown={handleKeyDown}
        className="h-7 w-auto min-w-[100px] px-2"
      />
    );
  }

  return (
    <BreadcrumbItem
      onClick={() => setIsEditing(true)}
      className="cursor-pointer hover:text-foreground transition-colors"
    >
      {workflow.name}
    </BreadcrumbItem>
  );
};

export const EditorBreadcrumbs = ({
  workflowId,
  initialData,
}: {
  workflowId: string;
  initialData?: Workflow;
}) => {
  return (
    <Breadcrumb>
      <BreadcrumbList>
        <BreadcrumbItem>
          <BreadcrumbLink render={<Link href="/workflows" />}>
            Workflows
          </BreadcrumbLink>
        </BreadcrumbItem>
        <BreadcrumbSeparator />
        <EditorNameInput workflowId={workflowId} initialData={initialData} />
      </BreadcrumbList>
    </Breadcrumb>
  );
};

export const EditorHeader = ({
  workflowId,
  initialData,
}: {
  workflowId: string;
  initialData?: Workflow;
}) => {
  return (
    <header className="flex h-14 shrink-0 items-center gap-2 border-b px-4 bg-background">
      <div className="flex flex-row items-center justify-between gap-x-4 w-full">
        <EditorBreadcrumbs workflowId={workflowId} initialData={initialData} />
        <EditorSaveButton workflowId={workflowId} />
      </div>
    </header>
  );
};
