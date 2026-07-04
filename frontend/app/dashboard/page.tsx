import { Activity, AlertTriangle, Flame, ShieldAlert, Siren } from "lucide-react";
import Link from "next/link";

import SeverityBadge from "@/components/SeverityBadge";
import StatCard from "@/components/StatCard";
import { getDashboardSummary, type Alert, type KeyCount } from "@/lib/api";
import { formatDateTime } from "@/lib/format";

export default async function DashboardPage() {
  const summary = await getDashboardSummary();

  return (
    <div className="grid gap-6">
      <PageHeader title="Dashboard" subtitle="Security operations overview" />

      <section className="grid gap-4 md:grid-cols-2 xl:grid-cols-5">
        <StatCard label="Events Today" value={summary.total_events_today} icon={Activity} tone="green" />
        <StatCard label="Alerts Today" value={summary.total_alerts_today} icon={Siren} tone="amber" />
        <StatCard label="Open Alerts" value={summary.open_alerts} icon={ShieldAlert} tone="blue" />
        <StatCard label="Critical" value={summary.critical_alerts} icon={Flame} tone="red" />
        <StatCard label="High" value={summary.high_alerts} icon={AlertTriangle} tone="amber" />
      </section>

      <section className="grid gap-4 xl:grid-cols-3">
        <CountPanel title="Alert Severity" items={summary.alert_count_by_severity} badgeKind="severity" />
        <CountPanel title="Event Types" items={summary.event_count_by_type} />
        <CountPanel title="Top Source IPs" items={summary.top_src_ips} mono />
      </section>

      <section className="grid gap-4 xl:grid-cols-[360px_minmax(0,1fr)]">
        <CountPanel title="Top Usernames" items={summary.top_usernames} mono />
        <RecentAlerts alerts={summary.recent_alerts} />
      </section>
    </div>
  );
}

function PageHeader({ title, subtitle }: { title: string; subtitle: string }) {
  return (
    <div className="flex flex-wrap items-end justify-between gap-3">
      <div>
        <h1 className="text-2xl font-semibold text-zinc-50">{title}</h1>
        <p className="mt-1 text-sm text-zinc-500">{subtitle}</p>
      </div>
      <div className="rounded-md border border-cyber/30 bg-cyber/10 px-3 py-2 font-mono text-xs text-cyber">
        live API
      </div>
    </div>
  );
}

function CountPanel({
  title,
  items,
  mono,
  badgeKind
}: {
  title: string;
  items: KeyCount[];
  mono?: boolean;
  badgeKind?: "severity";
}) {
  const max = Math.max(...items.map((item) => item.count), 1);
  return (
    <div className="panel p-4">
      <div className="mb-4 flex items-center justify-between">
        <h2 className="text-base font-semibold text-zinc-50">{title}</h2>
        <span className="text-xs text-zinc-500">{items.length}</span>
      </div>
      <div className="grid gap-3">
        {items.map((item) => (
          <div key={item.key} className="grid gap-2">
            <div className="flex items-center justify-between gap-3 text-sm">
              {badgeKind ? (
                <SeverityBadge value={item.key} />
              ) : (
                <span className={mono ? "font-mono text-zinc-200" : "text-zinc-200"}>{item.key}</span>
              )}
              <span className="font-mono text-zinc-400">{item.count}</span>
            </div>
            <div className="h-2 overflow-hidden rounded-full bg-zinc-900">
              <div className="h-full rounded-full bg-cyber" style={{ width: `${(item.count / max) * 100}%` }} />
            </div>
          </div>
        ))}
        {items.length === 0 ? <div className="text-sm text-zinc-500">No data</div> : null}
      </div>
    </div>
  );
}

function RecentAlerts({ alerts }: { alerts: Alert[] }) {
  return (
    <div className="panel overflow-hidden">
      <div className="border-b border-line px-4 py-3">
        <h2 className="text-base font-semibold text-zinc-50">Recent Alerts</h2>
      </div>
      <div className="divide-y divide-line">
        {alerts.map((alert) => (
          <Link key={alert.id} href={`/alerts/${alert.id}`} className="grid gap-2 px-4 py-3 transition hover:bg-zinc-900/80">
            <div className="flex flex-wrap items-center gap-2">
              <SeverityBadge value={alert.severity} />
              <SeverityBadge value={alert.status} kind="status" />
              <span className="font-medium text-zinc-50">{alert.title}</span>
            </div>
            <div className="flex flex-wrap gap-3 text-xs text-zinc-500">
              <span className="font-mono">{alert.src_ip || "-"}</span>
              <span>{alert.event_count} events</span>
              <span>{formatDateTime(alert.last_seen)}</span>
              <span className="font-mono">{alert.rule_id}</span>
            </div>
          </Link>
        ))}
        {alerts.length === 0 ? <div className="px-4 py-8 text-center text-sm text-zinc-500">No alerts</div> : null}
      </div>
    </div>
  );
}
