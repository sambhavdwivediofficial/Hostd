"use client";

import { useEffect, useRef, useState } from "react";

import { getToken } from "@/lib/auth";

const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || "http://localhost:8080";

interface DeploymentLogsProps {
  deploymentId: string;
}

export function DeploymentLogs({ deploymentId }: DeploymentLogsProps) {
  const [lines, setLines] = useState("");
  const containerRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const controller = new AbortController();
    setLines("");

    async function stream() {
      const token = getToken();
      const response = await fetch(`${API_BASE_URL}/api/v1/deployments/${deploymentId}/logs`, {
        headers: token ? { Authorization: `Bearer ${token}` } : undefined,
        signal: controller.signal,
      });

      if (!response.body) return;

      const reader = response.body.getReader();
      const decoder = new TextDecoder();

      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        setLines((prev) => prev + decoder.decode(value, { stream: true }));
      }
    }

    stream().catch(() => undefined);

    return () => controller.abort();
  }, [deploymentId]);

  useEffect(() => {
    containerRef.current?.scrollTo({ top: containerRef.current.scrollHeight });
  }, [lines]);

  return (
    <div className="log-viewer" ref={containerRef}>
      {lines || "Waiting for logs..."}
    </div>
  );
}
