"use client";

import clsx from "clsx";
import { AlertTriangle, Gauge, ListFilter, Radar } from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";

const navItems = [
  { href: "/dashboard", label: "Dashboard", icon: Gauge },
  { href: "/events", label: "Events", icon: ListFilter },
  { href: "/alerts", label: "Alerts", icon: AlertTriangle },
  { href: "/rules", label: "Detection Rules", icon: Radar }
];

export default function Sidebar() {
  const pathname = usePathname();

  return (
    <aside className="flex w-full flex-col border-b border-line bg-surface px-4 py-5 md:min-h-screen md:w-64 md:border-b-0 md:border-r">
      <Link href="/dashboard" className="mb-8 flex items-center gap-3 px-2">
        <div className="grid h-10 w-10 place-items-center rounded-lg border border-cyber/40 bg-cyber/10 text-cyber">
          <Radar size={20} aria-hidden />
        </div>
        <div>
          <div className="text-sm font-semibold uppercase tracking-normal text-zinc-500">Mini SOC</div>
          <div className="text-lg font-semibold text-zinc-50">Platform</div>
        </div>
      </Link>

      <nav className="grid gap-1">
        {navItems.map((item) => {
          const Icon = item.icon;
          const active = pathname === item.href || pathname.startsWith(`${item.href}/`);
          return (
            <Link
              key={item.href}
              href={item.href}
              className={clsx(
                "flex h-11 items-center gap-3 rounded-md px-3 text-sm font-medium transition",
                active
                  ? "border border-cyber/30 bg-cyber/10 text-cyber"
                  : "text-zinc-400 hover:bg-zinc-900 hover:text-zinc-100"
              )}
            >
              <Icon size={18} aria-hidden />
              {item.label}
            </Link>
          );
        })}
      </nav>
    </aside>
  );
}
