"use server";

import { cookies } from "next/headers";
import { fetchApi } from "@/lib/api";
import { LoginFormValues, RegisterFormValues } from "../schemas/auth.schema";

export async function loginAction(data: LoginFormValues) {
  try {
    const res = await fetchApi("/auth/login", {
      method: "POST",
      body: JSON.stringify(data),
    });

    if (res.token) {
      const cookieStore = await cookies();
      cookieStore.delete("x-workspace-id");
      cookieStore.set("token", res.token, {
        httpOnly: true,
        secure: process.env.NODE_ENV === "production",
        sameSite: "lax",
        path: "/",
        maxAge: 60 * 60 * 24, // 1 day
      });
      return { success: true, user: res.user };
    }
    
    return { success: false, error: "Falha ao receber token" };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function registerAction(data: RegisterFormValues) {
  try {
    const res = await fetchApi("/auth/register", {
      method: "POST",
      body: JSON.stringify({
        name: data.name,
        email: data.email,
        password: data.password,
      }),
    });

    if (res.token) {
      const cookieStore = await cookies();
      cookieStore.delete("x-workspace-id");
      cookieStore.set("token", res.token, {
        httpOnly: true,
        secure: process.env.NODE_ENV === "production",
        sameSite: "lax",
        path: "/",
        maxAge: 60 * 60 * 24, // 1 day
      });
      return { success: true, user: res.user };
    }

    return { success: false, error: "Falha ao receber token" };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function logoutAction() {
  const cookieStore = await cookies();
  cookieStore.delete("token");
}
