import { NodeDescriptor } from "@/features/editor/types/node-descriptor.types";

export type CustomNodeType = "HTTP" | "EXPR" | "CODE" | "WEBHOOK" | "POLLING";

export interface CustomNode {
  id: string;
  user_id: number;
  name: string;
  type: CustomNodeType;
  descriptor: NodeDescriptor;
  execution_config: Record<string, any>;
  active_version?: number;
  draft_version?: number;
  integration_id?: string;
  group_id?: string;
  folder_id?: string;
  is_native?: boolean;
  created_at: string;
  updated_at: string;
}

export type CustomNodeVersionStatus = "DRAFT" | "PUBLISHED";

export interface CustomNodeVersion {
  id: string;
  custom_node_id: string;
  version: number;
  status: CustomNodeVersionStatus;
  name: string;
  description?: string;
  descriptor: NodeDescriptor;
  execution_config: Record<string, any>;
  author_id?: number;
  created_at: string;
}

export interface PublishedVersionDescriptor {
  version: number;
  is_active: boolean;
  descriptor: NodeDescriptor;
}

export interface ExportCustomNodesPackage {
  version: string;
  exported_at: string;
  source_workspace_id: string;
  folders: Array<{
    id: string;
    name: string;
    parent_folder_id?: string;
  }>;
  custom_nodes: CustomNode[];
}

export type ImportConflictStrategy = "KEEP_BOTH" | "OVERWRITE" | "SKIP";

export interface ImportCustomNodesInput {
  conflict_strategy: ImportConflictStrategy;
  target_folder_id?: string | null;
  package: ExportCustomNodesPackage;
}

export interface ImportCustomNodesResult {
  imported_count: number;
  overwritten_count: number;
  skipped_count: number;
  copies_created: number;
}

/**
 * What running a node definition in isolation produced.
 *
 * `error` arrives with a 200: a node that fails is a result to read, not a broken request, and the
 * editor shows it beside the output rather than as a network failure.
 */
export interface CustomNodeTestResult {
  /** The value the next node would receive, under the node's own variable name. */
  output: any;
  /** The executor's whole context — the bookkeeping around `output`. */
  rawOutput: any;
  /** Whatever the code printed with console.log. */
  logs: string[];
  durationMs: number;
  variableName: string;
  error?: string;
}

export interface TestCustomNodeInput {
  type: string;
  executionConfig: any;
  descriptor?: any;
  params?: Record<string, any>;
  credentialId?: string;
  input?: any;
  timeoutMs?: number;
}
