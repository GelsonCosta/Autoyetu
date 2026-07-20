"use server";

import { fetchApi } from "@/lib/api";
import { revalidatePath } from "next/cache";

export async function deleteUserAction(id: number) {
  try {
    await fetchApi(`/users/${id}`, {
      method: "DELETE",
    });
    
    revalidatePath("/users");
    return { success: true };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}
