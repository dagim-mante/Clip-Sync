import { Navigate, Outlet, useLocation } from "react-router";
import { State } from "../api/session";
import { isSignedIn, useSession } from "../context/SessionContext";
import Splash from "../components/Splash";

/** Renders the child routes only for a signed-in user; otherwise sends them to /login. */
export default function ProtectedRoute() {
  const { status } = useSession();
  const location = useLocation();

  if (status.state === State.StateRestoring) return <Splash />;
  if (!isSignedIn(status.state)) {
    return <Navigate to="/login" replace state={{ from: location.pathname }} />;
  }
  return <Outlet />;
}
