import { useEffect } from "react";

export function useDocumentTitle(title: string) {
  useEffect(() => {
    const defaultTitle = "Autoyetu - Automação de Workflows";
    if (title) {
      document.title = `${title} | Autoyetu`;
    } else {
      document.title = defaultTitle;
    }
  }, [title]);
}
