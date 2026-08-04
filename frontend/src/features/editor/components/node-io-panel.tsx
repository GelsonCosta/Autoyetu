import { useState } from "react";
import { CopyIcon, CheckIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import Editor from "@monaco-editor/react";
import { setupAutoyetuMonaco, AUTOYETU_LIGHT_THEME_NAME, COMMON_MONACO_OPTIONS } from "@/lib/monaco-theme";

interface NodeIOPanelProps {
  data: any;
  emptyMessage?: string;
}

type ViewMode = "json" | "table";

/**
 * NodeIOPanel — Displays node input or output data with JSON and Table views.
 * Used inside NodeSettingsPanel tabs.
 */
export function NodeIOPanel({ data, emptyMessage }: NodeIOPanelProps) {
  const [viewMode, setViewMode] = useState<ViewMode>("json");
  const [copied, setCopied] = useState(false);

  if (!data) {
    return (
      <div className="flex flex-col items-center justify-center py-12 text-muted-foreground">
        <p className="text-sm text-center px-4">
          {emptyMessage || "No data available."}
        </p>
      </div>
    );
  }

  const jsonString = JSON.stringify(data, null, 2);

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(jsonString);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // Fallback ignored
    }
  };

  return (
    <div className="space-y-3">
      {/* View Mode Toggle + Copy */}
      <div className="flex items-center justify-between">
        <div className="flex rounded-md border text-xs">
          <button
            type="button"
            onClick={() => setViewMode("json")}
            className={`px-3 py-1.5 cursor-pointer transition-colors ${
              viewMode === "json"
                ? "bg-primary text-primary-foreground"
                : "hover:bg-accent"
            }`}
          >
            JSON
          </button>
          <button
            type="button"
            onClick={() => setViewMode("table")}
            className={`px-3 py-1.5 cursor-pointer transition-colors ${
              viewMode === "table"
                ? "bg-primary text-primary-foreground"
                : "hover:bg-accent"
            }`}
          >
            Table
          </button>
        </div>
        <Button variant="ghost" size="icon" onClick={handleCopy} className="h-8 w-8">
          {copied ? (
            <CheckIcon className="h-3.5 w-3.5 text-emerald-500" />
          ) : (
            <CopyIcon className="h-3.5 w-3.5" />
          )}
        </Button>
      </div>

      {/* JSON View */}
      {viewMode === "json" && (
        <div className="h-[320px] border rounded-lg overflow-hidden bg-muted/20">
          <Editor
            height="100%"
            defaultLanguage="json"
            value={jsonString}
            theme={AUTOYETU_LIGHT_THEME_NAME}
            beforeMount={setupAutoyetuMonaco}
            options={{
              ...COMMON_MONACO_OPTIONS,
              readOnly: true,
              minimap: { enabled: false },
              wordWrap: "on",
              folding: true,
              lineNumbersMinChars: 3,
              scrollBeyondLastLine: false,
              domReadOnly: true,
            }}
          />
        </div>
      )}

      {/* Table View */}
      {viewMode === "table" && <TableView data={data} />}
    </div>
  );
}

// ── Table View ─────────────────────────────────────────────────

function TableView({ data }: { data: any }) {
  // If data is an array of objects
  if (Array.isArray(data) && data.length > 0 && typeof data[0] === "object") {
    const keys = Array.from(
      new Set(data.flatMap((item: any) => Object.keys(item))),
    );
    return (
      <div className="overflow-auto max-h-[60vh] rounded-lg border">
        <table className="w-full text-xs">
          <thead className="bg-muted">
            <tr>
              {keys.map((key) => (
                <th
                  key={key}
                  className="px-3 py-2 text-left font-medium text-muted-foreground whitespace-nowrap"
                >
                  {key}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {data.map((item: any, i: number) => (
              <tr key={i} className="border-t">
                {keys.map((key) => (
                  <td key={key} className="px-3 py-2 whitespace-nowrap">
                    {formatCellValue(item[key])}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    );
  }

  // If data is a flat object, show key-value table
  if (typeof data === "object" && data !== null && !Array.isArray(data)) {
    return (
      <div className="overflow-auto max-h-[60vh] rounded-lg border">
        <table className="w-full text-xs">
          <thead className="bg-muted">
            <tr>
              <th className="px-3 py-2 text-left font-medium text-muted-foreground">
                Key
              </th>
              <th className="px-3 py-2 text-left font-medium text-muted-foreground">
                Value
              </th>
            </tr>
          </thead>
          <tbody>
            {Object.entries(data).map(([key, value]) => (
              <tr key={key} className="border-t">
                <td className="px-3 py-2 font-mono font-medium whitespace-nowrap">
                  {key}
                </td>
                <td className="px-3 py-2 break-all">
                  {formatCellValue(value)}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    );
  }

  // Fallback: just show as JSON
  return (
    <pre className="p-3 bg-muted rounded-lg text-xs font-mono overflow-auto max-h-[60vh]">
      {JSON.stringify(data, null, 2)}
    </pre>
  );
}

function formatCellValue(value: any): string {
  if (value === null || value === undefined) return "—";
  if (typeof value === "object") return JSON.stringify(value);
  return String(value);
}
