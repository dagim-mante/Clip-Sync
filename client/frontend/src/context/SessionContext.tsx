import { createContext, useContext, useEffect, useRef, useState, type ReactNode } from "react";
import { Events } from "@wailsio/runtime";
import { AuthService } from "../api/auth";
import { AUTH_CHANGED, REASON_SESSION_EXPIRED, State, type Status } from "../api/session";
import { useToast } from "./ToastContext";

type SessionValue = {
  status: Status;
  /** Apply a status the backend returned directly (e.g. in an AuthResult). */
  setStatus: (status: Status) => void;
  logout: () => Promise<void>;
};

const initial: Status = { state: State.StateRestoring, user: null, lastEmail: "" };

const SessionContext = createContext<SessionValue | null>(null);

export function isSignedIn(state: State) {
  return state === State.StateLoggedIn || state === State.StateOffline;
}

export function SessionProvider({ children }: { children: ReactNode }) {
  const [status, setStatus] = useState<Status>(initial);
  const toast = useToast();
  const prev = useRef<Status>(initial);

  useEffect(() => {
    // Subscribe first so a change that lands while Status() is in flight isn't lost.
    const off = Events.On(AUTH_CHANGED, (ev) => setStatus(ev.data as Status));
    AuthService.Status()
      .then((st) => setStatus((cur) => (cur === initial ? st : cur)))
      .catch((err) => console.error("session status:", err));
    return off;
  }, []);

  // Tell the user when the session ends without them asking (refresh rejected).
  useEffect(() => {
    const was = prev.current;
    prev.current = status;
    const ended = was.state !== State.StateLoggedOut && status.state === State.StateLoggedOut;
    if (ended && status.reason === REASON_SESSION_EXPIRED) {
      toast.error("Session expired", "Sign in again to keep syncing.");
    }
  }, [status, toast]);

  async function logout() {
    try {
      const result = await AuthService.Logout();
      setStatus(result.status);
      toast.success("Signed out", "See you next time.");
    } catch (err) {
      console.error("logout:", err);
      toast.error("Couldn’t sign out", "Something went wrong. Try again.");
    }
  }

  return (
    <SessionContext.Provider value={{ status, setStatus, logout }}>
      {children}
    </SessionContext.Provider>
  );
}

export function useSession() {
  const ctx = useContext(SessionContext);
  if (!ctx) throw new Error("useSession must be used inside <SessionProvider>");
  return ctx;
}
