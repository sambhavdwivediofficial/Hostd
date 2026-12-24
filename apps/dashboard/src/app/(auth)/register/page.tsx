"use client";

import Link from "next/link";
import { FormEvent, useState, CSSProperties } from "react";

import logoImg from "../login/img.png";
import { useAuth } from "@/hooks/useAuth";
import { ApiError } from "@/lib/api";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";

export default function RegisterPage() {
  const { register } = useAuth();
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");
    setSubmitting(true);
    try {
      await register(email, password, name);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Registration failed. Please try again.");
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

            <h1 className="auth-heading">Create your account</h1>
            <p className="auth-subtitle">
              Get started with HOSTD to deploy and manage your infrastructure.
            </p>
          </div>

          <form onSubmit={handleSubmit}>
            <label className="field auth-stagger" style={stagger(1)}>
              <span>Full name</span>
              <input
                type="text"
                placeholder="Your Name"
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
                required
              />
            </label>

            <label className="field auth-stagger" style={stagger(3)}>
              <span>Password</span>
              <input
                type="password"
                placeholder="At least 8 characters"
                autoComplete="new-password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
                minLength={8}
              />
            </label>

            {error && <p className="field-error">{error}</p>}

            <div className="auth-stagger" style={stagger(4)}>
              <Button type="submit" className="btn-full" disabled={submitting}>
                {submitting ? "Creating account..." : "Create account"}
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
