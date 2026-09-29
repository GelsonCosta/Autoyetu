import {
  CustomNode,
  CustomNodeTestResult,
  TestCustomNodeInput,
} from "../types/custom-node.types";
import { clientFetchApi } from "@/lib/client-api";

export const getCustomNodes = async (folderId?: string): Promise<CustomNode[]> => {
  const url = folderId ? `/custom-nodes?folder_id=${encodeURIComponent(folderId)}` : "/custom-nodes";
  const response = await clientFetchApi(url);
  if (response?.error) throw new Error(response.error);
  return response as CustomNode[];
};

export const getCustomNode = async (id: string): Promise<CustomNode> => {
  const response = await clientFetchApi(`/custom-nodes/${id}`);
  if (response?.error) throw new Error(response.error);
  return response as CustomNode;
};

export const createCustomNode = async (data: Partial<CustomNode>): Promise<CustomNode> => {
  const response = await clientFetchApi("/custom-nodes", {
    method: "POST",
    body: JSON.stringify(data),
  });
  if (response?.error) throw new Error(response.error);
  return response as CustomNode;
};

export const updateCustomNode = async (id: string, data: Partial<CustomNode>): Promise<CustomNode> => {
  const response = await clientFetchApi(`/custom-nodes/${id}`, {
    method: "PUT",
    body: JSON.stringify(data),
  });
  if (response?.error) throw new Error(response.error);
  return response as CustomNode;
};

export const deleteCustomNode = async (id: string): Promise<void> => {
  const response = await clientFetchApi(`/custom-nodes/${id}`, {
    method: "DELETE",
  });
  if (response?.error) throw new Error(response.error);
};

export const getCustomNodeVersions = async (id: string) => {
  const response = await clientFetchApi(`/custom-nodes/${id}/versions`);
  if (response?.error) throw new Error(response.error);
  return response;
};

export const publishCustomNodeVersion = async (id: string) => {
  const response = await clientFetchApi(`/custom-nodes/${id}/publish`, {
    method: "POST",
  });
  if (response?.error) throw new Error(response.error);
  return response;
};

export const restoreCustomNodeVersion = async (id: string, version: number) => {
  const response = await clientFetchApi(`/custom-nodes/${id}/versions/${version}/restore`, {
    method: "POST",
  });
  if (response?.error) throw new Error(response.error);
  return response;
};

export const setPublishedCustomNodeVersion = async (id: string, version: number) => {
  const response = await clientFetchApi(`/custom-nodes/${id}/versions/${version}/publish`, {
    method: "POST",
  });
  if (response?.error) throw new Error(response.error);
  return response;
};

export const getPublishedVersionDescriptors = async (type: string) => {
  const response = await clientFetchApi(`/custom-nodes/by-type/${type}/published-versions`);
  if (response?.error) throw new Error(response.error);
  return response;
};

export const exportCustomNodes = async (folderId?: string) => {
  const url = folderId ? `/custom-nodes/export?folder_id=${encodeURIComponent(folderId)}` : "/custom-nodes/export";
  const response = await clientFetchApi(url);
  if (response?.error) throw new Error(response.error);
  return response;
};

export const importCustomNodes = async (input: any) => {
  const response = await clientFetchApi("/custom-nodes/import", {
    method: "POST",
    body: JSON.stringify(input),
  });
  if (response?.error) throw new Error(response.error);
  return response;
};

/**
 * Runs a node definition as it currently stands in the editor — unsaved and unpublished.
 *
 * Nothing is persisted either side: a node only becomes a usable type once published, so without
 * this the only way to find out whether the code worked was to publish a version and wire it into
 * a workflow.
 */
export const testCustomNode = async (
  input: TestCustomNodeInput,
): Promise<CustomNodeTestResult> => {
  const response = await clientFetchApi("/custom-nodes/test", {
    method: "POST",
    body: JSON.stringify(input),
  });
  if (response?.error && !response.logs) throw new Error(response.error);
  return response as CustomNodeTestResult;
};
