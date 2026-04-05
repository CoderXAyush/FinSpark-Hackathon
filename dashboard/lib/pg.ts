import { Pool } from "pg";

let pool: Pool | null = null;

export function getPool(): Pool {
  if (pool) return pool;
  const conn =
    process.env.POSTGRES_URL ||
    `postgres://${process.env.POSTGRES_USER || "finspark"}:${process.env.POSTGRES_PASSWORD || ""}@${process.env.POSTGRES_HOST || "127.0.0.1"}:${process.env.POSTGRES_PORT || "5432"}/${process.env.POSTGRES_DB || "finspark_meta"}`;
  pool = new Pool({ connectionString: conn, max: 5 });
  return pool;
}
