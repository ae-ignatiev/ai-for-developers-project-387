import { useEffect, useId, useRef, type FormEvent } from "react";
import { cn } from "@/lib/utils";
import type { Format, MeetingCreateInput, PublicInvitation } from "../../api/client";
import { fieldErrorMessage } from "../invitations/validation";

export type MeetingDraft = Pick<MeetingCreateInput, "title" | "wisherName"> & {
  comment: string;
  location: string;
  wisherPhone: string;
};

const commonFields = [
  { field: "title", label: "Название встречи", required: true, kind: "text" },
  { field: "wisherName", label: "Ваше имя", required: true, kind: "text" },
  { field: "comment", label: "Комментарий", required: false, kind: "textarea" },
] as const;

export function MeetingDetails({
  id,
  draft,
  format,
  invitation,
  disabled,
  error,
  onFormatChange,
  onChange,
  onSubmit,
}: {
  id: string;
  draft: MeetingDraft;
  format: Format;
  invitation: PublicInvitation;
  disabled: boolean;
  error: unknown;
  onFormatChange: (format: Format) => void;
  onChange: (draft: MeetingDraft) => void;
  onSubmit: (event: FormEvent<HTMLFormElement>) => void;
}) {
  const prefix = useId();
  const form = useRef<HTMLFormElement>(null);
  useEffect(() => {
    if (error) form.current?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus();
  }, [error]);

  const online = format === "online";
  const fields: ReadonlyArray<{
    field: keyof MeetingDraft;
    label: string;
    required: boolean;
    kind: "text" | "tel" | "textarea";
  }> = [
    ...commonFields,
    online
      ? { field: "wisherPhone", label: "Ваш телефон", required: true, kind: "tel" }
      : { field: "location", label: "Место встречи", required: true, kind: "textarea" },
  ];
  const formatMessage = fieldErrorMessage(error, "/format");
  const formatErrorID = `${prefix}-format-error`;
  return (
    <form id={id} ref={form} noValidate onSubmit={onSubmit}>
      <fieldset disabled={disabled} className="space-y-4">
        <legend className="mb-2 font-medium">Данные встречи</legend>
        <fieldset>
          <legend className="text-sm font-medium">Формат встречи</legend>
          {invitation.formats.map((option) => (
            <label key={option} className="mt-1 flex items-center gap-2 text-sm">
              <input
                type="radio"
                name="format"
                value={option}
                checked={format === option}
                aria-describedby={formatMessage ? formatErrorID : undefined}
                onChange={() => onFormatChange(option)}
              />
              {option === "offline" ? "Офлайн" : "Онлайн — телефонный звонок"}
            </label>
          ))}
          {formatMessage ? (
            <p id={formatErrorID} className="text-sm text-destructive">
              {formatMessage}
            </p>
          ) : null}
        </fieldset>
        {online ? (
          <div className="space-y-1 rounded-lg border border-border bg-background p-3 text-sm">
            <p className="font-semibold">Вы сами звоните владельцу в назначенное время.</p>
            <p>
              Телефон владельца: <span className="font-medium">{invitation.ownerPhone}</span>
            </p>
            <p>Владелец и сервис не звонят вам.</p>
          </div>
        ) : null}
        {fields.map(({ field, label, required, kind }) => {
          const fieldID = `${prefix}-${field}`;
          const message = fieldErrorMessage(error, `/${field}`);
          const descriptionIDs = [];
          if (kind === "tel") descriptionIDs.push(`${fieldID}-hint`);
          if (message) descriptionIDs.push(`${fieldID}-error`);
          const props = {
            id: fieldID,
            required,
            value: draft[field],
            "aria-invalid": message ? true : undefined,
            "aria-describedby": descriptionIDs.join(" ") || undefined,
            className: cn(
              "w-full rounded-md border border-input bg-background px-3 py-2 focus-visible:outline-2 focus-visible:outline-primary",
              message && "border-destructive",
            ),
          };
          return (
            <div key={field} className="space-y-1">
              <label htmlFor={fieldID} className="block text-sm font-medium">
                {label}
              </label>
              {kind === "textarea" ? (
                <textarea
                  {...props}
                  rows={2}
                  onChange={(event) => onChange({ ...draft, [field]: event.target.value })}
                />
              ) : (
                <input
                  {...props}
                  type={kind}
                  autoComplete={kind === "tel" ? "tel" : undefined}
                  onChange={(event) => onChange({ ...draft, [field]: event.target.value })}
                />
              )}
              {kind === "tel" ? (
                <p id={`${fieldID}-hint`} className="text-sm text-muted-foreground">
                  Это запасной контакт. Введите номер в формате E.164, например +79990000001.
                </p>
              ) : null}
              {message ? (
                <p id={`${fieldID}-error`} className="text-sm text-destructive">
                  {message}
                </p>
              ) : null}
            </div>
          );
        })}
      </fieldset>
    </form>
  );
}
