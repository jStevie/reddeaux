"use client";

import { Activity, Database, Server } from "lucide-react";
import { useCallback, useEffect, useState } from "react";

import { Button } from "@/components/ui/button";

type SystemStatus = {
  environment: string;
  database: string;
  cache: string;
  databaseReady: boolean;
  cacheReady: boolean;
  checkedAt: string;
};

export function SystemStatusPanel() {
  const [status, setStatus] = useState<SystemStatus | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  const refresh = useCallback(async () => {
    setLoading(true);
    try {
      const response = await fetch("/api/v1/system/status", { cache: "no-store" });
      if (!response.ok) {
        throw new Error(`API returned ${response.status}`);
      }
      setStatus((await response.json()) as SystemStatus);
      setError(null);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Unable to reach API");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  return (
    <section className="rounded-xl border border-border bg-card p-6 shadow-sm">
      <div className="flex items-center justify-between gap-4">
        <div>
          <p className="text-sm font-medium text-slate-500">Runtime status</p>
          <h2 className="mt-1 text-xl font-semibold">Connected services</h2>
        </div>
        <Button onClick={() => void refresh()} disabled={loading} variant="outline" size="sm">
          <Activity className="mr-2 h-4 w-4" />
          {loading ? "Checking" : "Refresh"}
        </Button>
      </div>
      {error ? (
        <div className="mt-6 rounded-lg border border-red-200 bg-red-50 p-4 text-sm text-red-700">{error}</div>
      ) : (
        <div className="mt-6 grid gap-4 sm:grid-cols-3">
          <StatusCard icon={<Server />} label="Environment" value={status?.environment ?? "…"} />
          <StatusCard
            icon={<Database />}
            label="Database"
            value={status?.database ?? "…"}
            healthy={status?.databaseReady}
          />
          <StatusCard icon={<Activity />} label="Cache" value={status?.cache ?? "…"} healthy={status?.cacheReady} />
        </div>
      )}
    </section>
  );
}

function StatusCard({
  icon,
  label,
  value,
  healthy = true,
}: {
  icon: React.ReactNode;
  label: string;
  value: string;
  healthy?: boolean;
}) {
  return (
    <div className="rounded-lg bg-muted p-4">
      <div className="flex items-center gap-2 text-slate-500">
        {icon}
        <span className="text-xs font-semibold uppercase tracking-wider">{label}</span>
        <span className={`ml-auto h-2.5 w-2.5 rounded-full ${healthy ? "bg-emerald-500" : "bg-red-500"}`} />
      </div>
      <p className="mt-3 font-mono text-sm font-semibold">{value}</p>
    </div>
  );
}
