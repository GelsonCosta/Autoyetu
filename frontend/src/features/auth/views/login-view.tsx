import { LoginForm } from "@/features/auth/components/login-form";
import { useDocumentTitle } from "@/hooks/use-document-title";

export function LoginView() {
  useDocumentTitle("Iniciar Sessão");
  return <LoginForm />;
}
