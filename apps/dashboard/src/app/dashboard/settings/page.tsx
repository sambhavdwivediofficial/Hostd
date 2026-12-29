"use client";

import { useAuth } from "@/hooks/useAuth";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";

export default function SettingsPage() {
  const { user, logout } = useAuth();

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
        <div className="overview-row" style={{ borderBottom: "none" }}>
          <span>Member since</span>
          <span>{user ? new Date(user.created_at).toLocaleDateString() : "-"}</span>
        </div>

        <div style={{ marginTop: 20 }}>
          <Button variant="danger" onClick={logout}>
            Log out
          </Button>
        </div>
      </Card>
    </div>
  );
}
