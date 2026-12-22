import type { OwnerMeeting } from "../../api/client";
import { instantLabel } from "@/lib/time";

export function MeetingList({
  meetings,
  timeZone,
  empty,
}: {
  meetings: OwnerMeeting[];
  timeZone?: string;
  empty: string;
}) {
  if (meetings.length === 0) return <p className="text-muted-foreground">{empty}</p>;

  const clock =
    timeZone &&
    new Intl.DateTimeFormat("ru-RU", {
      timeZone,
      hour: "2-digit",
      minute: "2-digit",
    });
  const timeLabel = clock ? (instant: string) => clock.format(new Date(instant)) : instantLabel;

  return (
    <ul className="space-y-3">
      {meetings.map((meeting) => (
        <li
          key={meeting.id}
          className="space-y-2 rounded-lg border p-3 [overflow-wrap:anywhere] sm:p-4"
        >
          <h3 className="font-semibold">{meeting.title}</h3>
          <div className="flex flex-wrap items-baseline gap-x-3 text-sm text-muted-foreground">
            <span>
              <time dateTime={meeting.start}>{timeLabel(meeting.start)}</time>
              {" – "}
              <time dateTime={meeting.end}>{timeLabel(meeting.end)}</time>
            </span>
            <span>{meeting.durationMinutes} мин</span>
            <span>{meeting.wisherName}</span>
            <span>{meeting.format === "offline" ? "Офлайн" : "Онлайн"}</span>
          </div>
          {meeting.format === "offline" ? (
            <p>{meeting.location}</p>
          ) : (
            <div className="text-sm">
              <p>Телефон владельца: {meeting.ownerPhone}</p>
              <p>Телефон желающего: {meeting.wisherPhone}</p>
            </div>
          )}
          {meeting.comment && <p className="whitespace-pre-wrap">{meeting.comment}</p>}
        </li>
      ))}
    </ul>
  );
}
