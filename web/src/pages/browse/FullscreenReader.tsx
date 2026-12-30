import { useEffect, useRef, useState, type ReactNode } from 'react'
import { Button } from '@hi-ui/hiui'
import { Minimize2 } from 'lucide-react'

export function FullscreenReader({ children, onClose }: {
  children: ReactNode
  onClose: () => void
}) {
  const [touchControls, setTouchControls] = useState(false)
  const dialog = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const el = dialog.current!
    const overflow = document.body.style.overflow
    el.showModal()
    el.focus()
    document.body.style.overflow = 'hidden'
    return () => {
      el.close()
      document.body.style.overflow = overflow
    }
  }, [])
  return (
    <dialog ref={dialog} className={'wr-fullscreen' + (touchControls ? ' controls-visible' : '')} tabIndex={-1} aria-label="周报全屏阅读" onCancel={(e) => {
      e.preventDefault()
      onClose()
    }}>
      <div className="wr-fullscreen-reveal" aria-hidden="true" onPointerDown={e => {
        if (e.pointerType === 'touch') setTouchControls(v => !v)
      }} />
      <div className="wr-fullscreen-header">
        <Button onClick={onClose}><Minimize2 size={15} />退出全屏</Button>
      </div>
      {children}
    </dialog>
  )
}
