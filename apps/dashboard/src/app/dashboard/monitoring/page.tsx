"use client";

import { useCallback, useEffect, useState } from "react";

import { useAuth } from "@/hooks/useAuth";
import { useServers } from "@/hooks/useServers";
import { Card } from "@/components/ui/Card";
import { MetricsChart } from "@/components/monitoring/MetricsChart";
import { api, ApiError } from "@/lib/api";

interface Snapshot {
  cpu_percent: number;
  memory_percent: number;
  disk_percent: number;
  uptime_seconds: number;
  collected_at: string;
}

export default function MonitoringPage() {
  const { teamId } = useAuth();
  const { servers } = useServers(teamId);
  const [serverId, setServerId] = useState("");
  const [snapshot, setSnapshot] = useState<Snapshot | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  const refresh = useCallback(async () => {
    if (!serverId) return;
    setLoading(true);
    try {
      const data = await api.get<Snapshot>(`/api/v1/servers/${serverId}/metrics`);
      setSnapshot(data);
      setError("");
    } catch (err) {
      setSnapshot(null);
      setError(err instanceof ApiError ? err.message : "server is not reachable yet");
    } finally {
      setLoading(false);
    }
  }, [serverId]);

  useEffect(() => {
    refresh();
    const interval = setInterval(refresh, 10000);
    return () => clearInterval(interval);
  }, [refresh]);

  const uptimeHours = snapshot ? Math.floor(snapshot.uptime_seconds / 3600) : 0;

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Monitoring</h1>
          <p className="page-subtitle">Live resource usage, refreshed every 10 seconds.</p>
        </div>
      </div>

      <Card>
        <label className="field" style={{ maxWidth: 360 }}>
          <span>Server</span>
          <select value={serverId} onChange={(e) => setServerId(e.target.value)}>
            <option value="">Select a server</option>
            {servers.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </select>
        </label>

        {!serverId ? (
          <p className="empty-state">Pick a server to see its metrics.</p>
        ) : loading && !snapshot ? (
          <p className="empty-state">Loading...</p>
        ) : snapshot ? (
          <div>
            <MetricsChart label="CPU" percent={snapshot.cpu_percent} />
            <MetricsChart label="Memory" percent={snapshot.memory_percent} />
            <MetricsChart label="Disk" percent={snapshot.disk_percent} />
            <p className="stat-sub">Uptime: {uptimeHours} hours</p>
          </div>
        ) : (
          <p className="empty-state">{error || "No metrics available yet."}</p>
        )}
      </Card>
    </div>
  );
}
