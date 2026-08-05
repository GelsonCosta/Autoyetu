import { CustomNode } from "../types/custom-node.types";
import { clientFetchApi } from "@/lib/client-api";

export const getCustomNodes = async (): Promise<CustomNode[]> => {
  const response = await clientFetchApi("/custom-nodes");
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
