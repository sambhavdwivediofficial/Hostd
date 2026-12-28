"use client";

import Link from "next/link";
import { FormEvent, useState, CSSProperties } from "react";

import logoImg from "./img.png";
import { useAuth } from "@/hooks/useAuth";
import { ApiError } from "@/lib/api";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";

export default function LoginPage() {
  const { login } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");
    const trimmedEmail = email.trim();
    if (!trimmedEmail || !password) {
      setError("Enter your email and password.");
      return;
    }
    setSubmitting(true);
    try {
      await login(trimmedEmail, password);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Invalid email or password.");
    } finally {
      setSubmitting(false);
    }
  }

  const stagger = (i: number) => ({ "--i": i } as CSSProperties);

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

            <h1 className="auth-heading">Welcome back</h1>
            <p className="auth-subtitle">
              Sign in to manage your deployments and infrastructure.
            </p>
          </div>

          <a
            href={`${process.env.NEXT_PUBLIC_API_BASE_URL || "http://localhost:8080"}/api/v1/auth/github`}
            className="btn btn-secondary btn-full"
            style={{ marginBottom: 18, textDecoration: "none" }}
          >
            Continue with GitHub
          </a>
          <div className="auth-divider">or</div>

          <form onSubmit={handleSubmit} noValidate>
            <label className="field auth-stagger" style={stagger(1)}>
              <span>Email address</span>
              <input
                type="email"
                placeholder="you@company.com"
                autoComplete="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
              />
            </label>

            <label className="field auth-stagger" style={stagger(2)}>
              <span>Password</span>
              <div className="field-password">
                <input
                  type={showPassword ? "text" : "password"}
                  placeholder="Enter your password"
                  autoComplete="current-password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  required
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

            <div className="auth-stagger" style={stagger(3)}>
              <Button type="submit" className="btn-full" disabled={submitting}>
                {submitting ? "Signing in..." : "Sign in"}
              </Button>
            </div>
          </form>

          <p className="auth-switch auth-stagger" style={stagger(4)}>
            Don&apos;t have an account? <Link href="/register">Create one</Link>
          </p>
        </Card>
      </div>
    </div>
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
