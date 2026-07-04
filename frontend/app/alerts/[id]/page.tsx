import Link from "next/link";

import AlertStatusActions from "@/components/AlertStatusActions";
import SeverityBadge from "@/components/SeverityBadge";
import Timeline from "@/components/Timeline";
import { getAlert } from "@/lib/api";
import { formatDateTime } from "@/lib/format";

type PageProps = {
  params: Promise<{
    id: string;
  }>;
};

export default async function AlertDetailPage({ params }: PageProps) {
  const { id } = await params;
  const alert = await getAlert(id);

  return (
    <div className="grid gap-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <Link href="/alerts" className="text-sm text-cyber hover:text-cyber/80">
            Alerts
          </Link>
          <h1 className="mt-2 text-2xl font-semibold text-zinc-50">{alert.title}</h1>
        </div>
        <div className="flex flex-wrap gap-2">
          <SeverityBadge value={alert.severity} />
          <SeverityBadge value={alert.status} kind="status" />
        </div>
      </div>

      <section className="grid gap-4 xl:grid-cols-[minmax(0,1fr)_420px]">
        <div className="panel p-4">
          <div className="mb-4">
            <div className="label">summary</div>
            <p className="mt-2 text-base leading-7 text-zinc-200">{alert.summary || alert.description || "-"}</p>
          </div>
          <div className="grid gap-3 md:grid-cols-2">
            <Field label="severity" value={alert.severity} />
            <Field label="status" value={alert.status} />
            <Field label="rule_id" value={alert.rule_id} mono />
            <Field label="src_ip" value={alert.src_ip || "-"} mono />
            <Field label="event_count" value={String(alert.event_count)} />
            <Field label="first_seen" value={formatDateTime(alert.first_seen)} mono />
            <Field label="last_seen" value={formatDateTime(alert.last_seen)} mono />
            <Field label="MITRE tactic" value={alert.mitre_tactic || "-"} />
            <Field
              label="MITRE technique"
              value={alert.mitre_technique_id ? `${alert.mitre_technique_id} ${alert.mitre_technique_name || ""}` : "-"}
            />
          </div>
        </div>

        <div className="panel p-4">
          <div className="mb-4">
            <div className="label">status control</div>
            <h2 className="mt-1 text-lg font-semibold text-zinc-50">Investigation State</h2>
          </div>
          <AlertStatusActions alertID={alert.id} currentStatus={alert.status} />
          <div className="mt-5 grid gap-3 text-sm text-zinc-400">
            <div className="rounded-md border border-line bg-zinc-950 p-3">
              <span className="text-zinc-500">created</span>
              <div className="mt-1 font-mono text-zinc-300">{formatDateTime(alert.created_at)}</div>
            </div>
            <div className="rounded-md border border-line bg-zinc-950 p-3">
              <span className="text-zinc-500">updated</span>
              <div className="mt-1 font-mono text-zinc-300">{formatDateTime(alert.updated_at)}</div>
            </div>
          </div>
        </div>
      </section>

      <Timeline events={alert.events || []} />
    </div>
  );
}

function Field({ label, value, mono }: { label: string; value: string; mono?: boolean }) {
  return (
    <div className="rounded-md border border-line bg-zinc-950 p-3">
      <div className="label">{label}</div>
      <div className={mono ? "mt-1 break-words font-mono text-sm text-zinc-200" : "mt-1 break-words text-sm text-zinc-200"}>
        {value}
      </div>
    </div>
  );
}
