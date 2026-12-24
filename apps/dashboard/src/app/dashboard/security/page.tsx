"use client";

import { useCallback, useEffect, useState } from "react";

import { useAuth } from "@/hooks/useAuth";
import { Card } from "@/components/ui/Card";
import { api } from "@/lib/api";

interface AuditEntry {
  id: string;
  user_id: string | null;
  team_id: string | null;
  action: string;
  resource: string;
  metadata: Record<string, unknown>;
  created_at: string;
}

export default function SecurityPage() {
  const { teamId } = useAuth();
  const [entries, setEntries] = useState<AuditEntry[]>([]);
  const [loading, setLoading] = useState(true);

  const refresh = useCallback(async () => {
    if (!teamId) return;
    setLoading(true);
    try {
      const data = await api.get<AuditEntry[]>(`/api/v1/security/audit-logs?team_id=${teamId}`);
      setEntries(data || []);
    } finally {
      setLoading(false);
    }
  }, [teamId]);

  useEffect(() => {
    refresh();
  }, [refresh]);

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Security</h1>
          <p className="page-subtitle">Audit log of actions taken across your team.</p>
        </div>
      </div>

      <Card>
        {loading ? (
          <p className="empty-state">Loading...</p>
        ) : entries.length === 0 ? (
          <p className="empty-state">No audit activity recorded yet.</p>
        ) : (
          <div className="table-wrap">
            <table className="table">
              <thead>
                <tr>
                  <th>Action</th>
                  <th>Resource</th>
                  <th>When</th>
                </tr>
              </thead>
              <tbody>
                {entries.map((e) => (
                  <tr key={e.id}>
                    <td>{e.action}</td>
                    <td className="table-mono">{e.resource}</td>
                    <td>{new Date(e.created_at).toLocaleString()}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>
    </div>
  );
}
