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
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");
    setSubmitting(true);
    try {
      await login(email, password);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Invalid email or password.");
    } finally {
      setSubmitting(false);
    }
  }

  const stagger = (i: number) => ({ "--i": i } as CSSProperties);

  return (
    <div className="auth-page auth-page--enter">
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
              Sign in to your account to manage deployments and infrastructure.
            </p>
          </div>

          <form onSubmit={handleSubmit}>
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
              <input
                type="password"
                placeholder="Enter your password"
                autoComplete="current-password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
              />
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
