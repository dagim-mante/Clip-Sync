import { Laptop, X } from "lucide-react";
import type { ClipView } from "../../api/clips";
import { timeAgo } from "../../utils/format";

type Props = {
  clip: ClipView;
  index: number;
  selected: boolean;
  onHover: () => void;
  onUse: () => void;
  onDelete: () => void;
};

/** Commands, paths and connection strings read better in monospace; prose and web links don't. */
function looksLikeCode(text: string) {
  if (/^https?:\/\/\S+$/i.test(text.trim())) return false;
  return /[=:/\\_{}[\]<>$|;`]/.test(text);
}

export default function ClipItem({ clip, index, selected, onHover, onUse, onDelete }: Props) {
  const code = !!clip.preview && looksLikeCode(clip.preview);
  return (
    <li
      id={`clip-${clip.id}`}
      data-index={index}
      className={`clip${selected ? " clip--selected" : ""}`}
      role="option"
      aria-selected={selected}
      onMouseMove={onHover}
      onClick={onUse}
    >
      <div className={`clip__text${code ? " clip__text--code" : ""}`}>
        {clip.preview || <em className="clip__blank">Whitespace only</em>}
      </div>
      <div className="clip__meta">
        <Laptop size={14} strokeWidth={1.75} aria-hidden="true" />
        <span>{clip.device}</span>
        <span aria-hidden="true">·</span>
        <span>{timeAgo(clip.createdAt)}</span>
        {clip.chars > 200 && (
          <>
            <span aria-hidden="true">·</span>
            <span>{clip.chars.toLocaleString()} characters</span>
          </>
        )}
      </div>
      <button
        type="button"
        className="clip__delete"
        aria-label="Delete clip"
        title="Delete (Shift+Del)"
        tabIndex={-1}
        onClick={(e) => {
          e.stopPropagation();
          onDelete();
        }}
      >
        <X size={16} strokeWidth={2} aria-hidden="true" />
      </button>
    </li>
  );
}
