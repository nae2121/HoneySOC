"use client";

import clsx from "clsx";
import { CheckCircle2, Eye, ShieldQuestion, XCircle, type LucideIcon } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";

import type { Alert } from "@/lib/api";
import { updateAlertStatus } from "@/lib/api";

type AlertStatusActionsProps = {
  alertID: number;
  currentStatus: Alert["status"];
};

const statuses: Array<{ value: Alert["status"]; label: string; icon: LucideIcon }> = [
  { value: "open", label: "Open", icon: ShieldQuestion },
  { value: "investigating", label: "Investigating", icon: Eye },
  { value: "closed", label: "Closed", icon: CheckCircle2 },
  { value: "false_positive", label: "False Positive", icon: XCircle }
];

export default function AlertStatusActions({ alertID, currentStatus }: AlertStatusActionsProps) {
  const router = useRouter();
  const [pending, setPending] = useState<Alert["status"] | null>(null);

  async function changeStatus(status: Alert["status"]) {
    setPending(status);
    try {
      await updateAlertStatus(alertID, status);
      router.refresh();
    } finally {
      setPending(null);
    }
  }

  return (
    <div className="flex flex-wrap gap-2">
      {statuses.map((status) => {
        const Icon = status.icon;
        const active = currentStatus === status.value;
        return (
          <button
            key={status.value}
            type="button"
            onClick={() => changeStatus(status.value)}
            disabled={pending !== null || active}
            className={clsx(
              "inline-flex h-10 items-center gap-2 rounded-md border px-3 text-sm font-medium transition disabled:cursor-not-allowed disabled:opacity-60",
              active
                ? "border-cyber/40 bg-cyber/15 text-cyber"
                : "border-line bg-zinc-950 text-zinc-300 hover:border-cyber/50 hover:text-cyber"
            )}
            title={`Set status to ${status.label}`}
          >
            <Icon size={16} aria-hidden />
            {pending === status.value ? "Updating" : status.label}
          </button>
        );
      })}
    </div>
  );
}
