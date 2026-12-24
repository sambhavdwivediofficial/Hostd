"use client";

import { useCallback, useEffect, useState } from "react";

import { api } from "@/lib/api";
import { Domain } from "@/types/domain";

export function useDomains(deploymentId: string | null) {
  const [domains, setDomains] = useState<Domain[]>([]);
  const [loading, setLoading] = useState(true);

  const refresh = useCallback(async () => {
    if (!deploymentId) return;
    setLoading(true);
    try {
      const data = await api.get<Domain[]>(`/api/v1/domains?deployment_id=${deploymentId}`);
      setDomains(data || []);
    } finally {
      setLoading(false);
    }
  }, [deploymentId]);

  useEffect(() => {
    refresh();
  }, [refresh]);

  return { domains, loading, refresh };
}
