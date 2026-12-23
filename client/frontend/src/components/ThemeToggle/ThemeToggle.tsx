import { Moon, Sun } from "lucide-react";
import { useTheme } from "../../context/ThemeContext";

type Props = {
  /** "labelled" shows "Dark"/"Light" next to the icon; "icon" is a square icon button. */
  variant?: "labelled" | "icon" | "bare";
  className?: string;
};

export default function ThemeToggle({ variant = "labelled", className }: Props) {
  const { theme, toggle } = useTheme();
  const next = theme === "dark" ? "Light" : "Dark";
  const Icon = theme === "dark" ? Sun : Moon;
  return (
    <button
      type="button"
      className={["theme-toggle", `theme-toggle--${variant}`, className].filter(Boolean).join(" ")}
      onClick={toggle}
      aria-label={`Switch to ${next.toLowerCase()} mode`}
      title={`Switch to ${next.toLowerCase()} mode`}
    >
      <Icon size={variant === "labelled" ? 16 : 18} strokeWidth={1.75} aria-hidden="true" />
      {variant === "labelled" && <span>{next}</span>}
    </button>
  );
}
