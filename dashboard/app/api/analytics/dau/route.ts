import { NextResponse } from "next/server";
import { getClickHouse } from "@/lib/clickhouse";
import { requireAnalyticsSession } from "@/lib/api-session";

type Row = { d: string; dau: string };

export async function GET(req: Request) {
  try {
    const session = await requireAnalyticsSession();
    const { searchParams } = new URL(req.url);
    const days = Math.min(90, Math.max(1, parseInt(searchParams.get("days") || "30", 10) || 30));
    const ch = getClickHouse();
    const result = await ch.query({
      query: `
        SELECT toDate(event_ts) AS d, uniqExact(user_hash) AS dau
        FROM finspark.telemetry_events
        WHERE tenant_id = {t:String}
          AND event_ts >= now() - toIntervalDay({days:UInt8})
        GROUP BY d
        ORDER BY d
      `,
      query_params: { t: session.tenantId, days },
      format: "JSONEachRow",
    });
    const rows = (await result.json()) as Row[];
    return NextResponse.json({ tenantId: session.tenantId, days, rows });
  } catch (e) {
    const status = e instanceof Error && e.message === "unauthorized" ? 401 : 500;
    return NextResponse.json({ error: "failed" }, { status });
  }
}
