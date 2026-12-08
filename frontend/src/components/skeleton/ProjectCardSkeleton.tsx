export default function ProjectCardSkeleton() {
  return (
    <div className="bg-surface-2 border border-border rounded-lg p-6 animate-pulse">
      <div className="flex items-center gap-3 mb-3">
        <div className="w-10 h-10 rounded-lg bg-surface-3 shrink-0" />
        <div className="flex-1">
          <div className="h-5 w-40 bg-surface-3 rounded" />
        </div>
        <div className="h-4 w-14 bg-surface-3 rounded" />
      </div>
      <div className="h-4 w-full bg-surface-3 rounded mb-1" />
      <div className="h-4 w-4/5 bg-surface-3 rounded mb-3.5" />
      <div className="flex gap-2">
        <div className="h-4 w-14 bg-surface-3 rounded" />
        <div className="h-4 w-12 bg-surface-3 rounded" />
        <div className="h-4 w-14 bg-surface-3 rounded" />
      </div>
    </div>
  );
}
