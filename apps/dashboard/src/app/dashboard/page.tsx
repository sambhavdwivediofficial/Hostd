"use client";

import { useAuth } from "@/hooks/useAuth";
import { useServers } from "@/hooks/useServers";
import { useDeployments } from "@/hooks/useDeployments";
import { Card } from "@/components/ui/Card";

export default function DashboardOverviewPage() {
  const { teamId } = useAuth();
  const { servers } = useServers(teamId);
  const { deployments } = useDeployments(teamId);

  const onlineServers = servers.filter((s) => s.status === "online").length;
  const runningDeployments = deployments.filter((d) => d.status === "running").length;

  return (
    <div className="overview-grid">
      <Card title="Servers">
        <p className="stat">{servers.length}</p>
        <p className="stat-sub">{onlineServers} online</p>
      </Card>
      <Card title="Deployments">
        <p className="stat">{deployments.length}</p>
        <p className="stat-sub">{runningDeployments} running</p>
      </Card>
      <Card title="Recent Deployments" className="overview-wide">
        {deployments.slice(0, 5).map((d) => (
          <div key={d.id} className="overview-row">
            <span>{d.repo_url}</span>
            <span className={`badge badge-${d.status}`}>{d.status}</span>
          </div>
        ))}
        {deployments.length === 0 && <p className="empty-state">No deployments yet.</p>}
      </Card>
    </div>
  );
}
