import type { ButtonHTMLAttributes } from "react";

type Props = ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: "primary" | "secondary" | "ghost" | "danger" | "danger-soft";
  size?: "md" | "sm";
  block?: boolean;
  loading?: boolean;
  loadingText?: string;
};

export default function Button({
  variant = "primary",
  size = "md",
  block,
  loading,
  loadingText,
  className,
  children,
  disabled,
  ...rest
}: Props) {
  const cls = ["btn", `btn--${variant}`, `btn--${size}`, block && "btn--block", className]
    .filter(Boolean)
    .join(" ");
  return (
    <button className={cls} disabled={disabled || loading} aria-busy={loading} {...rest}>
      {loading && <span className="spinner spinner--sm" aria-hidden="true" />}
      {loading ? (loadingText ?? children) : children}
    </button>
  );
}
