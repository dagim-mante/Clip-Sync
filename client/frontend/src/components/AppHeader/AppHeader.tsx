import { useState } from "react";
import { NavLink } from "react-router";
import { useSession } from "../../context/SessionContext";
import Button from "../Button";

export default function AppHeader() {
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
    <header className="app-header">
      <div className="app-header__nav">
        <span className="wordmark">ClipSync</span>
        <nav className="nav" aria-label="Main">
          <NavLink to="/devices" className="nav__link">Devices</NavLink>
          <NavLink to="/settings" className="nav__link">Settings</NavLink>
        </nav>
      </div>
      <div className="app-header__account">
        {status.user && (
          <span className="app-header__user">
            <span className="app-header__name">{status.user.name}</span>
            <span className="app-header__email">{status.user.email}</span>
          </span>
        )}
        <Button variant="secondary" size="sm" onClick={handleLogout} loading={busy}>
          Sign out
        </Button>
      </div>
    </header>
  );
}
