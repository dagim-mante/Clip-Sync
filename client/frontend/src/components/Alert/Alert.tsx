import type { ReactNode } from "react";
import { Info, X } from "lucide-react";

type Props = { children: ReactNode; tone?: "error" | "info" | "brand"; onDismiss?: () => void };

export default function Alert({ children, tone = "error", onDismiss }: Props) {
  return (
    <div className={`alert alert--${tone}`} role={tone === "error" ? "alert" : "status"}>
      <Info className="alert__icon" size={18} strokeWidth={1.75} aria-hidden="true" />
      <div className="alert__body">{children}</div>
      {onDismiss && (
        <button type="button" className="alert__close" onClick={onDismiss} aria-label="Dismiss">
          <X size={16} strokeWidth={2} aria-hidden="true" />
        </button>
      )}
    </div>
  );
}
