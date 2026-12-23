import { AuthTopBar } from "../AuthLayout/AuthLayout";

/** Shown while the stored session is being restored at startup. */
export default function Splash() {
  return (
    <div className="auth">
      <AuthTopBar />
      <div className="splash" role="status">
        <span className="spinner spinner--lg" aria-hidden="true" />
        <span className="splash__label">Loading…</span>
      </div>
    </div>
  );
}
