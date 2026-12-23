import { useState, type ReactNode } from "react";
import { NavLink } from "react-router";
import { LogOut, MonitorSmartphone, SlidersHorizontal } from "lucide-react";
import { useSession } from "../../context/SessionContext";
import Logo from "../Logo";
import ThemeToggle from "../ThemeToggle";
import Button from "../Button";

/** Signed-in window: sidebar navigation and account on the left, the page on the right. */
export default function AppShell({ children }: { children: ReactNode }) {
  const { status, logout } = useSession();
  const [busy, setBusy] = useState(false);

  async function handleLogout() {
    setBusy(true);
    try {
      await logout();
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="shell">
      <aside className="sidebar">
        <Logo height={32} className="sidebar__logo" />
        <nav className="sidebar__nav" aria-label="Main">
          <NavLink to="/devices" className="nav-item">
            <MonitorSmartphone size={18} strokeWidth={1.75} aria-hidden="true" />
            Devices
          </NavLink>
          <NavLink to="/settings" className="nav-item">
            <SlidersHorizontal size={18} strokeWidth={1.75} aria-hidden="true" />
            Settings
          </NavLink>
        </nav>
        <div className="sidebar__account">
          <div className="sidebar__user">
            {status.user && (
              <div className="sidebar__who">
                <span className="sidebar__name">{status.user.name}</span>
                <span className="sidebar__email">{status.user.email}</span>
              </div>
            )}
            <ThemeToggle variant="icon" />
          </div>
          <Button variant="secondary" size="sm" block onClick={handleLogout} loading={busy}>
            <LogOut size={16} strokeWidth={1.75} aria-hidden="true" />
            Sign out
          </Button>
        </div>
      </aside>
      <main className="page">{children}</main>
    </div>
  );
}
