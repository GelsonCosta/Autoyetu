"use server";

import { fetchApi } from "@/lib/api";
import { revalidatePath } from "next/cache";

export async function createUserAction(data: { name: string; email: string; password?: string; role?: string }) {
  try {
    const res = await fetchApi("/admin/users", {
      method: "POST",
      body: JSON.stringify(data),
    });
    
    revalidatePath("/users");
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function updateUserAction(id: number, data: { name?: string; email?: string; password?: string; role?: string }) {
  try {
    const res = await fetchApi(`/admin/users/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    });
    
    revalidatePath("/users");
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function deleteUserAction(id: number) {
  try {
    await fetchApi(`/admin/users/${id}`, {
      method: "DELETE",
    });
    
    revalidatePath("/users");
    return { success: true };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}
