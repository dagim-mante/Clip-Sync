import type { ReactNode } from "react";
import Logo from "../Logo";
import ThemeToggle from "../ThemeToggle";
import AuthTabs from "../AuthTabs";

type Props = {
  title: string;
  subtitle: string;
  children: ReactNode;
};

export default function AuthLayout({ title, subtitle, children }: Props) {
  return (
    <div className="auth">
      <AuthTopBar />
      <main className="auth__main">
        <AuthTabs />
        <section className="auth__card">
          <header className="auth__header">
            <h1 className="auth__title">{title}</h1>
            <p className="auth__subtitle">{subtitle}</p>
          </header>
          {children}
        </section>
      </main>
    </div>
  );
}

/** Logo on the left, theme toggle on the right. Shared with the startup splash. */
export function AuthTopBar() {
  return (
    <header className="auth__top">
      <Logo height={36} />
      <ThemeToggle />
    </header>
  );
}
