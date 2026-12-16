import { Link } from "react-router";

export default function LoginPage() {
  return (
    <main>
      <h1>Welcome back</h1>
      <p>Sign in to your account</p>

      <form>
        <div>
          <label htmlFor="email">Email</label>
          <input
            id="email"
            type="email"
            placeholder="you@example.com"
            required
          />
        </div>

        <div>
          <label htmlFor="password">Password</label>
          <input
            id="password"
            type="password"
            placeholder="Enter your password"
            required
          />
        </div>

        <button type="submit">Sign in</button>
      </form>

      <p>
        Don't have an account? <Link to="/register">Create one</Link>
      </p>
    </main>
  );
}