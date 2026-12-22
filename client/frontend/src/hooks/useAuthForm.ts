import { useState } from "react";
import type { AuthResult } from "../api/auth";
import { useSession } from "../context/SessionContext";
import { useToast } from "../context/ToastContext";

type Fields = Record<string, string>;

type SubmitOptions = {
  /** Toast title on failure, e.g. "Couldn’t sign in". */
  failureTitle: string;
  /** Toast shown on success; gets the result so it can greet the user. */
  success: (result: AuthResult) => { title: string; description?: string };
};

/**
 * Shared state for the auth forms: values, per-field errors and a loading
 * flag. `submit` runs the backend call, shows a toast with the outcome, and
 * maps field problems onto the inputs. On success the returned session status
 * is applied, which lets the route guards move the user on.
 */
export function useAuthForm<V extends Fields>(initial: V) {
  const { setStatus } = useSession();
  const toast = useToast();
  const [values, setValues] = useState<V>(initial);
  const [errors, setErrors] = useState<Fields>({});
  const [loading, setLoading] = useState(false);

  function onChange(e: React.ChangeEvent<HTMLInputElement>) {
    const { name, value } = e.target;
    setValues((prev) => ({ ...prev, [name]: value }));
    setErrors((prev) => ({ ...prev, [name]: "" }));
  }

  async function submit(call: (values: V) => Promise<AuthResult>, opts: SubmitOptions) {
    if (loading) return;
    setLoading(true);
    setErrors({});

    try {
      const result = await call(values);
      if (!result.ok) {
        setErrors(
          Object.fromEntries(Object.entries(result.fields ?? {}).map(([k, v]) => [k, v ?? ""])),
        );
        toast.error(opts.failureTitle, result.message || "Something went wrong. Try again.");
        return;
      }
      const { title, description } = opts.success(result);
      toast.success(title, description);
      setStatus(result.status);
    } catch (error) {
      console.error(opts.failureTitle, error);
      toast.error(opts.failureTitle, "Something went wrong. Try again.");
    } finally {
      setLoading(false);
    }
  }

  return { values, errors, loading, onChange, submit };
}
