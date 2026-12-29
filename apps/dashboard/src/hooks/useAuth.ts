"use client";

import { useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";

import { api } from "@/lib/api";
import { clearToken, isAuthenticated, setToken } from "@/lib/auth";
import { User } from "@/types/user";

interface Team {
  id: string;
  name: string;
  owner_id: string;
  created_at: string;
}

const INVITE_KEY = "hostd_invite_token";

export function useAuth() {
  const router = useRouter();
  const [user, setUser] = useState<User | null>(null);
  const [teamId, setTeamId] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  const loadSession = useCallback(async () => {
    if (!isAuthenticated()) {
      setLoading(false);
      return;
    }
    try {
      const me = await api.get<User>("/api/v1/auth/me");
      setUser(me);
      const teams = await api.get<Team[]>("/api/v1/teams/mine");
      if (teams && teams.length > 0) {
        setTeamId(teams[0].id);
      }
    } catch {
      clearToken();
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    loadSession();
  }, [loadSession]);

  const completeAuth = useCallback(
    async (token: string) => {
      setToken(token);
      await loadSession();

      const inviteToken = sessionStorage.getItem(INVITE_KEY);
      if (inviteToken) {
        sessionStorage.removeItem(INVITE_KEY);
        try {
          await api.post("/api/v1/teams/invites/accept", { token: inviteToken });
        } catch {
          // invite may have expired or already been used; proceed anyway
        }
      }

      router.push("/dashboard");
    },
    [router, loadSession]
  );

  const logout = useCallback(() => {
    clearToken();
    setUser(null);
    setTeamId(null);
    router.push("/login");
  }, [router]);

  return { user, teamId, loading, completeAuth, logout };
}
