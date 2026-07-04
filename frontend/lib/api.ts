export type SecurityEvent = {
  id: number;
  timestamp: string;
  source: string;
  sensor_name?: string;
  event_type: string;
  src_ip?: string;
  dst_ip?: string;
  username?: string;
  password?: string;
  command?: string;
  url?: string;
  user_agent?: string;
  status_code?: number;
  session_id?: string;
  raw: unknown;
  created_at: string;
};

export type Alert = {
  id: number;
  title: string;
  description?: string;
  severity: "low" | "medium" | "high" | "critical";
  status: "open" | "investigating" | "closed" | "false_positive";
  rule_id: string;
  src_ip?: string;
  event_count: number;
  first_seen?: string;
  last_seen?: string;
  mitre_tactic?: string;
  mitre_technique_id?: string;
  mitre_technique_name?: string;
  summary?: string;
  created_at: string;
  updated_at: string;
  events?: SecurityEvent[];
};

export type Rule = {
  rule_id: string;
  title: string;
  description: string;
  severity: Alert["severity"];
  mitre_tactic: string;
  mitre_technique_id: string;
  mitre_technique_name: string;
  condition: string;
};

export type KeyCount = {
  key: string;
  count: number;
};

export type DashboardSummary = {
  total_events_today: number;
  total_alerts_today: number;
  open_alerts: number;
  critical_alerts: number;
  high_alerts: number;
  top_src_ips: KeyCount[];
  top_usernames: KeyCount[];
  recent_alerts: Alert[];
  event_count_by_type: KeyCount[];
  alert_count_by_severity: KeyCount[];
};

type QueryValue = string | string[] | undefined;
type QueryParams = Record<string, QueryValue>;

const browserBaseURL = process.env.NEXT_PUBLIC_API_BASE_URL || "http://localhost:8080";
const serverBaseURL = process.env.BACKEND_INTERNAL_URL || browserBaseURL;

export function apiBaseURL() {
  return typeof window === "undefined" ? serverBaseURL : browserBaseURL;
}

export async function apiFetch<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${apiBaseURL()}${path}`, {
    ...init,
    cache: "no-store",
    headers: {
      "Content-Type": "application/json",
      ...((init?.headers || {}) as Record<string, string>)
    }
  });

  if (!response.ok) {
    let message = `${response.status} ${response.statusText}`;
    try {
      const body = (await response.json()) as { error?: string };
      if (body.error) {
        message = body.error;
      }
    } catch {
      // Keep the HTTP status when the API does not return JSON.
    }
    throw new Error(message);
  }

  return response.json() as Promise<T>;
}

export function queryString(params: QueryParams) {
  const search = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    const normalized = Array.isArray(value) ? value[0] : value;
    if (normalized) {
      search.set(key, normalized);
    }
  });
  return search.toString() ? `?${search.toString()}` : "";
}

export async function getDashboardSummary() {
  return apiFetch<DashboardSummary>("/api/dashboard/summary");
}

export async function getEvents(params: QueryParams) {
  const data = await apiFetch<{ events: SecurityEvent[] }>(`/api/events${queryString(params)}`);
  return data.events;
}

export async function getAlerts(params: QueryParams) {
  const data = await apiFetch<{ alerts: Alert[] }>(`/api/alerts${queryString(params)}`);
  return data.alerts;
}

export async function getAlert(id: string) {
  return apiFetch<Alert>(`/api/alerts/${id}`);
}

export async function updateAlertStatus(id: number, status: Alert["status"]) {
  return apiFetch<Alert>(`/api/alerts/${id}/status`, {
    method: "PATCH",
    body: JSON.stringify({ status })
  });
}

export async function getRules() {
  const data = await apiFetch<{ rules: Rule[] }>("/api/rules");
  return data.rules;
}
