export const NODE_DESCRIPTOR_SCHEMA = {
  $schema: "http://json-schema.org/draft-07/schema#",
  title: "NodeDescriptor",
  type: "object",
  required: ["type", "displayName", "category", "properties"],
  properties: {
    type: {
      type: "string",
      description: "Unique string identifier for the node type (e.g. CUSTOM_GITHUB_GET_REPO)",
    },
    displayName: {
      type: "string",
      description: "User-facing title shown in the node selector and canvas card",
    },
    description: {
      type: "string",
      description: "Brief summary of what this node accomplishes",
    },
    icon: {
      type: "string",
      description: "Lucide icon name (e.g. globe, bot, zap, box, code) or image path starting with /",
    },
    category: {
      type: "string",
      enum: ["action", "trigger", "transform", "flow"],
      description: "Primary category type",
    },
    rootCategoryId: {
      type: "string",
      enum: ["action", "triggers", "core", "data_transformation", "human_review"],
      description: "Root sidebar category ID",
    },
    integrationId: {
      type: "string",
      description: "Integration ID (e.g. google_gemini, http_request, data_transform_items)",
    },
    groupId: {
      type: "string",
      description: "Action group ID (e.g. items_actions, gemini_text_actions)",
    },
    version: {
      type: "number",
      default: 1,
      description: "Version number of the node definition",
    },
    inputs: {
      type: "array",
      items: {
        type: "object",
        required: ["name", "type"],
        properties: {
          name: { type: "string" },
          type: { type: "string", default: "main" },
        },
      },
      default: [{ name: "main", type: "main" }],
    },
    outputs: {
      type: "array",
      items: {
        type: "object",
        required: ["name", "type"],
        properties: {
          name: { type: "string" },
          type: { type: "string", default: "main" },
        },
      },
      default: [{ name: "main", type: "main" }],
    },
    credentials: {
      type: "array",
      items: {
        type: "object",
        required: ["name"],
        properties: {
          name: { type: "string" },
          required: { type: "boolean", default: true },
        },
      },
    },
    properties: {
      type: "array",
      items: {
        type: "object",
        required: ["displayName", "name", "type"],
        properties: {
          displayName: { type: "string", description: "Label rendered above the form field" },
          name: { type: "string", description: "Property key used in payload & execution context" },
          type: {
            type: "string",
            enum: ["string", "number", "boolean", "options", "json", "keyValuePairs", "collection"],
            description: "Data type of the field",
          },
          default: { description: "Default value for the field" },
          required: { type: "boolean", default: false },
          description: { type: "string", description: "Help text rendered below the field" },
          placeholder: { type: "string", description: "Placeholder text for inputs" },
          group: { type: "string", enum: ["parameter", "setting"], default: "parameter" },
          options: {
            type: "array",
            items: {
              type: "object",
              required: ["name", "value"],
              properties: {
                name: { type: "string" },
                value: { description: "Option value" },
                description: { type: "string" },
              },
            },
          },
        },
      },
    },
  },
};
