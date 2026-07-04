import clsx from "clsx";

type BadgeProps = {
  value: string;
  kind?: "severity" | "status";
};

const severityClasses: Record<string, string> = {
  critical: "border-danger bg-danger/15 text-danger",
  high: "border-orange-400/50 bg-orange-400/15 text-orange-300",
  medium: "border-signal/50 bg-signal/15 text-signal",
  low: "border-cobalt/50 bg-cobalt/15 text-cobalt"
};

const statusClasses: Record<string, string> = {
  open: "border-cyber/50 bg-cyber/15 text-cyber",
  investigating: "border-signal/50 bg-signal/15 text-signal",
  closed: "border-zinc-500/50 bg-zinc-500/15 text-zinc-300",
  false_positive: "border-cobalt/50 bg-cobalt/15 text-cobalt"
};

export default function SeverityBadge({ value, kind = "severity" }: BadgeProps) {
  const classes = kind === "severity" ? severityClasses : statusClasses;
  return (
    <span
      className={clsx(
        "inline-flex min-h-6 items-center rounded-md border px-2 py-1 text-xs font-semibold uppercase tracking-normal",
        classes[value] || "border-zinc-500/50 bg-zinc-500/15 text-zinc-300"
      )}
    >
      {value.replace("_", " ")}
    </span>
  );
}
