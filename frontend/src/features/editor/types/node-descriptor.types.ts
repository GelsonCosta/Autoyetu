// Node Descriptor types — mirrors the backend Go types exactly.
// These are fetched from GET /api/node-types and used to dynamically render node UIs.

export interface NodeDescriptor {
  type: string;
  displayName: string;
  description: string;
  icon: string;
  category: "trigger" | "action" | "transform" | "flow";
  version: number;
  inputs: PortDef[];
  outputs: PortDef[];
  credentials?: CredentialRef[];
  properties: NodeProperty[];
  defaults?: Record<string, any>;
  comingSoon?: boolean;
}

export interface PortDef {
  name: string;
  type: string;
}

export interface CredentialRef {
  name: string;
  required: boolean;
}

export interface NodeProperty {
  displayName: string;
  name: string;
  type:
    | "string"
    | "number"
    | "boolean"
    | "options"
    | "json"
    | "keyValuePairs"
    | "collection";
  default?: any;
  required?: boolean;
  description?: string;
  placeholder?: string;
  options?: OptionValue[];
  displayOptions?: DisplayRule;
  typeOptions?: Record<string, any>;
  properties?: NodeProperty[]; // For collection (nested)
  group?: "parameter" | "setting"; // Controls which tab renders this field. Default is "parameter".
}

export interface OptionValue {
  name: string;
  value: any;
  description?: string;
}

export interface DisplayRule {
  show?: Record<string, any[]>;
  hide?: Record<string, any[]>;
}

export interface NodeTypesResponse {
  nodeTypes: NodeDescriptor[];
  grouped: Record<string, NodeDescriptor[]>;
}
