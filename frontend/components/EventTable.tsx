"use client";

import { useMemo, useState } from "react";

import type { SecurityEvent } from "@/lib/api";
import { formatDateTime } from "@/lib/format";
import RawJsonViewer from "./RawJsonViewer";

type EventTableProps = {
  events: SecurityEvent[];
};

export default function EventTable({ events }: EventTableProps) {
  const [selectedID, setSelectedID] = useState<number | null>(events[0]?.id ?? null);
  const selected = useMemo(
    () => events.find((event) => event.id === selectedID) ?? events[0],
    [events, selectedID]
  );

  return (
    <div className="grid gap-4 xl:grid-cols-[minmax(0,1fr)_420px]">
      <div className="panel overflow-hidden">
        <div className="overflow-x-auto">
          <table className="min-w-full border-collapse">
            <thead className="table-head">
              <tr>
                <th className="px-4 py-3">timestamp</th>
                <th className="px-4 py-3">source</th>
                <th className="px-4 py-3">event_type</th>
                <th className="px-4 py-3">src_ip</th>
                <th className="px-4 py-3">username</th>
                <th className="px-4 py-3">command</th>
                <th className="px-4 py-3">session_id</th>
              </tr>
            </thead>
            <tbody>
              {events.map((event) => (
                <tr
                  key={event.id}
                  onClick={() => setSelectedID(event.id)}
                  className="cursor-pointer transition hover:bg-zinc-900/80"
                >
                  <td className="table-cell whitespace-nowrap text-zinc-300">{formatDateTime(event.timestamp)}</td>
                  <td className="table-cell text-zinc-200">{event.source}</td>
                  <td className="table-cell font-mono text-cyber">{event.event_type}</td>
                  <td className="table-cell font-mono text-zinc-200">{event.src_ip || "-"}</td>
                  <td className="table-cell text-zinc-200">{event.username || "-"}</td>
                  <td className="table-cell max-w-72 truncate font-mono text-zinc-300">{event.command || "-"}</td>
                  <td className="table-cell font-mono text-zinc-400">{event.session_id || "-"}</td>
                </tr>
              ))}
              {events.length === 0 ? (
                <tr>
                  <td className="px-4 py-8 text-center text-sm text-zinc-500" colSpan={7}>
                    No events
                  </td>
                </tr>
              ) : null}
            </tbody>
          </table>
        </div>
      </div>

      <div className="panel p-4">
        <div className="mb-3 flex items-center justify-between gap-3">
          <div>
            <div className="label">raw json</div>
            <div className="mt-1 font-mono text-sm text-zinc-300">{selected ? `event #${selected.id}` : "-"}</div>
          </div>
        </div>
        {selected ? <RawJsonViewer value={selected.raw} /> : <div className="text-sm text-zinc-500">No event selected</div>}
      </div>
    </div>
  );
}
