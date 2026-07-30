"use server";

import { fetchApi } from "@/lib/api";
import { revalidatePath } from "next/cache";
import { FolderListResponse } from "../types";

export async function getFolders(parentId?: string | null, all: boolean = false): Promise<FolderListResponse | null> {
  try {
    let url = "/folders";
    if (all) {
      url += "?all=true";
    } else if (parentId) {
      url += `?parent_id=${parentId}`;
    }
    const res = await fetchApi(url);
    return res;
  } catch (error) {
    console.error("Error fetching folders:", error);
    return null;
  }
}

export async function createFolderAction(name: string, parentId?: string | null) {
  try {
    const body = parentId ? { name, parent_folder_id: parentId } : { name };
    const res = await fetchApi("/folders", {
      method: "POST",
      body: JSON.stringify(body),
    });
    revalidatePath("/workflows");
    return { success: true, data: res };
  } catch (error: any) {
    console.error("Error creating folder:", error);
    return { success: false, error: error.message || "Failed to create folder" };
  }
}

export async function updateFolderAction(id: string, data: { name?: string; parent_folder_id?: string | null }) {
  try {
    const res = await fetchApi(`/folders/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    });
    revalidatePath("/workflows");
    return { success: true, data: res };
  } catch (error: any) {
    console.error("Error updating folder:", error);
    return { success: false, error: error.message || "Failed to update folder" };
  }
}

export async function deleteFolderAction(id: string) {
  try {
    const res = await fetchApi(`/folders/${id}`, {
      method: "DELETE",
    });
    revalidatePath("/workflows");
    return { success: true, data: res };
  } catch (error: any) {
    console.error("Error deleting folder:", error);
    return { success: false, error: error.message || "Failed to delete folder" };
  }
}
