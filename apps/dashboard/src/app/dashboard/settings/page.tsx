"use client";

import { useState } from "react";

import { useAuth } from "@/hooks/useAuth";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { api } from "@/lib/api";

export default function SettingsPage() {
  const { user, logout } = useAuth();
  const [resending, setResending] = useState(false);
  const [sent, setSent] = useState(false);

  async function handleResend() {
    setResending(true);
    try {
      await api.post("/api/v1/auth/resend-verification");
      setSent(true);
    } finally {
      setResending(false);
    }
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Settings</h1>
          <p className="page-subtitle">Your account details.</p>
        </div>
      </div>

      <Card title="Account">
        <div className="overview-row">
          <span>Name</span>
          <span>{user?.name}</span>
        </div>
        <div className="overview-row">
          <span>Email</span>
          <span>{user?.email}</span>
        </div>
        <div className="overview-row">
          <span>Email status</span>
          <span className={`badge ${user?.email_verified ? "badge-active" : "badge-pending"}`}>
            {user?.email_verified ? "verified" : "not verified"}
          </span>
        </div>
        <div className="overview-row" style={{ borderBottom: "none" }}>
          <span>Member since</span>
          <span>{user ? new Date(user.created_at).toLocaleDateString() : "-"}</span>
        </div>

        {user && !user.email_verified && (
          <div style={{ marginTop: 20 }}>
            {sent ? (
              <p className="field-hint" style={{ marginTop: 0 }}>
                Verification email sent — check your inbox.
              </p>
            ) : (
              <Button variant="secondary" onClick={handleResend} disabled={resending}>
                {resending ? "Sending..." : "Resend verification email"}
              </Button>
            )}
          </div>
        )}

        <div style={{ marginTop: 20 }}>
          <Button variant="danger" onClick={logout}>
            Log out
          </Button>
        </div>
      </Card>
    </div>
  );
}
