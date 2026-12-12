import { Download, FileText } from 'lucide-react'
import { useState } from 'react'
import { cn } from '../../lib/cn.ts'
import { isMediaMessage } from '../../lib/messageStatus.ts'
import { messageMediaUrl } from '../../services/messages.ts'
import type { Message } from '../../types/message.ts'

type Props = {
  message: Message
  className?: string
}

export default function MediaPreview({ message, className }: Props) {
  const [failed, setFailed] = useState(false)
  const content = message.content ?? {}
  if (!isMediaMessage(message)) {
    return null
  }

  if (failed || !content.media_path) {
    return (
      <p className={cn('mb-1 text-[0.75rem] opacity-80', className)}>
        {content.media_error
          ? 'Media gagal diproses.'
          : content.media_pending
            ? 'Media sedang diproses…'
            : 'Media tidak tersedia.'}
      </p>
    )
  }

  const src = messageMediaUrl(message.id)
  const name = content.media_name || 'Media'

  if (message.type === 'image' || message.type === 'sticker') {
    return (
      <img
        src={src}
        alt={name}
        loading="lazy"
        onError={() => setFailed(true)}
        className={cn('mb-1 max-h-64 w-auto max-w-full rounded-md bg-black/5 object-contain', className)}
      />
    )
  }

  if (message.type === 'video') {
    return (
      <video
        src={src}
        controls
        preload="metadata"
        onError={() => setFailed(true)}
        className={cn('mb-1 max-h-64 w-full max-w-xs rounded-md bg-black/10', className)}
      />
    )
  }

  if (message.type === 'audio') {
    return (
      <audio
        src={src}
        controls
        preload="metadata"
        onError={() => setFailed(true)}
        className={cn('mb-1 w-full max-w-xs', className)}
      />
    )
  }

  return (
    <a
      href={src}
      download={name}
      onClick={(event) => event.stopPropagation()}
      className={cn(
        'mb-1 flex items-center gap-2 text-[0.8125rem] underline underline-offset-2',
        className,
      )}
    >
      <FileText className="h-4 w-4 shrink-0" strokeWidth={1.75} aria-hidden="true" />
      <span className="min-w-0 flex-1 truncate">{name}</span>
      <Download className="h-4 w-4 shrink-0" strokeWidth={1.75} aria-hidden="true" />
    </a>
  )
}
