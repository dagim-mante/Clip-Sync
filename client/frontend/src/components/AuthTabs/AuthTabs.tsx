import { NavLink } from "react-router";

/** The "Sign in / Create account" segmented control above the auth card. */
export default function AuthTabs() {
  return (
    <nav className="segmented" aria-label="Account">
      <NavLink to="/login" replace className="segmented__item">Sign in</NavLink>
      <NavLink to="/register" replace className="segmented__item">Create account</NavLink>
    </nav>
  );
}
