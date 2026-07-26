"use client";

import { useParams } from "next/navigation";
import { useCustomNode } from "@/features/custom-nodes/hooks/use-custom-nodes";
import { CustomNodeEditor } from "@/features/custom-nodes/components/custom-node-editor";

export default function EditCustomNodePage() {
  const params = useParams();
  const id = params.id as string;
  const { data, isLoading } = useCustomNode(id);

  if (isLoading) {
    return (
      <div className="flex h-full items-center justify-center">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
      </div>
    );
  }

  if (!data) {
    return (
      <div className="flex h-full items-center justify-center text-muted-foreground">
        Custom Node não encontrado.
      </div>
    );
  }

  return <CustomNodeEditor initialData={data} isNew={false} />;
}
