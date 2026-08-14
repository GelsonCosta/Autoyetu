import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter, DialogDescription } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { useState, useEffect } from "react";
import Editor from "@monaco-editor/react";
import { useAppTheme } from "@/lib/theme-store";
import { COMMON_MONACO_OPTIONS } from "@/lib/monaco-theme";

interface PinDataModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  nodeId?: string;
  initialData?: any;
  isPinned?: boolean;
  onSave: (data: any) => void;
}

export function PinDataModal({
  open,
  onOpenChange,
  nodeId,
  initialData,
  isPinned,
  onSave,
}: PinDataModalProps) {
  const [value, setValue] = useState("{}");
  const { theme } = useAppTheme();
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (open) {
      if (initialData !== undefined && initialData !== null) {
        setValue(JSON.stringify(initialData, null, 2));
      } else {
        setValue("");
      }
      setError(null);
    }
  }, [open, initialData]);

  const handleSave = () => {
    try {
      if (!value.trim()) {
        onSave(undefined);
        onOpenChange(false);
        return;
      }
      const parsed = JSON.parse(value);
      onSave(parsed);
      onOpenChange(false);
    } catch (err: any) {
      setError(err.message || "JSON inválido");
    }
  };

  const handleUnpin = () => {
    onSave(undefined);
    onOpenChange(false);
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-3xl h-[70vh] flex flex-col bg-background z-[100]">
        <DialogHeader>
          <div className="flex items-center gap-2">
            <DialogTitle>Pin Data do Node {nodeId}</DialogTitle>
            {isPinned && (
              <span className="text-[11px] bg-amber-500/15 text-amber-600 dark:text-amber-400 border border-amber-500/30 px-2 py-0.5 rounded font-mono font-medium">
                Ativo
              </span>
            )}
          </div>
          <DialogDescription>
            Insira um objeto ou lista JSON. Quando fixado (Pinned), o motor usará diretamente estes dados como saída do nó sem executar a lógica real (útil para testes rápidos e mocks).
          </DialogDescription>
        </DialogHeader>

        <div className="flex-grow flex flex-col min-h-0 border rounded-md overflow-hidden relative">
          <Editor
            height="100%"
            language="json"
            theme={theme === "dark" ? "autoyetu-dark" : "light"}
            value={value}
            onChange={(val) => setValue(val || "")}
            options={{
              ...COMMON_MONACO_OPTIONS,
              minimap: { enabled: false },
              formatOnPaste: true,
            }}
          />
          {error && (
            <div className="absolute bottom-0 left-0 right-0 bg-destructive/90 text-destructive-foreground p-2 text-xs z-[10]">
              {error}
            </div>
          )}
        </div>

        <DialogFooter className="flex items-center justify-between sm:justify-between w-full">
          <div>
            {isPinned && (
              <Button
                variant="destructive"
                size="sm"
                onClick={handleUnpin}
                type="button"
              >
                Desafixar (Unpin)
              </Button>
            )}
          </div>
          <div className="flex items-center gap-2">
            <Button variant="outline" size="sm" onClick={() => onOpenChange(false)}>
              Cancelar
            </Button>
            <Button size="sm" onClick={handleSave}>
              Salvar Pinned Data
            </Button>
          </div>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
