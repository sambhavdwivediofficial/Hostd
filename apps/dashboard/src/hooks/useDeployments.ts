"use client";

import { useCallback, useEffect, useState } from "react";

import { api } from "@/lib/api";
import { Deployment } from "@/types/deployment";

export function useDeployments(teamId: string | null) {
  const [deployments, setDeployments] = useState<Deployment[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const refresh = useCallback(async () => {
    if (!teamId) return;
    setLoading(true);
    try {
      const data = await api.get<Deployment[]>(`/api/v1/deployments?team_id=${teamId}`);
      setDeployments(data || []);
      setError("");
    } catch (err) {
      setError(err instanceof Error ? err.message : "failed to load deployments");
    } finally {
      setLoading(false);
    }
  }, [teamId]);

  useEffect(() => {
    refresh();
  }, [refresh]);

  const createDeployment = useCallback(
    async (
      teamIdArg: string,
      payload: {
        server_id: string;
        repo_url: string;
        git_ref?: string;
        build_command?: string;
        container_port?: number;
        environment?: Record<string, string>;
      }
    ) => {
      await api.post<Deployment>(`/api/v1/deployments?team_id=${teamIdArg}`, payload);
      await refresh();
    },
    [refresh]
  );

  return { deployments, loading, error, refresh, createDeployment };
}
