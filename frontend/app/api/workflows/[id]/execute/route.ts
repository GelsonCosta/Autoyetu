import { NextRequest, NextResponse } from "next/server";
import { fetchApi } from "@/lib/api";

export async function POST(
  request: NextRequest,
  { params }: { params: Promise<{ id: string }> }
) {
  try {
    const { id } = await params;
    const res = await fetchApi(`/workflows/${id}/execute`, {
      method: "POST",
    });
    return NextResponse.json(res ?? { success: true });
  } catch (error: any) {
    return NextResponse.json(
      { error: error.message || "Falha ao executar workflow" },
      { status: 400 }
    );
  }
}
