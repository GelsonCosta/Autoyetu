"use client";

import { Button } from "@/components/ui/button";
import { Pagination } from "../types/user.types";
import { usePathname, useRouter, useSearchParams } from "next/navigation";

export function PaginationControls({ pagination }: { pagination: Pagination }) {
  const searchParams = useSearchParams();
  const pathname = usePathname();
  const router = useRouter();

  const handlePageChange = (newPage: number) => {
    const params = new URLSearchParams(searchParams.toString());
    params.set("page", newPage.toString());
    router.push(pathname + "?" + params.toString());
  };

  return (
    <div className="flex items-center justify-between">
      <div className="text-sm text-muted-foreground">
        A mostrar página {pagination.current_page} de {pagination.total_pages} ({pagination.total_items} no total)
      </div>
      <div className="flex items-center gap-2">
        <Button
          variant="outline"
          size="sm"
          onClick={() => handlePageChange(pagination.current_page - 1)}
          disabled={pagination.current_page <= 1}
        >
          Anterior
        </Button>
        <Button
          variant="outline"
          size="sm"
          onClick={() => handlePageChange(pagination.current_page + 1)}
          disabled={pagination.current_page >= pagination.total_pages}
        >
          Próxima
        </Button>
      </div>
    </div>
  );
}
