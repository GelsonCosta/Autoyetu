import { fetchApi } from "@/lib/api";
import Cookies from "js-cookie";
import { LoginFormValues, RegisterFormValues } from "../schemas/auth.schema";
import { clearSession } from "@/lib/session";

export async function loginAction(data: LoginFormValues) {
  try {
    const res = await fetchApi("/auth/login", {
      method: "POST",
      body: JSON.stringify(data),
    });

    if (res.token) {
      Cookies.remove("x-workspace-id");
      Cookies.set("token", res.token, {
        expires: 1, // 1 day
        path: "/",
        sameSite: "lax",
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
      Cookies.remove("x-workspace-id");
      Cookies.set("token", res.token, {
        expires: 1, // 1 day
        path: "/",
        sameSite: "lax",
      });
      return { success: true, user: res.user };
    }

    return { success: false, error: "Falha ao receber token" };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function logoutAction() {
  try {
    await fetchApi("/auth/logout", { method: "POST" });
  } catch (error) {
    console.error("Erro ao efetuar logout:", error);
  }
  // The server clears the httpOnly cookie; the copy written by js-cookie is only reachable here.
  clearSession();
}
