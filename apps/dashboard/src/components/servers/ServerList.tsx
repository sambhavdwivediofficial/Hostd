import { Server } from "@/types/server";
import { ServerCard } from "./ServerCard";

interface ServerListProps {
  servers: Server[];
  onDelete?: (id: string) => void;
}

export function ServerList({ servers, onDelete }: ServerListProps) {
  if (servers.length === 0) {
    return <p className="empty-state">No servers connected yet.</p>;
  }

  return (
    <div className="card-grid">
      {servers.map((server) => (
        <ServerCard key={server.id} server={server} onDelete={onDelete} />
      ))}
    </div>
  );
}
