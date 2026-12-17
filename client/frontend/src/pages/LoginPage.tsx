
import { useState } from "react";
import { Link, useNavigate } from "react-router";
import { AuthResult, AuthService } from "../../bindings/github.com/dagim-mante/Clip-Sync/client/internal/services";

export default function LoginPage() {
  const navigate = useNavigate();

  const [form, setForm] = useState({
    serverUrl: "",
    email: "",
    password: "",
  });

  const [errors, setErrors] = useState<Record<string, string>>({});
  const [message, setMessage] = useState("");
  const [loading, setLoading] = useState(false);

  function handleChange(e: React.ChangeEvent<HTMLInputElement>) {
    const { name, value } = e.target;

    setForm((prev) => ({
      ...prev,
      [name]: value,
    }));

    // Clear the corresponding field error when editing.
    setErrors((prev) => ({
      ...prev,
      [name]: "",
    }));

    setMessage("");
  }

  async function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();

    if (loading) return;

    setLoading(true);
    setErrors({});
    setMessage("");

    try {
      const result: AuthResult = await AuthService.Login({
        serverUrl: form.serverUrl.trim(),
        email: form.email.trim(),
        password: form.password,
      });

      if (!result.ok) {
        setMessage(result.message || "Unable to sign in.");
        setErrors(
          Object.fromEntries(
            Object.entries(result.fields || {}).map(([field, error]) => [field, error ?? ""]),
          ),
        );
        return;
      }

      // Login succeeded. Navigate to the authenticated application.
      navigate("/dashboard");
    } catch (error) {
      console.error("Login failed:", error);
      setMessage("Something went wrong. Please try again.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <main>
      <h1>Welcome back</h1>
      <p>Sign in to your account</p>

      <form onSubmit={handleSubmit}>
        <div>
          <label htmlFor="serverUrl">Server URL</label>
          <input
            id="serverUrl"
            name="serverUrl"
            type="url"
            placeholder="https://your-server.com"
            value={form.serverUrl}
            onChange={handleChange}
            required
            disabled={loading}
          />
          {errors.serverUrl && (
            <p role="alert">{errors.serverUrl}</p>
          )}
        </div>

        <div>
          <label htmlFor="email">Email</label>
          <input
            id="email"
            name="email"
            type="email"
            placeholder="you@example.com"
            value={form.email}
            onChange={handleChange}
            required
            disabled={loading}
          />
          {errors.email && (
            <p role="alert">{errors.email}</p>
          )}
        </div>

        <div>
          <label htmlFor="password">Password</label>
          <input
            id="password"
            name="password"
            type="password"
            placeholder="Enter your password"
            value={form.password}
            onChange={handleChange}
            required
            disabled={loading}
          />
          {errors.password && (
            <p role="alert">{errors.password}</p>
          )}
        </div>

        {message && (
          <p role="alert" aria-live="polite">
            {message}
          </p>
        )}

        <button type="submit" disabled={loading}>
          {loading ? "Signing in..." : "Sign in"}
        </button>
      </form>

      <p>
        Don't have an account? <Link to="/register">Create one</Link>
      </p>
    </main>
  );
}
