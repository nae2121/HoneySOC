import { Filter, Search } from "lucide-react";

import EventTable from "@/components/EventTable";
import { getEvents } from "@/lib/api";

type PageProps = {
  searchParams?: Promise<Record<string, string | string[] | undefined>>;
};

export default async function EventsPage({ searchParams }: PageProps) {
  const resolvedSearchParams = searchParams ? await searchParams : {};
  const events = await getEvents({ ...resolvedSearchParams, limit: "100" });

  return (
    <div className="grid gap-6">
      <PageHeader />
      <FilterForm searchParams={resolvedSearchParams} />
      <EventTable events={events} />
    </div>
  );
}

function PageHeader() {
  return (
    <div>
      <h1 className="text-2xl font-semibold text-zinc-50">Events</h1>
      <p className="mt-1 text-sm text-zinc-500">Normalized honeypot and server security events</p>
    </div>
  );
}

function FilterForm({ searchParams }: { searchParams: Record<string, string | string[] | undefined> }) {
  return (
    <form className="panel grid gap-3 p-4 md:grid-cols-[repeat(4,minmax(0,1fr))_auto]" action="/events">
      <label className="grid gap-1">
        <span className="label">event_type</span>
        <select name="event_type" defaultValue={stringValue(searchParams?.event_type)} className="field">
          <option value="">Any</option>
          <option value="ssh_login_failed">ssh_login_failed</option>
          <option value="ssh_login_success">ssh_login_success</option>
          <option value="ssh_command">ssh_command</option>
          <option value="http_request">http_request</option>
          <option value="web_attack_attempt">web_attack_attempt</option>
        </select>
      </label>
      <label className="grid gap-1">
        <span className="label">src_ip</span>
        <input name="src_ip" defaultValue={stringValue(searchParams?.src_ip)} className="field" placeholder="203.0.113.10" />
      </label>
      <label className="grid gap-1">
        <span className="label">username</span>
        <input name="username" defaultValue={stringValue(searchParams?.username)} className="field" placeholder="root" />
      </label>
      <label className="grid gap-1">
        <span className="label">source</span>
        <input name="source" defaultValue={stringValue(searchParams?.source)} className="field" placeholder="cowrie" />
      </label>
      <button
        type="submit"
        className="mt-5 inline-flex h-10 items-center justify-center gap-2 rounded-md border border-cyber/40 bg-cyber/10 px-4 text-sm font-semibold text-cyber transition hover:bg-cyber/15"
      >
        <Search size={16} aria-hidden />
        Search
      </button>
      <div className="hidden items-end text-zinc-600 md:flex">
        <Filter size={18} aria-hidden />
      </div>
    </form>
  );
}

function stringValue(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] || "" : value || "";
}
