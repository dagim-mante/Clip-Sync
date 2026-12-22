import { Navigate, Outlet, useLocation } from "react-router";
import { State } from "../api/session";
import { isSignedIn, useSession } from "../context/SessionContext";
import Splash from "../components/Splash";

/** Sign-in and sign-up screens: a signed-in user is sent on to where they were going. */
export default function PublicOnlyRoute() {
  const { status } = useSession();
  const location = useLocation();

  if (status.state === State.StateRestoring) return <Splash />;
  if (isSignedIn(status.state)) {
    const from = (location.state as { from?: string } | null)?.from;
    return <Navigate to={from && from !== "/login" ? from : "/devices"} replace />;
  }
  return <Outlet />;
}
