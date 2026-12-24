"use client";

import { FormEvent, useState } from "react";

import { useAuth } from "@/hooks/useAuth";
import { useDeployments } from "@/hooks/useDeployments";
import { useDomains } from "@/hooks/useDomains";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { Modal } from "@/components/ui/Modal";
import { api, ApiError } from "@/lib/api";

export default function DomainsPage() {
  const { teamId } = useAuth();
  const { deployments } = useDeployments(teamId);
  const [deploymentId, setDeploymentId] = useState("");
  const { domains, loading, refresh } = useDomains(deploymentId || null);

  const [open, setOpen] = useState(false);
  const [hostname, setHostname] = useState("");
  const [upstream, setUpstream] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  async function handleCreate(e: FormEvent) {
    e.preventDefault();
    if (!deploymentId) return;
    setError("");
    setSubmitting(true);
    try {
      await api.post("/api/v1/domains", { deployment_id: deploymentId, hostname, upstream });
      setHostname("");
      setUpstream("");
      setOpen(false);
      await refresh();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "failed to add domain");
    } finally {
      setSubmitting(false);
    }
  }

  async function handleDelete(id: string) {
    await api.delete(`/api/v1/domains/${id}`);
    await refresh();
  }

  async function handleVerify(id: string) {
    await api.post(`/api/v1/domains/${id}/verify`);
    await refresh();
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Domains</h1>
          <p className="page-subtitle">Point a custom domain at one of your deployments.</p>
        </div>
        <div className="page-actions">
          <Button onClick={() => setOpen(true)} disabled={!deploymentId}>
            Add domain
          </Button>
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
          <p className="empty-state">Pick a deployment to manage its domains.</p>
        ) : loading ? (
          <p className="empty-state">Loading...</p>
        ) : domains.length === 0 ? (
          <p className="empty-state">No domains added for this deployment yet.</p>
        ) : (
          <div className="table-wrap">
            <table className="table">
              <thead>
                <tr>
                  <th>Hostname</th>
                  <th>Verified</th>
                  <th>SSL</th>
                  <th></th>
                </tr>
              </thead>
              <tbody>
                {domains.map((d) => (
                  <tr key={d.id}>
                    <td>{d.hostname}</td>
                    <td>
                      <span className={`badge ${d.verified ? "badge-active" : "badge-pending"}`}>
                        {d.verified ? "verified" : "pending"}
                      </span>
                    </td>
                    <td>
                      <span className={`badge badge-${d.ssl_status}`}>{d.ssl_status}</span>
                    </td>
                    <td style={{ display: "flex", gap: 8 }}>
                      <Button className="btn-sm" variant="secondary" onClick={() => handleVerify(d.id)}>
                        Verify
                      </Button>
                      <Button className="btn-sm" variant="danger" onClick={() => handleDelete(d.id)}>
                        Remove
                      </Button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>

      <Modal open={open} onClose={() => setOpen(false)} title="Add domain">
        <form onSubmit={handleCreate}>
          <label className="field">
            <span>Hostname</span>
            <input
              value={hostname}
              onChange={(e) => setHostname(e.target.value)}
              placeholder="app.example.com"
              required
            />
          </label>
          <label className="field">
            <span>Upstream (server:port)</span>
            <input
              value={upstream}
              onChange={(e) => setUpstream(e.target.value)}
              placeholder="hostd-<deployment-id>:3000"
              required
            />
          </label>
          {error && <p className="field-error">{error}</p>}
          <Button type="submit" className="btn-full" disabled={submitting}>
            {submitting ? "Adding..." : "Add domain"}
          </Button>
        </form>
      </Modal>
    </div>
  );
}
