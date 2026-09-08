"use client";

import { Button } from "@/components/ui/button";
import { 
  DropdownMenu, 
  DropdownMenuContent, 
  DropdownMenuItem, 
  DropdownMenuTrigger 
} from "@/components/ui/dropdown-menu";
import { 
  SaveIcon, 
  Loader2Icon, 
  UploadCloud, 
  MoreVertical, 
  CalendarClock, 
  Webhook,
  MessageSquare,
  History,
  AlertOctagon,
} from "lucide-react";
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
  usePublishWorkflow
} from "@/features/workflows/hooks/use-workflows";
import { useAtomValue } from "jotai";
import { editorAtom, nodesAtom, edgesAtom } from "../store/atoms";
import { Workflow, NodeType } from "@/features/workflows/types/workflow.types";
import { ExecuteWorkflowButton } from "./execute-workflow-button";
import { ScheduleDialog } from "@/features/schedules/components/schedule-dialog";
import { WebhookInfoDialog } from "./webhook-info-dialog";
import { VersionHistoryDialog } from "./version-history-dialog";
import { ChatTestModal } from "./chat-test-modal";
import { WebhookDLQModal } from "./webhook-dlq-modal";

export const EditorActions = ({ workflowId, initialData }: { workflowId: string, initialData?: Workflow }) => {
  const { data: workflow } = useSuspenseWorkflow(workflowId, initialData);
  const editor = useAtomValue(editorAtom);
  const nodes = useAtomValue(nodesAtom);
  const edges = useAtomValue(edgesAtom);
  const saveWorkflow = useUpdateWorkflow();
  const publishWorkflow = usePublishWorkflow();

  const [isScheduleOpen, setIsScheduleOpen] = useState(false);
  const [isWebhookOpen, setIsWebhookOpen] = useState(false);
  const [isDLQOpen, setIsDLQOpen] = useState(false);
  const [isHistoryOpen, setIsHistoryOpen] = useState(false);
  const [isChatOpen, setIsChatOpen] = useState(false);

  const hasChatTrigger = useMemo(() => {
    return nodes.some(
      (node) =>
        node.type === NodeType.CHAT_TRIGGER ||
        node.type === "CHAT_TRIGGER" ||
        node.data?.type === "CHAT_TRIGGER",
    );
  }, [nodes]);

  const hasTrigger = useMemo(() => {
    return nodes.some(
      (node) =>
        node.type === NodeType.MANUAL_TRIGGER ||
        node.type === NodeType.WEBHOOK_TRIGGER ||
        node.type === NodeType.POLLING_TRIGGER ||
        node.type === NodeType.CRON_TRIGGER ||
        (node.type && node.type.includes("TRIGGER")),
    );
  }, [nodes]);

  const isTriggerConnected = useMemo(() => {
    const triggerNodes = nodes.filter(
      (node) =>
        node.type === NodeType.MANUAL_TRIGGER ||
        node.type === NodeType.WEBHOOK_TRIGGER ||
        node.type === NodeType.POLLING_TRIGGER ||
        node.type === NodeType.CRON_TRIGGER ||
        (node.type && node.type.includes("TRIGGER")),
    );
    if (triggerNodes.length === 0) return false;
    return triggerNodes.some((tn) => edges.some((edge) => edge.source === tn.id));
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

  const handlePublish = () => {
    // Ideally we should save first, but for now just call publish
    publishWorkflow.mutate({ id: workflowId });
  };

  const getDisabledReason = () => {
    if (!hasTrigger) {
      return "Adicione pelo menos 1 Trigger (Polling, Webhook, Schedule ou Manual) para executar.";
    }
    if (!isTriggerConnected) {
      return "Conecte o Trigger a um node para testar a execução.";
    }
    return undefined;
  };

  const isDisabled = !hasTrigger || !isTriggerConnected;

  return (
    <div className="ml-auto flex items-center gap-2">
      {workflow.draft_version > workflow.active_version && workflow.active_version > 0 ? (
        <span className="text-xs font-semibold text-amber-600 bg-amber-500/10 px-2 py-1 rounded-md border border-amber-500/20 mr-2">
          Editando Rascunho (v{workflow.draft_version}) | Publicado: v{workflow.active_version}
        </span>
      ) : workflow.active_version > 0 ? (
        <span className="text-xs font-semibold text-emerald-600 bg-emerald-500/10 px-2 py-1 rounded-md border border-emerald-500/20 mr-2">
          Publicado v{workflow.active_version}
        </span>
      ) : (
        <span className="text-xs font-semibold text-amber-600 bg-amber-500/10 px-2 py-1 rounded-md border border-amber-500/20 mr-2">
          Rascunho v{workflow.draft_version}
        </span>
      )}

      {hasChatTrigger && (
        <Button
          type="button"
          size="sm"
          variant="outline"
          onClick={() => setIsChatOpen(true)}
          className="cursor-pointer border-violet-500/40 text-violet-600 dark:text-violet-400 hover:bg-violet-500/10 hover:border-violet-500 gap-1.5 shadow-xs font-medium"
        >
          <MessageSquare className="size-4 text-violet-500" />
          Testar Chat
        </Button>
      )}

      <ExecuteWorkflowButton
        workflowId={workflowId}
        disabled={isDisabled}
        disabledReason={getDisabledReason()}
      />
      <Button
        type="button"
        size="sm"
        onClick={handleSave}
        disabled={saveWorkflow.isPending}
        className="cursor-pointer"
        variant="outline"
      >
        {saveWorkflow.isPending ? (
          <Loader2Icon className="size-4 animate-spin" />
        ) : (
          <SaveIcon className="size-4" />
        )}
        Guardar
      </Button>
      <Button
        type="button"
        size="sm"
        onClick={handlePublish}
        disabled={publishWorkflow.isPending}
        className="cursor-pointer"
      >
        {publishWorkflow.isPending ? (
          <Loader2Icon className="size-4 animate-spin" />
        ) : (
          <UploadCloud className="size-4" />
        )}
        Publicar
      </Button>

      <DropdownMenu>
        <DropdownMenuTrigger className="inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-md text-sm font-medium transition-colors focus-visible:outline-hidden focus-visible:ring-1 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:size-4 [&_svg]:shrink-0 border border-input bg-background shadow-xs hover:bg-accent hover:text-accent-foreground h-9 w-9">
          <MoreVertical className="h-4 w-4" />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuItem className="gap-2 cursor-pointer" onClick={() => setIsHistoryOpen(true)}>
            <History className="h-4 w-4" />
            <span>Histórico de Versões</span>
          </DropdownMenuItem>
          <DropdownMenuItem className="gap-2 cursor-pointer" onClick={() => setIsScheduleOpen(true)}>
            <CalendarClock className="h-4 w-4" />
            <span>Agendar</span>
          </DropdownMenuItem>
          <DropdownMenuItem className="gap-2 cursor-pointer" onClick={() => setIsWebhookOpen(true)}>
            <Webhook className="h-4 w-4" />
            <span>Webhook Info</span>
          </DropdownMenuItem>
          <DropdownMenuItem className="gap-2 cursor-pointer text-destructive focus:text-destructive" onClick={() => setIsDLQOpen(true)}>
            <AlertOctagon className="h-4 w-4 text-destructive" />
            <span>Fila Morta (DLQ)</span>
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>

      <ScheduleDialog
        workflowId={workflowId}
        open={isScheduleOpen}
        onOpenChange={setIsScheduleOpen}
      />
      
      <WebhookInfoDialog
        workflow={workflow}
        open={isWebhookOpen}
        onOpenChange={setIsWebhookOpen}
      />

      <WebhookDLQModal
        workflowId={workflowId}
        open={isDLQOpen}
        onOpenChange={setIsDLQOpen}
      />
      
      <VersionHistoryDialog
        workflowId={workflowId}
        open={isHistoryOpen}
        onOpenChange={setIsHistoryOpen}
      />

      <ChatTestModal
        workflowId={workflowId}
        open={isChatOpen}
        onOpenChange={setIsChatOpen}
      />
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
        <EditorActions workflowId={workflowId} initialData={initialData} />
      </div>
    </header>
  );
};
