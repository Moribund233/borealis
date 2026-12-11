import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { MessageSquare, Send, X } from 'lucide-react';
import { createLabComment } from '../../services/api';
import { guestAuthor } from '../../utils/identity';
import { useI18n } from '../../i18n/LocaleProvider';

/** 实验室评论的底部发送条：发送与关闭都在这里，气泡层只负责展示。 */
export default function CommentComposer({
  slug,
  bubblesVisible,
  onToggleBubbles,
}: {
  slug: string;
  bubblesVisible: boolean;
  onToggleBubbles: () => void;
}) {
  const { t } = useI18n();
  const queryClient = useQueryClient();
  const [draft, setDraft] = useState('');

  const send = useMutation({
    mutationFn: (content: string) => createLabComment(slug, guestAuthor(), content),
    onSuccess: () => {
      setDraft('');
      queryClient.invalidateQueries({ queryKey: ['lab-comments', slug] });
    },
  });

  const submit = () => {
    if (draft.trim() && !send.isPending) send.mutate(draft.trim());
  };

  return (
    <div className="mx-auto flex w-full max-w-[640px] items-center gap-2 rounded-lg border border-border bg-surface-2/90 p-2 shadow-lg backdrop-blur">
      <textarea
        value={draft}
        onChange={e => setDraft(e.target.value)}
        onKeyDown={e => {
          if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault();
            submit();
          }
        }}
        placeholder={t('lab.commentPlaceholder')}
        rows={1}
        maxLength={10000}
        className="min-w-0 flex-1 resize-none bg-transparent px-2 py-1 text-xs text-text placeholder:text-text-dim focus:outline-none"
      />
      <button
        type="button"
        onClick={submit}
        disabled={!draft.trim() || send.isPending}
        title={t('lab.commentSend')}
        className="flex h-8 w-8 shrink-0 items-center justify-center rounded border border-cyan/40 bg-cyan/10 text-cyan transition-colors hover:bg-cyan/20 disabled:cursor-not-allowed disabled:opacity-40"
      >
        <Send className="h-3.5 w-3.5" />
      </button>
      {/* 底部常驻，这里只切换气泡层的显隐，不再有右上角总开关。 */}
      <button
        type="button"
        onClick={onToggleBubbles}
        title={t(bubblesVisible ? 'lab.hideBubbles' : 'lab.showBubbles')}
        className="flex h-8 w-8 shrink-0 items-center justify-center rounded border border-border text-text-dim transition-colors hover:border-cyan hover:text-cyan"
      >
        {bubblesVisible ? <X className="h-3.5 w-3.5" /> : <MessageSquare className="h-3.5 w-3.5" />}
      </button>
    </div>
  );
}
