"use client";

import { ReactNode, useState } from "react";
import { Dialog, DialogContent } from "@/components/ui/dialog";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Button, buttonVariants } from "@/components/ui/button";
import {
  PlayIcon,
  AlertCircleIcon,
  ArrowRightIcon,
  ArrowLeftIcon,
  ChevronDownIcon,
  PlaySquareIcon,
  StepForwardIcon,
  Loader2Icon,
  CheckCircle2Icon,
  PinIcon,
} from "lucide-react";
import { cn } from "@/lib/utils";
import { SchemaView, TableView, JsonView, BinaryView, extractBinaryObjects } from "./data-view-panels";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";

interface ExecutionNodeDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  nodeName: string;
  nodeIcon: ReactNode;
  nodeId?: string;
  nodeVersion?: string;
  formId: string;
  inputData?: any;
  outputData?: any;
  hasError?: boolean;
  isExecuting?: boolean;
  isSuccess?: boolean;
  errorData?: any;
  onExecuteStep?: (mode: "single" | "upto") => void;
  onPinData?: () => void;
  isPinned?: boolean;
  onDiscard?: () => void;
  children: ReactNode;
  settingsContent?: ReactNode; // Content for the Settings tab
  // Rendered between the header and the tabs, so it stays visible whichever tab is open. Used by
  // the editor to keep the node's name where the user looks for it.
  headerContent?: ReactNode;
  hideInput?: boolean;
}

type ViewTab = "schema" | "table" | "json" | "binary" | "error";

export const ExecutionNodeDialog = ({
  open,
  onOpenChange,
  nodeName,
  nodeIcon,
  nodeId = "node-1",
  nodeVersion = "v1.0.0",
  formId,
  inputData,
  outputData,
  hasError,
  isExecuting,
  isSuccess,
  errorData,
  onExecuteStep,
  onPinData,
  isPinned,
  onDiscard,
  children,
  settingsContent,
  headerContent,
  hideInput = false,
}: ExecutionNodeDialogProps) => {
  const hasInputBinary = extractBinaryObjects(inputData).length > 0;
  const hasOutputBinary = extractBinaryObjects(outputData).length > 0;

  const [leftTab, setLeftTab] = useState<ViewTab>(hasInputBinary ? "binary" : "json");
  const [rightTab, setRightTab] = useState<ViewTab>(hasOutputBinary ? "binary" : "json");

  const leftTabs: ViewTab[] = hasInputBinary
    ? ["binary", "schema", "table", "json"]
    : ["schema", "table", "json"];

  const rightTabs: ViewTab[] = hasOutputBinary
    ? ["binary", "schema", "table", "json"]
    : ["schema", "table", "json"];

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        className="max-w-[98vw] sm:max-w-[98vw] md:max-w-[95vw] lg:max-w-[95vw] h-[90vh] p-0 flex overflow-hidden gap-0 bg-background"
        showCloseButton={false}
      >
        {/* Left Column: Input (28%) */}
        {!hideInput && (
          <aside className="w-[28%] shrink-0 border-r border-border flex flex-col bg-muted/20">
          <div className="p-3.5 border-b border-border flex justify-between items-center bg-card/60">
            <div className="flex items-center gap-1.5">
              <span className="text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">
                Input
              </span>
              <ArrowRightIcon className="w-3.5 h-3.5 text-muted-foreground" />
            </div>
            <div className="flex gap-1">
              {leftTabs.map((tab) => (
                <button
                  key={tab}
                  type="button"
                  onClick={() => setLeftTab(tab)}
                  className={cn(
                    "text-[10px] uppercase font-mono font-medium px-2 py-0.5 rounded transition-all",
                    leftTab === tab
                      ? tab === "binary"
                        ? "bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border border-emerald-500/25"
                        : "bg-primary/15 text-primary border border-primary/25"
                      : "text-muted-foreground hover:text-foreground border border-transparent",
                  )}
                >
                  {tab === "binary" ? "$binary" : tab}
                </button>
              ))}
            </div>
          </div>
          <div className="flex-1 relative overflow-hidden bg-background flex flex-col min-h-0">
            {!inputData || (typeof inputData === "object" && Object.keys(inputData).length === 0) ? (
              <div className="flex-1 p-6 flex flex-col items-center justify-center text-center gap-3.5 bg-muted/5">
                <div className="w-9 h-9 rounded-md bg-muted/60 flex items-center justify-center text-muted-foreground">
                  <StepForwardIcon className="w-4 h-4" />
                </div>
                <div className="space-y-1 max-w-[220px]">
                  <h4 className="text-xs font-semibold text-foreground">
                    Sem dados de entrada ainda
                  </h4>
                  <p className="text-xs text-muted-foreground leading-relaxed">
                    Execute os passos anteriores para carregar dados reais e preencher as variáveis.
                  </p>
                </div>
                {onExecuteStep && (
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={isExecuting}
                    onClick={() => onExecuteStep("upto")}
                    className="text-xs font-medium border-border hover:bg-muted gap-1.5 shadow-xs h-8"
                  >
                    {isExecuting ? (
                      <>
                        <Loader2Icon className="w-3.5 h-3.5 animate-spin" />
                        <span>Executando...</span>
                      </>
                    ) : (
                      <>
                        <PlayIcon className="w-3.5 h-3.5 fill-current text-primary" />
                        <span>Obter Dados Anteriores</span>
                      </>
                    )}
                  </Button>
                )}
              </div>
            ) : (
              <>
                {leftTab === "binary" && (
                  <BinaryView data={inputData} emptyMessage="No input binary files" />
                )}
                {leftTab === "json" && (
                  <JsonView data={inputData} emptyMessage="No input data" />
                )}
                {leftTab === "schema" && (
                  <div className="p-4 overflow-y-auto h-full">
                    <SchemaView data={inputData} emptyMessage="No input data" />
                  </div>
                )}
                {leftTab === "table" && (
                  <div className="p-4 overflow-y-auto h-full">
                    <TableView data={inputData} emptyMessage="No input data" />
                  </div>
                )}
              </>
            )}
          </div>
        </aside>
        )}

        {/* Center Column: Settings */}
        <main className="grow flex flex-col bg-background min-w-0">
          <header className="px-5 py-3 border-b border-border flex items-center justify-between bg-card/60">
            <div className="flex items-center gap-3">
              <div className="w-9 h-9 rounded-md bg-muted/60 border border-border flex items-center justify-center text-foreground shrink-0">
                {nodeIcon}
              </div>
              <div>
                <h1 className="text-sm font-semibold text-foreground leading-tight">
                  {nodeName}
                </h1>
                <span className="font-mono text-[10px] text-muted-foreground mt-0.5 block">
                  {nodeVersion} • Node ID: {nodeId}
                </span>
              </div>
            </div>
            <div className="flex items-center gap-2">
              <Button
                variant={isPinned ? "default" : "outline"}
                size="sm"
                onClick={onPinData}
                className={cn(
                  "flex items-center gap-1.5 transition-colors h-8 text-xs font-mono",
                  isPinned
                    ? "bg-amber-500/15 text-amber-600 dark:text-amber-400 border border-amber-500/30 hover:bg-amber-500/25"
                    : ""
                )}
                type="button"
                title={isPinned ? "Dados fixados (Pinned). Clique para editar ou remover" : "Fixar dados (Mock) para este nó"}
              >
                <PinIcon className={cn("w-3.5 h-3.5", isPinned && "fill-current")} />
                <span>{isPinned ? "Pinned Data" : "Pin Data"}</span>
              </Button>
              <div className="flex items-center">
                <Button
                  onClick={() => !isExecuting && onExecuteStep?.("single")}
                  className={cn(
                    "flex items-center gap-2 font-medium rounded-r-none transition-colors h-8 text-xs bg-primary hover:bg-primary/90 text-primary-foreground shadow-xs",
                    isSuccess && !isExecuting && "bg-emerald-600 hover:bg-emerald-700 text-white",
                    hasError && !isExecuting && "bg-destructive hover:bg-destructive/90 text-destructive-foreground"
                  )}
                  type="button"
                  size="sm"
                  disabled={isExecuting}
                >
                  {isExecuting ? (
                    <Loader2Icon className="w-3.5 h-3.5 animate-spin" />
                  ) : isSuccess ? (
                    <CheckCircle2Icon className="w-3.5 h-3.5" />
                  ) : hasError ? (
                    <AlertCircleIcon className="w-3.5 h-3.5" />
                  ) : (
                    <PlayIcon className="w-3.5 h-3.5 fill-current" />
                  )}
                  Execute Step
                </Button>
                <DropdownMenu>
                  <DropdownMenuTrigger
                    className={cn(
                      buttonVariants({ size: "sm" }),
                      "px-2 rounded-l-none border-l border-primary-foreground/20 h-8 bg-primary hover:bg-primary/90 text-primary-foreground shadow-xs",
                      isSuccess && !isExecuting && "bg-emerald-600 hover:bg-emerald-700 border-white/20",
                      hasError && !isExecuting && "bg-destructive hover:bg-destructive/90 border-white/20"
                    )}
                    disabled={isExecuting}
                  >
                    <ChevronDownIcon className="w-3.5 h-3.5" />
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end">
                    <DropdownMenuItem onClick={() => onExecuteStep?.("single")} className="text-xs">
                      <PlaySquareIcon className="w-3.5 h-3.5 mr-2" />
                      Execute this node
                    </DropdownMenuItem>
                    <DropdownMenuItem onClick={() => onExecuteStep?.("upto")} className="text-xs">
                      <StepForwardIcon className="w-3.5 h-3.5 mr-2" />
                      Execute up to here
                    </DropdownMenuItem>
                  </DropdownMenuContent>
                </DropdownMenu>
              </div>
            </div>
          </header>

          {headerContent && (
            <div className="px-5 py-3 border-b border-border bg-background">{headerContent}</div>
          )}

          <Tabs
            defaultValue="parameters"
            className="grow flex flex-col overflow-hidden"
          >
            <nav className="flex px-6 border-b border-border bg-muted/10">
              <TabsList
                className="bg-transparent h-auto p-0 gap-8 justify-start rounded-none border-b-0 w-full"
                variant="line"
              >
                <TabsTrigger
                  value="parameters"
                  className="rounded-none py-3 font-bold text-[11px] uppercase tracking-wider data-[state=active]:border-b-2 data-[state=active]:border-primary data-[state=active]:shadow-none"
                >
                  Parameters
                </TabsTrigger>
                <TabsTrigger
                  value="settings"
                  className="rounded-none py-3 font-bold text-[11px] uppercase tracking-wider data-[state=active]:border-b-2 data-[state=active]:border-primary data-[state=active]:shadow-none"
                >
                  Settings
                </TabsTrigger>
              </TabsList>
            </nav>
            <div className="grow overflow-y-auto p-5 relative">
              <TabsContent
                value="parameters"
                className="h-full m-0 border-0 outline-none"
              >
                <div className="flex flex-col h-full">
                  {children}
                  <div className=" h-12 w-full shrink-0" />
                </div>
              </TabsContent>
              <TabsContent
                value="settings"
                className="h-full m-0 border-0 outline-none"
              >
                {settingsContent ? (
                  <div className="flex flex-col h-full">
                    {settingsContent}
                    <div className=" h-12 w-full shrink-0" />
                  </div>
                ) : (
                  <div className="text-sm text-muted-foreground flex items-center justify-center h-32">
                    No settings available for this node.
                  </div>
                )}
              </TabsContent>
            </div>
          </Tabs>

          <footer className="p-4 border-t border-border flex justify-end gap-3 bg-muted/10">
            <Button
              variant="ghost"
              type="button"
              onClick={onDiscard || (() => onOpenChange(false))}
            >
              Discard
            </Button>
            <Button type="submit" form={formId}>
              Save Node
            </Button>
          </footer>
        </main>

        {/* Right Column: Output (28%) */}
        <section className="w-[28%] shrink-0 border-l border-border flex flex-col bg-muted/20">
          <div className="p-3.5 border-b border-border flex justify-between items-center bg-card/60">
            <div className="flex items-center gap-1.5">
              <span
                className={cn(
                  "text-[11px] font-semibold uppercase tracking-wider",
                  hasError ? "text-destructive" : "text-muted-foreground",
                )}
              >
                {hasError ? "Output Error" : "Output"}
              </span>
              {hasError ? (
                <AlertCircleIcon className="w-3.5 h-3.5 text-destructive" />
              ) : (
                <ArrowLeftIcon className="w-3.5 h-3.5 text-muted-foreground rotate-180" />
              )}
            </div>
            <div className="flex gap-1 items-center">
              {rightTabs.map((tab) => (
                <button
                  key={tab}
                  type="button"
                  onClick={() => setRightTab(tab)}
                  className={cn(
                    "text-[10px] uppercase font-mono font-medium px-2 py-0.5 rounded transition-all",
                    rightTab === tab
                      ? tab === "binary"
                        ? "bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border border-emerald-500/25"
                        : "bg-primary/15 text-primary border border-primary/25"
                      : "text-muted-foreground hover:text-foreground border border-transparent",
                  )}
                >
                  {tab === "binary" ? "$binary" : tab}
                </button>
              ))}
              <button
                type="button"
                onClick={() => setRightTab("error")}
                className={cn(
                  "text-[10px] uppercase font-mono font-medium px-2 py-0.5 rounded transition-all",
                  rightTab === "error"
                    ? "bg-destructive/15 text-destructive border border-destructive/25"
                    : "text-muted-foreground hover:text-destructive border border-transparent",
                )}
              >
                Error
              </button>
            </div>
          </div>
          <div className="flex-1 relative overflow-hidden bg-background flex flex-col min-h-0">
            {rightTab === "binary" && (
              <BinaryView data={outputData} emptyMessage="No output binary files" />
            )}
            {rightTab === "json" && (
              <JsonView data={outputData} emptyMessage="No output data yet" />
            )}
            {rightTab === "schema" && (
              <div className="p-4 overflow-y-auto h-full">
                <SchemaView data={outputData} emptyMessage="No output data yet" />
              </div>
            )}
            {rightTab === "table" && (
              <div className="p-4 overflow-y-auto h-full">
                <TableView data={outputData} emptyMessage="No output data yet" />
              </div>
            )}
            {rightTab === "error" && (
              <div className="p-4 overflow-y-auto h-full space-y-4">
                {hasError ? (
                  <>
                    <div className="flex items-center gap-2 text-destructive bg-destructive/10 p-3 rounded border border-destructive/20">
                      <AlertCircleIcon className="w-4 h-4" />
                      <span className="font-bold text-sm">Execution Error</span>
                    </div>
                    {errorData && (
                      <div className="space-y-3">
                        <div className="flex flex-col gap-1">
                          <span className="text-[10px] uppercase text-muted-foreground font-bold">
                            Message
                          </span>
                          <span className="text-foreground text-sm">
                            {errorData.message || "Unknown error"}
                          </span>
                        </div>
                        {errorData.stack && (
                          <div className="flex flex-col gap-1">
                            <span className="text-[10px] uppercase text-muted-foreground font-bold">
                              Stack Trace
                            </span>
                            <pre className="bg-muted p-3 rounded font-mono text-[11px] text-muted-foreground overflow-x-auto">
                              {errorData.stack}
                            </pre>
                          </div>
                        )}
                      </div>
                    )}
                  </>
                ) : (
                  <div className="flex items-center justify-center h-full text-muted-foreground text-sm">
                    No errors to display
                  </div>
                )}
              </div>
            )}
          </div>
        </section>
      </DialogContent>
    </Dialog>
  );
};
