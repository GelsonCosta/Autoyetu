"use client";

import { Button } from "@/components/ui/button";
import { Pagination } from "../types/user.types";
import { usePathname, useRouter, useSearchParams } from "@/lib/next-compat";

interface PaginationProps {
  pagination?: Pagination;
  page?: number;
  totalPages?: number;
  total?: number;
  entityName?: string;
}

export function PaginationControls({ pagination, page, totalPages, total, entityName = "itens" }: PaginationProps) {
  const searchParams = useSearchParams();
  const pathname = usePathname();
  const router = useRouter();

  const currentPage = page || pagination?.current_page || 1;
  const maxPages = totalPages || pagination?.total_pages || 1;
  const totalCount = total !== undefined ? total : (pagination?.total_items || 0);

  const handlePageChange = (newPage: number) => {
    const params = new URLSearchParams(searchParams.toString());
    params.set("page", newPage.toString());
    router.push(pathname + "?" + params.toString());
  };

  return (
    <div className="flex items-center justify-between">
      <div className="text-sm text-muted-foreground">
        Página {currentPage} de {maxPages} ({totalCount} {entityName} no total)
      </div>
      <div className="flex items-center gap-2">
        <Button
          variant="outline"
          size="sm"
          onClick={() => handlePageChange(currentPage - 1)}
          disabled={currentPage <= 1}
        >
          Anterior
        </Button>
        <Button
          variant="outline"
          size="sm"
          onClick={() => handlePageChange(currentPage + 1)}
          disabled={currentPage >= maxPages}
        >
          Próxima
        </Button>
      </div>
    </div>
  );
}

