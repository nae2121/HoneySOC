import SeverityBadge from "@/components/SeverityBadge";
import { getRules } from "@/lib/api";

export default async function RulesPage() {
  const rules = await getRules();

  return (
    <div className="grid gap-6">
      <div>
        <h1 className="text-2xl font-semibold text-zinc-50">Detection Rules</h1>
        <p className="mt-1 text-sm text-zinc-500">Rule-based detections mapped to MITRE ATT&CK</p>
      </div>

      <div className="panel overflow-hidden">
        <div className="overflow-x-auto">
          <table className="min-w-full border-collapse">
            <thead className="table-head">
              <tr>
                <th className="px-4 py-3">rule_id</th>
                <th className="px-4 py-3">title</th>
                <th className="px-4 py-3">description</th>
                <th className="px-4 py-3">severity</th>
                <th className="px-4 py-3">MITRE tactic</th>
                <th className="px-4 py-3">MITRE technique</th>
                <th className="px-4 py-3">condition</th>
              </tr>
            </thead>
            <tbody>
              {rules.map((rule) => (
                <tr key={rule.rule_id} className="transition hover:bg-zinc-900/80">
                  <td className="table-cell font-mono text-cyber">{rule.rule_id}</td>
                  <td className="table-cell min-w-64 font-medium text-zinc-50">{rule.title}</td>
                  <td className="table-cell min-w-80 text-zinc-300">{rule.description}</td>
                  <td className="table-cell"><SeverityBadge value={rule.severity} /></td>
                  <td className="table-cell min-w-44 text-zinc-300">{rule.mitre_tactic}</td>
                  <td className="table-cell min-w-56 text-zinc-300">
                    {rule.mitre_technique_id} {rule.mitre_technique_name}
                  </td>
                  <td className="table-cell min-w-80 font-mono text-zinc-400">{rule.condition}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
