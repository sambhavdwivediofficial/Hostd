import { Deployment } from "@/types/deployment";
import { Server } from "@/types/server";

interface DeploymentListProps {
  deployments: Deployment[];
  servers: Server[];
  onSelect: (deployment: Deployment) => void;
}

function formatHostPort(ip: string, port: number): string | null {
  if (!ip || !port) return null;
  let host = ip;
  if (host.includes(":") && !host.startsWith("[")) {
    host = `[${host}]`;
  }
  if (host === "::1" || host === "[::1]" || host === "127.0.0.1") {
    host = "localhost";
  }
  return `http://${host}:${port}`;
}

export function DeploymentList({ deployments, servers, onSelect }: DeploymentListProps) {
  if (deployments.length === 0) {
    return <p className="empty-state">No deployments yet.</p>;
  }

  return (
    <div className="table-wrap">
      <table className="table">
        <thead>
          <tr>
            <th>Source</th>
            <th>Branch</th>
            <th>Status</th>
            <th>Stage</th>
            <th>Preview</th>
            <th>Created</th>
          </tr>
        </thead>
        <tbody>
          {deployments.map((d) => {
            const server = servers.find((s) => s.id === d.server_id);
            const previewUrl =
              d.status === "running" && server?.ip_address
                ? formatHostPort(server.ip_address, d.host_port)
                : null;

            return (
              <tr key={d.id}>
                <td className="deployment-source" onClick={() => onSelect(d)} style={{ cursor: "pointer" }}>
                  {d.repo_url}
                </td>
                <td className="table-mono">{d.kind === "static" ? "-" : d.git_ref}</td>
                <td>
                  <span className={`badge badge-${d.status}`}>{d.status}</span>
                </td>
                <td>{d.stage || "-"}</td>
                <td>
                  {previewUrl ? (
                    <a href={previewUrl} target="_blank" rel="noreferrer" onClick={(e) => e.stopPropagation()}>
                      Open ↗
                    </a>
                  ) : (
                    <span className="stat-sub">-</span>
                  )}
                </td>
                <td>{new Date(d.created_at).toLocaleString()}</td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
