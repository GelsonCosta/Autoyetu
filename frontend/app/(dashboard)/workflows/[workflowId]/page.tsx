import {
    Editor,
    EditorError,
    EditorLoading
} from "@/features/editor/components/editor";
import { EditorHeader } from "@/features/editor/components/editor-header";
import { EditorProvider } from "@/features/editor/components/editor-provider";
import { fetchApi } from "@/lib/api";
import { Suspense } from "react";
import { ErrorBoundary } from "react-error-boundary";
import { NotFound } from "@/components/not-found";

const UUID_REGEX = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

interface PageProps {
    params: Promise<{
        workflowId: string;
    }>
};

const Page = async ({ params }: PageProps) => {
    const { workflowId } = await params;

    if (!UUID_REGEX.test(workflowId)) {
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

    let initialWorkflow = undefined;
    try {
        initialWorkflow = await fetchApi(`/workflows/${workflowId}`);
    } catch {
        // Initial fetch fallback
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
                    <Suspense fallback={<EditorLoading />}>
                        <EditorHeader workflowId={workflowId} initialData={initialWorkflow} />
                        <main className="flex-1 w-full h-full relative overflow-hidden flex flex-col">
                            <Editor workflowId={workflowId} />
                        </main>
                    </Suspense>
                </ErrorBoundary>
            </EditorProvider>
        </div>
    );
};

export default Page;
