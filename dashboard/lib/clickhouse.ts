import { createClient, type ClickHouseClient } from "@clickhouse/client";

let singleton: ClickHouseClient | null = null;

export function getClickHouse(): ClickHouseClient {
  if (singleton) return singleton;
  const url = process.env.CLICKHOUSE_URL || "http://127.0.0.1:8123";
  singleton = createClient({
    url,
    username: process.env.CLICKHOUSE_USER || "default",
    password: process.env.CLICKHOUSE_PASSWORD || "",
    database: process.env.CLICKHOUSE_DATABASE || "finspark",
  });
  return singleton;
}
