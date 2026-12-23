import { useTheme } from "../../context/ThemeContext";
import logoLight from "../../assets/logo-light.svg?raw";
import logoDark from "../../assets/logo-dark.svg?raw";

type Props = { height?: number; className?: string };

/**
 * The ClipSync logo badge, from the design's exported SVGs. Inlined rather than
 * used as an <img> so its wordmark can use the page's Outfit font.
 */
export default function Logo({ height = 36, className }: Props) {
  const { theme } = useTheme();
  return (
    <span
      className={["logo", className].filter(Boolean).join(" ")}
      style={{ height, width: (height * 176) / 48 }}
      role="img"
      aria-label="ClipSync"
      dangerouslySetInnerHTML={{ __html: theme === "dark" ? logoDark : logoLight }}
    />
  );
}
