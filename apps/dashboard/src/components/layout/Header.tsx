"use client";

import { useAuth } from "@/hooks/useAuth";

export function Header() {
  const { user, logout } = useAuth();

  return (
    <header className="header">
      <div className="header-spacer" />
      <div className="header-user">
        {user && <span className="header-user-name">{user.name}</span>}
        <button className="btn btn-secondary" onClick={logout}>
          Log out
        </button>
      </div>
    </header>
  );
}
