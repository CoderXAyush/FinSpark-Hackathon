import { NextResponse } from "next/server";
import { getPool } from "@/lib/pg";
import { requireAnalyticsSession } from "@/lib/api-session";

export async function GET() {
  try {
    await requireAnalyticsSession();
    const pool = getPool();
    const r = await pool.query<{ external_id: string; display_name: string; tenant_consent: boolean }>(
      `SELECT external_id, display_name, tenant_consent FROM tenants ORDER BY display_name`,
    );
    return NextResponse.json({ tenants: r.rows });
  } catch (e) {
    const status = e instanceof Error && e.message === "unauthorized" ? 401 : 500;
    return NextResponse.json({ error: "failed" }, { status });
  }
}
