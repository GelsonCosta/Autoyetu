import { AlertCircleIcon } from "lucide-react";
import Link from "next/link";
import { Button } from "@/components/ui/button";

interface NotFoundProps {
  title?: string;
  description?: string;
  backHref?: string;
  backLabel?: string;
}

export function NotFound({
  title = "Recurso não encontrado",
  description = "O item que procura não existe ou foi removido.",
  backHref = "/dashboard",
  backLabel = "Voltar ao Dashboard",
}: NotFoundProps) {
  return (
    <div className="flex flex-col items-center justify-center h-full min-h-[400px] gap-4">
      <AlertCircleIcon className="w-12 h-12 text-muted-foreground" />
      <div className="text-center space-y-2">
        <h2 className="text-lg font-semibold">{title}</h2>
        <p className="text-sm text-muted-foreground">{description}</p>
      </div>
      <Button variant="outline">
        <Link href={backHref}>{backLabel}</Link>
      </Button>
    </div>
  );
}
