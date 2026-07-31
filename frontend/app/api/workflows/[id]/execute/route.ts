import { NextRequest, NextResponse } from "next/server";
import { fetchApi } from "@/lib/api";

export async function POST(
  request: NextRequest,
  { params }: { params: Promise<{ id: string }> }
) {
  try {
    const { id } = await params;
    const workspaceIdHeader = request.headers.get("x-workspace-id") || request.headers.get("X-Workspace-ID");
    const reqHeaders: Record<string, string> = {};
    if (workspaceIdHeader) reqHeaders["X-Workspace-ID"] = workspaceIdHeader;

    const res = await fetchApi(`/workflows/${id}/execute`, {
      method: "POST",
      headers: reqHeaders,
    });
    return NextResponse.json(res ?? { success: true });
  } catch (error: any) {
    return NextResponse.json(
      { error: error.message || "Falha ao executar workflow" },
      { status: 400 }
    );
  }
}
