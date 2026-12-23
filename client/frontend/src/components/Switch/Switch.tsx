import type { ReactNode } from "react";

type Props = {
  id: string;
  label: string;
  description?: string;
  checked: boolean;
  disabled?: boolean;
  onChange: (checked: boolean) => void;
  /** Extra controls shown before the switch. */
  children?: ReactNode;
};

/** A labelled on/off setting row. */
export default function Switch({ id, label, description, checked, disabled, onChange, children }: Props) {
  return (
    <div className="setting">
      <div className="setting__text">
        <label className="setting__label" htmlFor={id}>{label}</label>
        {description && <p className="setting__description" id={`${id}-desc`}>{description}</p>}
      </div>
      <div className="setting__controls">
        {children}
        <button
          id={id}
          type="button"
          role="switch"
          className="switch"
          aria-checked={checked}
          aria-describedby={description ? `${id}-desc` : undefined}
          disabled={disabled}
          onClick={() => onChange(!checked)}
        >
          <span className="switch__thumb" aria-hidden="true" />
        </button>
      </div>
    </div>
  );
}
