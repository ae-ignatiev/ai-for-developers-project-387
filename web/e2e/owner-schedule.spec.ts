import AxeBuilder from "@axe-core/playwright";
import { expect } from "@playwright/test";
import type { components } from "../src/api.generated";
import { invitationInput } from "../src/test/fixtures";
import { test } from "./fixtures";

type Dashboard = components["schemas"]["Dashboard"];
type OwnerInvitation = components["schemas"]["OwnerInvitation"];
type PublicAvailability = components["schemas"]["PublicAvailability"];
type MeetingInput = components["schemas"]["OfflineMeetingCreateInput"];
type Calendar = components["schemas"]["Calendar"];

function dayName(date: string) {
  return new Intl.DateTimeFormat("ru-RU", { dateStyle: "full", timeZone: "UTC" }).format(
    new Date(`${date}T00:00:00Z`),
  );
}

test("the Owner opens a real offline Meeting from the dashboard mini-calendar", async ({
  page,
  request,
}) => {
  const dashboardResponse = await request.get("/api/owner/dashboard");
  expect(dashboardResponse.ok()).toBe(true);
  const dashboard: Dashboard = await dashboardResponse.json();
  const create = await request.post("/api/owner/invitations", {
    data: invitationInput({ formats: ["offline"], ownerPhone: undefined }),
  });
  expect(create.status()).toBe(201);
  const invitation: OwnerInvitation = await create.json();
  const publicAPI = `/api/public/invitations/${invitation.publicPath.slice(3)}`;

  // Use a future working date so the test works outside business hours.
  const day = new Date(`${dashboard.currentDate}T00:00:00Z`);
  do {
    day.setUTCDate(day.getUTCDate() + 1);
  } while (day.getUTCDay() === 0 || day.getUTCDay() === 6);
  const date = day.toISOString().slice(0, 10);
  const month = date.slice(0, 7);
  const availabilityResponse = await request.get(`${publicAPI}/availability`, {
    params: { date, durationMinutes: 30 },
  });
  expect(availabilityResponse.ok()).toBe(true);
  const availability: PublicAvailability = await availabilityResponse.json();
  const time = "16:30";
  const start = availability.starts.find((instant) => instant.slice(11, 16) === time);
  if (!start) throw new Error(`Missing expected free start: ${date} ${time}`);
  const comment = "Буду у входа";
  const meeting: MeetingInput = {
    expectedRevision: invitation.revision,
    start,
    durationMinutes: 30,
    format: "offline",
    title: "Встреча календаря",
    wisherName: "Елена",
    location: "Зал 4",
    comment,
  };
  expect((await request.post(`${publicAPI}/meetings`, { data: meeting })).status()).toBe(201);

  const monthResponse = await request.get("/api/owner/calendar", { params: { month } });
  expect(monthResponse.ok()).toBe(true);
  const calendar: Calendar = await monthResponse.json();
  expect(calendar.meetings).toContainEqual(
    expect.objectContaining({ title: meeting.title, invitationId: invitation.id, start }),
  );

  await page.goto("/owner");
  const agenda = page.getByRole("region", { name: "Встречи на сегодня" });
  await expect(agenda.getByRole("heading", { level: 3 })).toHaveText(
    dashboard.meetings.map(({ title }) => title),
  );
  if (dashboard.meetings.length === 0) {
    await expect(agenda.getByText("Сегодня встреч нет.")).toBeVisible();
  }
  await expect(agenda).toContainText(dayName(dashboard.currentDate));
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
  if (month !== dashboard.currentDate.slice(0, 7)) {
    await page.getByRole("button", { name: "Следующий месяц" }).click();
  }
  const dateLink = page.getByRole("link", { name: `${dayName(date)}, встреч:`, exact: false });
  await dateLink.focus();
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(`/owner/calendar?month=${month}`);
  await expect(page.getByRole("heading", { name: "Календарь", level: 1 })).toBeFocused();
  const selected = page.getByRole("region", { name: dayName(date) });
  const row = selected.getByRole("listitem").filter({ hasText: meeting.title });
  for (const detail of [
    meeting.title,
    time,
    "30 мин",
    "Офлайн",
    meeting.wisherName,
    meeting.location,
    comment,
  ]) {
    await expect(row.getByText(detail, { exact: true })).toBeVisible();
  }
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
  const viewport = page.viewportSize();
  if (!viewport) throw new Error("Expected a configured viewport");
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
    viewport.width,
  );

  // No test schedules Meetings on this weekend day; choose it in the same month.
  day.setUTCDate(1);
  while (day.getUTCDay() !== 0) day.setUTCDate(day.getUTCDate() + 1);
  const emptyLabel = dayName(day.toISOString().slice(0, 10));
  await page.getByRole("button", { name: emptyLabel, exact: true }).click();
  await expect(page.getByRole("region", { name: emptyLabel })).toContainText(
    "На этот день встреч нет.",
  );
  await expect(page).toHaveURL(`/owner/calendar?month=${month}`);
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});
