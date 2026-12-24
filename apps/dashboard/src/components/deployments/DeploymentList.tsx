import { Deployment } from "@/types/deployment";

interface DeploymentListProps {
  deployments: Deployment[];
  onSelect: (deployment: Deployment) => void;
}

export function DeploymentList({ deployments, onSelect }: DeploymentListProps) {
  if (deployments.length === 0) {
    return <p className="empty-state">No deployments yet.</p>;
  }

  return (
    <div className="table-wrap">
      <table className="table">
        <thead>
          <tr>
            <th>Repository</th>
            <th>Branch</th>
            <th>Status</th>
            <th>Stage</th>
            <th>Created</th>
          </tr>
        </thead>
        <tbody>
          {deployments.map((d) => (
            <tr key={d.id} onClick={() => onSelect(d)} style={{ cursor: "pointer" }}>
              <td>{d.repo_url}</td>
              <td className="table-mono">{d.git_ref}</td>
              <td>
                <span className={`badge badge-${d.status}`}>{d.status}</span>
              </td>
              <td>{d.stage || "-"}</td>
              <td>{new Date(d.created_at).toLocaleString()}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
