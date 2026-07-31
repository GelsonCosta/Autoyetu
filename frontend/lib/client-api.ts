export async function clientFetchApi(endpoint: string, options: RequestInit = {}) {
  const isServer = typeof window === "undefined";
  const baseUrl = isServer ? (process.env.NEXT_PUBLIC_APP_URL || "http://localhost:3000") : "";
  const url = `${baseUrl}/api${endpoint}`;

  const headers = new Headers(options.headers);
  if (!headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  if (!isServer) {
    const match = document.cookie.match(/(?:^|; )x-workspace-id=([^;]*)/);
    if (match && match[1]) {
      headers.set("X-Workspace-ID", decodeURIComponent(match[1]));
    }
  }

  const res = await fetch(url, {
    ...options,
    headers,
  });

  if (!res.ok) {
    let msg = `API Error: ${res.status}`;
    try {
      const text = await res.text();
      if (text) {
        try {
          const json = JSON.parse(text);
          if (json.error) msg = json.error;
          else if (json.message) msg = json.message;
          else msg = text;
        } catch {
          msg = text;
        }
      }
    } catch {}
    throw new Error(msg);
  }

  const text = await res.text();
  if (!text) return null;
  try {
    return JSON.parse(text);
  } catch {
    return text;
  }
}
