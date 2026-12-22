import type { InputHTMLAttributes, ReactNode } from "react";

export type TextFieldProps = InputHTMLAttributes<HTMLInputElement> & {
  name: string;
  label: string;
  error?: string;
  hint?: string;
  /** Rendered inside the input's right edge (e.g. a show/hide button). */
  trailing?: ReactNode;
};

export default function TextField({ name, label, error, hint, trailing, ...input }: TextFieldProps) {
  const describedBy = error ? `${name}-error` : hint ? `${name}-hint` : undefined;
  return (
    <div className="field">
      <label className="field__label" htmlFor={name}>{label}</label>
      <div className="field__control">
        <input
          id={name}
          name={name}
          className="field__input"
          aria-invalid={!!error}
          aria-describedby={describedBy}
          {...input}
        />
        {trailing && <div className="field__trailing">{trailing}</div>}
      </div>
      {error ? (
        <p className="field__error" id={`${name}-error`}>{error}</p>
      ) : hint ? (
        <p className="field__hint" id={`${name}-hint`}>{hint}</p>
      ) : null}
    </div>
  );
}
