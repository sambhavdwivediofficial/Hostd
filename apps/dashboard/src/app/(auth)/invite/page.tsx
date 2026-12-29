"use client";

import { Suspense, useEffect, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";

import { useAuth } from "@/hooks/useAuth";
import { api } from "@/lib/api";
import { isAuthenticated } from "@/lib/auth";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";

interface InviteInfo {
  valid: boolean;
  expired?: boolean;
  email?: string;
  team_name?: string;
  account_exists: boolean;
}

export default function InvitePage() {
  return (
    <Suspense fallback={null}>
      <InvitePageInner />
    </Suspense>
  );
}

function InvitePageInner() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { user, loading: authLoading } = useAuth();
  const token = searchParams.get("token") || "";

  const [info, setInfo] = useState<InviteInfo | null>(null);
  const [checking, setChecking] = useState(true);
  const [accepting, setAccepting] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!token) {
      setChecking(false);
      return;
    }
    api
      .get<InviteInfo>(`/api/v1/teams/invites/info?token=${token}`)
      .then(setInfo)
      .finally(() => setChecking(false));
  }, [token]);

  async function handleAccept() {
    setAccepting(true);
    setError("");
    try {
      await api.post("/api/v1/teams/invites/accept", { token });
      router.push("/dashboard");
    } catch (err) {
      setError(err instanceof Error ? err.message : "failed to accept invite");
    } finally {
      setAccepting(false);
    }
  }

  if (checking || authLoading) {
    return (
      <div className="auth-page">
        <span className="spinner" />
      </div>
    );
  }

  if (!info || !info.valid) {
    return (
      <div className="auth-page">
        <div className="auth-wrapper">
          <Card className="auth-card auth-card--pro">
            <h1 className="auth-heading">
              {info?.expired ? "This invite has expired" : "Invalid invite link"}
            </h1>
            <p className="auth-subtitle">
              {info?.expired
                ? "Ask your team admin to send a new one."
                : "This link is no longer valid."}
            </p>
          </Card>
        </div>
      </div>
    );
  }

  const loggedIn = isAuthenticated();
  const emailMatches = loggedIn && user?.email?.toLowerCase() === info.email?.toLowerCase();

  return (
    <div className="auth-page">
      <div className="auth-wrapper">
        <Card className="auth-card auth-card--pro">
          <h1 className="auth-heading">You&apos;re invited</h1>
          <p className="auth-subtitle" style={{ marginBottom: 24 }}>
            You&apos;ve been invited to join <strong>{info.team_name}</strong> on HOSTD as{" "}
            <strong>{info.email}</strong>.
          </p>

          {error && <p className="field-error">{error}</p>}

          {loggedIn ? (
            emailMatches ? (
              <Button className="btn-full" onClick={handleAccept} disabled={accepting}>
                {accepting ? "Accepting..." : "Accept invite"}
              </Button>
            ) : (
              <p className="field-hint" style={{ marginTop: 0 }}>
                You&apos;re signed in as {user?.email}, but this invite is for {info.email}. Sign
                out and sign in with that email to accept.
              </p>
            )
          ) : info.account_exists ? (
            <Button
              className="btn-full"
              onClick={() =>
                router.push(`/login?email=${encodeURIComponent(info.email || "")}&invite=${token}`)
              }
            >
              Sign in to accept
            </Button>
          ) : (
            <Button
              className="btn-full"
              onClick={() =>
                router.push(
                  `/register?email=${encodeURIComponent(info.email || "")}&invite=${token}`
                )
              }
            >
              Create account to accept
            </Button>
          )}
        </Card>
      </div>
    </div>
  );
}
