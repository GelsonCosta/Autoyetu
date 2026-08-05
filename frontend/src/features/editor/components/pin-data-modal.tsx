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
  onSave: (data: any) => void;
}

export function PinDataModal({ open, onOpenChange, nodeId, initialData, onSave }: PinDataModalProps) {
  const [value, setValue] = useState("{}");
  const { theme } = useAppTheme();
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (open) {
      if (initialData) {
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
      setError(err.message || "Invalid JSON");
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-3xl h-[70vh] flex flex-col bg-background z-[100]">
        <DialogHeader>
          <DialogTitle>Pin Data for Node {nodeId}</DialogTitle>
          <DialogDescription>
            Enter a valid JSON object or array. This data will be used as the output for this node in future executions. Leave empty to clear.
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

        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Cancel
          </Button>
          <Button onClick={handleSave}>
            Save Pinned Data
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
