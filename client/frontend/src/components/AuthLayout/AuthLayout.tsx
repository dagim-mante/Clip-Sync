import type { ReactNode } from "react";

type Props = {
  title: string;
  subtitle: string;
  children: ReactNode;
  footer?: ReactNode;
};

export default function AuthLayout({ title, subtitle, children, footer }: Props) {
  return (
    <div className="auth">
      <span className="wordmark auth__wordmark">ClipSync</span>
      <main className="auth__panel">
        <header className="auth__header">
          <h1 className="auth__title">{title}</h1>
          <p className="auth__subtitle">{subtitle}</p>
        </header>
        {children}
        {footer && <p className="auth__footer">{footer}</p>}
      </main>
    </div>
  );
}
