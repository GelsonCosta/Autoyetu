// Node Descriptor types — mirrors the backend Go types exactly.
// These are fetched from GET /api/node-types and used to dynamically render node UIs.

export interface RootCategory {
  id: string;
  displayName: string;
  icon: string;
  order: number;
}

export interface RootCategoryWithIntegrations extends RootCategory {
  integrations: IntegrationWithGroups[];
}

export interface Integration {
  id: string;
  rootCategoryId: string;
  displayName: string;
  description?: string;
  icon: string;
  color?: string;
  order: number;
  isComingSoon?: boolean;
}

export interface IntegrationWithGroups extends Integration {
  groups: GroupWithNodes[];
}

export interface ActionGroup {
  id: string;
  integrationId: string;
  displayName: string;
  icon?: string;
  order: number;
}

export interface GroupWithNodes extends ActionGroup {
  nodes: NodeDescriptor[];
}

export interface HierarchyTree {
  rootCategories: RootCategoryWithIntegrations[];
}

export interface NodeDescriptor {
  type: string;
  displayName: string;
  description: string;
  icon: string;
  category: "trigger" | "action" | "transform" | "flow";
  version: number;
  rootCategoryId?: string;
  integrationId?: string;
  groupId?: string;
  tags?: string[];
  inputs: PortDef[];
  outputs: PortDef[];
  credentials?: CredentialRef[];
  properties: NodeProperty[];
  defaults?: Record<string, any>;
  comingSoon?: boolean;
  isCustom?: boolean;
  isTrigger?: boolean;
  triggerType?: "webhook" | "polling" | "cron" | string;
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
    | "javascript"
    | "code"
    | "keyValuePairs"
    | "collection"
    | "credential"
    | "resourceLocator";
  default?: any;
  required?: boolean;
  description?: string;
  placeholder?: string;
  options?: OptionValue[];
  loadOptions?: LoadOptions;
  displayOptions?: DisplayRule;
  typeOptions?: Record<string, any>;
  properties?: NodeProperty[]; // For collection (nested)
  group?: "parameter" | "setting"; // Controls which tab renders this field. Default is "parameter".
}

export interface LoadOptions {
  resourceType: string;
  dependsOn?: Record<string, string>;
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
  hierarchy?: HierarchyTree;
  nodeTypes: NodeDescriptor[];
  totalNodes?: number;
  total?: number;
  grouped?: Record<string, NodeDescriptor[]>;
}
