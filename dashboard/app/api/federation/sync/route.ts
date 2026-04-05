import { NextResponse } from "next/server";

export async function POST(req: Request) {
  const secret = process.env.FEDERATION_SECRET || "";
  if (secret) {
    const h = req.headers.get("x-federation-secret");
    if (h !== secret) {
      return NextResponse.json({ error: "forbidden" }, { status: 403 });
    }
  }
  const body = await req.json().catch(() => null);
  const rows = body?.rows;
  const count = Array.isArray(rows) ? rows.length : 0;
  return NextResponse.json({
    ok: true,
    received: count,
    source: body?.source ?? "unknown",
    window_hours: body?.window_hours ?? body?.windowHours,
  });
}
