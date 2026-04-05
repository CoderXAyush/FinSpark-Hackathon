"use client";

import { useEffect, useMemo, useState } from "react";
import {
  Bar,
  BarChart,
  CartesianGrid,
  Legend,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
  type TooltipContentProps,
  type TooltipPayloadEntry,
} from "recharts";
import { motion } from "framer-motion";
import {
  Activity,
  LogOut,
  Database,
  Users,
  Target,
  BarChart3,
} from "lucide-react";

type Me = { email: string; tenantId: string; role: string };

const CustomTooltip = ({ active, payload, label }: TooltipContentProps) => {
  if (active && payload && payload.length) {
    return (
      <div className="rounded-xl border border-white/10 bg-slate-900/90 p-4 shadow-2xl backdrop-blur-xl">
        <p className="mb-3 text-sm font-semibold text-slate-200">{label}</p>
        <div className="flex flex-col gap-2">
          {payload.map((entry: TooltipPayloadEntry, index: number) => (
            <div key={`item-${index}`} className="flex flex-row items-center justify-between gap-6">
              <div className="flex items-center gap-2">
                <div
                  className="h-2 w-2 rounded-full"
                  style={{ backgroundColor: entry.fill || entry.stroke || entry.color }}
                />
                <span className="text-xs font-medium text-slate-400 capitalize">
                  {entry.name}
                </span>
              </div>
              <span className="text-sm font-bold text-white">
                {entry.value}
              </span>
            </div>
          ))}
        </div>
      </div>
    );
  }
  return null;
};

export function DashboardClient() {
  const [me, setMe] = useState<Me | null>(null);
  const [heatmap, setHeatmap] = useState<{ feature_id: string; hr: number; cnt: string }[]>([]);
  const [dau, setDau] = useState<{ d: string; dau: string }[]>([]);
  const [funnel, setFunnel] = useState<{ step: string; users: string; events: string }[]>([]);
  const [tenants, setTenants] = useState<{ external_id: string; display_name: string }[]>([]);
  const [err, setErr] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const [m, h, d, f, t] = await Promise.all([
          fetch("/api/auth/me").then((r) => r.json()),
          fetch("/api/analytics/heatmap?days=7").then((r) => r.json()),
          fetch("/api/analytics/dau?days=30").then((r) => r.json()),
          fetch("/api/analytics/funnel?days=14").then((r) => r.json()),
          fetch("/api/tenants").then((r) => r.json()),
        ]);
        if (cancelled) return;
        if (m.user) setMe(m.user);
        if (h.rows) setHeatmap(h.rows);
        if (d.rows) setDau(d.rows);
        if (f.rows) setFunnel(f.rows);
        if (t.tenants) setTenants(t.tenants);
      } catch {
        if (!cancelled) setErr("Failed to load analytics");
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  const heatmapBars = useMemo(() => {
    const byFeature = new Map<string, Record<string, number>>();
    for (const row of heatmap) {
      const f = row.feature_id || "unknown";
      if (!byFeature.has(f)) byFeature.set(f, {});
      const slot = byFeature.get(f)!;
      slot[`h${row.hr}`] = (slot[`h${row.hr}`] || 0) + parseInt(row.cnt, 10);
    }
    const hours = Array.from({ length: 24 }, (_, i) => `h${i}`);
    return hours.map((hk) => {
      const point: Record<string, string | number> = { hour: parseInt(hk.slice(1), 10) };
      for (const [feat, vals] of byFeature) {
        point[feat] = vals[hk] || 0;
      }
      return point;
    });
  }, [heatmap]);

  const heatmapKeys = useMemo(() => {
    const s = new Set<string>();
    for (const row of heatmap) {
      if (row.feature_id) s.add(row.feature_id);
    }
    return Array.from(s).slice(0, 8);
  }, [heatmap]);

  const funnelChart = useMemo(
    () =>
      funnel.map((r) => ({
        step: r.step,
        users: parseInt(r.users, 10),
        events: parseInt(r.events, 10),
      })),
    [funnel],
  );

  const dauChart = useMemo(
    () => dau.map((r) => ({ day: r.d, dau: parseInt(r.dau, 10) })),
    [dau],
  );

  async function logout() {
    await fetch("/api/auth/logout", { method: "POST" });
    window.location.href = "/login";
  }

  // Animation variants
  const containerVariants = {
    hidden: { opacity: 0 },
    show: {
      opacity: 1,
      transition: { staggerChildren: 0.1 },
    },
  };

  const itemVariants = {
    hidden: { opacity: 0, y: 20 },
    show: {
      opacity: 1,
      y: 0,
      transition: { type: "spring" as const, stiffness: 300, damping: 24 },
    },
  };

  return (
    <div className="min-h-screen text-slate-100">
      {/* Floating Glass Header */}
      <header className="sticky top-0 z-50 border-b border-white/[0.05] bg-slate-950/60 backdrop-blur-xl">
        <div className="mx-auto flex max-w-7xl items-center justify-between px-6 py-4">
          <div className="flex items-center gap-4">
            <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-gradient-to-tr from-sky-500 to-indigo-500 shadow-lg shadow-indigo-500/20">
              <Activity className="h-5 w-5 text-white" />
            </div>
            <div>
              <h1 className="text-lg font-bold tracking-tight text-white">Feature Intelligence</h1>
              <div className="flex items-center gap-2 text-xs font-medium text-slate-400">
                <span className="flex items-center gap-1">
                  <Database className="h-3 w-3" />
                  {me?.tenantId ?? "…"}
                </span>
                <span className="h-1 w-1 rounded-full bg-slate-600"></span>
                <span className="flex items-center gap-1 text-indigo-400">
                  <Users className="h-3 w-3" />
                  {me?.role ?? "…"}
                </span>
              </div>
            </div>
          </div>
          <button
            type="button"
            onClick={logout}
            className="group flex items-center gap-2 rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm font-medium transition-all hover:bg-white/10 hover:text-rose-400"
          >
            <LogOut className="h-4 w-4 transition-transform group-hover:-translate-x-0.5" />
            <span>Sign out</span>
          </button>
        </div>
      </header>

      <main className="mx-auto max-w-7xl px-6 py-8">
        {err && (
          <motion.div
            initial={{ opacity: 0, y: -10 }}
            animate={{ opacity: 1, y: 0 }}
            className="mb-8 rounded-xl border border-rose-500/20 bg-rose-500/10 p-4 text-center text-sm font-medium text-rose-400"
          >
            {err}
          </motion.div>
        )}

        <motion.div
          variants={containerVariants}
          initial="hidden"
          animate="show"
          className="grid gap-6 lg:grid-cols-2"
        >
          {/* Tenant Registry Card */}
          <motion.section variants={itemVariants} className="col-span-full rounded-2xl border border-white/[0.05] bg-white/[0.02] p-6 shadow-2xl backdrop-blur-md transition-colors hover:bg-white/[0.03]">
            <div className="mb-4 flex items-center gap-2">
              <div className="rounded-lg bg-indigo-500/20 p-2 text-indigo-400">
                <Database className="h-5 w-5" />
              </div>
              <h2 className="text-base font-semibold text-slate-200">Tenant registry</h2>
            </div>
            <ul className="grid gap-3 sm:grid-cols-3">
              {tenants.map((t) => (
                <li
                  key={t.external_id}
                  className="group flex flex-col gap-1 rounded-xl border border-white/5 bg-white/[0.01] p-4 transition-all hover:-translate-y-1 hover:border-indigo-500/30 hover:bg-white/[0.03] hover:shadow-xl hover:shadow-indigo-500/10"
                >
                  <span className="font-semibold text-slate-200">{t.display_name}</span>
                  <span className="font-mono text-xs text-slate-500 transition-colors group-hover:text-indigo-400">
                    {t.external_id}
                  </span>
                </li>
              ))}
              {tenants.length === 0 && (
                <div className="col-span-full py-8 text-center text-sm text-slate-500">
                  <Activity className="mx-auto mb-2 h-6 w-6 animate-pulse opacity-50" />
                  Loading tenants...
                </div>
              )}
            </ul>
          </motion.section>

          {/* DAU Card */}
          <motion.section variants={itemVariants} className="col-span-full lg:col-span-1 rounded-2xl border border-white/[0.05] bg-white/[0.02] p-6 shadow-2xl backdrop-blur-md transition-colors hover:bg-white/[0.03]">
            <div className="mb-6 flex items-center gap-2">
              <div className="rounded-lg bg-sky-500/20 p-2 text-sky-400">
                <Users className="h-5 w-5" />
              </div>
              <div>
                <h2 className="text-base font-semibold text-slate-200">Daily Active Users</h2>
                <p className="text-xs text-slate-400">30-day trailing metric</p>
              </div>
            </div>
            <div className="h-[280px] w-full">
              <ResponsiveContainer width="100%" height="100%">
                <LineChart data={dauChart} margin={{ top: 10, right: 10, left: -20, bottom: 0 }}>
                  <defs>
                    <linearGradient id="colorDau" x1="0" y1="0" x2="0" y2="1">
                      <stop offset="5%" stopColor="#38bdf8" stopOpacity={0.3} />
                      <stop offset="95%" stopColor="#38bdf8" stopOpacity={0} />
                    </linearGradient>
                  </defs>
                  <CartesianGrid strokeDasharray="3 3" stroke="rgba(255,255,255,0.05)" vertical={false} />
                  <XAxis dataKey="day" stroke="#64748b" fontSize={11} tickLine={false} axisLine={false} />
                  <YAxis stroke="#64748b" fontSize={11} tickLine={false} axisLine={false} />
                  <Tooltip
                    content={(props) => <CustomTooltip {...props} />}
                    cursor={{ stroke: "rgba(255,255,255,0.1)", strokeWidth: 1 }}
                  />
                  <Line
                    type="monotone"
                    dataKey="dau"
                    name="Active Users"
                    stroke="#38bdf8"
                    strokeWidth={3}
                    dot={{ fill: '#0f172a', stroke: '#38bdf8', strokeWidth: 2, r: 4 }}
                    activeDot={{ r: 6, strokeWidth: 0, fill: '#38bdf8' }}
                  />
                </LineChart>
              </ResponsiveContainer>
            </div>
          </motion.section>

          {/* Journey / Funnel Card */}
          <motion.section variants={itemVariants} className="col-span-full lg:col-span-1 rounded-2xl border border-white/[0.05] bg-white/[0.02] p-6 shadow-2xl backdrop-blur-md transition-colors hover:bg-white/[0.03]">
            <div className="mb-6 flex items-center justify-between">
              <div className="flex items-center gap-2">
                <div className="rounded-lg bg-emerald-500/20 p-2 text-emerald-400">
                  <Target className="h-5 w-5" />
                </div>
                <div>
                  <h2 className="text-base font-semibold text-slate-200">Journey Drop-off</h2>
                  <p className="text-xs text-slate-400">Top features by relative volume</p>
                </div>
              </div>
            </div>
            <div className="h-[280px] w-full">
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={funnelChart} layout="vertical" margin={{ left: 20, right: 20 }}>
                  <CartesianGrid strokeDasharray="3 3" stroke="rgba(255,255,255,0.05)" horizontal={false} />
                  <XAxis type="number" stroke="#64748b" fontSize={11} tickLine={false} axisLine={false} />
                  <YAxis
                    type="category"
                    dataKey="step"
                    stroke="#cbd5e1"
                    fontSize={11}
                    fontWeight={500}
                    width={100}
                    tickLine={false}
                    axisLine={false}
                  />
                  <Tooltip content={(props) => <CustomTooltip {...props} />} cursor={{ fill: "rgba(255,255,255,0.05)" }} />
                  <Bar
                    dataKey="users"
                    name="Unique users"
                    fill="#10b981"
                    radius={[0, 4, 4, 0]}
                    barSize={24}
                  />
                </BarChart>
              </ResponsiveContainer>
            </div>
          </motion.section>

          {/* Heatmap Card */}
          <motion.section variants={itemVariants} className="col-span-full rounded-2xl border border-white/[0.05] bg-white/[0.02] p-6 shadow-2xl backdrop-blur-md transition-colors hover:bg-white/[0.03]">
            <div className="mb-6 flex items-center gap-2">
              <div className="rounded-lg bg-fuchsia-500/20 p-2 text-fuchsia-400">
                <BarChart3 className="h-5 w-5" />
              </div>
              <div>
                <h2 className="text-base font-semibold text-slate-200">Feature Heatmap</h2>
                <p className="text-xs text-slate-400">Hourly engagement by feature</p>
              </div>
            </div>
            <div className="h-[320px] w-full">
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={heatmapBars} margin={{ top: 10, right: 10, left: -20, bottom: 0 }}>
                  <CartesianGrid strokeDasharray="3 3" stroke="rgba(255,255,255,0.05)" vertical={false} />
                  <XAxis
                    dataKey="hour"
                    stroke="#64748b"
                    fontSize={11}
                    tickLine={false}
                    axisLine={false}
                    tickFormatter={(val) => `${val}:00`}
                  />
                  <YAxis stroke="#64748b" fontSize={11} tickLine={false} axisLine={false} />
                  <Tooltip content={(props) => <CustomTooltip {...props} />} cursor={{ fill: "rgba(255,255,255,0.05)" }} />
                  <Legend
                    wrapperStyle={{ paddingTop: '20px', fontSize: '12px' }}
                    iconType="circle"
                  />
                  {heatmapKeys.map((k, i) => (
                    <Bar
                      key={k}
                      dataKey={k}
                      stackId="a"
                      radius={[i === heatmapKeys.length - 1 ? 4 : 0, i === heatmapKeys.length - 1 ? 4 : 0, i === 0 ? 4 : 0, i === 0 ? 4 : 0]}
                      fill={[
                        "#38bdf8", // Sky
                        "#c084fc", // Purple
                        "#34d399", // Emerald
                        "#fbbf24", // Amber
                        "#fb7185", // Rose
                        "#2dd4bf", // Teal
                        "#f472b6", // Pink
                        "#818cf8", // Indigo
                      ][i % 8]}
                      barSize={16}
                    />
                  ))}
                </BarChart>
              </ResponsiveContainer>
            </div>
          </motion.section>
        </motion.div>
      </main>
    </div>
  );
}
