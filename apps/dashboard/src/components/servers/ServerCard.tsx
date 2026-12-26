import { Server } from "@/types/server";
import { Button } from "@/components/ui/Button";

interface ServerCardProps {
  server: Server;
  onDelete?: (id: string) => void;
}

export function ServerCard({ server, onDelete }: ServerCardProps) {
  return (
    <div className="card">
      <div className="server-card-head">
        <strong className="server-card-name">{server.name}</strong>
        <span className={`badge badge-${server.status}`}>{server.status}</span>
      </div>
      <p className="table-mono" style={{ margin: "4px 0" }}>
        {server.ip_address || "no IP yet"}
      </p>
      <p className="stat-sub" style={{ margin: 0 }}>
        {server.last_heartbeat_at
          ? `Last seen ${new Date(server.last_heartbeat_at).toLocaleString()}`
          : "Never connected"}
      </p>
      {onDelete && (
        <div style={{ marginTop: 12 }}>
          <Button className="btn-sm" variant="danger" onClick={() => onDelete(server.id)}>
            Remove
          </Button>
        </div>
      )}
    </div>
  );
}
