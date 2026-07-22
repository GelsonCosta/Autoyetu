import {
    Editor,
    EditorError,
    EditorLoading
} from "@/features/editor/components/editor";
import { EditorHeader } from "@/features/editor/components/editor-header";
import { fetchApi } from "@/lib/api";
import { Suspense } from "react";
import { ErrorBoundary } from "react-error-boundary";

interface PageProps {
    params: Promise<{
        workflowId: string;
    }>
};

const Page = async ({ params }: PageProps) => {
    const { workflowId } = await params;

    let initialWorkflow = undefined;
    try {
        initialWorkflow = await fetchApi(`/workflows/${workflowId}`);
    } catch {
        // Initial fetch fallback
    }

    return (
        <div className="flex flex-col h-full w-full flex-1 min-h-0 overflow-hidden">
            <ErrorBoundary fallback={<EditorError />}>
                <Suspense fallback={<EditorLoading />}>
                    <EditorHeader workflowId={workflowId} initialData={initialWorkflow} />
                    <main className="flex-1 w-full h-full relative overflow-hidden flex flex-col">
                        <Editor workflowId={workflowId} />
                    </main>
                </Suspense>
            </ErrorBoundary>
        </div>
    );
};

export default Page;