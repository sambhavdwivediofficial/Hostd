import { getToken } from "@/lib/auth";

const WS_BASE_URL = process.env.NEXT_PUBLIC_WS_URL || "ws://localhost:8080";

export type DeploymentStatusMessage = {
  type: "deployment_status";
  deployment_id: string;
  status: string;
  stage: string;
  message: string;
};

export function connectDeploymentSocket(
  onMessage: (msg: DeploymentStatusMessage) => void
): WebSocket | null {
  const token = getToken();
  if (!token) return null;

  const socket = new WebSocket(`${WS_BASE_URL}/ws?token=${encodeURIComponent(token)}`);

  socket.onmessage = (event) => {
    try {
      const data = JSON.parse(event.data);
      if (data.type === "deployment_status") {
        onMessage(data as DeploymentStatusMessage);
      }
    } catch {
      return;
    }
  };

  return socket;
}
