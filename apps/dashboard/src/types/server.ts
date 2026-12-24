export type ServerStatus = "provisioning" | "online" | "offline" | "error";

export interface Server {
  id: string;
  team_id: string;
  name: string;
  hostname: string;
  ip_address: string;
  grpc_port: number;
  status: ServerStatus;
  last_heartbeat_at?: string;
  created_at: string;
}
