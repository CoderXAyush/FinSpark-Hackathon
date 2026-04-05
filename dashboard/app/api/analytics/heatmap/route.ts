import { NextResponse } from "next/server";
import { getClickHouse } from "@/lib/clickhouse";
import { requireAnalyticsSession } from "@/lib/api-session";

type Row = { feature_id: string; hr: number; cnt: string };

export async function GET(req: Request) {
  try {
    const session = await requireAnalyticsSession();
    const { searchParams } = new URL(req.url);
    const days = Math.min(30, Math.max(1, parseInt(searchParams.get("days") || "7", 10) || 7));
    const ch = getClickHouse();
    const result = await ch.query({
      query: `
        SELECT feature_id, toHour(event_ts) AS hr, count() AS cnt
        FROM finspark.telemetry_events
        WHERE tenant_id = {t:String}
          AND event_ts >= now() - toIntervalDay({d:UInt8})
        GROUP BY feature_id, hr
        ORDER BY feature_id, hr
      `,
      query_params: { t: session.tenantId, d: days },
      format: "JSONEachRow",
    });
    const rows = (await result.json()) as Row[];
    return NextResponse.json({ tenantId: session.tenantId, days, rows });
  } catch (e) {
    const msg = e instanceof Error && e.message === "unauthorized" ? 401 : 500;
    return NextResponse.json({ error: "failed" }, { status: msg });
  }
}
