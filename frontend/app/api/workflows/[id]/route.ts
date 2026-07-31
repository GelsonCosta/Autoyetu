import { NextRequest, NextResponse } from "next/server";
import { fetchApi } from "@/lib/api";

export async function GET(
  request: NextRequest,
  { params }: { params: Promise<{ id: string }> }
) {
  try {
    const { id } = await params;
    const workspaceIdHeader = request.headers.get("x-workspace-id") || request.headers.get("X-Workspace-ID");
    const reqHeaders: Record<string, string> = {};
    if (workspaceIdHeader) reqHeaders["X-Workspace-ID"] = workspaceIdHeader;

    const res = await fetchApi(`/workflows/${id}`, {
      cache: "no-store",
      headers: reqHeaders,
    });
    return NextResponse.json(res);
  } catch (error: any) {
    return NextResponse.json(
      { error: error.message || "Failed to fetch workflow" },
      { status: 400 }
    );
  }
}

export async function PUT(
  request: NextRequest,
  { params }: { params: Promise<{ id: string }> }
) {
  try {
    const { id } = await params;
    const body = await request.json();
    const workspaceIdHeader = request.headers.get("x-workspace-id") || request.headers.get("X-Workspace-ID");
    const reqHeaders: Record<string, string> = {};
    if (workspaceIdHeader) reqHeaders["X-Workspace-ID"] = workspaceIdHeader;

    const res = await fetchApi(`/workflows/${id}`, {
      method: "PUT",
      headers: reqHeaders,
      body: JSON.stringify(body),
    });
    return NextResponse.json(res);
  } catch (error: any) {
    return NextResponse.json(
      { error: error.message || "Failed to update workflow" },
      { status: 400 }
    );
  }
}
