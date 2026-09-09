"use client";

import { usePathname, useRouter, useSearchParams } from "@/lib/next-compat";
import { useCallback, useEffect, useState } from "react";
import { Input } from "@/components/ui/input";
import { Search } from "lucide-react";

export function SearchInput({ placeholder }: { placeholder: string }) {
  const searchParams = useSearchParams();
  const pathname = usePathname();
  const router = useRouter();

  const currentQuery = searchParams.get("search") || "";
  const [value, setValue] = useState(currentQuery);

  const createQueryString = useCallback(
    (name: string, value: string) => {
      const params = new URLSearchParams(searchParams.toString());
      if (value) {
        params.set(name, value);
      } else {
        params.delete(name);
      }
      params.delete("page"); // Reset page on search
      return params.toString();
    },
    [searchParams]
  );

  useEffect(() => {
    const timeout = setTimeout(() => {
      if (value !== currentQuery) {
        router.push(pathname + "?" + createQueryString("search", value));
      }
    }, 600); // 600ms debounce (só envia a pesquisa após o utilizador parar de escrever)

    return () => clearTimeout(timeout);
  }, [value, currentQuery, pathname, router, createQueryString]);

  return (
    <div className="relative w-full max-w-sm">
      <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4.5 w-4.5 text-muted-foreground pointer-events-none" />
      <Input
        type="search"
        placeholder={placeholder}
        className="pl-10 focus-visible:ring-primary/20 focus-visible:border-primary"
        value={value}
        onChange={(e) => setValue(e.target.value)}
      />
    </div>
  );
}
