import { BrowserRouter, Navigate, Route, Routes } from "react-router";
import { ToastProvider } from "../context/ToastContext";
import { SessionProvider } from "../context/SessionContext";
import ProtectedRoute from "./ProtectedRoute";
import PublicOnlyRoute from "./PublicOnlyRoute";
import LoginPage from "../pages/Login";
import RegisterPage from "../pages/Register";
import DevicesPage from "../pages/Devices";

export default function AppRouter() {
  return (
    <ToastProvider>
      <SessionProvider>
        <BrowserRouter>
          <Routes>
            <Route element={<PublicOnlyRoute />}>
              <Route path="/login" element={<LoginPage />} />
              <Route path="/register" element={<RegisterPage />} />
            </Route>
            <Route element={<ProtectedRoute />}>
              <Route path="/devices" element={<DevicesPage />} />
            </Route>
            <Route path="*" element={<Navigate to="/devices" replace />} />
          </Routes>
        </BrowserRouter>
      </SessionProvider>
    </ToastProvider>
  );
}
