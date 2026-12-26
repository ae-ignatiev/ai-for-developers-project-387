import AxeBuilder from "@axe-core/playwright";
import { expect, type Page } from "@playwright/test";
import type { components } from "../src/api.generated";
import { activate, checkPage, tabTo } from "./accessibility";
import { test } from "./fixtures";

test.use({ permissions: ["clipboard-read", "clipboard-write"] });

test("Owner creates an Invitation, copies its link, and Wisher opens public details", async ({
  page,
}) => {
  const suffix = `${test.info().project.name}-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;
  const name = `Приглашение ${suffix}`;
  const description = `Публичное описание ${suffix}`;

  await page.goto("/owner/invitations");
  await expect(page.getByRole("heading", { name: "Приглашения" })).toBeVisible();
  await expect(page.getByText("Приглашений пока нет.")).toBeVisible();
  await checkPage(page);
  await page.getByRole("link", { name: "Создать приглашение" }).click();
  await expect(page.getByRole("heading", { name: "Новое приглашение" })).toBeVisible();

  await page.getByLabel("Название (только для владельца)").fill(name);
  await page.getByLabel("Описание для желающих (необязательно)").fill(description);
  await page.getByLabel("Место по умолчанию (необязательно)").fill("Переговорная");
  await page.getByRole("button", { name: "Добавить длительность" }).click();
  await page.getByLabel("Длительность 2, минут").fill("60");
  await page.getByRole("checkbox", { name: "Онлайн" }).check();
  await page.getByLabel("Телефон владельца").fill("+79991234567");
  await page.getByRole("button", { name: "Создать приглашение" }).click();

  await expect(page).toHaveURL(/\/owner\/invitations\/[^/]+$/);
  await expect(page.getByRole("heading", { name: "Приглашение", exact: true })).toBeVisible();
  await expect(page.getByRole("heading", { name })).toBeVisible();
  const selected = page.getByRole("link", { name, exact: true });
  if (test.info().project.name === "desktop-chromium") {
    await expect(selected).toHaveAttribute("aria-current", "page");
    const listLink = await selected.boundingBox();
    const detail = await page.getByRole("heading", { name }).boundingBox();
    expect(listLink && detail && listLink.x + listLink.width <= detail.x).toBe(true);
  } else {
    await expect(selected).toBeHidden();
    await expect(page.getByRole("link", { name: "← К приглашениям" })).toBeVisible();
  }
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);

  const origin = new URL(page.url()).origin;
  const displayedLink = (await page.locator("code").textContent())?.trim() ?? "";
  expect(displayedLink).toContain(`${origin}/i/`);
  await page.getByRole("button", { name: "Скопировать ссылку" }).click();
  await expect(page.getByText("Ссылка скопирована")).toBeVisible();
  const copied = await page.evaluate(() => navigator.clipboard.readText());
  expect(copied).toBe(displayedLink);

  await page.getByRole("link", { name: "Приглашения", exact: true }).click();
  await expect(page.getByRole("link", { name, exact: true })).toBeVisible();
  await checkPage(page);

  await page.goto(copied);
  await expect(page.getByRole("heading", { name: "Запись на встречу" })).toBeVisible();
  await expect(page.getByRole("link", { name: "Регистратура" })).toHaveAttribute("href", "/");
  await expect(page.getByText(description)).toBeVisible();
  await expect(page.getByText("30 мин")).toBeVisible();
  await expect(page.getByText("60 мин")).toBeVisible();
  await expect(page.getByText("Офлайн", { exact: true })).toBeVisible();
  await expect(page.getByText("Онлайн", { exact: true })).toBeVisible();
  await expect(page.getByText(/место по умолчанию: Переговорная/)).toBeVisible();
  await expect(page.getByText(/желающий звонит владельцу: \+79991234567/)).toBeVisible();
  await expect(page.getByText(name)).toHaveCount(0);
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);

  await page.goto(`/i/${"x".repeat(43)}`);
  await expect(page.getByRole("heading", { name: "Запись на встречу" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Приглашение не найдено" })).toBeVisible();
  await expect(page.getByRole("link", { name: "Регистратура" })).toHaveAttribute("href", "/");
  await checkPage(page);
});

async function openMeetingForm(page: Page, day: string, start: string, duration = 30) {
  const next = page.getByRole("button", { name: "Продолжить" });
  await page.getByRole("button", { name: `${duration} минут` }).click();
  await next.click();
  await page.getByRole("button", { name: day, exact: true }).click();
  await next.click();
  await page.getByRole("button", { name: start, exact: true }).click();
  await next.click();
  await expect(page.getByRole("heading", { name: "Осталось рассказать о встрече" })).toBeFocused();
}

test("Owner keeps booked history across edit and revoke while open Wisher forms are rejected", async ({
  page,
  context,
  request,
}) => {
  const suffix = `${test.info().project.name}-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;
  const name = `Приглашение ${suffix}`;
  const editedName = `Приглашение ${suffix} — новая версия`;
  const ownerPhone = "+79991234567";
  const newPhone = "+79991234568";
  const wisherPhone = "+79990000001";

  await page.goto("/owner/invitations");
  await activate(page, page.getByRole("link", { name: "Создать приглашение" }));
  await expect(page.getByRole("heading", { name: "Новое приглашение" })).toBeFocused();
  await checkPage(page);
  await activate(page, page.getByRole("button", { name: "Создать приглашение" }));
  await expect(page.getByRole("alert")).toHaveText(/Проверьте/);
  const ownerName = page.getByRole("textbox", { name: "Название (только для владельца)" });
  await expect(ownerName).toBeFocused();
  await expect(ownerName).toHaveAccessibleDescription(/Обязательное поле/);
  await checkPage(page);
  await page.keyboard.insertText(name);
  await page.getByLabel("Место по умолчанию (необязательно)").fill("Старое место");
  await tabTo(page, page.getByRole("checkbox", { name: "Онлайн" }));
  await page.keyboard.press("Space");
  await page.getByLabel("Телефон владельца").fill(ownerPhone);
  await activate(page, page.getByRole("button", { name: "Создать приглашение" }));
  await expect(page.getByRole("heading", { name, exact: true })).toBeVisible();
  await expect(page).toHaveURL(/\/owner\/invitations\/[^/]+$/);
  await expect(page.getByRole("heading", { name: "Приглашение", exact: true })).toBeFocused();
  const detailUrl = page.url();
  const origin = new URL(detailUrl).origin;
  const publicLink = await page.locator("code").innerText();
  expect(publicLink).toContain(`${origin}/i/`);
  await page.getByRole("button", { name: "Скопировать ссылку" }).click();
  await expect(page.getByText("Ссылка скопирована")).toBeVisible();
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(publicLink);
  const history = page.getByRole("region", { name: "История встреч" });
  await expect(history.getByText("По этому приглашению пока нет встреч.")).toBeVisible();
  await checkPage(page);

  const publicAPI = `/api/public/invitations/${new URL(publicLink).pathname.slice(3)}`;
  const meta = await request.get(publicAPI);
  expect(meta.status()).toBe(200);
  const invitation: components["schemas"]["PublicInvitation"] = await meta.json();
  const date = new Date(`${invitation.bookingWindow.startDate}T00:00:00Z`);
  date.setUTCDate(date.getUTCDate() + 7);
  while (date.getUTCDay() === 0 || date.getUTCDay() === 6) {
    date.setUTCDate(date.getUTCDate() + 1);
  }
  const day = new Intl.DateTimeFormat("ru-RU", {
    weekday: "long",
    day: "numeric",
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  }).format(date);
  const [early, late, draftStart] = ["09:00", "09:30", "10:00"];
  const wisher = await context.newPage();
  const submit = wisher.getByRole("button", { name: "Записаться" });
  async function submitMeeting(status: number) {
    const outcome = wisher.waitForResponse(
      (response) =>
        new URL(response.url()).pathname === `${publicAPI}/meetings` &&
        response.request().method() === "POST",
    );
    await submit.click();
    const response = await outcome;
    expect(response.status()).toBe(status);
    return response.json();
  }
  async function fillDraft(title: string, online: boolean) {
    await wisher.getByLabel("Название встречи").fill(title);
    await wisher.getByLabel("Ваше имя").fill("Анна");
    await wisher.getByLabel("Комментарий").fill(`Комментарий: ${title}`);
    if (online) {
      await wisher.getByRole("radio", { name: "Онлайн — телефонный звонок" }).check();
      await wisher.getByLabel("Ваш телефон").fill(wisherPhone);
    } else {
      await wisher.getByLabel("Место встречи").fill("Фактическое место");
    }
  }

  for (const [title, start, online] of [
    ["Дневной звонок", late, true],
    ["Утренняя встреча", early, false],
  ] as const) {
    await wisher.goto(publicLink);
    await wisher.getByRole("button", { name: "Выбрать время" }).click();
    await openMeetingForm(wisher, day, start);
    await fillDraft(title, online);
    await submitMeeting(201);
    await expect(wisher.getByRole("heading", { name: "Встреча назначена" })).toBeVisible();
    expect((await new AxeBuilder({ page: wisher }).analyze()).violations).toEqual([]);
  }
  async function expectHistory() {
    const rows = history.getByRole("listitem");
    await expect(rows).toHaveCount(2);
    await expect(rows.nth(0).getByRole("heading")).toHaveText("Утренняя встреча");
    await expect(rows.nth(0).getByText("Фактическое место")).toBeVisible();
    await expect(rows.nth(0).getByText("Комментарий: Утренняя встреча")).toBeVisible();
    await expect(rows.nth(1).getByRole("heading")).toHaveText("Дневной звонок");
    await expect(rows.nth(1).getByText(`Телефон владельца: ${ownerPhone}`)).toBeVisible();
    await expect(rows.nth(1).getByText(`Телефон желающего: ${wisherPhone}`)).toBeVisible();
    await expect(rows.nth(1).getByText("Комментарий: Дневной звонок")).toBeVisible();
    await expect(history.getByRole("button")).toHaveCount(0);
    await expect(history.getByRole("link")).toHaveCount(0);
  }
  await page.reload();
  await expectHistory();
  await checkPage(page);
  await wisher.goto(publicLink);
  await wisher.getByRole("button", { name: "Выбрать время" }).click();
  await openMeetingForm(wisher, day, draftStart);
  await fillDraft("Открыто до изменения", true);

  await activate(page, page.getByRole("link", { name: "Изменить" }));
  await expect(page.getByRole("heading", { name: "Редактирование приглашения" })).toBeFocused();
  await expect(page.getByLabel("Название (только для владельца)")).toHaveValue(name);
  await expect(page.getByLabel("Место по умолчанию (необязательно)")).toBeVisible();
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);

  const editName = page.getByRole("textbox", { name: "Название (только для владельца)" });
  const save = page.getByRole("button", { name: "Сохранить" });
  const ownerAPI = `/api${new URL(detailUrl).pathname}`;
  const current = await request.get(ownerAPI);
  expect(current.status()).toBe(200);
  const original: components["schemas"]["OwnerInvitation"] = await current.json();
  const concurrentlyEdited = await request.put(ownerAPI, {
    data: {
      expectedRevision: original.revision,
      name: original.name,
      formats: original.formats,
      durationsMinutes: original.durationsMinutes,
      defaultOfflineLocation: "Зал после изменения",
      ownerPhone,
    },
  });
  expect(concurrentlyEdited.status()).toBe(200);
  await activate(page, save);
  const staleEditor = page.getByRole("status").filter({ hasText: /Приглашение изменилось/ });
  await expect(staleEditor).toBeFocused();
  await expect(page.getByLabel("Место по умолчанию (необязательно)")).toHaveValue(
    "Зал после изменения",
  );
  await checkPage(page);

  await editName.clear();
  await activate(page, save);
  await expect(page.getByRole("alert")).toHaveText(/Проверьте/);
  await expect(editName).toBeFocused();
  await expect(editName).toHaveAccessibleDescription("Обязательное поле");
  await checkPage(page);
  await page.getByLabel("Название (только для владельца)").fill(editedName);
  await page.getByRole("checkbox", { name: "Офлайн" }).uncheck();
  await page.getByLabel("Телефон владельца").fill(newPhone);
  await page.getByRole("button", { name: "Добавить длительность" }).click();
  await page.getByLabel("Длительность 2, минут").fill("60");
  await activate(page, save);
  await expect(page).toHaveURL(/\/owner\/invitations\/[^/]+$/);
  await expect(page.getByRole("heading", { name: editedName })).toBeVisible();

  await expect(page.locator("code")).toHaveText(publicLink);
  await expectHistory();
  expect((await submitMeeting(409)).error.code).toBe("invitation_stale");
  await expect(wisher.getByRole("heading", { name: "Сколько времени нужно?" })).toBeFocused();
  await expect(wisher.getByRole("alert")).toHaveText(/Условия приглашения изменились/);
  await expect(wisher.getByRole("button", { name: "60 минут" })).toBeVisible();
  await expect(wisher.getByRole("button", { name: "Продолжить" })).toBeDisabled();
  expect((await new AxeBuilder({ page: wisher }).analyze()).violations).toEqual([]);
  await openMeetingForm(wisher, day, draftStart, 60);
  await expect(wisher.getByText(newPhone, { exact: true })).toBeVisible();
  await expect(wisher.getByLabel("Название встречи")).toHaveValue("");
  await fillDraft("Открыто до отзыва", true);

  await expect(page.getByRole("heading", { name: editedName })).toBeVisible();
  const revoke = page.getByRole("button", { name: "Отозвать приглашение" });
  const cancel = page.getByRole("button", { name: "Оставить активным" });
  await activate(page, revoke);
  await expect(page.getByRole("group", { name: "Подтверждение отзова приглашения" })).toBeVisible();
  await expect(cancel).toBeFocused();
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);

  await activate(page, cancel);
  await expect(page.getByRole("group", { name: "Подтверждение отзова приглашения" })).toHaveCount(
    0,
  );
  await expect(revoke).toBeFocused();
  await activate(page, revoke);
  await activate(page, page.getByRole("button", { name: "Да, отозвать" }));

  await expect(page.getByRole("article").getByText("Отозвано", { exact: true })).toBeVisible();
  await expect(page.getByRole("heading", { name: editedName })).toBeFocused();
  await expect(page.getByRole("status").filter({ hasText: "Приглашение отозвано:" })).toBeVisible();
  await expect(
    page.getByText("Приглашение отозвано: желающие не могут открыть его по ссылке."),
  ).toBeVisible();
  await expect(page.getByRole("link", { name: "Изменить" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Отозвать приглашение" })).toHaveCount(0);
  await expect(page.getByText(newPhone, { exact: true })).toBeVisible();
  expect((await submitMeeting(410)).error.code).toBe("invitation_revoked");
  await expect(wisher.getByRole("heading", { name: "Приглашение отозвано" })).toBeFocused();
  await expect(wisher.getByRole("link", { name: "Регистратура" })).toHaveAttribute("href", "/");
  await expect(wisher.getByText(newPhone, { exact: true })).toHaveCount(0);
  await expect(wisher.getByText(ownerPhone, { exact: true })).toHaveCount(0);
  await expect(wisher.getByRole("textbox")).toHaveCount(0);
  await expect(wisher.getByText(/60 мин/)).toHaveCount(0);
  expect((await new AxeBuilder({ page: wisher }).analyze()).violations).toEqual([]);

  await page.reload();
  await expect(page).toHaveURL(detailUrl);
  await expectHistory();
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});
