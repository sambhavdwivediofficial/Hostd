"use client";

import { FormEvent, useCallback, useEffect, useState } from "react";

import { useAuth } from "@/hooks/useAuth";
import { useServers } from "@/hooks/useServers";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { Modal } from "@/components/ui/Modal";
import { api, ApiError } from "@/lib/api";

interface DatabaseRecord {
  id: string;
  team_id: string;
  server_id: string;
  name: string;
  engine: string;
  status: string;
  created_at: string;
}

export default function DatabasesPage() {
  const { teamId } = useAuth();
  const { servers } = useServers(teamId);
  const [databases, setDatabases] = useState<DatabaseRecord[]>([]);
  const [loading, setLoading] = useState(true);
  const [open, setOpen] = useState(false);
  const [name, setName] = useState("");
  const [engine, setEngine] = useState("postgres");
  const [serverId, setServerId] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  const refresh = useCallback(async () => {
    if (!teamId) return;
    setLoading(true);
    try {
      const data = await api.get<DatabaseRecord[]>(`/api/v1/databases?team_id=${teamId}`);
      setDatabases(data || []);
    } finally {
      setLoading(false);
    }
  }, [teamId]);

  useEffect(() => {
    refresh();
  }, [refresh]);

  async function handleCreate(e: FormEvent) {
    e.preventDefault();
    if (!teamId || !serverId) return;
    setError("");
    setSubmitting(true);
    try {
      await api.post("/api/v1/databases", { team_id: teamId, server_id: serverId, name, engine });
      setName("");
      setOpen(false);
      await refresh();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "failed to create database");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Databases</h1>
          <p className="page-subtitle">Managed Postgres, MySQL and Redis instances.</p>
        </div>
        <div className="page-actions">
          <Button onClick={() => setOpen(true)} disabled={servers.length === 0}>
            New database
          </Button>
        </div>
      </div>

      <Card>
        {loading ? (
          <p className="empty-state">Loading...</p>
        ) : databases.length === 0 ? (
          <p className="empty-state">No managed databases yet.</p>
        ) : (
          <div className="table-wrap">
            <table className="table">
              <thead>
                <tr>
                  <th>Name</th>
                  <th>Engine</th>
                  <th>Status</th>
                  <th>Created</th>
                </tr>
              </thead>
              <tbody>
                {databases.map((d) => (
                  <tr key={d.id}>
                    <td>{d.name}</td>
                    <td className="table-mono">{d.engine}</td>
                    <td>
                      <span className={`badge badge-${d.status}`}>{d.status}</span>
                    </td>
                    <td>{new Date(d.created_at).toLocaleString()}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>

      <Modal open={open} onClose={() => setOpen(false)} title="New database">
        <form onSubmit={handleCreate}>
          <label className="field">
            <span>Server</span>
            <select value={serverId} onChange={(e) => setServerId(e.target.value)} required>
              <option value="">Select a server</option>
              {servers.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name}
                </option>
              ))}
            </select>
          </label>
          <label className="field">
            <span>Name</span>
            <input value={name} onChange={(e) => setName(e.target.value)} required />
          </label>
          <label className="field">
            <span>Engine</span>
            <select value={engine} onChange={(e) => setEngine(e.target.value)}>
              <option value="postgres">PostgreSQL</option>
              <option value="mysql">MySQL</option>
              <option value="redis">Redis</option>
            </select>
          </label>
          {error && <p className="field-error">{error}</p>}
          <Button type="submit" className="btn-full" disabled={submitting}>
            {submitting ? "Creating..." : "Create database"}
          </Button>
        </form>
      </Modal>
    </div>
  );
}
