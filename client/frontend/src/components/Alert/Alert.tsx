import type { ReactNode } from "react";

type Props = { children: ReactNode; tone?: "error" | "info" };

export default function Alert({ children, tone = "error" }: Props) {
  return (
    <div className={`alert alert--${tone}`} role="alert">
      {children}
    </div>
  );
}
