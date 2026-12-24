"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

const links = [
  { href: "/dashboard", label: "Overview" },
  { href: "/dashboard/servers", label: "Servers" },
  { href: "/dashboard/deployments", label: "Deployments" },
  { href: "/dashboard/domains", label: "Domains" },
  { href: "/dashboard/databases", label: "Databases" },
  { href: "/dashboard/backups", label: "Backups" },
  { href: "/dashboard/monitoring", label: "Monitoring" },
  { href: "/dashboard/files", label: "Files" },
  { href: "/dashboard/security", label: "Security" },
  { href: "/dashboard/team", label: "Team" },
  { href: "/dashboard/settings", label: "Settings" },
];

export function Sidebar() {
  const pathname = usePathname();

  return (
    <aside className="sidebar">
      <div className="sidebar-logo">HOSTD</div>
      <nav className="sidebar-nav">
        {links.map((link) => (
          <Link
            key={link.href}
            href={link.href}
            className={`sidebar-link ${pathname === link.href ? "active" : ""}`}
          >
            {link.label}
          </Link>
        ))}
      </nav>
    </aside>
  );
}
