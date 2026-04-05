import { NextResponse } from "next/server";
import { getClickHouse } from "@/lib/clickhouse";
import { requireAnalyticsSession } from "@/lib/api-session";

type Row = { step: string; users: string; events: string };

export async function GET(req: Request) {
  try {
    const session = await requireAnalyticsSession();
    const { searchParams } = new URL(req.url);
    const days = Math.min(30, Math.max(1, parseInt(searchParams.get("days") || "14", 10) || 14));
    const ch = getClickHouse();
    const result = await ch.query({
      query: `
        SELECT
          feature_id AS step,
          toString(uniqExact(user_hash)) AS users,
          toString(count()) AS events
        FROM finspark.telemetry_events
        WHERE tenant_id = {t:String}
          AND event_ts >= now() - toIntervalDay({d:UInt8})
        GROUP BY feature_id
        ORDER BY count() DESC
        LIMIT 25
      `,
      query_params: { t: session.tenantId, d: days },
      format: "JSONEachRow",
    });
    const rows = (await result.json()) as Row[];
    return NextResponse.json({
      tenantId: session.tenantId,
      days,
      rows,
      note: "Feature-level counts approximate journey drop-offs (top steps by volume).",
    });
  } catch (e) {
    const status = e instanceof Error && e.message === "unauthorized" ? 401 : 500;
    return NextResponse.json({ error: "failed" }, { status });
  }
}
