import { Link } from "react-router";
import { AuthService } from "../../api/auth";
import { useSession } from "../../context/SessionContext";
import { useAuthForm } from "../../hooks/useAuthForm";
import AuthLayout from "../../components/AuthLayout";
import TextField from "../../components/TextField";
import PasswordField from "../../components/PasswordField";
import Button from "../../components/Button";

export default function LoginPage() {
  const { status } = useSession();
  const form = useAuthForm({ email: status.lastEmail, password: "" });

  function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    form.submit(
      (v) => AuthService.Login({ email: v.email.trim(), password: v.password }),
      {
        failureTitle: "Couldn’t sign in",
        success: (r) => ({
          title: "Signed in",
          description: r.status.user ? `Welcome back, ${r.status.user.name}.` : undefined,
        }),
      },
    );
  }

  return (
    <AuthLayout
      title="Welcome back"
      subtitle="Sign in to sync your clipboard."
      footer={<>New to ClipSync? <Link to="/register">Create an account</Link></>}
    >
      <form className="form" onSubmit={handleSubmit} noValidate>
        <TextField
          name="email" label="Email" type="email" autoComplete="email"
          placeholder="you@example.com"
          value={form.values.email} onChange={form.onChange}
          error={form.errors.email} disabled={form.loading} required
          autoFocus={!status.lastEmail}
        />
        <PasswordField
          name="password" label="Password" autoComplete="current-password"
          placeholder="Your password"
          value={form.values.password} onChange={form.onChange}
          error={form.errors.password} disabled={form.loading} required
          autoFocus={!!status.lastEmail}
        />
        <Button type="submit" block loading={form.loading} loadingText="Signing in…">Sign in</Button>
      </form>
    </AuthLayout>
  );
}
