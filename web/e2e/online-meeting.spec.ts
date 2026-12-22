import { expect } from "@playwright/test";
import type { components } from "../src/api.generated";
import { invitationInput } from "../src/test/fixtures";
import { activate, checkPage, tabTo } from "./accessibility";
import { test } from "./fixtures";

type OwnerInvitation = components["schemas"]["OwnerInvitation"];
type PublicInvitation = components["schemas"]["PublicInvitation"];

test("Wisher books a phone Meeting by keyboard and gets one-time phone snapshots", async ({
  page,
  request,
}, testInfo) => {
  const mobile = testInfo.project.name === "mobile-chromium";
  if (mobile) expect(page.viewportSize()?.width).toBe(390);
  const offered = invitationInput(
    mobile ? { formats: ["online"], defaultOfflineLocation: undefined } : {},
  );
  const created = await request.post("/api/owner/invitations", { data: offered });
  expect(created.status()).toBe(201);
  const invitation: OwnerInvitation = await created.json();
  const apiPath = `/api/public/invitations/${invitation.publicPath.slice(3)}`;
  const metadataResponse = await request.get(apiPath);
  expect(metadataResponse.ok()).toBe(true);
  const metadata: PublicInvitation = await metadataResponse.json();
  const date = new Date(`${metadata.bookingWindow.startDate}T00:00:00Z`);
  // Choose a future working date so the test also works outside business hours.
  do {
    date.setUTCDate(date.getUTCDate() + 1);
  } while (date.getUTCDay() === 0 || date.getUTCDay() === 6);
  const day = new Intl.DateTimeFormat("ru-RU", {
    weekday: "long",
    day: "numeric",
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  }).format(date);
  const start = "15:00";

  await page.goto(invitation.publicPath);
  const open = page.getByRole("button", { name: "Выбрать время" });
  await expect(open).toBeVisible();
  await checkPage(page);
  await activate(page, open);
  const next = page.getByRole("button", { name: "Продолжить" });
  await expect(page.getByRole("heading", { name: "Сколько времени нужно?" })).toBeFocused();
  await checkPage(page);
  await activate(page, page.getByRole("button", { name: "30 минут" }));
  await activate(page, next);
  await expect(page.getByRole("heading", { name: "Какой день подходит?" })).toBeFocused();
  await checkPage(page);
  await activate(page, page.getByRole("button", { name: day, exact: true }));
  await activate(page, next);
  await expect(page.getByRole("heading", { name: "Выберите свободный старт" })).toBeFocused();
  const startButton = page.getByRole("button", { name: start, exact: true });
  await expect(startButton).toBeVisible();
  await checkPage(page);
  await activate(page, startButton);
  await activate(page, next);
  await expect(page.getByRole("heading", { name: "Осталось рассказать о встрече" })).toBeFocused();
  const offline = page.getByRole("radio", { name: "Офлайн" });
  const online = page.getByRole("radio", { name: "Онлайн — телефонный звонок" });
  if (mobile) {
    await expect(offline).toHaveCount(0);
  } else {
    await tabTo(page, offline);
    await page.keyboard.press("ArrowRight");
    await expect(online).toBeFocused();
    await expect(offline).not.toBeChecked();
  }
  await expect(online).toBeChecked();
  await expect(page.getByRole("textbox", { name: "Место встречи" })).toHaveCount(0);
  await expect(page.getByText(/Вы сами звоните владельцу/)).toBeVisible();
  await expect(page.getByText("+79991234567", { exact: true })).toBeVisible();
  await checkPage(page);

  const fields = {
    "Название встречи": "Обсуждение проекта",
    "Ваше имя": "Анна",
    Комментарий: "Подготовлю вопросы",
    "Ваш телефон": "89990000001",
  };
  for (const [label, value] of Object.entries(fields)) {
    await tabTo(page, page.getByRole("textbox", { name: label }));
    await page.keyboard.insertText(value);
  }
  const phone = page.getByRole("textbox", { name: "Ваш телефон" });
  await expect(phone).toHaveAccessibleDescription(/запасной контакт.*\+79990000001/);
  const submit = page.getByRole("button", { name: "Записаться" });
  await activate(page, submit);
  await expect(page.getByRole("alert")).toHaveText(/Проверьте данные/);
  await expect(phone).toBeFocused();
  await expect(phone).toHaveAccessibleDescription(/Некорректное значение/);
  await checkPage(page);
  await page.keyboard.press("Home");
  await page.keyboard.press("Shift+End");
  await page.keyboard.insertText("+79990000001");

  const responsePromise = page.waitForResponse(
    (response) =>
      new URL(response.url()).pathname === `${apiPath}/meetings` &&
      response.request().method() === "POST",
  );
  await activate(page, submit);
  const response = await responsePromise;
  expect(response.status()).toBe(201);
  expect(response.headers()).not.toHaveProperty("location");
  const meeting: components["schemas"]["OnlineMeetingConfirmation"] = await response.json();
  const isoDate = date.toISOString().slice(0, 10);
  const end = start.replace(":00", ":30");
  expect(meeting).toEqual({
    id: expect.any(String),
    format: "online",
    title: fields["Название встречи"],
    wisherName: fields["Ваше имя"],
    comment: fields["Комментарий"],
    ownerPhone: "+79991234567",
    wisherPhone: "+79990000001",
    phoneInstruction: "wisher_calls_owner",
    durationMinutes: 30,
    start: `${isoDate}T${start}:00+03:00`,
    end: `${isoDate}T${end}:00+03:00`,
  });
  const confirmed = page.getByRole("heading", { name: "Встреча назначена" });
  await expect(confirmed).toBeFocused();
  for (const value of [
    meeting.title,
    meeting.wisherName,
    meeting.comment,
    meeting.ownerPhone,
    meeting.wisherPhone,
    "Онлайн — телефонный звонок",
    "30 мин",
    "Europe/Moscow",
    `${isoDate} ${start} (UTC+03:00)`,
    `${isoDate} ${end} (UTC+03:00)`,
  ]) {
    await expect(page.getByText(value ?? "", { exact: true })).toBeVisible();
  }
  await expect(page.getByText("Место встречи")).toHaveCount(0);
  await expect(page.getByText(/Вы сами звоните владельцу/)).toBeVisible();
  await expect(page.getByText(/Владелец и сервис не звонят/)).toBeVisible();
  await expect(page.getByText(/Сохраните детали/)).toBeVisible();
  await checkPage(page);

  const changed = await request.put(`/api/owner/invitations/${invitation.id}`, {
    data: { ...offered, expectedRevision: invitation.revision, ownerPhone: "+79991234568" },
  });
  expect(changed.status()).toBe(200);
  await expect(page.getByText(meeting.ownerPhone, { exact: true })).toBeVisible();
  expect((await request.get(`${apiPath}/meetings/${meeting.id}`)).status()).toBe(404);
  await page.reload();
  await expect(open).toBeVisible();
  await expect(page.getByText(/\+79991234568/)).toBeVisible();
  await expect(confirmed).toHaveCount(0);
  await expect(page.getByText(meeting.wisherPhone, { exact: true })).toHaveCount(0);
  await checkPage(page);

  await page.goto(`/owner/calendar?month=${isoDate.slice(0, 7)}`);
  const ownerDay = new Intl.DateTimeFormat("ru-RU", { dateStyle: "full", timeZone: "UTC" }).format(
    date,
  );
  await activate(page, page.getByRole("button", { name: `${ownerDay}, встреч:`, exact: false }));
  const calendarRow = page
    .getByRole("region", { name: ownerDay })
    .getByRole("listitem")
    .filter({ hasText: meeting.title, has: page.getByText(start, { exact: true }) });
  await expect(calendarRow.getByText(`Телефон владельца: ${meeting.ownerPhone}`)).toBeVisible();
  await expect(calendarRow.getByText(`Телефон желающего: ${meeting.wisherPhone}`)).toBeVisible();
  await expect(calendarRow.getByText(/\+79991234568/)).toHaveCount(0);
  await expect(calendarRow.getByText("Место встречи")).toHaveCount(0);
  await checkPage(page);
});
