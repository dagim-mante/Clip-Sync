import { X } from "lucide-react";
import type { Toast } from "../../context/ToastContext";

type Props = { toasts: Toast[]; onDismiss: (id: number) => void };

export default function Toaster({ toasts, onDismiss }: Props) {
  return (
    <div className="toaster" aria-live="polite" aria-relevant="additions">
      {toasts.map((t) => (
        <div key={t.id} className={`toast toast--${t.tone}`} role={t.tone === "error" ? "alert" : "status"}>
          <span className="toast__dot" aria-hidden="true" />
          <div className="toast__body">
            <p className="toast__title">{t.title}</p>
            {t.description && <p className="toast__description">{t.description}</p>}
          </div>
          <button className="toast__close" onClick={() => onDismiss(t.id)} aria-label="Dismiss">
            <X size={14} strokeWidth={2} aria-hidden="true" />
          </button>
        </div>
      ))}
    </div>
  );
}
