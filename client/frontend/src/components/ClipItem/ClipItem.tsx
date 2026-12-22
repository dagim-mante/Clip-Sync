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

export default function ClipItem({ clip, index, selected, onHover, onUse, onDelete }: Props) {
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
      <div className="clip__text">{clip.preview || <em className="clip__blank">Whitespace only</em>}</div>
      <div className="clip__meta">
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
        tabIndex={-1}
        onClick={(e) => {
          e.stopPropagation();
          onDelete();
        }}
      >
        ×
      </button>
    </li>
  );
}
