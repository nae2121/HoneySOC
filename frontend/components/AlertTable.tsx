import Link from "next/link";

import type { Alert } from "@/lib/api";
import { formatDateTime } from "@/lib/format";
import SeverityBadge from "./SeverityBadge";

type AlertTableProps = {
  alerts: Alert[];
};

export default function AlertTable({ alerts }: AlertTableProps) {
  return (
    <div className="panel overflow-hidden">
      <div className="overflow-x-auto">
        <table className="min-w-full border-collapse">
          <thead className="table-head">
            <tr>
              <th className="px-4 py-3">severity</th>
              <th className="px-4 py-3">status</th>
              <th className="px-4 py-3">title</th>
              <th className="px-4 py-3">src_ip</th>
              <th className="px-4 py-3">event_count</th>
              <th className="px-4 py-3">first_seen</th>
              <th className="px-4 py-3">last_seen</th>
              <th className="px-4 py-3">MITRE technique</th>
              <th className="px-4 py-3">rule_id</th>
            </tr>
          </thead>
          <tbody>
            {alerts.map((alert) => (
              <tr key={alert.id} className="transition hover:bg-zinc-900/80">
                <td className="table-cell"><SeverityBadge value={alert.severity} /></td>
                <td className="table-cell"><SeverityBadge value={alert.status} kind="status" /></td>
                <td className="table-cell min-w-72">
                  <Link href={`/alerts/${alert.id}`} className="font-medium text-zinc-50 hover:text-cyber">
                    {alert.title}
                  </Link>
                </td>
                <td className="table-cell font-mono text-zinc-200">{alert.src_ip || "-"}</td>
                <td className="table-cell text-zinc-200">{alert.event_count}</td>
                <td className="table-cell whitespace-nowrap text-zinc-300">{formatDateTime(alert.first_seen)}</td>
                <td className="table-cell whitespace-nowrap text-zinc-300">{formatDateTime(alert.last_seen)}</td>
                <td className="table-cell min-w-48 text-zinc-300">
                  {alert.mitre_technique_id ? `${alert.mitre_technique_id} ${alert.mitre_technique_name || ""}` : "-"}
                </td>
                <td className="table-cell font-mono text-zinc-400">{alert.rule_id}</td>
              </tr>
            ))}
            {alerts.length === 0 ? (
              <tr>
                <td className="px-4 py-8 text-center text-sm text-zinc-500" colSpan={9}>
                  No alerts
                </td>
              </tr>
            ) : null}
          </tbody>
        </table>
      </div>
    </div>
  );
}
