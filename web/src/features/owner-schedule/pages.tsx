import { useEffect, useRef, useState } from "react";
import { Link, useLocation, useSearchParams } from "react-router-dom";
import { Button } from "@/components/ui/button";
import type { Calendar } from "../../api/client";
import { useCalendar, useDashboard, useUpcomingMeetings } from "../../api/query";
import { dateLabel, dayHeading, groupMeetings, MonthCalendar } from "./calendar";

import { MeetingList } from "./meeting-list";

function LoadFailure({ message, retry }: { message: string; retry: () => void }) {
  return (
    <div className="space-y-2">
      <p role="alert" className="text-destructive">
        {message}
      </p>
      <Button
        type="button"
        variant="outline"
        onClick={(event) => {
          event.currentTarget.closest("main")?.querySelector("h1")?.focus();
          retry();
        }}
      >
        Повторить
      </Button>
    </div>
  );
}

function MiniCalendar({ currentDate }: { currentDate: string }) {
  const [month, setMonth] = useState<string>();
  const query = useCalendar(month ?? currentDate.slice(0, 7));
  if (query.isPending) return <output>Загрузка мини-календаря…</output>;
  if (query.isError) {
    return (
      <LoadFailure
        message="Не удалось загрузить мини-календарь."
        retry={() => void query.refetch()}
      />
    );
  }
  return (
    <MonthCalendar
      calendar={query.data}
      meetingsByDate={groupMeetings(query.data.meetings, query.data.ownerTimeZone)}
      onChangeMonth={setMonth}
    />
  );
}

function UpcomingMeetingsSection() {
  const query = useUpcomingMeetings();
  const meetingsByDate = query.data
    ? groupMeetings(query.data.meetings, query.data.ownerTimeZone)
    : null;
  return (
    <section aria-labelledby="upcoming-meetings" className="min-w-0 space-y-3">
      <h2 id="upcoming-meetings" className="text-xl font-semibold">
        Предстоящие встречи
      </h2>
      {query.isPending ? (
        <output>Загрузка предстоящих встреч…</output>
      ) : query.isError ? (
        <LoadFailure
          message="Не удалось загрузить предстоящие встречи."
          retry={() => void query.refetch()}
        />
      ) : meetingsByDate && meetingsByDate.size > 0 && query.data ? (
        <div className="space-y-6">
          {[...meetingsByDate].map(([date, meetings]) => (
            <section key={date} aria-labelledby={`upcoming-${date}`} className="min-w-0 space-y-3">
              <h3 id={`upcoming-${date}`} className="font-semibold">
                {dayHeading(date, query.data.ownerTimeZone)}
              </h3>
              <MeetingList
                meetings={meetings}
                timeZone={query.data.ownerTimeZone}
                empty="Предстоящих встреч нет."
              />
            </section>
          ))}
        </div>
      ) : (
        <p className="text-muted-foreground">Предстоящих встреч нет.</p>
      )}
    </section>
  );
}

export function DashboardPage() {
  const query = useDashboard();
  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <h1 tabIndex={-1} className="text-3xl font-semibold">
          Главная
        </h1>
        <Button asChild>
          <Link to="/owner/invitations/new">Создать приглашение</Link>
        </Button>
      </div>
      {query.isPending ? (
        <output>Загрузка повестки…</output>
      ) : query.isError ? (
        <LoadFailure message="Не удалось загрузить повестку." retry={() => void query.refetch()} />
      ) : (
        <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_20rem]">
          <section aria-labelledby="today-agenda" className="min-w-0 space-y-3">
            <h2 id="today-agenda" className="text-xl font-semibold">
              Встречи на сегодня
            </h2>
            <p className="text-sm text-muted-foreground">
              {dateLabel(query.data.currentDate)} · {query.data.ownerTimeZone}
            </p>
            <MeetingList
              meetings={query.data.meetings}
              timeZone={query.data.ownerTimeZone}
              empty="Сегодня встреч нет."
            />
          </section>
          <section className="min-w-0 space-y-3">
            <h2 className="text-xl font-semibold">Перейти к дню</h2>
            <MiniCalendar currentDate={query.data.currentDate} />
          </section>
        </div>
      )}
      <UpcomingMeetingsSection />
    </div>
  );
}

export function CalendarPage() {
  const location = useLocation();
  return <CalendarView key={location.key} />;
}

function CalendarView() {
  const [params, setParams] = useSearchParams();
  const month = params.get("month") ?? undefined;
  const query = useCalendar(month);
  const location = useLocation();
  const initialDay = location.state?.selectedDay;
  const [selectedDay, setSelectedDay] = useState<string | undefined>(
    typeof initialDay === "string" ? initialDay : undefined,
  );
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => heading.current?.focus(), []);

  return (
    <div className="space-y-6">
      <h1 ref={heading} tabIndex={-1} className="text-3xl font-semibold">
        Календарь
      </h1>
      {query.isPending ? (
        <output>Загрузка календаря…</output>
      ) : query.isError ? (
        <>
          <LoadFailure
            message="Не удалось загрузить календарь."
            retry={() => void query.refetch()}
          />
          {month !== undefined && (
            <Link to="/owner/calendar" className="inline-block underline">
              К текущему месяцу
            </Link>
          )}
        </>
      ) : (
        <CalendarDetails
          calendar={query.data}
          selectedDay={selectedDay}
          onSelectDay={setSelectedDay}
          onChangeMonth={(nextMonth) => setParams({ month: nextMonth })}
        />
      )}
    </div>
  );
}

function CalendarDetails({
  calendar,
  selectedDay,
  onSelectDay,
  onChangeMonth,
}: {
  calendar: Calendar;
  selectedDay?: string;
  onChangeMonth: (month: string) => void;
  onSelectDay: (day: string) => void;
}) {
  const { month, currentDate, ownerTimeZone, meetings } = calendar;
  const meetingsByDate = groupMeetings(meetings, ownerTimeZone);
  const defaultDay = currentDate.startsWith(month) ? currentDate : `${month}-01`;
  const day = selectedDay?.startsWith(`${month}-`) ? selectedDay : defaultDay;

  return (
    <>
      <section className="space-y-3">
        <h2 className="text-xl font-semibold">Встречи месяца</h2>
        <p className="text-sm text-muted-foreground">{ownerTimeZone}</p>
        <MonthCalendar
          calendar={calendar}
          meetingsByDate={meetingsByDate}
          selectedDay={day}
          onSelectDay={onSelectDay}
          onChangeMonth={onChangeMonth}
        />
      </section>
      <section aria-labelledby="calendar-day" className="space-y-3">
        <h2 id="calendar-day" className="text-xl font-semibold capitalize">
          {dateLabel(day)}
        </h2>
        <MeetingList
          meetings={meetingsByDate.get(day) ?? []}
          timeZone={ownerTimeZone}
          empty="На этот день встреч нет."
        />
      </section>
    </>
  );
}
