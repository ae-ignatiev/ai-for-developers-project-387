import AxeBuilder from "@axe-core/playwright";
import { expect } from "@playwright/test";
import type { components } from "../src/api.generated";
import { checkPage } from "./accessibility";
import { test } from "./fixtures";

test.use({ permissions: ["clipboard-read", "clipboard-write"] });

type PublicInvitation = components["schemas"]["PublicInvitation"];

function futureWeekday(firstDate: string) {
  const date = new Date(`${firstDate}T00:00:00Z`);
  do {
    date.setUTCDate(date.getUTCDate() + 1);
  } while (date.getUTCDay() === 0 || date.getUTCDay() === 6);
  return {
    date: date.toISOString().slice(0, 10),
    wizardDay: new Intl.DateTimeFormat("ru-RU", {
      weekday: "long",
      day: "numeric",
      month: "long",
      year: "numeric",
      timeZone: "UTC",
    }).format(date),
    calendarDay: new Intl.DateTimeFormat("ru-RU", {
      dateStyle: "full",
      timeZone: "UTC",
    }).format(date),
  };
}

test(
  "Owner creates an offline Invitation, Wisher books it, and Owner sees the Meeting in Calendar",
  { tag: "@invitation-to-booking" },
  async ({ page, context, request }) => {
    const suffix = `${test.info().project.name}-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;
    const name = `Офлайн-приглашение ${suffix}`;
    const defaultLocation = "Переговорная";
    const meetingTitle = `Офлайн встреча ${suffix}`;
    const finalLocation = "Кафе";
    const wisherName = "Анна";
    const comment = "У входа";

    await page.goto("/owner/invitations");
    await page.getByRole("link", { name: "Создать приглашение" }).click();
    await expect(page.getByRole("heading", { name: "Новое приглашение" })).toBeVisible();
    await page.getByLabel("Название (только для владельца)").fill(name);
    await page.getByLabel("Место по умолчанию (необязательно)").fill(defaultLocation);
    await expect(page.getByRole("checkbox", { name: "Офлайн" })).toBeChecked();
    await expect(page.getByRole("checkbox", { name: "Онлайн" })).not.toBeChecked();
    await page.getByRole("button", { name: "Создать приглашение" }).click();

    await expect(page).toHaveURL(/\/owner\/invitations\/[^/]+$/);
    await expect(page.getByRole("heading", { name, exact: true })).toBeVisible();
    await page.getByRole("button", { name: "Скопировать ссылку" }).click();
    await expect(page.getByText("Ссылка скопирована")).toBeVisible();
    const publicLink = await page.evaluate(() => navigator.clipboard.readText());
    const publicPath = new URL(publicLink).pathname;
    expect(publicPath).toMatch(/^\/i\/[^/]+$/);

    const metadataResponse = await request.get(`/api/public/invitations/${publicPath.slice(3)}`);
    expect(metadataResponse.ok()).toBe(true);
    const metadata: PublicInvitation = await metadataResponse.json();
    const { date, wizardDay, calendarDay } = futureWeekday(metadata.bookingWindow.startDate);
    const start = "10:00";

    const wisher = await context.newPage();
    await wisher.goto(publicLink);
    await expect(wisher.getByRole("heading", { name: "Запись на встречу" })).toBeVisible();
    await expect(
      wisher.getByText(new RegExp(`место по умолчанию: ${defaultLocation}`)),
    ).toBeVisible();
    await wisher.getByRole("button", { name: "Выбрать время" }).click();

    const next = wisher.getByRole("button", { name: "Продолжить" });
    await wisher.getByRole("button", { name: "30 минут" }).click();
    await next.click();
    await wisher.getByRole("button", { name: wizardDay, exact: true }).click();
    await next.click();
    await wisher.getByRole("button", { name: start, exact: true }).click();
    await next.click();
    await expect(
      wisher.getByRole("heading", { name: "Осталось рассказать о встрече" }),
    ).toBeFocused();
    await expect(wisher.getByRole("link", { name: "Регистратура" })).toHaveAttribute("href", "/");

    await wisher.getByLabel("Название встречи").fill(meetingTitle);
    await wisher.getByLabel("Ваше имя").fill(wisherName);
    await wisher.getByLabel("Комментарий").fill(comment);
    const location = wisher.getByLabel("Место встречи");
    await expect(location).toHaveValue(defaultLocation);
    await location.fill(finalLocation);
    await wisher.getByRole("button", { name: "Записаться" }).click();

    await expect(wisher.getByRole("heading", { name: "Встреча назначена" })).toBeFocused();
    for (const value of [meetingTitle, wisherName, finalLocation, comment]) {
      await expect(wisher.getByText(value, { exact: true })).toBeVisible();
    }
    const confirmationServiceLink = wisher.getByRole("link", { name: "Регистратура" });
    await expect(confirmationServiceLink).toBeVisible();
    await expect(confirmationServiceLink).toHaveAttribute("href", "/");
    expect((await new AxeBuilder({ page: wisher }).analyze()).violations).toEqual([]);
    expect(new URL(wisher.url()).pathname).toBe(publicPath);

    await page.goto(`/owner/calendar?month=${date.slice(0, 7)}`);
    await expect(page.getByRole("heading", { name: "Календарь", level: 1 })).toBeVisible();
    const dayButton = page.getByRole("button", { name: `${calendarDay}, встреч: 1` });
    await expect(dayButton).toBeVisible();
    await dayButton.click();
    const meeting = page
      .getByRole("listitem")
      .filter({ has: page.getByRole("heading", { name: meetingTitle }) });
    await expect(meeting).toBeVisible();
    await expect(meeting).toContainText("10:00 – 10:30");
    await expect(meeting).toContainText(wisherName);
    await expect(meeting).toContainText("Офлайн");
    await expect(meeting).toContainText(finalLocation);
    await expect(meeting).toContainText(comment);
    await checkPage(page);
  },
);
