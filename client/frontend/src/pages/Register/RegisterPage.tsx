import { Link } from "react-router";
import { AuthService } from "../../api/auth";
import { useAuthForm } from "../../hooks/useAuthForm";
import AuthLayout from "../../components/AuthLayout";
import TextField from "../../components/TextField";
import PasswordField from "../../components/PasswordField";
import Button from "../../components/Button";

export default function RegisterPage() {
  const form = useAuthForm({ name: "", email: "", password: "" });

  function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    form.submit(
      (v) =>
        AuthService.Register({
          name: v.name.trim(),
          email: v.email.trim(),
          password: v.password,
        }),
      {
        failureTitle: "Couldn’t create your account",
        success: (r) => ({
          title: "Account created",
          description: r.status.user ? `Welcome to ClipSync, ${r.status.user.name}.` : undefined,
        }),
      },
    );
  }

  return (
    <AuthLayout
      title="Create your account"
      subtitle="Your clipboard, on every computer you use."
      footer={<>Already have an account? <Link to="/login">Sign in</Link></>}
    >
      <form className="form" onSubmit={handleSubmit} noValidate>
        <TextField
          name="name" label="Name" autoComplete="name" placeholder="Your name"
          value={form.values.name} onChange={form.onChange}
          error={form.errors.name} disabled={form.loading} required autoFocus
        />
        <TextField
          name="email" label="Email" type="email" autoComplete="email"
          placeholder="you@example.com"
          value={form.values.email} onChange={form.onChange}
          error={form.errors.email} disabled={form.loading} required
        />
        <PasswordField
          name="password" label="Password" autoComplete="new-password"
          placeholder="At least 10 characters"
          value={form.values.password} onChange={form.onChange}
          error={form.errors.password} disabled={form.loading} required
        />
        <Button type="submit" block loading={form.loading} loadingText="Creating account…">Create account</Button>
      </form>
    </AuthLayout>
  );
}
