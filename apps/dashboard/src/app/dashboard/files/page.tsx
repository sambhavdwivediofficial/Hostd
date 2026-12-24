"use client";

import { useState } from "react";

import { useAuth } from "@/hooks/useAuth";
import { useDeployments } from "@/hooks/useDeployments";
import { Card } from "@/components/ui/Card";

export default function FilesPage() {
  const { teamId } = useAuth();
  const { deployments } = useDeployments(teamId);
  const [deploymentId, setDeploymentId] = useState("");

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Files</h1>
          <p className="page-subtitle">Browse files inside a deployment&apos;s container.</p>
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
        <p className="empty-state">
          File management isn&apos;t available yet — it needs a file-transfer command on the agent
          that hasn&apos;t been built.
        </p>
      </Card>
    </div>
  );
}
