import { NextResponse } from "next/server";
import { signSession, sessionSecret, type Role } from "@/lib/session";

export async function POST(req: Request) {
  const body = (await req.json().catch(() => null)) as {
    email?: string;
    password?: string;
    role?: Role;
  } | null;
  const email = body?.email?.trim().toLowerCase();
  const password = body?.password ?? "";

  const demoEmail = (process.env.DEMO_LOGIN_EMAIL || "demo@finspark.local").toLowerCase();
  const demoPass = process.env.DEMO_LOGIN_PASSWORD || "demo";
  const demoTenant = process.env.DEMO_TENANT_EXTERNAL_ID || "demo-tenant-001";
  const demoRole = (process.env.DEMO_LOGIN_ROLE || "tenant_admin") as Role;

  if (email !== demoEmail || password !== demoPass) {
    return NextResponse.json({ error: "Invalid credentials" }, { status: 401 });
  }

  const token = signSession(
    { email: demoEmail, tenantId: demoTenant, role: demoRole },
    sessionSecret(),
  );
  const res = NextResponse.json({ ok: true, tenantId: demoTenant, role: demoRole });
  res.cookies.set("finspark_session", token, {
    httpOnly: true,
    sameSite: "lax",
    path: "/",
    maxAge: 60 * 60 * 24 * 7,
  });
  return res;
}
