export default function PostCardSkeleton() {
  return (
    <div className="bg-surface-2 border border-border rounded p-5 animate-pulse">
      <div className="flex gap-3 mb-2">
        <div className="h-3 w-16 bg-surface-3 rounded" />
        <div className="h-3 w-20 bg-surface-3 rounded" />
        <div className="h-3 w-14 bg-surface-3 rounded" />
        <div className="h-3 w-16 bg-surface-3 rounded ml-auto" />
      </div>
      <div className="h-5 w-3/4 bg-surface-3 rounded mb-2" />
      <div className="h-4 w-full bg-surface-3 rounded mb-1" />
      <div className="h-4 w-5/6 bg-surface-3 rounded mb-3" />
      <div className="flex gap-1.5">
        <div className="h-4 w-12 bg-surface-3 rounded" />
        <div className="h-4 w-14 bg-surface-3 rounded" />
        <div className="h-4 w-10 bg-surface-3 rounded" />
      </div>
    </div>
  );
}
