import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";

export function WorkflowsSkeleton() {
  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row justify-between items-stretch sm:items-center gap-4">
        <Skeleton className="h-10 w-full max-w-sm" />
        <Skeleton className="h-10 w-36" />
      </div>
      <div className="border rounded-xl bg-card shadow-xs overflow-hidden">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="py-4 px-6">ID</TableHead>
              <TableHead className="py-4 px-6">Nome</TableHead>
              <TableHead className="py-4 px-6">Data de Criação</TableHead>
              <TableHead className="text-right py-4 px-6">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {Array.from({ length: 5 }).map((_, i) => (
              <TableRow key={i}>
                <TableCell className="py-4 px-6"><Skeleton className="h-4 w-28" /></TableCell>
                <TableCell className="py-4 px-6"><Skeleton className="h-4 w-40" /></TableCell>
                <TableCell className="py-4 px-6"><Skeleton className="h-4 w-32" /></TableCell>
                <TableCell className="text-right py-4 px-6"><Skeleton className="h-8 w-16 ml-auto" /></TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </div>
    </div>
  );
}
