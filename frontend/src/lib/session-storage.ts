"use client";

import Cookies from "js-cookie";

/**
 * Removes the client-side trace of the session that this app is allowed to touch.
 *
 * Kept dependency-free on purpose: the API interceptor needs it synchronously (a 401 triggers a
 * navigation, and an async cleanup would be lost when the page unloads), and pulling it out of
 * session.ts avoids a circular import through the API client.
 *
 * Já não há token para limpar aqui. A sessão vive num cookie HttpOnly escrito pelo servidor, que
 * este código não consegue ler nem apagar — quem o apaga é /auth/logout, e é por isso que o logout
 * passou a ter de facto efeito. Antes existia uma cópia legível por JavaScript, e era deixá-la para
 * trás que fazia o logout parecer não fazer nada.
 */
export function clearStoredSession(): void {
  // O workspace escolhido é do cliente e sobrevive ao logout — mas apontaria para um espaço que já
  // não é desta sessão, por isso sai com ela.
  Cookies.remove("x-workspace-id", { path: "/" });
}
