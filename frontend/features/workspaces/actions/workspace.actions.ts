"use server";

import { fetchApi } from "@/lib/api";
import { revalidatePath } from "next/cache";
import { cookies } from "next/headers";
import { Workspace, WorkspaceMember } from "../types";

export async function getWorkspaces(): Promise<Workspace[]> {
  try {
    const res = await fetchApi("/workspaces");
    return Array.isArray(res) ? res : res?.workspaces || [];
  } catch (error) {
    console.error("Error fetching workspaces:", error);
    return [];
  }
}

export async function setActiveWorkspace(id: string) {
  const cookieStore = await cookies();
  cookieStore.set("x-workspace-id", id, {
    path: "/",
    maxAge: 60 * 60 * 24 * 30, // 30 days
  });
  
  revalidatePath("/");
}

export async function getWorkspaceMembers(id: string): Promise<WorkspaceMember[]> {
  try {
    const res = await fetchApi(`/workspaces/${id}/members`);
    return Array.isArray(res) ? res : res?.members || [];
  } catch (error) {
    console.error("Error fetching workspace members:", error);
    return [];
  }
}

export async function inviteToWorkspace(id: string, email: string, role: string = "member") {
  try {
    const res = await fetchApi(`/workspaces/${id}/invite`, {
      method: "POST",
      body: JSON.stringify({ email, role }),
    });
    revalidatePath("/workspaces/settings");
    return { success: true, data: res };
  } catch (error: any) {
    console.error("Error inviting to workspace:", error);
    return { success: false, error: error.message || "Failed to invite member" };
  }
}

export async function updateWorkspaceMemberRole(workspaceId: string, userId: string, role: string) {
  try {
    const res = await fetchApi(`/workspaces/${workspaceId}/members/${userId}`, {
      method: "PUT",
      body: JSON.stringify({ role }),
    });
    revalidatePath("/workspaces/settings");
    return { success: true, data: res };
  } catch (error: any) {
    console.error("Error updating member role:", error);
    return { success: false, error: error.message || "Failed to update role" };
  }
}

export async function createWorkspace(name: string) {
  try {
    const res = await fetchApi("/workspaces", {
      method: "POST",
      body: JSON.stringify({ name }),
    });
    revalidatePath("/");
    return { success: true, data: res };
  } catch (error: any) {
    console.error("Error creating workspace:", error);
    return { success: false, error: error.message || "Failed to create workspace" };
  }
}
