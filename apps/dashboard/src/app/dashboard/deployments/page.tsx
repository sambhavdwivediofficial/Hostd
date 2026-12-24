"use client";

import { FormEvent, useState } from "react";

import { useAuth } from "@/hooks/useAuth";
import { useDeployments } from "@/hooks/useDeployments";
import { useServers } from "@/hooks/useServers";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { Modal } from "@/components/ui/Modal";
import { DeploymentList } from "@/components/deployments/DeploymentList";
import { DeploymentLogs } from "@/components/deployments/DeploymentLogs";
import { ApiError } from "@/lib/api";
import { Deployment } from "@/types/deployment";

export default function DeploymentsPage() {
  const { teamId } = useAuth();
  const { deployments, loading, createDeployment } = useDeployments(teamId);
  const { servers } = useServers(teamId);
  const [open, setOpen] = useState(false);
  const [selected, setSelected] = useState<Deployment | null>(null);

  const [serverId, setServerId] = useState("");
  const [repoUrl, setRepoUrl] = useState("");
  const [gitRef, setGitRef] = useState("main");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  async function handleCreate(e: FormEvent) {
    e.preventDefault();
    if (!teamId || !serverId) return;
    setError("");
    setSubmitting(true);
    try {
      await createDeployment(teamId, { server_id: serverId, repo_url: repoUrl, git_ref: gitRef });
      setOpen(false);
      setRepoUrl("");
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "failed to start deployment");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Deployments</h1>
          <p className="page-subtitle">Deploy a GitHub repository to one of your servers.</p>
        </div>
        <div className="page-actions">
          <Button onClick={() => setOpen(true)} disabled={servers.length === 0}>
            New deployment
          </Button>
        </div>
      </div>

      <Card>
        {loading ? (
          <p className="empty-state">Loading...</p>
        ) : (
          <DeploymentList deployments={deployments} onSelect={setSelected} />
        )}
      </Card>

      <Modal open={open} onClose={() => setOpen(false)} title="New deployment">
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
            <span>Repository URL</span>
            <input
              value={repoUrl}
              onChange={(e) => setRepoUrl(e.target.value)}
              placeholder="https://github.com/user/repo.git"
              required
            />
          </label>
          <label className="field">
            <span>Branch</span>
            <input value={gitRef} onChange={(e) => setGitRef(e.target.value)} />
          </label>
          {error && <p className="field-error">{error}</p>}
          <Button type="submit" className="btn-full" disabled={submitting}>
            {submitting ? "Starting..." : "Deploy"}
          </Button>
        </form>
      </Modal>

      <Modal open={!!selected} onClose={() => setSelected(null)} title={selected?.repo_url}>
        {selected && <DeploymentLogs deploymentId={selected.id} />}
      </Modal>
    </div>
  );
}
