import AxeBuilder from "@axe-core/playwright";
import { expect, type APIRequestContext, type Page } from "@playwright/test";
import type { components } from "../src/api.generated";
import { invitationInput } from "../src/test/fixtures";
import { activate, checkPage } from "./accessibility";
import { test } from "./fixtures";

type OwnerInvitation = components["schemas"]["OwnerInvitation"];
type PublicInvitation = components["schemas"]["PublicInvitation"];
type MeetingInput = components["schemas"]["OfflineMeetingCreateInput"];
type MeetingConfirmation = components["schemas"]["OfflineMeetingConfirmation"];

const offlineInvitation = invitationInput({ formats: ["offline"], ownerPhone: undefined });
const details = {
  title: "Обсуждение проекта",
  wisherName: "Анна",
  comment: "У входа",
  location: "Кафе",
};

async function createInvitation(request: APIRequestContext) {
  const response = await request.post("/api/owner/invitations", { data: offlineInvitation });
  expect(response.status()).toBe(201);
  const invitation: OwnerInvitation = await response.json();
  return invitation;
}

function futureWeekdayLabel(firstDate: string) {
  const date = new Date(`${firstDate}T00:00:00Z`);
  // Start tomorrow so none of the reserved test starts can already be in the past.
  do {
    date.setUTCDate(date.getUTCDate() + 1);
  } while (date.getUTCDay() === 0 || date.getUTCDay() === 6);
  return {
    date: date.toISOString().slice(0, 10),
    label: new Intl.DateTimeFormat("ru-RU", {
      weekday: "long",
      day: "numeric",
      month: "long",
      year: "numeric",
      timeZone: "UTC",
    }).format(date),
  };
}

async function openOfflineDetails(
  page: Page,
  request: APIRequestContext,
  invitation: OwnerInvitation,
  start: string,
) {
  const metadataResponse = await request.get(
    `/api/public/invitations/${invitation.publicPath.slice(3)}`,
  );
  expect(metadataResponse.ok()).toBe(true);
  const metadata: PublicInvitation = await metadataResponse.json();
  const { date, label } = futureWeekdayLabel(metadata.bookingWindow.startDate);

  await page.getByRole("button", { name: "Выбрать время" }).click();
  const next = page.getByRole("button", { name: "Продолжить" });
  await page.getByRole("button", { name: "30 минут" }).click();
  await next.click();
  await page.getByRole("button", { name: label, exact: true }).click();
  await next.click();
  await page.getByRole("button", { name: start, exact: true }).click();
  await next.click();
  await expect(page.getByRole("textbox", { name: "Название встречи" })).toHaveValue("");
  await expect(page.getByRole("textbox", { name: "Ваше имя" })).toHaveValue("");
  await expect(page.getByRole("textbox", { name: "Комментарий" })).toHaveValue("");
  await page.getByRole("textbox", { name: "Название встречи" }).fill(details.title);
  await page.getByRole("textbox", { name: "Ваше имя" }).fill(details.wisherName);
  await page.getByRole("textbox", { name: "Комментарий" }).fill(details.comment);
  const location = page.getByRole("textbox", { name: "Место встречи" });
  await expect(location).toHaveValue("Офис");
  await location.fill(details.location);
  return date;
}

test(
  "offline booking confirms the final location once, without a public Meeting URL",
  { tag: "@offline-booking" },
  async ({ page, request }) => {
    const invitation = await createInvitation(request);
    const start = "10:00";
    await page.goto(invitation.publicPath);
    await openOfflineDetails(page, request, invitation, start);
    expect(await page.evaluate(() => [localStorage.length, sessionStorage.length])).toEqual([0, 0]);
    await page.reload();
    await expect(page.getByRole("button", { name: "Выбрать время" })).toBeVisible();
    await expect(page.getByRole("textbox", { name: "Название встречи" })).toHaveCount(0);
    await openOfflineDetails(page, request, invitation, start);
    const bookingPath = `/api/public/invitations/${invitation.publicPath.slice(3)}/meetings`;
    const submit = page.getByRole("button", { name: "Записаться" });
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
    expect(await page.evaluate(() => [localStorage.length, sessionStorage.length])).toEqual([0, 0]);

    const required = page.getByRole("textbox", { name: "Название встречи" });
    const comment = page.getByRole("textbox", { name: "Комментарий" });
    await required.fill(" ");
    await comment.fill("я".repeat(1001));
    await activate(page, submit);
    await expect(page.getByRole("alert")).toHaveText(/Проверьте данные/);
    await expect(required).toBeFocused();
    await expect(required).toHaveAccessibleDescription("Обязательное поле");
    await expect(comment).toHaveAccessibleDescription("Слишком длинное значение");
    await checkPage(page);
    await required.fill(details.title);
    await comment.fill(details.comment);

    const responsePromise = page.waitForResponse(
      (response) =>
        new URL(response.url()).pathname === bookingPath && response.request().method() === "POST",
    );
    await submit.focus();
    await page.keyboard.press("Enter");
    const response = await responsePromise;
    expect(response.status()).toBe(201);
    expect(response.headers()).not.toHaveProperty("location");
    const meeting: MeetingConfirmation = await response.json();
    expect(meeting).toMatchObject({ ...details, format: "offline", durationMinutes: 30 });
    const confirmed = page.getByRole("heading", { name: "Встреча назначена" });
    await expect(confirmed).toBeFocused();
    for (const value of Object.values(details)) {
      await expect(page.getByText(value, { exact: true })).toBeVisible();
    }
    await expect(
      page.getByText(`${meeting.start.slice(0, 10)} ${start} (UTC+03:00)`),
    ).toBeVisible();
    await expect(
      page.getByText(`${meeting.end.slice(0, 10)} ${start.replace(":00", ":30")} (UTC+03:00)`),
    ).toBeVisible();
    await expect(page.getByText(/Сохраните детали/)).toBeVisible();
    await expect(page.getByText(/телефон/i)).toHaveCount(0);
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
    expect(await page.evaluate(() => [localStorage.length, sessionStorage.length])).toEqual([0, 0]);
    expect(new URL(page.url()).pathname).toBe(invitation.publicPath);

    const changed = await request.put(`/api/owner/invitations/${invitation.id}`, {
      data: {
        ...offlineInvitation,
        expectedRevision: invitation.revision,
        defaultOfflineLocation: "Зал",
      },
    });
    expect(changed.status()).toBe(200);
    await expect(page.getByText("Кафе", { exact: true })).toBeVisible();
    expect((await request.get(`${bookingPath}/${meeting.id}`)).status()).toBe(404);
    await page.reload();
    await expect(page.getByRole("button", { name: "Выбрать время" })).toBeVisible();
    await expect(page.getByText(/Зал/)).toBeVisible();
    await expect(confirmed).toHaveCount(0);
    await expect(page.getByText("Кафе", { exact: true })).toHaveCount(0);
    await page.goto(`${invitation.publicPath}/meetings/${meeting.id}`);
    await expect(page.getByRole("heading", { name: "Страница не найдена" })).toBeVisible();
  },
);

test("the confirmation screen links the service name to the home page", async ({
  page,
  request,
}) => {
  const invitation = await createInvitation(request);
  await page.goto(invitation.publicPath);
  await openOfflineDetails(page, request, invitation, "10:00");
  await page.getByRole("button", { name: "Записаться" }).click();
  await expect(page.getByRole("heading", { name: "Встреча назначена" })).toBeVisible();
  const serviceLink = page.getByRole("link", { name: "Регистратура" });
  await expect(serviceLink).toBeVisible();
  await expect(serviceLink).toHaveAttribute("href", "/");
  await checkPage(page);
});

test(
  "a second Wisher books the selected start through the real API and the draft survives",
  { tag: "@slot-conflict" },
  async ({ page, request, playwright, baseURL }) => {
    const invitation = await createInvitation(request);
    const competingInvitation = await createInvitation(request);
    const start = "13:00";
    await page.goto(invitation.publicPath);
    const date = await openOfflineDetails(page, request, invitation, start);
    const competingAPI = await playwright.request.newContext({ baseURL });
    try {
      const data: MeetingInput = {
        expectedRevision: competingInvitation.revision,
        start: `${date}T${start}:00+03:00`,
        durationMinutes: 30,
        title: "Чужая встреча",
        wisherName: "Другой желающий",
        format: "offline",
        location: "Другое место",
      };
      const booked = await competingAPI.post(
        `/api/public/invitations/${competingInvitation.publicPath.slice(3)}/meetings`,
        { data },
      );
      expect(booked.status()).toBe(201);
    } finally {
      await competingAPI.dispose();
    }

    const bookingPath = `/api/public/invitations/${invitation.publicPath.slice(3)}/meetings`;
    const responsePromise = page.waitForResponse(
      (response) =>
        new URL(response.url()).pathname === bookingPath && response.request().method() === "POST",
    );
    await page.getByRole("button", { name: "Записаться" }).click();
    const response = await responsePromise;
    expect(response.status()).toBe(409);
    expect((await response.json()).error.code).toBe("slot_unavailable");
    await expect(page.getByRole("alert")).toHaveText(/Старт уже недоступен/);
    await expect(page.getByRole("heading", { name: "Выберите свободный старт" })).toBeFocused();
    const alternate = page.getByRole("button", { name: start.replace(":00", ":30"), exact: true });
    await expect(alternate).toBeVisible();
    await expect(page.getByRole("button", { name: start, exact: true })).toHaveCount(0);
    await expect(page.getByRole("button", { name: "Продолжить" })).toBeDisabled();
    await expect(page.getByText("Чужая встреча")).toHaveCount(0);
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
    await activate(page, alternate);
    await activate(page, page.getByRole("button", { name: "Продолжить" }));
    await expect(page.getByRole("textbox", { name: "Название встречи" })).toHaveValue(
      details.title,
    );
    await expect(page.getByRole("textbox", { name: "Ваше имя" })).toHaveValue(details.wisherName);
    await expect(page.getByRole("textbox", { name: "Комментарий" })).toHaveValue(details.comment);
    await expect(page.getByRole("textbox", { name: "Место встречи" })).toHaveValue(
      details.location,
    );
    await expect(page.getByRole("radio", { name: "Офлайн" })).toBeChecked();
    await checkPage(page);

    await page.route(`**${bookingPath}`, (route) => route.abort("internetdisconnected"));
    await activate(page, page.getByRole("button", { name: "Записаться" }));
    const uncertain = page.getByRole("alert");
    await expect(uncertain).toHaveText(/Встреча могла быть создана/);
    await expect(uncertain).toBeFocused();
    await expect(page.getByRole("textbox", { name: "Место встречи" })).toHaveValue(
      details.location,
    );
    await checkPage(page);
  },
);
