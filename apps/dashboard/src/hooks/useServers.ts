"use client";

import { useCallback, useEffect, useState } from "react";

import { api } from "@/lib/api";
import { Server } from "@/types/server";

export function useServers(teamId: string | null) {
  const [servers, setServers] = useState<Server[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const refresh = useCallback(async () => {
    if (!teamId) return;
    setLoading(true);
    try {
      const data = await api.get<Server[]>(`/api/v1/servers?team_id=${teamId}`);
      setServers(data || []);
      setError("");
    } catch (err) {
      setError(err instanceof Error ? err.message : "failed to load servers");
    } finally {
      setLoading(false);
    }
  }, [teamId]);

  useEffect(() => {
    refresh();
  }, [refresh]);

  const createServer = useCallback(
    async (name: string) => {
      if (!teamId) return;
      await api.post<Server>(`/api/v1/servers?team_id=${teamId}`, { name });
      await refresh();
    },
    [teamId, refresh]
  );

  return { servers, loading, error, refresh, createServer };
}
