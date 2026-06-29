export default function ArticleSkeleton() {
  return (
    <div className="animate-pulse">
      <div className="flex gap-4 mb-3">
        <div className="h-3 w-16 bg-surface-3 rounded" />
        <div className="h-3 w-20 bg-surface-3 rounded" />
        <div className="h-3 w-14 bg-surface-3 rounded" />
      </div>
      <div className="h-8 w-4/5 bg-surface-3 rounded mb-4" />
      <div className="flex gap-1.5 mb-8">
        <div className="h-4 w-10 bg-surface-3 rounded" />
        <div className="h-4 w-16 bg-surface-3 rounded" />
        <div className="h-4 w-12 bg-surface-3 rounded" />
      </div>
      <div className="space-y-3">
        <div className="h-4 w-full bg-surface-3 rounded" />
        <div className="h-4 w-11/12 bg-surface-3 rounded" />
        <div className="h-4 w-4/5 bg-surface-3 rounded" />
        <div className="h-4 w-full bg-surface-3 rounded" />
        <div className="h-4 w-3/4 bg-surface-3 rounded" />
      </div>
      <div className="h-1 w-full my-6 bg-surface-3 rounded" />
      <div className="space-y-3">
        <div className="h-4 w-full bg-surface-3 rounded" />
        <div className="h-4 w-5/6 bg-surface-3 rounded" />
        <div className="h-4 w-full bg-surface-3 rounded" />
      </div>
    </div>
  );
}
