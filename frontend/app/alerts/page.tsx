import { Search } from "lucide-react";

import AlertTable from "@/components/AlertTable";
import { getAlerts } from "@/lib/api";

type PageProps = {
  searchParams?: Promise<Record<string, string | string[] | undefined>>;
};

export default async function AlertsPage({ searchParams }: PageProps) {
  const resolvedSearchParams = searchParams ? await searchParams : {};
  const alerts = await getAlerts({ ...resolvedSearchParams, limit: "100" });

  return (
    <div className="grid gap-6">
      <div>
        <h1 className="text-2xl font-semibold text-zinc-50">Alerts</h1>
        <p className="mt-1 text-sm text-zinc-500">Rule detections and investigation status</p>
      </div>
      <FilterForm searchParams={resolvedSearchParams} />
      <AlertTable alerts={alerts} />
    </div>
  );
}

function FilterForm({ searchParams }: { searchParams: Record<string, string | string[] | undefined> }) {
  return (
    <form className="panel grid gap-3 p-4 md:grid-cols-[repeat(4,minmax(0,1fr))_auto]" action="/alerts">
      <label className="grid gap-1">
        <span className="label">severity</span>
        <select name="severity" defaultValue={stringValue(searchParams?.severity)} className="field">
          <option value="">Any</option>
          <option value="low">low</option>
          <option value="medium">medium</option>
          <option value="high">high</option>
          <option value="critical">critical</option>
        </select>
      </label>
      <label className="grid gap-1">
        <span className="label">status</span>
        <select name="status" defaultValue={stringValue(searchParams?.status)} className="field">
          <option value="">Any</option>
          <option value="open">open</option>
          <option value="investigating">investigating</option>
          <option value="closed">closed</option>
          <option value="false_positive">false_positive</option>
        </select>
      </label>
      <label className="grid gap-1">
        <span className="label">src_ip</span>
        <input name="src_ip" defaultValue={stringValue(searchParams?.src_ip)} className="field" placeholder="198.51.100.25" />
      </label>
      <label className="grid gap-1">
        <span className="label">rule_id</span>
        <input name="rule_id" defaultValue={stringValue(searchParams?.rule_id)} className="field" placeholder="ssh-bruteforce-001" />
      </label>
      <button
        type="submit"
        className="mt-5 inline-flex h-10 items-center justify-center gap-2 rounded-md border border-cyber/40 bg-cyber/10 px-4 text-sm font-semibold text-cyber transition hover:bg-cyber/15"
      >
        <Search size={16} aria-hidden />
        Search
      </button>
    </form>
  );
}

function stringValue(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] || "" : value || "";
}
