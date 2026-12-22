import { HashRouter, Navigate, Route, Routes } from "react-router";
import { ToastProvider } from "../context/ToastContext";
import { SessionProvider } from "../context/SessionContext";
import ProtectedRoute from "./ProtectedRoute";
import PublicOnlyRoute from "./PublicOnlyRoute";
import LoginPage from "../pages/Login";
import RegisterPage from "../pages/Register";
import DevicesPage from "../pages/Devices";
import PopupPage from "../pages/Popup";
import SettingsPage from "../pages/Settings";

export default function AppRouter() {
  return (
    <ToastProvider>
      <SessionProvider>
        <HashRouter>
          <Routes>
            {/* The clipboard popup window (/#/popup); it handles signed-out itself. */}
            <Route path="/popup" element={<PopupPage />} />
            <Route element={<PublicOnlyRoute />}>
              <Route path="/login" element={<LoginPage />} />
              <Route path="/register" element={<RegisterPage />} />
            </Route>
            <Route element={<ProtectedRoute />}>
              <Route path="/devices" element={<DevicesPage />} />
              <Route path="/settings" element={<SettingsPage />} />
            </Route>
            <Route path="*" element={<Navigate to="/devices" replace />} />
          </Routes>
        </HashRouter>
      </SessionProvider>
    </ToastProvider>
  );
}
