"use client";

import { useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";

import { api } from "@/lib/api";
import { clearToken, isAuthenticated, setToken } from "@/lib/auth";
import { User } from "@/types/user";

interface AuthResponse {
  token: string;
  user: User;
}

interface Team {
  id: string;
  name: string;
  owner_id: string;
  created_at: string;
}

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

  const login = useCallback(
    async (email: string, password: string) => {
      const res = await api.post<AuthResponse>("/api/v1/auth/login", { email, password });
      setToken(res.token);
      setUser(res.user);
      await loadSession();
      router.push("/dashboard");
    },
    [router, loadSession]
  );

  const register = useCallback(
    async (email: string, password: string, name: string) => {
      const res = await api.post<AuthResponse>("/api/v1/auth/register", {
        email,
        password,
        name,
      });
      setToken(res.token);
      setUser(res.user);
      await loadSession();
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

  return { user, teamId, loading, login, register, logout };
}
