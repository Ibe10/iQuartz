import { ErrorNotice } from './ErrorNotice.tsx'
import { Modal } from './Modal.tsx'

interface Props {
  title: string
  message: string
  confirmLabel: string
  pending: boolean
  error: Error | null
  onConfirm: () => void
  onClose: () => void
}

/** Asks before a destructive action and stays open to show why it failed. */
export function ConfirmModal({ title, message, confirmLabel, pending, error, onConfirm, onClose }: Props) {
  return (
    <Modal title={title} onClose={onClose} busy={pending}>
      <p>{message}</p>
      {error && <ErrorNotice message={error.message} />}
      <footer className="modal-actions">
        <button type="button" onClick={onClose} disabled={pending}>
          Go back
        </button>
        <button type="button" className="danger" onClick={onConfirm} disabled={pending}>
          {pending ? 'Working…' : confirmLabel}
        </button>
      </footer>
    </Modal>
  )
}
