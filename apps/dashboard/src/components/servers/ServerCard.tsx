import { Server } from "@/types/server";

interface ServerCardProps {
  server: Server;
}

export function ServerCard({ server }: ServerCardProps) {
  return (
    <div className="card">
      <div style={{ display: "flex", justifyContent: "space-between", marginBottom: 10 }}>
        <strong>{server.name}</strong>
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
    </div>
  );
}
