import { CustomNodeEditor } from "@/features/custom-nodes/components/custom-node-editor";
import { useDocumentTitle } from "@/hooks/use-document-title";

export function NewCustomNodeView() {
  useDocumentTitle("Novo Nó Personalizado");
  return <CustomNodeEditor isNew={true} />;
}
