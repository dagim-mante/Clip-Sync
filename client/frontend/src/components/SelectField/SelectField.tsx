import type { SelectHTMLAttributes } from "react";
import { ChevronDown } from "lucide-react";

type Props = SelectHTMLAttributes<HTMLSelectElement> & {
  name: string;
  label: string;
  options: { value: string; label: string }[];
  error?: string;
};

export default function SelectField({ name, label, options, error, ...select }: Props) {
  return (
    <div className="field">
      <label className="field__label" htmlFor={name}>{label}</label>
      <div className="field__control">
        <select
          id={name}
          name={name}
          className="field__input field__select"
          aria-invalid={!!error}
          aria-describedby={error ? `${name}-error` : undefined}
          {...select}
        >
          {options.map((o) => (
            <option key={o.value} value={o.value}>{o.label}</option>
          ))}
        </select>
        <ChevronDown className="field__chevron" size={16} strokeWidth={2} aria-hidden="true" />
      </div>
      {error && <p className="field__error" id={`${name}-error`}>{error}</p>}
    </div>
  );
}
