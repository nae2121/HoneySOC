import type { SecurityEvent } from "@/lib/api";
import { formatDateTime } from "@/lib/format";
import RawJsonViewer from "./RawJsonViewer";

type TimelineProps = {
  events: SecurityEvent[];
};

export default function Timeline({ events }: TimelineProps) {
  return (
    <div className="panel p-4">
      <div className="mb-4 flex items-center justify-between">
        <div>
          <div className="label">timeline</div>
          <h2 className="mt-1 text-lg font-semibold text-zinc-50">Related Events</h2>
        </div>
        <div className="text-sm text-zinc-500">{events.length} events</div>
      </div>
      <div className="grid gap-4">
        {events.map((event) => (
          <div key={event.id} className="grid gap-3 border-l-2 border-cyber/40 pl-4">
            <div className="flex flex-wrap items-center gap-2 text-sm">
              <span className="font-mono text-cyber">{formatDateTime(event.timestamp)}</span>
              <span className="rounded-md border border-line bg-zinc-950 px-2 py-1 font-mono text-xs text-zinc-300">
                {event.event_type}
              </span>
              <span className="font-mono text-zinc-400">{event.src_ip || "-"}</span>
              {event.username ? <span className="text-zinc-300">{event.username}</span> : null}
            </div>
            {event.command || event.url ? (
              <div className="rounded-md border border-line bg-zinc-950 px-3 py-2 font-mono text-sm text-zinc-300">
                {event.command || event.url}
              </div>
            ) : null}
            <RawJsonViewer value={event.raw} />
          </div>
        ))}
        {events.length === 0 ? <div className="text-sm text-zinc-500">No related events</div> : null}
      </div>
    </div>
  );
}
