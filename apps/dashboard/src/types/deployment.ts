export type DeploymentStatus =
  | "pending"
  | "deploying"
  | "running"
  | "failed"
  | "rolled_back";

export interface Deployment {
  id: string;
  server_id: string;
  team_id: string;
  kind: "git" | "static";
  repo_url: string;
  git_ref: string;
  build_command: string;
  environment: Record<string, string>;
  host_port: number;
  container_port: number;
  status: DeploymentStatus;
  stage: string;
  message: string;
  created_at: string;
  updated_at: string;
}
