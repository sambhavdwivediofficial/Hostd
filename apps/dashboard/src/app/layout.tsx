import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "HOSTD",
  description: "Build, deploy and manage your own web servers",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
