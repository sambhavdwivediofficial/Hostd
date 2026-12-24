interface MetricsChartProps {
  label: string;
  percent: number;
}

export function MetricsChart({ label, percent }: MetricsChartProps) {
  const value = Math.max(0, Math.min(100, percent));
  const color = value > 85 ? "var(--danger)" : value > 60 ? "var(--warning)" : "var(--accent)";

  return (
    <div style={{ marginBottom: 18 }}>
      <div style={{ display: "flex", justifyContent: "space-between", fontSize: 13, marginBottom: 6 }}>
        <span style={{ color: "var(--text-secondary)" }}>{label}</span>
        <span style={{ fontWeight: 600 }}>{value.toFixed(1)}%</span>
      </div>
      <div style={{ height: 8, background: "var(--bg)", borderRadius: 999, overflow: "hidden" }}>
        <div
          style={{
            height: "100%",
            width: `${value}%`,
            background: color,
            transition: "width 0.4s ease",
          }}
        />
      </div>
    </div>
  );
}
