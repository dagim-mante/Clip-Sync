import { useState } from "react";
import { PLATFORM_OPTIONS, type Device, type DeviceResult } from "../../api/devices";
import TextField from "../TextField";
import SelectField from "../SelectField";
import Button from "../Button";

type Props = {
  device: Device;
  onSave: (values: { name: string; platform: string }) => Promise<DeviceResult>;
  onCancel: () => void;
};

const KNOWN = new Set(PLATFORM_OPTIONS.map((o) => o.value));

export default function DeviceEditForm({ device, onSave, onCancel }: Props) {
  const [name, setName] = useState(device.name);
  const initialPlatform = KNOWN.has(device.platform) ? device.platform : "";
  const [platform, setPlatform] = useState(initialPlatform);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [saving, setSaving] = useState(false);

  const unchanged = name.trim() === device.name && platform === initialPlatform;

  async function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (unchanged) return onCancel();
    setSaving(true);
    setErrors({});
    const result = await onSave({ name, platform });
    setSaving(false);
    if (!result.ok && result.fields) {
      setErrors(Object.fromEntries(Object.entries(result.fields).map(([k, v]) => [k, v ?? ""])));
    }
  }

  // Ids must be unique per row: several rows may be editing at once.
  const id = (field: string) => `${field}-${device.id}`;

  return (
    <form
      className="device-edit"
      onSubmit={handleSubmit}
      onKeyDown={(e) => e.key === "Escape" && onCancel()}
      noValidate
    >
      <div className="device-edit__fields">
        <TextField
          name={id("name")} label="Name" value={name} maxLength={100}
          onChange={(e) => { setName(e.target.value); setErrors((p) => ({ ...p, name: "" })); }}
          error={errors.name} disabled={saving} autoFocus required
        />
        <SelectField
          name={id("platform")} label="Platform" value={platform} options={PLATFORM_OPTIONS}
          onChange={(e) => setPlatform(e.target.value)}
          error={errors.platform} disabled={saving}
        />
      </div>
      <div className="device-edit__actions">
        <Button type="button" variant="ghost" size="sm" onClick={onCancel} disabled={saving}>
          Cancel
        </Button>
        <Button type="submit" size="sm" loading={saving} loadingText="Saving…" disabled={!name.trim()}>
          Save
        </Button>
      </div>
    </form>
  );
}
