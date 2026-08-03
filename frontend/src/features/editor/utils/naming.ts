import type { Node } from "@xyflow/react";

/**
 * Converts a string to camelCase.
 * Example: HTTP_REQUEST -> httpRequest
 */
function toCamelCase(str: string): string {
  if (!str) return "";
  
  // Convert from SCREAMING_SNAKE_CASE or snake_case or kebab-case
  const words = str.split(/[-_]+/).filter(Boolean);
  if (words.length === 0) return "";
  
  const firstWord = words[0].toLowerCase();
  const restWords = words.slice(1).map(
    (word) => word.charAt(0).toUpperCase() + word.slice(1).toLowerCase()
  );
  
  return [firstWord, ...restWords].join("");
}

/**
 * Generates a unique variable name based on the base type and existing nodes.
 * E.g., HTTP_REQUEST -> httpRequest1, httpRequest2
 */
export function generateUniqueVariableName(baseType: string, existingNodes: Node[]): string {
  const baseName = toCamelCase(baseType);
  if (!baseName) return "var1";

  // Collect all existing variable names from the current nodes
  const existingNames = new Set<string>();
  for (const node of existingNodes) {
    if (node.data?.variableName && typeof node.data.variableName === "string") {
      existingNames.add(node.data.variableName);
    }
  }

  // Find the next available suffix
  let suffix = 1;
  let newName = `${baseName}${suffix}`;
  
  while (existingNames.has(newName)) {
    suffix++;
    newName = `${baseName}${suffix}`;
  }

  return newName;
}
