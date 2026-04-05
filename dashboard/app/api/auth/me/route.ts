import { NextResponse } from "next/server";
import { getSessionFromCookies } from "@/lib/api-session";

export async function GET() {
  const s = await getSessionFromCookies();
  if (!s) return NextResponse.json({ user: null }, { status: 401 });
  return NextResponse.json({ user: s });
}
