"use client";

import { useEffect, useRef } from "react";

import { api } from "@/lib/api";

interface ConfirmationWaitProps {
  pollUrl: string;
  pendingToken: string;
  email: string;
  expiresAt: number;
  onConfirmed: (token: string) => void;
  onExpired: () => void;
}

interface PollResponse {
  status: "pending" | "confirmed" | "expired";
  token?: string;
}

export function ConfirmationWait({
  pollUrl,
  pendingToken,
  email,
  expiresAt,
  onConfirmed,
  onExpired,
}: ConfirmationWaitProps) {
  const doneRef = useRef(false);

  useEffect(() => {
    const remaining = expiresAt - Date.now();
    if (remaining <= 0) {
      onExpired();
      return;
    }
    const timeout = setTimeout(() => {
      if (!doneRef.current) {
        doneRef.current = true;
        onExpired();
      }
    }, remaining);
    return () => clearTimeout(timeout);
  }, [expiresAt, onExpired]);

  useEffect(() => {
    let stopped = false;

    async function poll() {
      if (stopped || doneRef.current) return;
      try {
        const res = await api.get<PollResponse>(`${pollUrl}?token=${pendingToken}`);
        if (res.status === "confirmed" && res.token) {
          doneRef.current = true;
          onConfirmed(res.token);
          return;
        }
        if (res.status === "expired") {
          doneRef.current = true;
          onExpired();
          return;
        }
      } catch {
        // transient network error, keep polling
      }
      if (!stopped) {
        setTimeout(poll, 2500);
      }
    }

    poll();
    return () => {
      stopped = true;
    };
  }, [pollUrl, pendingToken, onConfirmed, onExpired]);

  return (
    <div className="confirm-wait">
      <div className="confirm-wait-icon">
        <MailIcon />
      </div>
      <h2 className="confirm-wait-title">Check your inbox</h2>
      <p className="confirm-wait-subtitle">
        We sent a confirmation link to <strong>{email}</strong>. Open it to continue — this
        window will update automatically.
      </p>
      <div className="confirm-wait-status">
        <span className="confirm-wait-dots">
          <span></span>
          <span></span>
          <span></span>
        </span>
        <span>Waiting</span>
      </div>
      <p className="confirm-wait-timer">This link is valid for 5 minutes.</p>
    </div>
  );
}

function MailIcon() {
  return (
    <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.6">
      <rect x="3" y="5" width="18" height="14" rx="2" />
      <path d="M3 7l9 6 9-6" />
    </svg>
  );
}
