import { fetchApi } from "@/lib/api";
import Cookies from "js-cookie";
import { LoginFormValues, RegisterFormValues } from "../schemas/auth.schema";
import { clearSession } from "@/lib/session";

/**
 * A sessão vive num cookie HttpOnly escrito pelo servidor. Estas acções deixaram de guardar uma
 * cópia do token: era isso que punha a credencial ao alcance de qualquer JavaScript na página e
 * tornava o HttpOnly decorativo. O sucesso passou a medir-se pelo utilizador devolvido, porque é
 * o que o servidor manda agora.
 */
export async function loginAction(data: LoginFormValues) {
  try {
    const res = await fetchApi("/auth/login", {
      method: "POST",
      body: JSON.stringify(data),
    });

    if (!res?.user) {
      return { success: false, error: "Falha ao iniciar sessão" };
    }

    // O workspace anterior é de outra conta: manter o cookie fazia o pedido seguinte ir buscar
    // dados de um workspace que já não é desta sessão.
    Cookies.remove("x-workspace-id");
    return { success: true, user: res.user };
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

    if (!res?.user) {
      return { success: false, error: "Falha ao criar a conta" };
    }

    Cookies.remove("x-workspace-id");
    return { success: true, user: res.user };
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
  // O servidor apaga o cookie de sessão; aqui só sobra o workspace escolhido.
  clearSession();
}
