import Cookies from "js-cookie";

export async function getWsToken(): Promise<string | null> {
  return Cookies.get("token") || null;
}
