import { CustomNodeEditor } from "@/features/custom-nodes/components/custom-node-editor";
import { useDocumentTitle } from "@/hooks/use-document-title";
import { useQuery } from "@tanstack/react-query";
import { clientFetchApi } from "@/lib/client-api";

export function NewCustomNodeView() {
  const { data: currentUser } = useQuery({
    queryKey: ["auth-me"],
    queryFn: () => clientFetchApi("/auth/me").then((res: any) => res?.user || res),
    staleTime: 300000,
  });
  const isAdmin = currentUser?.role === "admin";

  useDocumentTitle(isAdmin ? "Novo Nó Nativo" : "Novo Nó Personalizado");
  return <CustomNodeEditor isNew={true} />;
}
