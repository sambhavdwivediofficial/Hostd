"use client";

import { useEffect, useRef, useState } from "react";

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
  const [secondsLeft, setSecondsLeft] = useState(
    Math.max(0, Math.round((expiresAt - Date.now()) / 1000))
  );
  const doneRef = useRef(false);

  useEffect(() => {
    const tick = setInterval(() => {
      setSecondsLeft(Math.max(0, Math.round((expiresAt - Date.now()) / 1000)));
    }, 1000);
    return () => clearInterval(tick);
  }, [expiresAt]);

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

  useEffect(() => {
    if (secondsLeft === 0 && !doneRef.current) {
      doneRef.current = true;
      onExpired();
    }
  }, [secondsLeft, onExpired]);

  const minutes = Math.floor(secondsLeft / 60);
  const seconds = secondsLeft % 60;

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
      <p className="confirm-wait-timer">
        Link expires in {minutes}:{seconds.toString().padStart(2, "0")}
      </p>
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
