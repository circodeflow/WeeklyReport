import { useEffect, useRef, type ReactNode } from 'react'
import { Button } from '@hi-ui/hiui'
import { Minimize2 } from 'lucide-react'

export function FullscreenReader({ children, onClose }: {
  children: ReactNode
  onClose: () => void
}) {
  const dialog = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const el = dialog.current!
    const overflow = document.body.style.overflow
    el.showModal()
    document.body.style.overflow = 'hidden'
    return () => {
      el.close()
      document.body.style.overflow = overflow
    }
  }, [])
  return (
    <dialog ref={dialog} className="wr-fullscreen" aria-labelledby="wr-fullscreen-title" onCancel={(e) => {
      e.preventDefault()
      onClose()
    }}>
      <div className="wr-fullscreen-header">
        <strong id="wr-fullscreen-title">周报全屏阅读</strong>
        <Button onClick={onClose} autoFocus><Minimize2 size={15} />退出全屏</Button>
      </div>
      {children}
    </dialog>
  )
}
