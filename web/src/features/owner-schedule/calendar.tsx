import { Link } from "react-router-dom";
import { Button } from "@/components/ui/button";
import type { Calendar, OwnerMeeting } from "../../api/client";

const weekDays = ["Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"];
const dateFormatter = new Intl.DateTimeFormat("ru-RU", {
  dateStyle: "full",
  timeZone: "UTC",
});
const monthFormatter = new Intl.DateTimeFormat("ru-RU", {
  month: "long",
  year: "numeric",
  timeZone: "UTC",
});

// A Calendar date is a civil date, not an instant in the browser's time zone.
export function dateLabel(date: string) {
  return dateFormatter.format(new Date(`${date}T00:00:00Z`));
}

export function calendarPath(month: string) {
  return `/owner/calendar?month=${month}`;
}

function monthStart(month: string) {
  return new Date(`${month}-01T00:00:00Z`);
}

function daysByWeek(month: string) {
  const date = monthStart(month);
  const offset = (date.getUTCDay() + 6) % 7;
  const slots: string[] = Array.from({ length: offset }, () => "");
  let day = 1;
  while (date.getUTCDate() === day) {
    slots.push(`${month}-${String(day).padStart(2, "0")}`);
    day++;
    date.setUTCDate(day);
  }
  return Array.from({ length: Math.ceil(slots.length / 7) }, (_, week) =>
    Array.from({ length: 7 }, (_, day) => slots[week * 7 + day]),
  );
}

function compareMeetings(first: OwnerMeeting, second: OwnerMeeting) {
  const startDifference = Date.parse(first.start) - Date.parse(second.start);
  if (startDifference !== 0) return startDifference;
  if (first.id === second.id) return 0;
  return first.id < second.id ? -1 : 1;
}

export function groupMeetings(meetings: OwnerMeeting[], timeZone: string) {
  const formatter = new Intl.DateTimeFormat("en", {
    timeZone,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  });
  const groups = new Map<string, OwnerMeeting[]>();
  for (const meeting of [...meetings].sort(compareMeetings)) {
    const parts = formatter.formatToParts(new Date(meeting.start));
    const year = parts.find((part) => part.type === "year")?.value.padStart(4, "0");
    const month = parts.find((part) => part.type === "month")?.value;
    const day = parts.find((part) => part.type === "day")?.value;
    const date = `${year}-${month}-${day}`;
    const group = groups.get(date);
    if (group) group.push(meeting);
    else groups.set(date, [meeting]);
  }
  return new Map([...groups].sort(([first], [second]) => first.localeCompare(second)));
}

export function dayHeading(date: string, timeZone: string) {
  return `${dateLabel(date)} · ${timeZone}`;
}

export function MonthCalendar({
  calendar,
  meetingsByDate,
  selectedDay,
  onSelectDay,
  onChangeMonth,
}: {
  calendar: Calendar;
  meetingsByDate: Map<string, OwnerMeeting[]>;
  selectedDay?: string;
  onSelectDay?: (day: string) => void;
  onChangeMonth: (month: string) => void;
}) {
  const { month, currentDate } = calendar;
  const label = monthFormatter.format(monthStart(month));
  function changeMonth(delta: number) {
    const date = monthStart(month);
    date.setUTCMonth(date.getUTCMonth() + delta);
    onChangeMonth(date.toISOString().slice(0, 7));
  }

  return (
    <div className="space-y-2">
      <div className="flex items-center justify-between gap-2">
        <Button
          type="button"
          size="icon"
          variant="outline"
          aria-label="Предыдущий месяц"
          disabled={month === "0001-01"}
          onClick={() => changeMonth(-1)}
        >
          ‹
        </Button>
        <h3 className="font-semibold capitalize">{label}</h3>
        <Button
          type="button"
          size="icon"
          variant="outline"
          aria-label="Следующий месяц"
          disabled={month === "9999-12"}
          onClick={() => changeMonth(1)}
        >
          ›
        </Button>
      </div>
      <table className="w-full table-fixed border-separate border-spacing-0.5" aria-label={label}>
        <thead>
          <tr>
            {weekDays.map((day) => (
              <th key={day} scope="col" className="py-2 text-sm text-muted-foreground">
                {day}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {daysByWeek(month).map((week, row) => (
            <tr key={row}>
              {week.map((date, column) => {
                if (!date) return <td key={column} aria-hidden="true" />;
                const meetings = meetingsByDate.get(date) ?? [];
                const accessibleName = `${dateLabel(date)}${meetings.length ? `, встреч: ${meetings.length}` : ""}`;
                const content = (
                  <>
                    <span>{Number(date.slice(8))}</span>
                    {meetings.length > 0 && (
                      <span aria-hidden="true" className="size-1.5 rounded-full bg-current" />
                    )}
                  </>
                );
                const style =
                  "min-h-9 w-full flex-wrap gap-0.5 px-0 transition-none aria-[current=date]:border-primary sm:gap-1";
                return (
                  <td key={column} className="align-top">
                    {onSelectDay ? (
                      <Button
                        type="button"
                        variant={selectedDay === date ? "default" : "outline"}
                        className={style}
                        aria-label={accessibleName}
                        aria-current={date === currentDate ? "date" : undefined}
                        aria-pressed={selectedDay === date}
                        onClick={() => onSelectDay(date)}
                      >
                        {content}
                      </Button>
                    ) : (
                      <Button variant="outline" className={style} asChild>
                        <Link
                          to={calendarPath(month)}
                          state={{ selectedDay: date }}
                          aria-label={accessibleName}
                          aria-current={date === currentDate ? "date" : undefined}
                        >
                          {content}
                        </Link>
                      </Button>
                    )}
                    {onSelectDay &&
                      meetings.map((meeting) => (
                        <span
                          key={meeting.id}
                          className="mt-1 hidden truncate px-1 text-xs text-muted-foreground lg:block"
                          aria-hidden="true"
                        >
                          {meeting.title}
                        </span>
                      ))}
                  </td>
                );
              })}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
