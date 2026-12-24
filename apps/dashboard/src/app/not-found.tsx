import Link from "next/link";

export default function NotFound() {
  return (
    <div className="notfound-page">
      <div className="notfound-content">
        <span className="notfound-code">404</span>
        <h1 className="notfound-title">This page doesn&apos;t exist</h1>
        <p className="notfound-subtitle">
          The page you&apos;re looking for was moved, deleted, or never existed.
        </p>
        <Link href="/dashboard" className="btn btn-primary">
          Back to dashboard
        </Link>
      </div>
    </div>
  );
}
