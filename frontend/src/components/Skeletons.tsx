export function KpiSkeletonLoader() {
  return (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-5">
      {Array.from({ length: 5 }).map((_, i) => (
        <div key={i} className="panel flex min-h-[118px] flex-col justify-between">
          <div className="skeleton h-3 w-24 rounded" />
          <div className="skeleton h-8 w-20 rounded" />
          <div className="skeleton h-2.5 w-32 rounded" />
        </div>
      ))}
    </div>
  );
}

export function ChartSkeletonLoader({ height = 280 }: { height?: number }) {
  return (
    <div className="panel">
      <div className="mb-4 flex items-center justify-between">
        <div className="skeleton h-3.5 w-44 rounded" />
        <div className="skeleton h-3 w-24 rounded" />
      </div>
      <div className="skeleton rounded" style={{ height }} />
    </div>
  );
}

export function TableRowSkeleton({ cols = 7 }: { cols?: number }) {
  return (
    <tr className="border-b border-subtle">
      {Array.from({ length: cols }).map((_, i) => (
        <td key={i} className="px-3 py-3">
          <div className="skeleton h-3 w-full max-w-[120px] rounded" />
        </td>
      ))}
    </tr>
  );
}
