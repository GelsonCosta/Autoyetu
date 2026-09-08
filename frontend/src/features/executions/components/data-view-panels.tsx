import { useState } from "react";
import {
  ChevronRightIcon,
  Maximize2,
  Minimize2,
  FileIcon,
  FileTextIcon,
  FileArchiveIcon,
  FileAudioIcon,
  FileVideoIcon,
  FileSpreadsheetIcon,
  ImageIcon,
  DownloadIcon,
  ExternalLinkIcon,
  HardDriveIcon,
  CopyIcon,
  CheckIcon,
} from "lucide-react";
import { toast } from "sonner";
import { Button, buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import Editor from "@monaco-editor/react";
import { setupAutoyetuMonaco, COMMON_MONACO_OPTIONS } from "@/lib/monaco-theme";
import { useAppTheme } from "@/lib/theme-store";

// ── Shared Types ──────────────────────────────────────────────

interface DataViewProps {
  data: any;
  emptyMessage?: string;
  executionId?: string;
}

// ── Helpers ───────────────────────────────────────────────────

function parseData(data: any): any {
  if (!data) return null;
  if (typeof data === "string") {
    try {
      return JSON.parse(data);
    } catch {
      return data;
    }
  }
  return data;
}

// Reorders object properties so Array lists appear FIRST, Objects SECOND, Primitives LAST
function reorderObjectKeys(val: any): any {
  if (!val || typeof val !== "object") return val;

  if (Array.isArray(val)) {
    return val.map(reorderObjectKeys);
  }

  const keys = Object.keys(val);
  const arrayKeys: string[] = [];
  const objectKeys: string[] = [];
  const primitiveKeys: string[] = [];

  for (const k of keys) {
    const v = val[k];
    if (Array.isArray(v)) {
      arrayKeys.push(k);
    } else if (v !== null && typeof v === "object") {
      objectKeys.push(k);
    } else {
      primitiveKeys.push(k);
    }
  }

  const sortedKeys = [...arrayKeys, ...objectKeys, ...primitiveKeys];
  const reordered: Record<string, any> = {};

  for (const k of sortedKeys) {
    reordered[k] = reorderObjectKeys(val[k]);
  }

  return reordered;
}

function getType(value: any): string {
  if (value === null) return "null";
  if (value === undefined) return "undefined";
  if (Array.isArray(value)) return "array";
  return typeof value;
}

function getTypeColor(type: string): string {
  switch (type) {
    case "string":
      return "text-emerald-500";
    case "number":
      return "text-blue-500";
    case "boolean":
      return "text-amber-500";
    case "null":
    case "undefined":
      return "text-gray-400";
    case "array":
      return "text-purple-500";
    case "object":
      return "text-orange-500";
    default:
      return "text-muted-foreground";
  }
}

// ── JSON View ─────────────────────────────────────────────────

export function JsonView({ data, emptyMessage }: DataViewProps) {
  const { monacoThemeName } = useAppTheme();
  const [isMaximized, setIsMaximized] = useState(false);
  const formatted = data ? formatData(data) : null;

  if (!formatted) {
    return (
      <div className="flex items-center justify-center h-full text-muted-foreground text-sm p-4">
        {emptyMessage || "No data available"}
      </div>
    );
  }

  return (
    <div
      className={cn(
        "relative flex-1 w-full h-full min-h-0 overflow-hidden flex flex-col",
        isMaximized && "fixed inset-4 z-50 bg-background shadow-2xl border rounded-lg p-2"
      )}
    >
      <Button
        type="button"
        variant="ghost"
        size="icon"
        onClick={() => setIsMaximized((prev) => !prev)}
        className="absolute top-2 right-4 z-10 h-6 w-6 text-muted-foreground hover:text-foreground bg-background/50 hover:bg-background/80 backdrop-blur-sm"
        title={isMaximized ? "Minimizar Visualizador" : "Maximizar Visualizador"}
      >
        {isMaximized ? <Minimize2 className="h-3.5 w-3.5" /> : <Maximize2 className="h-3.5 w-3.5" />}
      </Button>
      <div className="flex-1 w-full h-full min-h-0">
        <Editor
          height="100%"
          width="100%"
          defaultLanguage="json"
          value={formatted}
          theme={monacoThemeName}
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
    </div>
  );
}

function formatData(data: any): string | null {
  if (!data) return null;
  let parsed: any = data;
  if (typeof data === "string") {
    try {
      parsed = JSON.parse(data);
    } catch {
      return data;
    }
  }
  const reordered = reorderObjectKeys(parsed);
  return JSON.stringify(reordered, null, 2);
}

// ── Schema View ───────────────────────────────────────────────

export function SchemaView({ data, emptyMessage }: DataViewProps) {
  const parsed = parseData(data);

  if (parsed === null || parsed === undefined) {
    return (
      <div className="flex items-center justify-center h-full text-muted-foreground text-sm">
        {emptyMessage || "No data available"}
      </div>
    );
  }

  const reordered = reorderObjectKeys(parsed);

  return (
    <div className="font-mono text-xs">
      <SchemaNode value={reordered} depth={0} />
    </div>
  );
}

function getArrayItemSchema(arr: any[]): any {
  if (arr.length === 0) return null;

  const sample = arr.slice(0, 20);
  const firstObj = sample.find((item) => item !== null && typeof item === "object" && !Array.isArray(item));

  if (firstObj) {
    const merged: Record<string, any> = {};
    for (const item of sample) {
      if (item && typeof item === "object" && !Array.isArray(item)) {
        for (const k of Object.keys(item)) {
          if (merged[k] === undefined || (merged[k] === null && item[k] !== null)) {
            merged[k] = item[k];
          }
        }
      }
    }
    return merged;
  }

  return arr[0];
}

function SchemaNode({
  name,
  value,
  depth,
  path = "",
}: {
  name?: string;
  value: any;
  depth: number;
  path?: string;
}) {
  const [isOpen, setIsOpen] = useState(depth < 3);
  const [copied, setCopied] = useState(false);
  const type = getType(value);
  const isExpandable = type === "object" || type === "array";

  const currentPath = name
    ? path
      ? name === "[item]"
        ? `${path}[0]`
        : `${path}.${name}`
      : name === "[item]"
        ? "[0]"
        : name
    : path;

  const handleCopy = (e: React.MouseEvent) => {
    e.stopPropagation();
    if (!currentPath) return;
    const tag = `{{ $json.${currentPath} }}`;
    navigator.clipboard.writeText(tag);
    setCopied(true);
    toast.success(`Copiado: ${tag}`);
    setTimeout(() => setCopied(false), 1500);
  };

  if (isExpandable) {
    let entries: { key: string; val: any }[] = [];
    let badgeText = "";

    if (type === "array") {
      const arr = value as any[];
      const count = arr.length;
      badgeText = `array[${count}]`;

      const itemSchema = getArrayItemSchema(arr);
      if (itemSchema !== null) {
        entries = [{ key: "[item]", val: itemSchema }];
      } else {
        entries = [];
      }
    } else {
      const obj = value as Record<string, any>;
      const keys = Object.keys(obj);
      badgeText = `object{${keys.length}}`;

      // Sort entries: arrays first, objects second, primitives last
      const arrayKeys: string[] = [];
      const objectKeys: string[] = [];
      const primitiveKeys: string[] = [];

      for (const k of keys) {
        const v = obj[k];
        if (Array.isArray(v)) arrayKeys.push(k);
        else if (v !== null && typeof v === "object") objectKeys.push(k);
        else primitiveKeys.push(k);
      }

      const sortedKeys = [...arrayKeys, ...objectKeys, ...primitiveKeys];
      entries = sortedKeys.map((k) => ({ key: k, val: obj[k] }));
    }

    return (
      <div style={{ paddingLeft: depth > 0 ? 16 : 0 }}>
        <div className="group/row flex items-center justify-between hover:bg-muted/50 rounded px-1 py-0.5">
          <button
            type="button"
            onClick={() => setIsOpen(!isOpen)}
            className="flex items-center gap-1 flex-1 text-left cursor-pointer min-w-0"
          >
            {entries.length > 0 ? (
              <ChevronRightIcon
                className={cn(
                  "w-3 h-3 transition-transform text-muted-foreground shrink-0",
                  isOpen && "rotate-90",
                )}
              />
            ) : (
              <span className="w-3 shrink-0" />
            )}
            {name && (
              <span className="text-foreground font-medium truncate">{name}</span>
            )}
            <span className={cn("text-[10px] shrink-0", getTypeColor(type))}>
              {badgeText}
            </span>
          </button>
          {currentPath && currentPath !== "[item]" && (
            <button
              type="button"
              onClick={handleCopy}
              className="opacity-0 group-hover/row:opacity-100 p-0.5 hover:bg-muted rounded text-muted-foreground hover:text-foreground transition-opacity shrink-0 ml-1"
              title={`Copiar tag {{ $json.${currentPath} }}`}
            >
              {copied ? (
                <CheckIcon className="w-3 h-3 text-emerald-500" />
              ) : (
                <CopyIcon className="w-3 h-3" />
              )}
            </button>
          )}
        </div>
        {isOpen && entries.length > 0 && (
          <div className="border-l border-border/50 ml-1.5">
            {entries.map(({ key, val }) => (
              <SchemaNode key={key} name={key} value={val} depth={depth + 1} path={currentPath} />
            ))}
          </div>
        )}
      </div>
    );
  }

  // Leaf value
  return (
    <div
      style={{ paddingLeft: depth > 0 ? 16 : 0 }}
      className="group/row flex items-center justify-between hover:bg-muted/40 rounded px-1 py-0.5"
    >
      <div className="flex items-center gap-2 min-w-0">
        <span className="w-3 shrink-0" /> {/* Spacer matching chevron width */}
        {name && <span className="text-foreground font-medium truncate">{name}</span>}
        <span className={cn("text-[10px] shrink-0", getTypeColor(type))}>{type}</span>
      </div>
      {currentPath && (
        <button
          type="button"
          onClick={handleCopy}
          className="opacity-0 group-hover/row:opacity-100 p-0.5 hover:bg-muted rounded text-muted-foreground hover:text-foreground transition-opacity shrink-0 ml-1"
          title={`Copiar tag {{ $json.${currentPath} }}`}
        >
          {copied ? (
            <CheckIcon className="w-3 h-3 text-emerald-500" />
          ) : (
            <CopyIcon className="w-3 h-3" />
          )}
        </button>
      )}
    </div>
  );
}

// ── Table View ────────────────────────────────────────────────

export function TableView({ data, emptyMessage }: DataViewProps) {
  const parsed = parseData(data);

  if (parsed === null || parsed === undefined) {
    return (
      <div className="flex items-center justify-center h-full text-muted-foreground text-sm">
        {emptyMessage || "No data available"}
      </div>
    );
  }

  // 1. Direct array of items
  if (Array.isArray(parsed)) {
    if (parsed.length > 0 && typeof parsed[0] === "object" && parsed[0] !== null) {
      return <ArrayTable rows={parsed} />;
    }
    return <PrimitiveArrayTable items={parsed} />;
  }

  // 2. Object response: check if it contains array properties (e.g. { users: [...], total: 208, skip: 0, limit: 30 })
  if (typeof parsed === "object" && parsed !== null) {
    const arrayEntries = Object.entries(parsed).filter(
      ([_, v]) => Array.isArray(v) && v.length > 0 && typeof v[0] === "object"
    ) as [string, Record<string, any>[]][];

    const metadataEntries = Object.entries(parsed).filter(
      ([_, v]) => !Array.isArray(v) && typeof v !== "object"
    );

    if (arrayEntries.length > 0) {
      return (
        <ObjectWithArrayTable
          arrayEntries={arrayEntries}
          metadataEntries={metadataEntries}
          fullObject={parsed}
        />
      );
    }

    // Single object without array properties
    return <ObjectTable obj={parsed} />;
  }

  // 3. Primitive value
  return (
    <div className="rounded border border-border overflow-hidden">
      <table className="w-full text-xs font-mono">
        <thead>
          <tr className="bg-muted/30 border-b border-border">
            <th className="text-left px-3 py-2 text-[10px] uppercase text-muted-foreground font-bold">
              Value
            </th>
          </tr>
        </thead>
        <tbody>
          <tr>
            <td className="px-3 py-2 text-foreground">{String(parsed)}</td>
          </tr>
        </tbody>
      </table>
    </div>
  );
}

// Helper to flatten nested objects into dot-notation keys up to a max depth
function flattenObject(
  obj: Record<string, any>,
  prefix = "",
  depth = 0,
  maxDepth = 2
): Record<string, any> {
  const result: Record<string, any> = {};

  if (!obj || typeof obj !== "object" || Array.isArray(obj)) {
    return result;
  }

  for (const key of Object.keys(obj)) {
    const propName = prefix ? `${prefix}.${key}` : key;
    const val = obj[key];

    if (
      val !== null &&
      typeof val === "object" &&
      !Array.isArray(val) &&
      depth < maxDepth
    ) {
      const flattenedChild = flattenObject(val, propName, depth + 1, maxDepth);
      Object.assign(result, flattenedChild);
    } else {
      result[propName] = val;
    }
  }

  return result;
}

function ObjectWithArrayTable({
  arrayEntries,
  metadataEntries,
  fullObject,
}: {
  arrayEntries: [string, Record<string, any>[]][];
  metadataEntries: [string, any][];
  fullObject: Record<string, any>;
}) {
  const [selectedKey, setSelectedKey] = useState<string>(arrayEntries[0][0]);
  const activeArray = fullObject[selectedKey] || arrayEntries[0][1];

  return (
    <div className="space-y-3">
      {/* Metadata Bar */}
      <div className="flex flex-wrap items-center justify-between gap-2 p-2.5 rounded bg-muted/20 border border-border">
        {metadataEntries.length > 0 ? (
          <div className="flex flex-wrap items-center gap-3">
            {metadataEntries.map(([k, v]) => (
              <div key={k} className="flex items-center gap-1.5 text-xs font-mono">
                <span className="text-muted-foreground font-semibold">{k}:</span>
                <span className="text-primary font-bold">{String(v)}</span>
              </div>
            ))}
          </div>
        ) : (
          <span className="text-xs text-muted-foreground font-mono">Array View ({selectedKey})</span>
        )}

        {arrayEntries.length > 1 && (
          <div className="flex items-center gap-1 bg-background p-1 rounded border border-border">
            {arrayEntries.map(([k, arr]) => (
              <button
                key={k}
                type="button"
                onClick={() => setSelectedKey(k)}
                className={cn(
                  "px-2 py-0.5 text-[10px] uppercase font-bold rounded transition-all",
                  selectedKey === k
                    ? "bg-primary text-primary-foreground"
                    : "text-muted-foreground hover:text-foreground"
                )}
              >
                {k} ({arr.length})
              </button>
            ))}
          </div>
        )}
      </div>

      {/* Main Array Table */}
      <ArrayTable rows={activeArray} />
    </div>
  );
}

function ArrayTable({ rows }: { rows: Record<string, any>[] }) {
  // Flatten each row's nested objects into dot-notation keys
  const flattenedRows = rows.map((r) => flattenObject(r));

  // Collect all unique keys across all flattened rows
  const allKeys = Array.from(
    new Set(flattenedRows.flatMap((row) => Object.keys(row)))
  );

  return (
    <div className="rounded border border-border overflow-auto max-h-[60vh]">
      <table className="w-full text-xs font-mono">
        <thead className="sticky top-0 bg-background border-b border-border z-10">
          <tr className="bg-muted/40 border-b border-border">
            <th className="text-left px-3 py-2 text-[10px] uppercase text-muted-foreground font-bold w-8">
              #
            </th>
            {allKeys.map((key) => (
              <th
                key={key}
                className="text-left px-3 py-2 text-[10px] uppercase text-muted-foreground font-bold whitespace-nowrap"
              >
                {key}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {flattenedRows.map((row, i) => (
            <tr
              key={i}
              className="border-b border-border/50 last:border-b-0 hover:bg-muted/20"
            >
              <td className="px-3 py-2 text-muted-foreground font-semibold">{i}</td>
              {allKeys.map((key) => (
                <td key={key} className="px-3 py-2 text-foreground max-w-62.5 truncate">
                  <CellValue value={row[key]} />
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function ObjectTable({ obj }: { obj: Record<string, any> }) {
  // Flatten single object if it has nested properties
  const flattened = flattenObject(obj);
  const entries = Object.entries(flattened);

  return (
    <div className="rounded border border-border overflow-hidden">
      <table className="w-full text-xs font-mono">
        <thead>
          <tr className="bg-muted/30 border-b border-border">
            <th className="text-left px-3 py-2 text-[10px] uppercase text-muted-foreground font-bold">
              Key
            </th>
            <th className="text-left px-3 py-2 text-[10px] uppercase text-muted-foreground font-bold">
              Value
            </th>
          </tr>
        </thead>
        <tbody>
          {entries.map(([key, value]) => (
            <tr
              key={key}
              className="border-b border-border/50 last:border-b-0 hover:bg-muted/20"
            >
              <td className="px-3 py-2 text-foreground font-medium whitespace-nowrap">
                {key}
              </td>
              <td className="px-3 py-2 text-foreground">
                <CellValue value={value} />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function PrimitiveArrayTable({ items }: { items: any[] }) {
  return (
    <div className="rounded border border-border overflow-hidden">
      <table className="w-full text-xs font-mono">
        <thead>
          <tr className="bg-muted/30 border-b border-border">
            <th className="text-left px-3 py-2 text-[10px] uppercase text-muted-foreground font-bold w-8">
              #
            </th>
            <th className="text-left px-3 py-2 text-[10px] uppercase text-muted-foreground font-bold">
              Value
            </th>
          </tr>
        </thead>
        <tbody>
          {items.map((item, i) => (
            <tr
              key={i}
              className="border-b border-border/50 last:border-b-0 hover:bg-muted/20"
            >
              <td className="px-3 py-2 text-muted-foreground">{i}</td>
              <td className="px-3 py-2 text-foreground">
                <CellValue value={item} />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function CellValue({ value }: { value: any }) {
  const type = getType(value);

  if (type === "object" || type === "array") {
    return (
      <span className={cn("text-[10px]", getTypeColor(type))}>
        {type === "array"
          ? `[${(value as any[]).length} items]`
          : `{${Object.keys(value).length} keys}`}
      </span>
    );
  }

  if (type === "null" || type === "undefined") {
    return (
      <span className="text-gray-400 italic">{type}</span>
    );
  }

  if (type === "boolean") {
    return (
      <span className={getTypeColor(type)}>
        {String(value)}
      </span>
    );
  }

  if (type === "string" && (value.startsWith("http://") || value.startsWith("https://"))) {
    const isImage = /\.(jpg|jpeg|png|gif|webp|svg)($|\?)/i.test(value) || value.includes("/icon/");
    if (isImage) {
      return (
        <span className="inline-flex items-center gap-1.5">
          {/* eslint-disable-next-line @next/next/no-img-element */}
          <img src={value} alt="" className="w-4 h-4 rounded object-cover border border-border shrink-0" />
          <a href={value} target="_blank" rel="noopener noreferrer" className="text-blue-500 hover:underline text-xs truncate">
            {value}
          </a>
        </span>
      );
    }
    return (
      <a href={value} target="_blank" rel="noopener noreferrer" className="text-blue-500 hover:underline text-xs truncate">
        {value}
      </a>
    );
  }

  return <span>{String(value)}</span>;
}

// ── Binary View ───────────────────────────────────────────────

export interface BinaryItem {
  id: string;
  fileName: string;
  mimeType: string;
  fileExtension?: string;
  fileSize: number;
  storageType?: string;
  storagePath?: string;
  executionId?: string;
}

export function extractBinaryObjects(data: any): { key: string; binary: BinaryItem }[] {
  const result: { key: string; binary: BinaryItem }[] = [];
  if (!data || typeof data !== "object") return result;

  const parsed = parseData(data);
  if (!parsed || typeof parsed !== "object") return result;

  const checkObject = (obj: any, prefix = "") => {
    if (!obj || typeof obj !== "object") return;

    if (obj.$binary && typeof obj.$binary === "object") {
      for (const [k, v] of Object.entries(obj.$binary)) {
        if (v && typeof v === "object" && (v as any).id) {
          result.push({
            key: prefix ? `${prefix}.$binary.${k}` : `$binary.${k}`,
            binary: v as BinaryItem,
          });
        }
      }
    }

    if (obj.id && typeof obj.id === "string" && obj.id.startsWith("bin_") && obj.fileName && typeof obj.fileSize === "number") {
      result.push({
        key: prefix || "data",
        binary: obj as BinaryItem,
      });
      return;
    }

    for (const [k, v] of Object.entries(obj)) {
      if (k !== "$binary" && v && typeof v === "object") {
        checkObject(v, prefix ? `${prefix}.${k}` : k);
      }
    }
  };

  checkObject(parsed);
  return result;
}

function formatBytes(bytes: number, decimals = 2): string {
  if (!bytes || bytes === 0) return "0 Bytes";
  const k = 1024;
  const dm = decimals < 0 ? 0 : decimals;
  const sizes = ["Bytes", "KB", "MB", "GB", "TB"];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return `${parseFloat((bytes / Math.pow(k, i)).toFixed(dm))} ${sizes[i]}`;
}

function getFileIcon(mimeType: string, extension?: string) {
  const ext = (extension || "").toLowerCase();
  const mime = (mimeType || "").toLowerCase();

  if (mime.startsWith("image/") || ["png", "jpg", "jpeg", "gif", "webp", "svg"].includes(ext)) {
    return <ImageIcon className="w-6 h-6 text-emerald-500" />;
  }
  if (mime.startsWith("video/") || ["mp4", "webm", "mkv", "mov", "avi"].includes(ext)) {
    return <FileVideoIcon className="w-6 h-6 text-indigo-500" />;
  }
  if (mime.startsWith("audio/") || ["mp3", "wav", "ogg", "flac"].includes(ext)) {
    return <FileAudioIcon className="w-6 h-6 text-amber-500" />;
  }
  if (mime.includes("pdf") || ext === "pdf") {
    return <FileTextIcon className="w-6 h-6 text-red-500" />;
  }
  if (mime.includes("zip") || mime.includes("tar") || mime.includes("compressed") || ["zip", "rar", "tar", "gz", "7z"].includes(ext)) {
    return <FileArchiveIcon className="w-6 h-6 text-purple-500" />;
  }
  if (mime.includes("spreadsheet") || mime.includes("csv") || mime.includes("excel") || ["csv", "xlsx", "xls"].includes(ext)) {
    return <FileSpreadsheetIcon className="w-6 h-6 text-teal-500" />;
  }
  return <FileIcon className="w-6 h-6 text-blue-500" />;
}

export function BinaryView({ data, emptyMessage, executionId }: DataViewProps) {
  const binaryEntries = extractBinaryObjects(data);

  if (binaryEntries.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center h-full text-muted-foreground text-sm p-6 gap-2">
        <HardDriveIcon className="w-8 h-8 opacity-40" />
        <span>{emptyMessage || "Nenhum arquivo binário ($binary) encontrado nesta etapa."}</span>
      </div>
    );
  }

  return (
    <div className="p-4 space-y-4 overflow-y-auto h-full">
      <div className="text-xs font-semibold text-muted-foreground uppercase tracking-wider">
        Arquivos Binários Produzidos ({binaryEntries.length})
      </div>
      <div className="grid grid-cols-1 gap-3">
        {binaryEntries.map(({ key, binary }) => {
          const fileExecId = binary.executionId || executionId || "exec_direct";
          const downloadUrl = `/api/executions/${encodeURIComponent(fileExecId)}/binary/${encodeURIComponent(binary.id)}?download=true&filename=${encodeURIComponent(binary.fileName)}&mime=${encodeURIComponent(binary.mimeType)}`;
          const streamUrl = `/api/executions/${encodeURIComponent(fileExecId)}/binary/${encodeURIComponent(binary.id)}?download=false&filename=${encodeURIComponent(binary.fileName)}&mime=${encodeURIComponent(binary.mimeType)}`;

          const isImage = binary.mimeType.startsWith("image/");
          const isAudio = binary.mimeType.startsWith("audio/");
          const isVideo = binary.mimeType.startsWith("video/");

          return (
            <div
              key={binary.id}
              className="bg-card border border-border/80 rounded-lg p-4 shadow-sm hover:border-primary/40 transition-all flex flex-col gap-3"
            >
              <div className="flex items-start justify-between gap-3">
                <div className="flex items-center gap-3 min-w-0">
                  <div className="p-2 bg-muted/40 rounded-lg shrink-0 border border-border/50">
                    {getFileIcon(binary.mimeType, binary.fileExtension)}
                  </div>
                  <div className="min-w-0">
                    <div className="font-semibold text-sm text-foreground truncate" title={binary.fileName}>
                      {binary.fileName}
                    </div>
                    <div className="flex items-center gap-2 text-xs text-muted-foreground mt-0.5">
                      <span className="font-mono bg-muted/50 px-1.5 py-0.5 rounded text-[10px] text-foreground/80">
                        {key}
                      </span>
                      <span>•</span>
                      <span>{formatBytes(binary.fileSize)}</span>
                      <span>•</span>
                      <span className="font-mono text-[10px]">{binary.mimeType}</span>
                    </div>
                  </div>
                </div>

                <div className="flex items-center gap-1.5 shrink-0">
                  <a
                    href={downloadUrl}
                    download={binary.fileName}
                    className={cn(buttonVariants({ variant: "outline", size: "sm" }), "h-8 gap-1.5 text-xs")}
                  >
                    <DownloadIcon className="w-3.5 h-3.5" />
                    Baixar
                  </a>
                  <a
                    href={streamUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    className={cn(buttonVariants({ variant: "ghost", size: "sm" }), "h-8 gap-1.5 text-xs")}
                  >
                    <ExternalLinkIcon className="w-3.5 h-3.5" />
                    Abrir
                  </a>
                </div>
              </div>

              {/* Media Previews */}
              {isImage && (
                <div className="mt-1 border border-border/60 rounded-md overflow-hidden bg-muted/10 max-h-60 flex items-center justify-center p-1">
                  {/* eslint-disable-next-line @next/next/no-img-element */}
                  <img
                    src={streamUrl}
                    alt={binary.fileName}
                    className="max-h-56 object-contain rounded"
                  />
                </div>
              )}

              {isAudio && (
                <div className="mt-1 p-2 bg-muted/20 border border-border/50 rounded-md">
                  <audio controls className="w-full h-8" src={streamUrl} />
                </div>
              )}

              {isVideo && (
                <div className="mt-1 border border-border/60 rounded-md overflow-hidden bg-black/40 max-h-72">
                  <video controls className="w-full max-h-72" src={streamUrl} />
                </div>
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
}
