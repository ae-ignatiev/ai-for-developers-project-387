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

const server = setupServer(
  http.get("/api/owner/dashboard", () => HttpResponse.json(dashboard)),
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
  expect(screen.getByRole("status")).toHaveTextContent("Загрузка повестки…");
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
