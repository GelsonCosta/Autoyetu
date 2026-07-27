"use client";

import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Textarea } from "@/components/ui/textarea";
import { useAtomValue } from "jotai";
import { nodeIODataAtom } from "../store/atoms";
import { Badge } from "@/components/ui/badge";
import { ScrollArea } from "@/components/ui/scroll-area";
import { ChevronRight, ChevronDown } from "lucide-react";
import { useState, useRef } from "react";
import { Button } from "@/components/ui/button";
import Editor, { useMonaco } from "@monaco-editor/react";

interface ExpressionEditorModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  value: string;
  onChange: (value: string) => void;
  title?: string;
}

// Recursive component to render a tree of variables
const VariableNode = ({ label, value, onSelect, depth = 0 }: { label: string, value: any, onSelect: (path: string) => void, depth?: number }) => {
  const [expanded, setExpanded] = useState(false);
  const isObject = value !== null && typeof value === "object" && !Array.isArray(value);
  const isArray = Array.isArray(value);
  const isExpandable = isObject || isArray;

  const handleSelect = (e: React.MouseEvent) => {
    e.stopPropagation();
    onSelect(label);
  };

  return (
    <div className="flex flex-col w-full text-sm font-mono" style={{ paddingLeft: `${depth * 12}px` }}>
      <div 
        className="flex items-center group py-1 px-2 hover:bg-muted/50 rounded-md cursor-pointer"
        onClick={() => isExpandable && setExpanded(!expanded)}
      >
        <span className="w-4 h-4 mr-1 flex items-center justify-center text-muted-foreground">
          {isExpandable && (expanded ? <ChevronDown size={14} /> : <ChevronRight size={14} />)}
        </span>
        <span className="text-primary truncate flex-1">{label.split('.').pop()}</span>
        <Button 
          variant="ghost" 
          size="sm" 
          className="h-6 px-2 text-xs opacity-0 group-hover:opacity-100 transition-opacity"
          onClick={handleSelect}
        >
          Add
        </Button>
      </div>
      
      {expanded && isObject && (
        <div className="flex flex-col mt-1">
          {Object.entries(value).map(([k, v]) => (
            <VariableNode 
              key={k} 
              label={`${label}.${k}`} 
              value={v} 
              onSelect={onSelect}
              depth={depth + 1} 
            />
          ))}
        </div>
      )}
      
      {expanded && isArray && value.length > 0 && (
        <div className="flex flex-col mt-1">
          <VariableNode 
            label={`${label}[0]`} 
            value={value[0]} 
            onSelect={onSelect}
            depth={depth + 1} 
          />
          {value.length > 1 && (
            <div className="px-2 py-1 text-xs text-muted-foreground ml-4">
              ... and {value.length - 1} more items
            </div>
          )}
        </div>
      )}
    </div>
  );
};

export const ExpressionEditorModal = ({
  open,
  onOpenChange,
  value,
  onChange,
  title = "Expression Editor",
}: ExpressionEditorModalProps) => {
  const ioData = useAtomValue(nodeIODataAtom);

  const editorRef = useRef<any>(null);

  const handleAddVariable = (path: string) => {
    const expr = `{{ ${path} }}`;
    if (editorRef.current) {
      const selection = editorRef.current.getSelection();
      const id = { major: 1, minor: 1 };
      const op = { identifier: id, range: selection, text: expr, forceMoveMarkers: true };
      editorRef.current.executeEdits("my-source", [op]);
      editorRef.current.focus();
    } else {
      const newValue = value ? `${value} ${expr}` : expr;
      onChange(newValue);
    }
  };

  const handleEditorDidMount = (editor: any, monaco: any) => {
    editorRef.current = editor;
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="w-[95vw] md:max-w-4xl h-[90vh] md:h-[80vh] flex flex-col p-0 overflow-hidden gap-0">
        <DialogHeader className="p-4 border-b shrink-0">
          <DialogTitle className="flex items-center gap-2">
            {title}
            <Badge variant="secondary">Go Template</Badge>
          </DialogTitle>
        </DialogHeader>

        <div className="flex flex-col md:flex-row flex-1 overflow-hidden">
          {/* Left Sidebar: Variable Tree */}
          <div className="w-full md:w-1/3 border-b md:border-b-0 md:border-r bg-muted/20 flex flex-col h-[35%] md:h-full shrink-0">
            <div className="p-3 border-b text-xs font-semibold text-muted-foreground uppercase tracking-wider">
              Available Variables
            </div>
            <ScrollArea className="flex-1">
              <div className="p-2 flex flex-col gap-2">
                {Object.entries(ioData).length === 0 ? (
                  <div className="text-sm text-muted-foreground p-4 text-center">
                    No execution data available. Run the workflow once to see variables.
                  </div>
                ) : (
                  <div className="mb-2">
                    <div className="text-xs font-semibold text-muted-foreground px-2 mb-1">
                      Global Context
                    </div>
                    {(() => {
                      // Merge all outputs to form the final global context available to templates
                      const globalContext = Object.values(ioData).reduce((acc: any, data: any) => ({ ...acc, ...(data.output || {}) }), {});
                      return Object.keys(globalContext).length > 0 ? (
                        <VariableNode 
                          label="$" 
                          value={globalContext} 
                          onSelect={handleAddVariable} 
                        />
                      ) : (
                        <div className="text-xs text-muted-foreground px-2 py-1">No variables found in context.</div>
                      );
                    })()}
                  </div>
                )}
              </div>
            </ScrollArea>
          </div>

          {/* Right Area: Code Editor */}
          <div className="w-full md:w-2/3 flex flex-col p-4 bg-background flex-1 md:h-full min-h-0 overflow-y-auto">
            <div className="flex-1 flex flex-col gap-2">
              <label className="text-sm font-medium">Expression Code</label>
              <div className="flex-1 border rounded-md overflow-hidden">
                <Editor
                  height="100%"
                  defaultLanguage="go"
                  value={value}
                  onChange={(val) => onChange(val || "")}
                  onMount={handleEditorDidMount}
                  theme="vs-dark"
                  options={{
                    minimap: { enabled: false },
                    wordWrap: "on",
                    formatOnPaste: true,
                  }}
                />
              </div>
            </div>
            <div className="mt-4 shrink-0 bg-muted/30 p-4 rounded-lg border">
              <label className="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-2 block">
                Result Preview
              </label>
              <div className="font-mono text-sm min-h-[60px] text-muted-foreground">
                Preview not available yet... (Save to evaluate)
              </div>
            </div>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  );
};
