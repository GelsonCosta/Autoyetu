import {
  Editor,
  EditorError,
  EditorLoading
} from "@/features/editor/components/editor";
import { EditorHeader } from "@/features/editor/components/editor-header";
import { ExecutionRunBar } from "@/features/editor/components/execution-run-bar";
import { EditorProvider } from "@/features/editor/components/editor-provider";
import { fetchApi } from "@/lib/api";
import { ErrorBoundary } from "react-error-boundary";
import { NotFound } from "@/components/not-found";
import { useQuery } from "@tanstack/react-query";
import { useDocumentTitle } from "@/hooks/use-document-title";

const UUID_REGEX = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export function WorkflowDetailView({ workflowId }: { workflowId: string }) {
  const isValidUuid = UUID_REGEX.test(workflowId);

  const { data: initialWorkflow, isLoading } = useQuery({
    queryKey: ["workflow", workflowId],
    queryFn: () => fetchApi(`/workflows/${workflowId}`),
    enabled: isValidUuid,
  });

  useDocumentTitle(initialWorkflow?.name ? `Editor - ${initialWorkflow.name}` : "Workflow");

  if (!isValidUuid) {
    return (
      <div className="flex flex-col h-full w-full flex-1 min-h-0 overflow-hidden p-4">
        <NotFound
          title="ID inválido"
          description="O identificador do workflow não é válido."
          backHref="/workflows"
          backLabel="Voltar aos Workflows"
        />
      </div>
    );
  }

  if (isLoading) {
    return <EditorLoading />;
  }

  if (!initialWorkflow) {
    return (
      <div className="flex flex-col h-full w-full flex-1 min-h-0 overflow-hidden p-4">
        <NotFound
          title="Workflow não encontrado"
          description="O workflow que procura não existe ou foi removido."
          backHref="/workflows"
          backLabel="Voltar aos Workflows"
        />
      </div>
    );
  }

  return (
    <div className="flex flex-col h-full w-full flex-1 min-h-0 overflow-hidden">
      <EditorProvider>
        <ErrorBoundary fallback={<EditorError />}>
          <EditorHeader workflowId={workflowId} initialData={initialWorkflow} />
          <ExecutionRunBar />
          <main className="flex-1 w-full h-full relative overflow-hidden flex flex-col">
            <Editor workflowId={workflowId} />
          </main>
        </ErrorBoundary>
      </EditorProvider>
    </div>
  );
}
