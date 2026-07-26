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
  created_at: string;
  updated_at: string;
}
