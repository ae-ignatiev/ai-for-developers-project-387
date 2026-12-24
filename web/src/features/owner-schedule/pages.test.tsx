import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { MemoryRouter } from "react-router-dom";
import { afterAll, afterEach, beforeAll, expect, it } from "vitest";
import type { components } from "../../api.generated";
import App from "../../App";
import { errorEnvelope } from "../../test/fixtures";

type Dashboard = components["schemas"]["Dashboard"];
type UpcomingMeetings = components["schemas"]["UpcomingMeetings"];
type Calendar = components["schemas"]["Calendar"];
type OwnerMeeting = components["schemas"]["OwnerMeeting"];

const early: OwnerMeeting = {
  id: "early",
  invitationId: "invitation",
  title: "Первая встреча",
  start: "2026-12-31T21:30:00Z",
  end: "2026-12-31T22:00:00Z",
  durationMinutes: 30,
  format: "offline",
  wisherName: "Анна",
  location: "Кафе",
  comment: "У входа",
};
const late: OwnerMeeting = {
  id: "late",
  invitationId: "invitation",
  title: "Вторая встреча",
  start: "2027-01-01T09:00:00+03:00",
  end: "2027-01-01T09:30:00+03:00",
  durationMinutes: 30,
  format: "online",
  wisherName: "Елена",
  ownerPhone: "+79991234567",
  wisherPhone: "+79990000001",
};
const dashboard: Dashboard = {
  ownerTimeZone: "Europe/Moscow",
  currentDate: "2027-01-01",
  meetings: [early, late],
};

const emptyUpcoming: UpcomingMeetings = {
  ownerTimeZone: "Europe/Moscow",
  currentDate: "2027-01-01",
  meetings: [],
};

const server = setupServer(
  http.get("/api/owner/dashboard", () => HttpResponse.json(dashboard)),
  http.get("/api/owner/upcoming-meetings", () => HttpResponse.json(emptyUpcoming)),
  http.get("/api/owner/calendar", ({ request }) => {
    const month = new URL(request.url).searchParams.get("month") ?? "2027-01";
    return HttpResponse.json<Calendar>({
      ...dashboard,
      month,
      meetings: month === "2027-01" ? [early, late] : [],
    });
  }),
);
beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  server.resetHandlers();
});
afterAll(() => server.close());

function open(path: string) {
  render(
    <MemoryRouter initialEntries={[path]}>
      <App />
    </MemoryRouter>,
  );
}

it("shows today's agenda in start order and opens the selected Owner-local day from the mini-calendar", async () => {
  const user = userEvent.setup();
  open("/owner");
  const today = await screen.findByRole("region", { name: "Встречи на сегодня" });
  expect(
    within(today)
      .getAllByRole("listitem")
      .map((row) => row.textContent),
  ).toEqual([expect.stringContaining(early.title), expect.stringContaining(late.title)]);
  expect(within(today).getByText("00:30")).toBeVisible();
  for (const text of ["Телефон владельца: +79991234567", "Телефон желающего: +79990000001"]) {
    expect(within(today).getByText(text, { exact: true })).toBeVisible();
  }
  await user.click(await screen.findByRole("link", { name: /1 января 2027 г., встреч: 2/ }));
  expect(screen.getByRole("heading", { name: "Календарь", level: 1 })).toHaveFocus();
  const day = await screen.findByRole("region", { name: /1 января 2027/ });
  const firstMeeting = within(day).getAllByRole("listitem")[0];
  for (const text of [
    early.title,
    "00:30",
    "01:00",
    "30 мин",
    "Анна",
    "Кафе",
    "Офлайн",
    "У входа",
  ]) {
    expect(within(firstMeeting).getByText(text, { exact: true })).toBeVisible();
  }
  const secondMeeting = within(day).getAllByRole("listitem")[1];
  for (const text of [
    "Онлайн",
    "Телефон владельца: +79991234567",
    "Телефон желающего: +79990000001",
  ]) {
    expect(within(secondMeeting).getByText(text, { exact: true })).toBeVisible();
  }
  await user.click(screen.getByRole("button", { name: /, 2 января 2027/ }));
  expect(
    within(await screen.findByRole("region", { name: /2 января 2027/ })).getByText(
      "На этот день встреч нет.",
    ),
  ).toBeVisible();
  await user.click(screen.getByRole("button", { name: "Следующий месяц" }));
  expect(await screen.findByRole("heading", { name: /февраль 2027/ })).toBeVisible();
  expect(screen.getByText("На этот день встреч нет.")).toBeVisible();
});

it("separates loading, load failure and an empty agenda", async () => {
  let release: () => void = () => undefined;
  const pending = new Promise<void>((resolve) => {
    release = resolve;
  });
  server.use(
    http.get("/api/owner/dashboard", async () => {
      await pending;
      return HttpResponse.json(errorEnvelope("bad_request"), { status: 400 });
    }),
  );
  open("/owner");
  expect(screen.getAllByRole("status").map((status) => status.textContent)).toContain(
    "Загрузка повестки…",
  );
  expect(screen.queryByText("Сегодня встреч нет.")).not.toBeInTheDocument();
  release();
  expect(await screen.findByRole("alert")).toHaveTextContent("Не удалось загрузить повестку.");
  server.use(
    http.get("/api/owner/dashboard", () =>
      HttpResponse.json<Dashboard>({ ...dashboard, meetings: [] }),
    ),
  );
  await userEvent.click(screen.getByRole("button", { name: "Повторить" }));
  expect(await screen.findByText("Сегодня встреч нет.")).toBeVisible();
  expect(screen.queryByRole("alert")).not.toBeInTheDocument();
});

it("clears the previous month while loading and shows Calendar errors separately from empty days", async () => {
  let release: () => void = () => undefined;
  const pending = new Promise<void>((resolve) => {
    release = resolve;
  });
  server.use(
    http.get("/api/owner/calendar", async ({ request }) => {
      const month = new URL(request.url).searchParams.get("month");
      if (month === "2027-01") {
        return HttpResponse.json<Calendar>({ ...dashboard, month });
      }
      await pending;
      return HttpResponse.json(errorEnvelope("internal_error"), { status: 500 });
    }),
  );
  open("/owner/calendar?month=2027-01");
  expect(await screen.findByRole("heading", { name: early.title })).toBeVisible();
  await userEvent.click(screen.getByRole("button", { name: "Следующий месяц" }));
  expect(screen.getByRole("status")).toHaveTextContent("Загрузка календаря…");
  expect(screen.queryByRole("heading", { name: early.title })).not.toBeInTheDocument();
  release();
  expect(await screen.findByRole("alert", {}, { timeout: 3000 })).toHaveTextContent(
    "Не удалось загрузить календарь.",
  );
  expect(screen.queryByText("На этот день встреч нет.")).not.toBeInTheDocument();
});

const upcomingFirst: OwnerMeeting = {
  id: "upcoming-first",
  invitationId: "invitation",
  title: "Утреннее обсуждение",
  start: "2026-12-23T06:00:00Z",
  end: "2026-12-23T06:30:00Z",
  durationMinutes: 30,
  format: "offline",
  wisherName: "Анна",
  location: "Кафе",
  comment: "У входа",
};
const upcomingSecond: OwnerMeeting = {
  id: "upcoming-second",
  invitationId: "invitation",
  title: "Дневной звонок",
  start: "2026-12-23T07:00:00Z",
  end: "2026-12-23T07:30:00Z",
  durationMinutes: 30,
  format: "online",
  wisherName: "Иван",
  ownerPhone: "+79991234567",
  wisherPhone: "+79990000001",
};
const upcomingThird: OwnerMeeting = {
  id: "upcoming-third",
  invitationId: "invitation",
  title: "После полуночи",
  start: "2026-12-25T22:30:00Z",
  end: "2026-12-25T23:00:00Z",
  durationMinutes: 30,
  format: "offline",
  wisherName: "Елена",
  location: "Офис",
};

it("shows upcoming Meetings below the agenda and mini-calendar grouped by Owner-local date", async () => {
  server.use(
    http.get("/api/owner/upcoming-meetings", () =>
      HttpResponse.json<UpcomingMeetings>({
        ownerTimeZone: "Europe/Moscow",
        currentDate: "2026-12-22",
        // Deliberately unordered to verify stable grouping and order in the client.
        meetings: [upcomingThird, upcomingSecond, upcomingFirst],
      }),
    ),
  );
  open("/owner");
  const today = await screen.findByRole("region", { name: "Встречи на сегодня" });
  const upcoming = await screen.findByRole("region", { name: "Предстоящие встречи" });
  const miniCalendarHeading = screen.getByRole("heading", { name: "Перейти к дню" });
  expect(today.compareDocumentPosition(upcoming) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  expect(
    miniCalendarHeading.compareDocumentPosition(upcoming) & Node.DOCUMENT_POSITION_FOLLOWING,
  ).toBeTruthy();
  expect(within(today).getAllByRole("listitem")).toHaveLength(2);
  expect(within(upcoming).getByRole("heading", { level: 2 })).toHaveTextContent(
    "Предстоящие встречи",
  );
  expect(
    within(upcoming)
      .getAllByRole("heading", { level: 3 })
      .map((heading) => heading.textContent)
      .filter((text) => text?.endsWith(" · Europe/Moscow")),
  ).toEqual([
    "среда, 23 декабря 2026 г. · Europe/Moscow",
    "суббота, 26 декабря 2026 г. · Europe/Moscow",
  ]);
  expect(within(upcoming).queryByText(/Сегодня|Завтра/)).not.toBeInTheDocument();
  const days = within(upcoming).getAllByRole("region");
  expect(days).toHaveLength(2);
  expect(
    within(days[0])
      .getAllByRole("listitem")
      .map((row) => row.textContent),
  ).toEqual([
    expect.stringContaining(upcomingFirst.title),
    expect.stringContaining(upcomingSecond.title),
  ]);
  const firstRow = within(days[0]).getAllByRole("listitem")[0];
  for (const text of ["09:00", "09:30", "30 мин", "Анна", "Офлайн", "Кафе", "У входа"]) {
    expect(within(firstRow).getByText(text, { exact: true })).toBeVisible();
  }
  const secondRow = within(days[0]).getAllByRole("listitem")[1];
  for (const text of [
    "10:00",
    "Иван",
    "Онлайн",
    "Телефон владельца: +79991234567",
    "Телефон желающего: +79990000001",
  ]) {
    expect(within(secondRow).getByText(text, { exact: true })).toBeVisible();
  }
  const thirdRow = within(days[1]).getByRole("listitem");
  expect(within(thirdRow).getByText("01:30", { exact: true })).toBeVisible();
  expect(within(thirdRow).getByText(upcomingThird.title)).toBeVisible();
});

it("loads upcoming Meetings independently of the loaded agenda and mini-calendar", async () => {
  let release: () => void = () => undefined;
  const pending = new Promise<void>((resolve) => {
    release = resolve;
  });
  server.use(
    http.get("/api/owner/upcoming-meetings", async () => {
      await pending;
      return HttpResponse.json<UpcomingMeetings>({
        ...emptyUpcoming,
        meetings: [upcomingFirst],
      });
    }),
  );
  open("/owner");
  const today = await screen.findByRole("region", { name: "Встречи на сегодня" });
  expect(within(today).getByText(early.title)).toBeVisible();
  const upcoming = screen.getByRole("region", { name: "Предстоящие встречи" });
  expect(within(upcoming).getByRole("status")).toHaveTextContent("Загрузка предстоящих встреч…");
  expect(within(upcoming).queryByText("Предстоящих встреч нет.")).not.toBeInTheDocument();
  release();
  expect(await within(upcoming).findByText(upcomingFirst.title)).toBeVisible();
  expect(within(upcoming).getByText("среда, 23 декабря 2026 г. · Europe/Moscow")).toBeVisible();
});

it("shows an upcoming error with manual retry without hiding the loaded agenda", async () => {
  let requests = 0;
  server.use(
    http.get("/api/owner/upcoming-meetings", () => {
      requests++;
      if (requests === 1) {
        return HttpResponse.json(errorEnvelope("bad_request", "Bad request"), { status: 400 });
      }
      return HttpResponse.json<UpcomingMeetings>({
        ...emptyUpcoming,
        meetings: [upcomingFirst],
      });
    }),
  );
  const user = userEvent.setup();
  open("/owner");
  const today = await screen.findByRole("region", { name: "Встречи на сегодня" });
  const upcoming = await screen.findByRole("region", { name: "Предстоящие встречи" });
  expect(await within(upcoming).findByRole("alert")).toHaveTextContent(
    "Не удалось загрузить предстоящие встречи.",
  );
  expect(within(upcoming).getByRole("button", { name: "Повторить" })).toBeVisible();
  expect(within(today).getByText(early.title)).toBeVisible();
  expect(screen.getByRole("heading", { name: "Перейти к дню" })).toBeVisible();
  await user.click(within(upcoming).getByRole("button", { name: "Повторить" }));
  expect(await within(upcoming).findByText(upcomingFirst.title)).toBeVisible();
  expect(within(upcoming).queryByRole("alert")).not.toBeInTheDocument();
  expect(requests).toBe(2);
});

it("shows the upcoming empty state while the today agenda can fail independently", async () => {
  server.use(
    http.get("/api/owner/dashboard", () =>
      HttpResponse.json(errorEnvelope("bad_request", "Bad request"), { status: 400 }),
    ),
    http.get("/api/owner/upcoming-meetings", () =>
      HttpResponse.json<UpcomingMeetings>({
        ...emptyUpcoming,
        meetings: [upcomingFirst],
      }),
    ),
  );
  open("/owner");
  const upcoming = await screen.findByRole("region", { name: "Предстоящие встречи" });
  expect(await screen.findByRole("alert")).toHaveTextContent("Не удалось загрузить повестку.");
  expect(await within(upcoming).findByText(upcomingFirst.title)).toBeVisible();
});

it("shows a distinct upcoming empty state", async () => {
  open("/owner");
  const upcoming = await screen.findByRole("region", { name: "Предстоящие встречи" });
  expect(await within(upcoming).findByText("Предстоящих встреч нет.")).toBeVisible();
  expect(within(upcoming).queryByRole("alert")).not.toBeInTheDocument();
});
