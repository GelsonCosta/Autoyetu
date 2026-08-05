import { NodeDescriptor } from "@/features/editor/types/node-descriptor.types";

export type CustomNodeType = "HTTP" | "EXPR";

export interface CustomNode {
  id: string;
  user_id: number;
  name: string;
  type: CustomNodeType;
  descriptor: NodeDescriptor;
  execution_config: Record<string, any>;
  is_public: boolean;
  active_version?: number;
  draft_version?: number;
  integration_id?: string;
  group_id?: string;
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
