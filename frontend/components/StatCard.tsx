import type { LucideIcon } from "lucide-react";

type StatCardProps = {
  label: string;
  value: number | string;
  icon: LucideIcon;
  tone?: "green" | "amber" | "red" | "blue";
};

const toneClasses = {
  green: "border-cyber/30 bg-cyber/10 text-cyber",
  amber: "border-signal/30 bg-signal/10 text-signal",
  red: "border-danger/30 bg-danger/10 text-danger",
  blue: "border-cobalt/30 bg-cobalt/10 text-cobalt"
};

export default function StatCard({ label, value, icon: Icon, tone = "green" }: StatCardProps) {
  return (
    <div className="panel p-4">
      <div className="flex items-start justify-between gap-3">
        <div>
          <div className="label">{label}</div>
          <div className="mt-3 text-3xl font-semibold text-zinc-50">{value}</div>
        </div>
        <div className={`grid h-10 w-10 shrink-0 place-items-center rounded-md border ${toneClasses[tone]}`}>
          <Icon size={19} aria-hidden />
        </div>
      </div>
    </div>
  );
}
