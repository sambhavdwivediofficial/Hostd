"use client";

import { useCallback, useEffect, useState } from "react";

import { useAuth } from "@/hooks/useAuth";
import { useDeployments } from "@/hooks/useDeployments";
import { Card } from "@/components/ui/Card";
import { api } from "@/lib/api";

interface BackupRecord {
  id: string;
  deployment_id: string;
  s3_key: string;
  size_bytes: number;
  status: string;
  created_at: string;
}

export default function BackupsPage() {
  const { teamId } = useAuth();
  const { deployments } = useDeployments(teamId);
  const [deploymentId, setDeploymentId] = useState("");
  const [backups, setBackups] = useState<BackupRecord[]>([]);
  const [loading, setLoading] = useState(false);

  const refresh = useCallback(async () => {
    if (!deploymentId) return;
    setLoading(true);
    try {
      const data = await api.get<BackupRecord[]>(`/api/v1/deployments/${deploymentId}/backups`);
      setBackups(data || []);
    } finally {
      setLoading(false);
    }
  }, [deploymentId]);

  useEffect(() => {
    refresh();
  }, [refresh]);

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Backups</h1>
          <p className="page-subtitle">Snapshots of a deployment stored in S3-compatible storage.</p>
        </div>
      </div>

      <Card>
        <label className="field" style={{ maxWidth: 360 }}>
          <span>Deployment</span>
          <select value={deploymentId} onChange={(e) => setDeploymentId(e.target.value)}>
            <option value="">Select a deployment</option>
            {deployments.map((d) => (
              <option key={d.id} value={d.id}>
                {d.repo_url}
              </option>
            ))}
          </select>
        </label>

        {!deploymentId ? (
          <p className="empty-state">Pick a deployment to see its backups.</p>
        ) : loading ? (
          <p className="empty-state">Loading...</p>
        ) : backups.length === 0 ? (
          <p className="empty-state">
            No backups yet. Scheduled backups aren&apos;t wired up on the agent side yet.
          </p>
        ) : (
          <div className="table-wrap">
            <table className="table">
              <thead>
                <tr>
                  <th>Key</th>
                  <th>Size</th>
                  <th>Status</th>
                  <th>Created</th>
                </tr>
              </thead>
              <tbody>
                {backups.map((b) => (
                  <tr key={b.id}>
                    <td className="table-mono">{b.s3_key}</td>
                    <td>{(b.size_bytes / 1024).toFixed(1)} KB</td>
                    <td>
                      <span className={`badge badge-${b.status}`}>{b.status}</span>
                    </td>
                    <td>{new Date(b.created_at).toLocaleString()}</td>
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
