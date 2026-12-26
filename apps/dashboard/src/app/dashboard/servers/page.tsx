"use client";

import { FormEvent, useState } from "react";

import { useAuth } from "@/hooks/useAuth";
import { useServers } from "@/hooks/useServers";
import { Button } from "@/components/ui/Button";
import { Modal } from "@/components/ui/Modal";
import { ServerList } from "@/components/servers/ServerList";
import { api, ApiError } from "@/lib/api";
import { Server } from "@/types/server";

interface CreatedServer extends Server {
  shared_secret: string;
}

const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || "http://localhost:8080";

export default function ServersPage() {
  const { teamId } = useAuth();
  const { servers, loading, refresh } = useServers(teamId);
  const [open, setOpen] = useState(false);
  const [name, setName] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [created, setCreated] = useState<CreatedServer | null>(null);

  async function handleCreate(e: FormEvent) {
    e.preventDefault();
    if (!teamId) return;
    setError("");
    setSubmitting(true);
    try {
      const server = await api.post<CreatedServer>(`/api/v1/servers?team_id=${teamId}`, { name });
      setCreated(server);
      setName("");
      await refresh();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "failed to create server");
    } finally {
      setSubmitting(false);
    }
  }

  async function handleDelete(id: string) {
    await api.delete(`/api/v1/servers/${id}`);
    await refresh();
  }

  function closeCreateModal() {
    setOpen(false);
    setCreated(null);
    setError("");
  }

  const installCommand = created
    ? `curl -sL https://raw.githubusercontent.com/sambhavdwivediofficial/Hostd/main/infra/scripts/install-agent.sh | sudo bash -s -- \\
  --control-plane-url ${API_BASE_URL} \\
  --server-id ${created.id} \\
  --shared-secret ${created.shared_secret}`
    : "";

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Servers</h1>
          <p className="page-subtitle">Connect a VPS and install the HOSTD agent on it.</p>
        </div>
        <div className="page-actions">
          <Button onClick={() => setOpen(true)}>Add server</Button>
        </div>
      </div>

      {loading ? (
        <p className="empty-state">Loading...</p>
      ) : (
        <ServerList servers={servers} onDelete={handleDelete} />
      )}

      <Modal open={open} onClose={closeCreateModal} title={created ? "Install the agent" : "Add a server"}>
        {created ? (
          <div>
            <p className="field-hint" style={{ marginTop: 0 }}>
              Run this on your VPS over SSH. The secret below is shown only once — copy it now.
            </p>
            <div className="log-viewer" style={{ fontSize: "12px" }}>
              {installCommand}
            </div>
            <p className="field-hint">
              This server will show as <strong>online</strong> on this page once the agent connects.
            </p>
            <div style={{ marginTop: 16 }}>
              <Button className="btn-full" onClick={closeCreateModal}>
                Done
              </Button>
            </div>
          </div>
        ) : (
          <form onSubmit={handleCreate}>
            <label className="field">
              <span>Server name</span>
              <input
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="production-1"
                required
              />
            </label>
            {error && <p className="field-error">{error}</p>}
            <Button type="submit" className="btn-full" disabled={submitting}>
              {submitting ? "Creating..." : "Create server"}
            </Button>
          </form>
        )}
      </Modal>
    </div>
  );
}
