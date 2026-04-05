import { createHmac, timingSafeEqual } from "crypto";

export type Role = "tenant_admin" | "analyst" | "viewer";

export type SessionPayload = {
  email: string;
  tenantId: string;
  role: Role;
};

export function sessionSecret(): string {
  return process.env.SESSION_SECRET || "dev-insecure-change-me";
}

export function signSession(s: SessionPayload, secret: string): string {
  const payload = Buffer.from(JSON.stringify(s), "utf8").toString("base64url");
  const sig = createHmac("sha256", secret).update(payload).digest("base64url");
  return `${payload}.${sig}`;
}

export function verifySession(token: string, secret: string): SessionPayload | null {
  const i = token.lastIndexOf(".");
  if (i <= 0) return null;
  const payload = token.slice(0, i);
  const sig = token.slice(i + 1);
  const expected = createHmac("sha256", secret).update(payload).digest("base64url");
  try {
    if (
      sig.length !== expected.length ||
      !timingSafeEqual(Buffer.from(sig, "utf8"), Buffer.from(expected, "utf8"))
    ) {
      return null;
    }
  } catch {
    return null;
  }
  try {
    return JSON.parse(Buffer.from(payload, "base64url").toString("utf8")) as SessionPayload;
  } catch {
    return null;
  }
}

export function roleCanViewAnalytics(role: Role): boolean {
  return role === "tenant_admin" || role === "analyst" || role === "viewer";
}
