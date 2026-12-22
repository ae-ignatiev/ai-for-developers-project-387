import { useEffect, useId, useReducer, useRef, useState, type FormEvent } from "react";
import {
  ApiError,
  isUncertainMutationError,
  type Format,
  type MeetingConfirmation,
  type PublicInvitation,
} from "../../api/client";
import { useAvailability, useCreateMeeting } from "../../api/query";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { MeetingDetails, type MeetingDraft } from "./meeting-details";
import {
  bookingWizardReducer,
  canContinueBooking,
  initialBookingWizardState,
  type WizardStage,
} from "./reducer";

const stages: WizardStage[] = ["duration", "day", "start", "details"];

const stageTitles: Record<WizardStage, string> = {
  duration: "Сколько времени нужно?",
  day: "Какой день подходит?",
  start: "Выберите свободный старт",
  details: "Осталось рассказать о встрече",
};

const stageNumbers: Record<WizardStage, number> = {
  duration: 1,
  day: 2,
  start: 3,
  details: 4,
};

function stageHint(stage: WizardStage, invitation: PublicInvitation): string {
  switch (stage) {
    case "duration":
      return "Владелец предлагает только фиксированные длительности.";
    case "day":
      return `Окно записи: ${formatDayLabel(invitation.bookingWindow.startDate)} — ${formatDayLabel(invitation.bookingWindow.endDate)}. Выберите одну дату.`;
    case "start":
      return "Показаны только свободные моменты. Выбор пока ничего не бронирует.";
    case "details":
      return "Проверьте выбранные параметры и заполните данные встречи.";
  }
}

function formatDayLabel(date: string): string {
  return new Intl.DateTimeFormat("ru-RU", {
    weekday: "short",
    day: "numeric",
    month: "long",
    timeZone: "UTC",
  }).format(new Date(`${date}T00:00:00Z`));
}

function formatDayFull(date: string): string {
  return new Intl.DateTimeFormat("ru-RU", {
    weekday: "long",
    day: "numeric",
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(`${date}T00:00:00Z`));
}

function formatMonth(year: number, month: number): string {
  return new Intl.DateTimeFormat("ru-RU", {
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(Date.UTC(year, month, 1)));
}

function formatClock(instant: Date, timeZone: string): string {
  return new Intl.DateTimeFormat("ru-RU", {
    hour: "2-digit",
    minute: "2-digit",
    timeZone,
  }).format(instant);
}

function startLabel(start: string): string {
  return start.slice(11, 16);
}

function BookingSummary({
  invitation,
  state,
}: {
  invitation: PublicInvitation;
  state: { durationMinutes?: number; date?: string; start?: string };
}) {
  const end =
    state.start && state.durationMinutes
      ? new Date(new Date(state.start).getTime() + state.durationMinutes * 60_000)
      : undefined;
  const rows: Array<{ label: string; value: string }> = [
    {
      label: "Длительность",
      value: state.durationMinutes ? `${state.durationMinutes} мин` : "—",
    },
    { label: "День", value: state.date ? formatDayLabel(state.date) : "—" },
    {
      label: "Время",
      value:
        state.start && end
          ? `${startLabel(state.start)}–${formatClock(end, invitation.ownerTimeZone)}`
          : "—",
    },
    { label: "Часовой пояс", value: invitation.ownerTimeZone },
  ];
  return (
    <dl className="grid gap-3 text-sm">
      {rows.map((row) => (
        <div key={row.label} className="flex justify-between gap-4">
          <dt className="text-muted-foreground">{row.label}</dt>
          <dd className="text-right font-medium">{row.value}</dd>
        </div>
      ))}
    </dl>
  );
}

function StepIndicator({ stage }: { stage: WizardStage }) {
  return (
    <ol aria-label="Шаги записи" className="grid grid-cols-4 gap-1 lg:grid-cols-1 lg:gap-3">
      {stages.map((item, index) => (
        <li
          key={item}
          aria-current={item === stage ? "step" : undefined}
          className={cn(
            "flex items-center gap-2 text-xs text-muted-foreground",
            item === stage && "font-semibold text-foreground",
          )}
        >
          <span
            className={cn(
              "flex size-5 items-center justify-center rounded-full border text-[0.65rem]",
              item === stage && "border-primary bg-primary text-primary-foreground",
            )}
          >
            {index + 1}
          </span>
          <span className="hidden lg:inline">{stageTitles[item]}</span>
        </li>
      ))}
    </ol>
  );
}

function DurationStage({
  durations,
  value,
  onChange,
}: {
  durations: number[];
  value: number | undefined;
  onChange: (durationMinutes: number) => void;
}) {
  return (
    <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
      {durations.map((duration) => (
        <button
          key={duration}
          type="button"
          aria-pressed={value === duration}
          onClick={() => onChange(duration)}
          className={cn(
            "flex min-h-20 flex-col items-start justify-center rounded-xl border border-border bg-background px-4 text-left transition hover:border-primary/50",
            value === duration && "border-primary bg-primary/5 ring-2 ring-primary/20",
          )}
        >
          <span className="text-xl font-semibold tracking-tight">{duration}</span>{" "}
          <span className="text-xs text-muted-foreground">минут</span>
        </button>
      ))}
    </div>
  );
}

type MonthGrid = {
  key: string;
  label: string;
  leading: number;
  days: string[];
};

function toISODate(year: number, month: number, day: number): string {
  return new Date(Date.UTC(year, month, day)).toISOString().slice(0, 10);
}

function monthGrids(windowStart: string, windowEnd: string): MonthGrid[] {
  const [startYear, startMonth] = windowStart.split("-").map(Number);
  const [endYear, endMonth] = windowEnd.split("-").map(Number);
  const grids: MonthGrid[] = [];
  let year = startYear;
  let month = startMonth - 1;
  while (year < endYear || (year === endYear && month <= endMonth - 1)) {
    const first = new Date(Date.UTC(year, month, 1));
    const daysInMonth = new Date(Date.UTC(year, month + 1, 0)).getUTCDate();
    const days: string[] = [];
    for (let day = 1; day <= daysInMonth; day += 1) {
      days.push(toISODate(year, month, day));
    }
    grids.push({
      key: `${year}-${month}`,
      label: formatMonth(year, month),
      leading: (first.getUTCDay() + 6) % 7,
      days,
    });
    month += 1;
    if (month > 11) {
      month = 0;
      year += 1;
    }
  }
  return grids;
}

function BookingCalendar({
  bookingWindow,
  value,
  onChange,
}: {
  bookingWindow: PublicInvitation["bookingWindow"];
  value: string | undefined;
  onChange: (date: string) => void;
}) {
  const grids = monthGrids(bookingWindow.startDate, bookingWindow.endDate);
  return (
    <div className="space-y-6">
      {grids.map((grid) => (
        <div key={grid.key} className="space-y-2">
          <h3 className="font-semibold capitalize">{grid.label}</h3>
          <div
            aria-hidden="true"
            className="grid grid-cols-7 gap-1 text-center text-xs font-medium text-muted-foreground"
          >
            {["Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"].map((weekday) => (
              <span key={weekday} className="py-1">
                {weekday}
              </span>
            ))}
          </div>
          <div className="grid grid-cols-7 gap-1">
            {Array.from({ length: grid.leading }, (_, index) => (
              <span key={`pad-${grid.key}-${index}`} aria-hidden="true" />
            ))}
            {grid.days.map((date) => {
              const enabled = date >= bookingWindow.startDate && date <= bookingWindow.endDate;
              const selected = date === value;
              return (
                <button
                  key={date}
                  type="button"
                  disabled={!enabled}
                  aria-pressed={selected}
                  aria-label={formatDayFull(date)}
                  onClick={() => onChange(date)}
                  className={cn(
                    "h-11 rounded-lg border border-transparent text-sm font-medium",
                    enabled
                      ? "hover:border-primary/40 hover:bg-primary/5"
                      : "cursor-not-allowed text-muted-foreground/35",
                    selected &&
                      "border-primary bg-primary text-primary-foreground hover:bg-primary",
                  )}
                >
                  {Number(date.slice(8, 10))}
                </button>
              );
            })}
          </div>
        </div>
      ))}
      <p className="text-xs leading-5 text-muted-foreground">
        Выбрать можно только даты окна записи. Встреча должна целиком помещаться в рабочее время
        выбранного дня.
      </p>
    </div>
  );
}

function StartStage({
  availability,
  value,
  onChange,
  onRetry,
}: {
  availability: ReturnType<typeof useAvailability>;
  value: string | undefined;
  onChange: (start: string) => void;
  onRetry: () => void;
}) {
  if (availability.isPending || availability.isFetching) {
    return <output className="block text-muted-foreground">Загружаем свободное время…</output>;
  }
  if (availability.isError) {
    return (
      <div role="alert" className="space-y-3 rounded-xl border border-destructive/30 p-4">
        <p className="text-destructive">Не удалось загрузить свободное время.</p>
        <Button type="button" variant="outline" size="sm" onClick={onRetry}>
          Повторить
        </Button>
      </div>
    );
  }
  const starts = availability.data.starts;
  if (starts.length === 0) {
    return (
      <div className="space-y-1 rounded-xl border border-dashed p-4">
        <p className="font-medium">На этот день нет свободного времени</p>
        <p className="text-sm text-muted-foreground">Выберите другой день или длительность.</p>
      </div>
    );
  }
  return (
    <ul className="grid grid-cols-3 gap-2 sm:grid-cols-4">
      {starts.map((start) => (
        <li key={start}>
          <button
            type="button"
            aria-pressed={value === start}
            onClick={() => onChange(start)}
            className={cn(
              "w-full rounded-lg border border-border bg-background px-2 py-2.5 text-sm font-medium transition hover:border-primary/50 hover:bg-primary/5",
              value === start &&
                "border-primary bg-primary text-primary-foreground hover:bg-primary",
            )}
          >
            {startLabel(start)}
            {starts.some((other) => other !== start && startLabel(other) === startLabel(start)) ? (
              <span className="block text-xs">UTC{start.slice(-6)}</span>
            ) : null}
          </button>
        </li>
      ))}
    </ul>
  );
}

export function BookingWizard({
  token,
  invitation,
  onExit,
  onBooked,
  onInvitationStale,
  onInvitationUnavailable,
  refreshingInvitation,
}: {
  token: string;
  invitation: PublicInvitation;
  onExit: () => void;
  onBooked: (meeting: MeetingConfirmation) => void;
  onInvitationStale: () => void;
  onInvitationUnavailable: (status: 404 | 410) => void;
  refreshingInvitation: boolean;
}) {
  const [state, dispatch] = useReducer(bookingWizardReducer, initialBookingWizardState);
  const [format, setFormat] = useState<Format>(invitation.formats[0]);
  const [draft, setDraft] = useState<MeetingDraft>({
    title: "",
    wisherName: "",
    comment: "",
    location: invitation.defaultOfflineLocation ?? "",
    wisherPhone: "",
  });
  const [uncertain, setUncertain] = useState(false);
  const availability = useAvailability(token, state.date, state.durationMinutes);
  const booking = useCreateMeeting(token);
  const heading = useRef<HTMLHeadingElement>(null);
  const alert = useRef<HTMLDivElement>(null);
  const formID = useId();
  const inFlight = useRef(false);
  useEffect(() => heading.current?.focus(), [state.stage]);

  const availabilityStatus =
    availability.error instanceof ApiError ? availability.error.status : undefined;
  useEffect(() => {
    if (availabilityStatus === 404 || availabilityStatus === 410)
      onInvitationUnavailable(availabilityStatus);
  }, [availabilityStatus, onInvitationUnavailable]);
  const error = booking.error instanceof ApiError ? booking.error.payload.error.code : undefined;
  const conflict = error === "slot_unavailable" && state.stage === "start";
  const validationFailed = booking.error instanceof ApiError && booking.error.status === 422;
  useEffect(() => {
    if (state.stage === "details" && booking.isError && !validationFailed) {
      alert.current?.focus();
    }
  }, [state.stage, booking.isError, validationFailed]);

  if (
    state.stage === "start" &&
    state.start &&
    availability.isSuccess &&
    !availability.data.starts.includes(state.start)
  ) {
    dispatch({ type: "clearUnavailableStart" });
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const { start, durationMinutes, stage } = state;
    if (inFlight.current || stage !== "details" || !start || !durationMinutes) {
      return;
    }
    inFlight.current = true;
    try {
      const confirmation = await booking.mutateAsync({
        title: draft.title,
        wisherName: draft.wisherName,
        comment: draft.comment || undefined,
        expectedRevision: invitation.revision,
        start,
        durationMinutes,
        ...(format === "offline"
          ? { format, location: draft.location }
          : { format, wisherPhone: draft.wisherPhone }),
      });
      onBooked(confirmation);
    } catch (failure) {
      if (failure instanceof ApiError && failure.payload.error.code === "slot_unavailable") {
        dispatch({ type: "clearUnavailableStart" });
        void availability.refetch();
      } else if (
        failure instanceof ApiError &&
        (failure.status === 404 || failure.status === 410)
      ) {
        onInvitationUnavailable(failure.status);
      } else if (failure instanceof ApiError && failure.payload.error.code === "invitation_stale") {
        onInvitationStale();
      } else if (isUncertainMutationError(failure)) {
        setUncertain(true);
      }
    } finally {
      inFlight.current = false;
    }
  }

  if (availabilityStatus === 404 || availabilityStatus === 410) return null;

  if (error === "invitation_stale") {
    return (
      <div ref={alert} tabIndex={-1} className="space-y-3">
        <p role="alert">Условия приглашения изменились. Нужно выбрать параметры заново.</p>
        <Button type="button" disabled={refreshingInvitation} onClick={onInvitationStale}>
          {refreshingInvitation ? "Обновляем приглашение…" : "Обновить приглашение"}
        </Button>
      </div>
    );
  }

  return (
    <div className="grid gap-8 lg:grid-cols-[19rem_1fr]">
      <aside className="h-fit space-y-6 lg:sticky lg:top-8">
        <Button
          type="button"
          variant="link"
          className="px-0"
          disabled={booking.isPending}
          onClick={onExit}
        >
          ← Все детали приглашения
        </Button>
        <div className="border-y py-5">
          <h2 className="text-sm font-semibold">Ваш выбор</h2>
          <div className="mt-3">
            <BookingSummary invitation={invitation} state={state} />
          </div>
        </div>
        <StepIndicator stage={state.stage} />
      </aside>
      <section
        aria-label={stageTitles[state.stage]}
        className="min-w-0 space-y-6 rounded-xl border border-border bg-card p-5 sm:p-8"
      >
        <div className="space-y-1">
          <p className="text-sm font-medium text-muted-foreground">
            Шаг {stageNumbers[state.stage]} из 4
          </p>
          <h2 ref={heading} tabIndex={-1} className="text-2xl font-semibold">
            {stageTitles[state.stage]}
          </h2>
          <p className="text-sm text-muted-foreground">{stageHint(state.stage, invitation)}</p>
        </div>

        {conflict || uncertain || (state.stage === "details" && booking.isError) ? (
          <div
            ref={alert}
            role="alert"
            tabIndex={-1}
            className="space-y-2 rounded-xl border border-destructive/30 p-4"
          >
            {conflict ? <p>Старт уже недоступен. Выберите другое свободное время.</p> : null}
            {uncertain ? (
              <p>
                Не удалось получить подтверждение. Встреча могла быть создана. Проверьте свободное
                время перед повтором: другой старт может создать вторую встречу.
              </p>
            ) : null}
            {state.stage === "details" && booking.isError && !uncertain ? (
              <p>
                {validationFailed
                  ? "Проверьте данные в полях формы."
                  : "Не удалось записаться. Попробуйте ещё раз."}
              </p>
            ) : null}
          </div>
        ) : null}

        {state.stage === "duration" ? (
          <DurationStage
            durations={invitation.durationsMinutes}
            value={state.durationMinutes}
            onChange={(durationMinutes) => dispatch({ type: "selectDuration", durationMinutes })}
          />
        ) : null}
        {state.stage === "day" ? (
          <BookingCalendar
            bookingWindow={invitation.bookingWindow}
            value={state.date}
            onChange={(date) => dispatch({ type: "selectDate", date })}
          />
        ) : null}
        {state.stage === "start" ? (
          <StartStage
            availability={availability}
            value={state.start}
            onRetry={() => {
              heading.current?.focus();
              void availability.refetch();
            }}
            onChange={(start) => {
              booking.reset();
              dispatch({ type: "selectStart", start });
            }}
          />
        ) : null}
        {state.stage === "details" ? (
          <MeetingDetails
            id={formID}
            draft={draft}
            format={format}
            invitation={invitation}
            disabled={booking.isPending}
            error={booking.error}
            onFormatChange={setFormat}
            onChange={setDraft}
            onSubmit={(event) => void submit(event)}
          />
        ) : null}

        <div className="flex items-center justify-between border-t pt-5">
          <Button
            type="button"
            variant="ghost"
            disabled={state.stage === "duration" || booking.isPending}
            onClick={() => {
              if (state.stage === "details" && uncertain) {
                void availability.refetch();
              }
              dispatch({ type: "back" });
            }}
          >
            Назад
          </Button>
          {state.stage === "details" ? (
            <Button key="submit" type="submit" form={formID} disabled={booking.isPending}>
              {booking.isPending ? "Записываем…" : "Записаться"}
            </Button>
          ) : (
            <Button
              key="continue"
              type="button"
              disabled={
                !canContinueBooking(state) ||
                (state.stage === "start" && (!availability.isSuccess || availability.isFetching))
              }
              onClick={() => dispatch({ type: "continue" })}
            >
              Продолжить
            </Button>
          )}
        </div>
      </section>
    </div>
  );
}
