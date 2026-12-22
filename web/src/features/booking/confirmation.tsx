import { useEffect, useRef } from "react";
import type { MeetingConfirmation } from "../../api/client";
import { instantLabel } from "@/lib/time";

export function BookingConfirmation({
  meeting,
  ownerTimeZone,
}: {
  meeting: MeetingConfirmation;
  ownerTimeZone: string;
}) {
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => heading.current?.focus(), []);
  const online = meeting.format === "online";
  const rows = [
    { label: "Название встречи", value: meeting.title },
    { label: "Ваше имя", value: meeting.wisherName },
    { label: "Начало", value: instantLabel(meeting.start) },
    { label: "Окончание", value: instantLabel(meeting.end) },
    { label: "Длительность", value: `${meeting.durationMinutes} мин` },
    { label: "Часовой пояс", value: ownerTimeZone },
    { label: "Формат", value: online ? "Онлайн — телефонный звонок" : "Офлайн" },
    ...(online
      ? [
          { label: "Телефон владельца", value: meeting.ownerPhone },
          { label: "Ваш телефон (запасной контакт)", value: meeting.wisherPhone },
        ]
      : [{ label: "Место встречи", value: meeting.location }]),
    { label: "Комментарий", value: meeting.comment },
  ];
  return (
    <section className="space-y-4 rounded-xl border border-border bg-card p-5 sm:p-8">
      <h2 tabIndex={-1} ref={heading} className="text-2xl font-semibold">
        Встреча назначена
      </h2>
      <p>Сохраните детали встречи: после ухода или обновления страницы подтверждение исчезнет.</p>
      {online ? (
        <p className="rounded-lg border border-border bg-background p-3">
          <strong>Вы сами звоните владельцу в назначенное время.</strong> Владелец и сервис не
          звонят вам.
        </p>
      ) : null}
      <dl className="grid gap-3 text-sm sm:grid-cols-2">
        {rows.map(({ label, value }) =>
          value ? (
            <div key={label} className="min-w-0">
              <dt className="text-muted-foreground">{label}</dt>
              <dd className="font-medium whitespace-pre-wrap [overflow-wrap:anywhere]">{value}</dd>
            </div>
          ) : null,
        )}
      </dl>
    </section>
  );
}
