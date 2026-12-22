import { useEffect, useRef, type Dispatch } from "react";
import { Button } from "@/components/ui/button";
import type { InvitationFormAction, InvitationFormState } from "./form";
import { fieldErrorMessage, fieldErrorsForPrefix } from "./validation";

export function useInvitationErrorFocus(error: unknown) {
  const form = useRef<HTMLFormElement>(null);
  useEffect(() => {
    if (error) {
      form.current
        ?.querySelector<HTMLElement>('[aria-invalid="true"], [role="alert"][tabindex="-1"]')
        ?.focus();
    }
  }, [error]);
  return form;
}

function DurationRow({
  index,
  value,
  error,
  onChange,
  onRemove,
}: {
  index: number;
  value: string;
  error?: string;
  onChange: (value: string) => void;
  onRemove: () => void;
}) {
  const id = `duration-${index}`;
  const errorId = `${id}-error`;
  return (
    <li className="space-y-1">
      <div className="flex flex-wrap items-end gap-2">
        <div className="min-w-40 flex-1">
          <label className="block text-sm font-medium" htmlFor={id}>
            Длительность {index + 1}, минут
          </label>
          <input
            id={id}
            className="mt-1 w-full rounded-md border border-input bg-background px-3 py-2 focus-visible:outline-2 focus-visible:outline-primary"
            type="number"
            inputMode="numeric"
            min={1}
            value={value}
            aria-invalid={error ? true : undefined}
            aria-describedby={error ? errorId : undefined}
            onChange={(event) => onChange(event.target.value)}
          />
        </div>
        <Button
          type="button"
          variant="outline"
          size="sm"
          aria-label={`Удалить длительность ${index + 1}`}
          onClick={onRemove}
        >
          Удалить
        </Button>
      </div>
      {error ? (
        <p id={errorId} className="text-sm text-destructive">
          {error}
        </p>
      ) : null}
    </li>
  );
}

export function InvitationFields({
  state,
  dispatch,
  error,
}: {
  state: InvitationFormState;
  dispatch: Dispatch<InvitationFormAction>;
  error: unknown;
}) {
  const nameError = fieldErrorMessage(error, "/name");
  const descriptionError = fieldErrorMessage(error, "/description");
  const durationsError = fieldErrorsForPrefix(error, "/durationsMinutes");
  const formatsError = fieldErrorsForPrefix(error, "/formats");
  const locationError = fieldErrorMessage(error, "/defaultOfflineLocation");
  const phoneError = fieldErrorMessage(error, "/ownerPhone");

  return (
    <>
      <div className="space-y-1">
        <label className="block text-sm font-medium" htmlFor="invitation-name">
          Название (только для владельца)
        </label>
        <input
          id="invitation-name"
          className="mt-1 w-full rounded-md border border-input bg-background px-3 py-2 focus-visible:outline-2 focus-visible:outline-primary"
          type="text"
          value={state.name}
          aria-invalid={nameError ? true : undefined}
          aria-describedby={nameError ? "invitation-name-error" : "invitation-name-hint"}
          onChange={(event) => dispatch({ type: "setName", value: event.target.value })}
        />
        <p id="invitation-name-hint" className="text-sm text-muted-foreground">
          Одна строка, до 100 символов. Желающие это название не видят.
        </p>
        {nameError ? (
          <p id="invitation-name-error" className="text-sm text-destructive">
            {nameError}
          </p>
        ) : null}
      </div>

      <div className="space-y-1">
        <label className="block text-sm font-medium" htmlFor="invitation-description">
          Описание для желающих (необязательно)
        </label>
        <textarea
          id="invitation-description"
          className="mt-1 min-h-24 w-full rounded-md border border-input bg-background px-3 py-2 focus-visible:outline-2 focus-visible:outline-primary"
          value={state.description}
          aria-invalid={descriptionError ? true : undefined}
          aria-describedby={
            descriptionError ? "invitation-description-error" : "invitation-description-hint"
          }
          onChange={(event) => dispatch({ type: "setDescription", value: event.target.value })}
        />
        <p id="invitation-description-hint" className="text-sm text-muted-foreground">
          До 250 символов. Будет видно на публичной странице приглашения.
        </p>
        {descriptionError ? (
          <p id="invitation-description-error" className="text-sm text-destructive">
            {descriptionError}
          </p>
        ) : null}
      </div>

      <fieldset className="space-y-3">
        <legend className="text-sm font-medium">Длительности встречи</legend>
        <p className="text-sm text-muted-foreground">
          Добавьте одну или несколько длительностей в минутах.
        </p>
        {durationsError ? (
          <p id="durations-error" className="text-sm text-destructive">
            {durationsError}
          </p>
        ) : null}
        <ul className="space-y-3">
          {state.durations.map((duration, index) => (
            <DurationRow
              key={index}
              index={index}
              value={duration}
              error={fieldErrorMessage(error, `/durationsMinutes/${index}`)}
              onChange={(value) => dispatch({ type: "setDuration", index, value })}
              onRemove={() => dispatch({ type: "removeDuration", index })}
            />
          ))}
        </ul>
        <Button
          type="button"
          variant="outline"
          size="sm"
          aria-invalid={state.durations.length === 0 && durationsError ? true : undefined}
          aria-describedby={durationsError ? "durations-error" : undefined}
          onClick={() => dispatch({ type: "addDuration" })}
        >
          Добавить длительность
        </Button>
      </fieldset>

      <fieldset className="space-y-3">
        <legend className="text-sm font-medium">Форматы встречи</legend>
        <p className="text-sm text-muted-foreground">Выберите один или оба формата.</p>
        {formatsError ? (
          <p id="formats-error" className="text-sm text-destructive">
            {formatsError}
          </p>
        ) : null}
        <div className="flex flex-wrap gap-4">
          <label className="flex items-center gap-2">
            <input
              type="checkbox"
              checked={state.offline}
              aria-invalid={formatsError ? true : undefined}
              aria-describedby={formatsError ? "formats-error" : undefined}
              onChange={(event) => dispatch({ type: "setOffline", checked: event.target.checked })}
            />
            Офлайн
          </label>
          <label className="flex items-center gap-2">
            <input
              type="checkbox"
              checked={state.online}
              aria-invalid={formatsError ? true : undefined}
              aria-describedby={formatsError ? "formats-error" : undefined}
              onChange={(event) => dispatch({ type: "setOnline", checked: event.target.checked })}
            />
            Онлайн
          </label>
        </div>
      </fieldset>

      {state.offline ? (
        <div className="space-y-1">
          <label className="block text-sm font-medium" htmlFor="invitation-location">
            Место по умолчанию (необязательно)
          </label>
          <input
            id="invitation-location"
            className="mt-1 w-full rounded-md border border-input bg-background px-3 py-2 focus-visible:outline-2 focus-visible:outline-primary"
            type="text"
            value={state.defaultOfflineLocation}
            aria-invalid={locationError ? true : undefined}
            aria-describedby={
              locationError ? "invitation-location-error" : "invitation-location-hint"
            }
            onChange={(event) =>
              dispatch({ type: "setDefaultOfflineLocation", value: event.target.value })
            }
          />
          <p id="invitation-location-hint" className="text-sm text-muted-foreground">
            Желающий сможет изменить это место при записи.
          </p>
          {locationError ? (
            <p id="invitation-location-error" className="text-sm text-destructive">
              {locationError}
            </p>
          ) : null}
        </div>
      ) : null}

      {state.online ? (
        <div className="space-y-1">
          <label className="block text-sm font-medium" htmlFor="invitation-owner-phone">
            Телефон владельца
          </label>
          <input
            id="invitation-owner-phone"
            className="mt-1 w-full rounded-md border border-input bg-background px-3 py-2 focus-visible:outline-2 focus-visible:outline-primary"
            type="tel"
            value={state.ownerPhone}
            aria-invalid={phoneError ? true : undefined}
            aria-describedby={
              phoneError ? "invitation-owner-phone-error" : "invitation-owner-phone-hint"
            }
            onChange={(event) => dispatch({ type: "setOwnerPhone", value: event.target.value })}
          />
          <p id="invitation-owner-phone-hint" className="text-sm text-muted-foreground">
            Только международный формат, например +79991234567.
          </p>
          {phoneError ? (
            <p id="invitation-owner-phone-error" className="text-sm text-destructive">
              {phoneError}
            </p>
          ) : null}
        </div>
      ) : null}
    </>
  );
}
