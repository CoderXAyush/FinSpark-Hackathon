import { cookies } from "next/headers";
import { roleCanViewAnalytics, sessionSecret, verifySession, type SessionPayload } from "./session";

export async function getSessionFromCookies(): Promise<SessionPayload | null> {
  const raw = (await cookies()).get("finspark_session")?.value;
  if (!raw) return null;
  return verifySession(raw, sessionSecret());
}

export async function requireAnalyticsSession(): Promise<SessionPayload> {
  const s = await getSessionFromCookies();
  if (!s || !roleCanViewAnalytics(s.role)) {
    throw new Error("unauthorized");
  }
  return s;
}
