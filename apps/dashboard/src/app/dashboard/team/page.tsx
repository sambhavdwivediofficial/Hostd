"use client";

import { FormEvent, useCallback, useEffect, useState } from "react";

import { useAuth } from "@/hooks/useAuth";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { Modal } from "@/components/ui/Modal";
import { api, ApiError } from "@/lib/api";
import { isValidEmail } from "@/lib/validate";

interface Member {
  user_id: string;
  email: string;
  name: string;
  role: string;
  status: "active" | "pending" | "expired";
  send_count?: number;
  joined_at: string;
}

export default function TeamPage() {
  const { teamId } = useAuth();
  const [members, setMembers] = useState<Member[]>([]);
  const [loading, setLoading] = useState(true);
  const [open, setOpen] = useState(false);
  const [email, setEmail] = useState("");
  const [role, setRole] = useState("member");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  const refresh = useCallback(async () => {
    if (!teamId) return;
    setLoading(true);
    try {
      const data = await api.get<Member[]>(`/api/v1/teams/${teamId}/members`);
      setMembers(data || []);
    } finally {
      setLoading(false);
    }
  }, [teamId]);

  useEffect(() => {
    refresh();
  }, [refresh]);

  async function handleInvite(e: FormEvent) {
    e.preventDefault();
    if (!teamId) return;
    setError("");
    if (!isValidEmail(email)) {
      setError("Enter a valid email address.");
      return;
    }
    setSubmitting(true);
    try {
      await api.post(`/api/v1/teams/${teamId}/members`, { email, role });
      setEmail("");
      setOpen(false);
      await refresh();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "failed to invite member");
    } finally {
      setSubmitting(false);
    }
  }

  async function handleRemove(userId: string) {
    if (!teamId) return;
    await api.delete(`/api/v1/teams/${teamId}/members/${userId}`);
    await refresh();
  }

  function statusLabel(m: Member): string {
    if (m.status === "active") return "active";
    const prefix = m.send_count && m.send_count > 1 ? `${m.send_count}× ` : "";
    return m.status === "expired" ? `${prefix}expired` : `${prefix}pending`;
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Team</h1>
          <p className="page-subtitle">Manage who has access to this team.</p>
        </div>
        <div className="page-actions">
          <Button onClick={() => setOpen(true)}>Invite member</Button>
        </div>
      </div>

      <Card>
        {loading ? (
          <p className="empty-state">Loading...</p>
        ) : (
          <div className="table-wrap">
            <table className="table">
              <thead>
                <tr>
                  <th>Name</th>
                  <th>Email</th>
                  <th>Role</th>
                  <th>Status</th>
                  <th></th>
                </tr>
              </thead>
              <tbody>
                {members.map((m) => (
                  <tr key={m.user_id || m.email}>
                    <td>{m.name}</td>
                    <td>{m.email}</td>
                    <td>
                      <span className="badge badge-active">{m.role}</span>
                    </td>
                    <td>
                      <span className={`badge badge-${m.status}`}>{statusLabel(m)}</span>
                    </td>
                    <td>
                      {m.status === "active" && m.role !== "owner" && (
                        <Button className="btn-sm" variant="danger" onClick={() => handleRemove(m.user_id)}>
                          Remove
                        </Button>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>

      <Modal open={open} onClose={() => setOpen(false)} title="Invite a member">
        <form onSubmit={handleInvite}>
          <label className="field">
            <span>Email</span>
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="teammate@company.com"
              required
            />
          </label>
          <label className="field">
            <span>Role</span>
            <select value={role} onChange={(e) => setRole(e.target.value)}>
              <option value="member">Member</option>
              <option value="admin">Admin</option>
            </select>
          </label>
          {error && <p className="field-error">{error}</p>}
          <Button type="submit" className="btn-full" disabled={submitting}>
            {submitting ? "Inviting..." : "Invite"}
          </Button>
        </form>
      </Modal>
    </div>
  );
}
