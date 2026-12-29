"use client";

import Link from "next/link";
import { Suspense, FormEvent, useEffect, useState, CSSProperties } from "react";
import { useSearchParams } from "next/navigation";

import logoImg from "../login/img.png";
import { useAuth } from "@/hooks/useAuth";
import { useGuestOnly } from "@/hooks/useGuestOnly";
import { api, ApiError } from "@/lib/api";
import { isValidEmail } from "@/lib/validate";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { ConfirmationWait } from "@/components/auth/ConfirmationWait";

const STORAGE_KEY = "hostd_pending_register";
const INVITE_KEY = "hostd_invite_token";

interface PendingState {
  token: string;
  email: string;
  expiresAt: number;
}

export default function RegisterPage() {
  return (
    <Suspense fallback={null}>
      <RegisterPageInner />
    </Suspense>
  );
}

function RegisterPageInner() {
  const checkingGuest = useGuestOnly();
  const { completeAuth } = useAuth();
  const searchParams = useSearchParams();
  const prefilledEmail = searchParams.get("email") || "";
  const inviteToken = searchParams.get("invite");

  const [status, setStatus] = useState<"checking" | "form" | "pending">("checking");
  const [name, setName] = useState("");
  const [email, setEmail] = useState(prefilledEmail);
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [pending, setPending] = useState<PendingState | null>(null);

  useEffect(() => {
    if (checkingGuest) return;
    if (inviteToken) {
      sessionStorage.setItem(INVITE_KEY, inviteToken);
    }
    const raw = sessionStorage.getItem(STORAGE_KEY);
    if (raw) {
      try {
        const saved: PendingState = JSON.parse(raw);
        if (saved.expiresAt > Date.now()) {
          setPending(saved);
          setStatus("pending");
          return;
        }
      } catch {
        // ignore malformed state
      }
      sessionStorage.removeItem(STORAGE_KEY);
    }
    setStatus("form");
  }, [inviteToken, checkingGuest]);

  function clearPending() {
    sessionStorage.removeItem(STORAGE_KEY);
    setPending(null);
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");
    const trimmedEmail = email.trim();
    const trimmedName = name.trim();
    if (!trimmedName || !trimmedEmail) {
      setError("Fill in all fields.");
      return;
    }
    if (!isValidEmail(trimmedEmail)) {
      setError("Enter a valid email address.");
      return;
    }
    if (password.length < 8) {
      setError("Password must be at least 8 characters.");
      return;
    }
    setSubmitting(true);
    try {
      const res = await api.post<{ pending_token: string; expires_in: number }>(
        "/api/v1/auth/register/start",
        { email: trimmedEmail, password, name: trimmedName }
      );
      const state: PendingState = {
        token: res.pending_token,
        email: trimmedEmail,
        expiresAt: Date.now() + res.expires_in * 1000,
      };
      sessionStorage.setItem(STORAGE_KEY, JSON.stringify(state));
      setPending(state);
      setStatus("pending");
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Registration failed. Please try again.");
    } finally {
      setSubmitting(false);
    }
  }

  const stagger = (i: number) => ({ "--i": i } as CSSProperties);

  if (checkingGuest || status === "checking") {
    return (
      <div className="auth-page">
        <span className="spinner" />
      </div>
    );
  }

  if (status === "pending" && pending) {
    return (
      <div className="auth-page">
        <div className="auth-wrapper">
          <Card className="auth-card auth-card--pro">
            <ConfirmationWait
              pollUrl="/api/v1/auth/register/poll"
              pendingToken={pending.token}
              email={pending.email}
              expiresAt={pending.expiresAt}
              onConfirmed={(token) => {
                clearPending();
                completeAuth(token);
              }}
              onExpired={() => {
                clearPending();
                setStatus("form");
                setError("That link expired. Please register again.");
              }}
            />
          </Card>
        </div>
      </div>
    );
  }

  return (
    <div className="auth-page">
      <div className="auth-wrapper">
        <Card className="auth-card auth-card--pro">
          <div className="auth-header auth-stagger" style={stagger(0)}>
            <div className="auth-brand-inside" aria-label="HOSTD">
              <img
                src={logoImg.src}
                alt="HOSTD"
                className="auth-logo-img"
                width={52}
                height={52}
              />
            </div>

            <h1 className="auth-heading">Create your account</h1>
            <p className="auth-subtitle">
              Get started with HOSTD to deploy and manage your infrastructure.
            </p>
          </div>

          <a
            href={`${process.env.NEXT_PUBLIC_API_BASE_URL || "http://localhost:8080"}/api/v1/auth/github`}
            className="btn btn-secondary btn-full"
            style={{
              marginBottom: 18,
              textDecoration: "none",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
              gap: 8,
            }}
          >
            <GitHubIcon />
            <span>GitHub</span>
          </a>
          <div className="auth-divider">or</div>

          <form onSubmit={handleSubmit} noValidate>
            <label className="field auth-stagger" style={stagger(1)}>
              <span>Full name</span>
              <input
                type="text"
                placeholder="Your name"
                autoComplete="name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                required
              />
            </label>

            <label className="field auth-stagger" style={stagger(2)}>
              <span>Email address</span>
              <input
                type="email"
                placeholder="you@company.com"
                autoComplete="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                readOnly={!!prefilledEmail}
                required
              />
            </label>

            <label className="field auth-stagger" style={stagger(3)}>
              <span>Password</span>
              <div className="field-password">
                <input
                  type={showPassword ? "text" : "password"}
                  placeholder="At least 8 characters"
                  autoComplete="new-password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  required
                  minLength={8}
                />
                <button
                  type="button"
                  className="field-toggle"
                  onClick={() => setShowPassword((v) => !v)}
                  aria-label={showPassword ? "Hide password" : "Show password"}
                  tabIndex={-1}
                >
                  {showPassword ? <EyeOffIcon /> : <EyeIcon />}
                </button>
              </div>
            </label>

            {error && <p className="field-error">{error}</p>}

            <div className="auth-stagger" style={stagger(4)}>
              <Button type="submit" className="btn-full" disabled={submitting}>
                {submitting ? "Sending confirmation..." : "Create account"}
              </Button>
            </div>
          </form>

          <p className="auth-switch auth-stagger" style={stagger(5)}>
            Already have an account? <Link href="/login">Sign in</Link>
          </p>
        </Card>
      </div>
    </div>
  );
}

function GitHubIcon() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true" style={{ display: "block", flexShrink: 0, overflow: "visible" }}>
      <path d="M12 0C5.37 0 0 5.37 0 12c0 5.31 3.435 9.795 8.205 11.385.6.105.825-.255.825-.57 0-.285-.015-1.23-.015-2.235-3.015.555-3.795-.735-4.035-1.41-.135-.345-.72-1.41-1.23-1.695-.42-.225-1.02-.78-.015-.795.945-.015 1.62.87 1.845 1.23 1.08 1.815 2.805 1.305 3.495.99.105-.78.42-1.305.765-1.605-2.67-.3-5.46-1.335-5.46-5.925 0-1.305.465-2.385 1.23-3.225-.12-.3-.54-1.53.12-3.18 0 0 1.005-.315 3.3 1.23.96-.27 1.98-.405 3-.405s2.04.135 3 .405c2.295-1.56 3.3-1.23 3.3-1.23.66 1.65.24 2.88.12 3.18.765.84 1.23 1.905 1.23 3.225 0 4.605-2.805 5.625-5.475 5.925.435.375.81 1.095.81 2.22 0 1.605-.015 2.895-.015 3.3 0 .315.225.69.825.57A12.02 12.02 0 0 0 24 12c0-6.63-5.37-12-12-12z" />
    </svg>
  );
}

function EyeIcon() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
      <path d="M1 12s4-7 11-7 11 7 11 7-4 7-11 7-11-7-11-7Z" />
      <circle cx="12" cy="12" r="3" />
    </svg>
  );
}

function EyeOffIcon() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
      <path d="M17.94 17.94A10.94 10.94 0 0 1 12 19c-7 0-11-7-11-7a20.3 20.3 0 0 1 5.17-5.94M9.9 4.24A10.4 10.4 0 0 1 12 4c7 0 11 7 11 7a20.4 20.4 0 0 1-3.22 4.27M14.12 14.12a3 3 0 1 1-4.24-4.24" />
      <path d="M1 1l22 22" />
    </svg>
  );
}
