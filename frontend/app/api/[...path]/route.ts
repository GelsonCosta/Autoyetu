import { NextRequest, NextResponse } from "next/server";
import { fetchApi } from "@/lib/api";

async function handleProxy(
  request: NextRequest,
  { params }: { params: Promise<{ path: string[] }> }
) {
  try {
    const { path } = await params;
    const endpoint = `/${path.join("/")}`;

    let body = undefined;
    if (["POST", "PUT", "PATCH"].includes(request.method)) {
      try {
        const text = await request.text();
        if (text) body = text;
      } catch {
        body = undefined;
      }
    }

    const requestHeaders: Record<string, string> = {};
    const workspaceIdHeader = request.headers.get("x-workspace-id") || request.headers.get("X-Workspace-ID");
    if (workspaceIdHeader) {
      requestHeaders["X-Workspace-ID"] = workspaceIdHeader;
    }

    const res = await fetchApi(endpoint, {
      method: request.method,
      headers: requestHeaders,
      body,
    });

    return NextResponse.json(res ?? { success: true });
  } catch (error: any) {
    return NextResponse.json(
      { error: error.message || "Erro na requisição" },
      { status: 400 }
    );
  }
}

export const GET = handleProxy;
export const POST = handleProxy;
export const PUT = handleProxy;
export const DELETE = handleProxy;
export const PATCH = handleProxy;
