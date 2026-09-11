"use client";

import Cookies from "js-cookie";

/**
 * Removes every client-side trace of the session.
 *
 * Kept dependency-free on purpose: the API interceptor needs it synchronously (a 401 triggers a
 * navigation, and an async cleanup would be lost when the page unloads), and pulling it out of
 * session.ts avoids a circular import through the API client.
 *
 * The token lives in two places — an httpOnly cookie set by the server (cleared by /auth/logout) and
 * a copy written here, which the API client sends as a bearer header. Leaving that copy behind is
 * what made logout look like it did nothing.
 */
export function clearStoredSession(): void {
  Cookies.remove("token", { path: "/" });
  Cookies.remove("x-workspace-id", { path: "/" });

  if (typeof window !== "undefined") {
    localStorage.removeItem("token");
    sessionStorage.removeItem("token");
  }
}
