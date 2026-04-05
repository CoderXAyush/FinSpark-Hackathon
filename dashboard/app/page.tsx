import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { sessionSecret, verifySession } from "@/lib/session";

export default async function Home() {
  const raw = (await cookies()).get("finspark_session")?.value;
  if (raw && verifySession(raw, sessionSecret())) {
    redirect("/dashboard");
  }
  redirect("/login");
}
