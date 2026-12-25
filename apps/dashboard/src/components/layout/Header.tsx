"use client";

import { useAuth } from "@/hooks/useAuth";

export function Header() {
  const { user } = useAuth();

  return (
    <header className="header">
      <div className="header-spacer" />
      <div className="header-user">
        {user && <span className="header-user-name">{user.name}</span>}
      </div>
    </header>
  );
}
