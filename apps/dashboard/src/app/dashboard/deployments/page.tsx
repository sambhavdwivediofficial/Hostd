"use client";

import { ChangeEvent, DragEvent, FormEvent, useEffect, useRef, useState } from "react";

import { useAuth } from "@/hooks/useAuth";
import { useDeployments } from "@/hooks/useDeployments";
import { useServers } from "@/hooks/useServers";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { Modal } from "@/components/ui/Modal";
import { DeploymentList } from "@/components/deployments/DeploymentList";
import { DeploymentLogs } from "@/components/deployments/DeploymentLogs";
import { api, ApiError } from "@/lib/api";
import { buildZip } from "@/lib/zip";
import { CollectedFile, collectFromDataTransfer, collectFromFileList } from "@/lib/fileCollect";
import { Deployment } from "@/types/deployment";

export default function DeploymentsPage() {
  const { teamId } = useAuth();
  const { deployments, loading, createDeployment, refresh } = useDeployments(teamId);
  const { servers } = useServers(teamId);
  const [open, setOpen] = useState(false);
  const [staticOpen, setStaticOpen] = useState(false);
  const [selected, setSelected] = useState<Deployment | null>(null);

  const [serverId, setServerId] = useState("");
  const [repoUrl, setRepoUrl] = useState("");
  const [gitRef, setGitRef] = useState("main");
  const [containerPort, setContainerPort] = useState("3000");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  const [staticServerId, setStaticServerId] = useState("");
  const [staticName, setStaticName] = useState("");
  const [collected, setCollected] = useState<CollectedFile[]>([]);
  const [dragging, setDragging] = useState(false);
  const [staticError, setStaticError] = useState("");
  const [staticSubmitting, setStaticSubmitting] = useState(false);
  const folderInputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (folderInputRef.current) {
      folderInputRef.current.setAttribute("webkitdirectory", "");
      folderInputRef.current.setAttribute("directory", "");
    }
  }, []);

  async function handleCreate(e: FormEvent) {
    e.preventDefault();
    if (!teamId || !serverId) return;
    setError("");
    setSubmitting(true);
    try {
      await createDeployment(teamId, {
        server_id: serverId,
        repo_url: repoUrl,
        git_ref: gitRef,
        container_port: Number(containerPort) || 3000,
      });
      setOpen(false);
      setRepoUrl("");
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "failed to start deployment");
    } finally {
      setSubmitting(false);
    }
  }

  function closeStaticModal() {
    setStaticOpen(false);
    setCollected([]);
    setStaticName("");
    setStaticError("");
  }

  async function handleFolderPicked(e: ChangeEvent<HTMLInputElement>) {
    if (!e.target.files) return;
    setCollected(await collectFromFileList(e.target.files));
  }

  async function handleDrop(e: DragEvent<HTMLDivElement>) {
    e.preventDefault();
    setDragging(false);
    if (e.dataTransfer.items && e.dataTransfer.items.length > 0) {
      setCollected(await collectFromDataTransfer(e.dataTransfer.items));
    } else if (e.dataTransfer.files) {
      setCollected(await collectFromFileList(e.dataTransfer.files));
    }
  }

  const totalSize = collected.reduce((sum, c) => sum + c.file.size, 0);
  const hasIndex = collected.some((c) => c.path.toLowerCase().endsWith("index.html"));

  async function handleStaticCreate(e: FormEvent) {
    e.preventDefault();
    if (!teamId || !staticServerId || collected.length === 0) return;
    setStaticError("");
    setStaticSubmitting(true);
    try {
      const entries = await Promise.all(
        collected.map(async (c) => ({
          path: c.path,
          data: new Uint8Array(await c.file.arrayBuffer()),
        }))
      );
      const zipBlob = await buildZip(entries);

      const form = new FormData();
      form.append("server_id", staticServerId);
      form.append("name", staticName || "static-site");
      form.append("file", zipBlob, "site.zip");
      await api.postForm(`/api/v1/deployments/static?team_id=${teamId}`, form);
      closeStaticModal();
      await refresh();
    } catch (err) {
      setStaticError(err instanceof ApiError ? err.message : "failed to upload static site");
    } finally {
      setStaticSubmitting(false);
    }
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Deployments</h1>
          <p className="page-subtitle">Deploy a GitHub repository, or drop a static site folder.</p>
        </div>
        <div className="page-actions">
          <Button variant="secondary" onClick={() => setStaticOpen(true)} disabled={servers.length === 0}>
            Upload static site
          </Button>
          <Button onClick={() => setOpen(true)} disabled={servers.length === 0}>
            New deployment
          </Button>
        </div>
      </div>

      <Card>
        {loading ? (
          <p className="empty-state">Loading...</p>
        ) : (
          <DeploymentList deployments={deployments} servers={servers} onSelect={setSelected} />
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
          <label className="field">
            <span>App port (what your app listens on inside the container)</span>
            <input
              type="number"
              value={containerPort}
              onChange={(e) => setContainerPort(e.target.value)}
              placeholder="3000"
            />
          </label>
          {error && <p className="field-error">{error}</p>}
          <Button type="submit" className="btn-full" disabled={submitting}>
            {submitting ? "Starting..." : "Deploy"}
          </Button>
        </form>
      </Modal>

      <Modal open={staticOpen} onClose={closeStaticModal} title="Upload a static site">
        <form onSubmit={handleStaticCreate}>
          <label className="field">
            <span>Server</span>
            <select value={staticServerId} onChange={(e) => setStaticServerId(e.target.value)} required>
              <option value="">Select a server</option>
              {servers.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name}
                </option>
              ))}
            </select>
          </label>
          <label className="field">
            <span>Site name</span>
            <input
              value={staticName}
              onChange={(e) => setStaticName(e.target.value)}
              placeholder="my-landing-page"
              required
            />
          </label>

          <div
            className={`dropzone ${dragging ? "dropzone-active" : ""}`}
            onDragOver={(e) => {
              e.preventDefault();
              setDragging(true);
            }}
            onDragLeave={() => setDragging(false)}
            onDrop={handleDrop}
          >
            {collected.length === 0 ? (
              <>
                <p className="dropzone-title">Drag and drop your site folder here</p>
                <p className="dropzone-subtitle">or</p>
                <Button type="button" variant="secondary" onClick={() => folderInputRef.current?.click()}>
                  Choose a folder
                </Button>
              </>
            ) : (
              <>
                <p className="dropzone-title">
                  {collected.length} files selected ({(totalSize / 1024).toFixed(1)} KB)
                </p>
                {!hasIndex && (
                  <p className="field-error" style={{ margin: "8px 0 0 0" }}>
                    No index.html found at the root — your site may not load.
                  </p>
                )}
                <Button type="button" variant="secondary" onClick={() => setCollected([])}>
                  Clear and pick again
                </Button>
              </>
            )}
            <input
              ref={folderInputRef}
              type="file"
              multiple
              style={{ display: "none" }}
              onChange={handleFolderPicked}
            />
          </div>

          {staticError && <p className="field-error">{staticError}</p>}
          <Button type="submit" className="btn-full" disabled={staticSubmitting || collected.length === 0}>
            {staticSubmitting ? "Uploading..." : "Upload and deploy"}
          </Button>
        </form>
      </Modal>

      <Modal open={!!selected} onClose={() => setSelected(null)} title={selected?.repo_url}>
        {selected && (
          <div>
            {selected.kind === "static" ? (
              <p className="field-hint" style={{ marginTop: 0 }}>
                Static sites don&apos;t stream build logs. Check the Preview column once status is
                &quot;running&quot;.
              </p>
            ) : (
              <DeploymentLogs deploymentId={selected.id} />
            )}
          </div>
        )}
      </Modal>
    </div>
  );
}
