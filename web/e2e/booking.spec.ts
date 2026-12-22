import AxeBuilder from "@axe-core/playwright";
import { expect } from "@playwright/test";
import { invitationInput } from "../src/test/fixtures";
import { activate, checkPage } from "./accessibility";
import { test } from "./fixtures";

test("Wisher chooses duration, day and start in order and can change those choices", async ({
  page,
  request,
}) => {
  const created = await request.post("/api/owner/invitations", { data: invitationInput() });
  expect(created.status()).toBe(201);
  const { publicPath } = await created.json();
  await page.goto(publicPath);
  await page.getByRole("button", { name: "Выбрать время" }).click();

  const next = page.getByRole("button", { name: "Продолжить" });
  const back = page.getByRole("button", { name: "Назад" });
  const summary = page.getByRole("complementary");
  await expect(next).toBeDisabled();
  await page.getByRole("button", { name: "30 минут" }).click();
  await activate(page, next);
  await expect(next).toBeDisabled();
  await expect(summary.getByText("30 мин")).toBeVisible();
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);

  const weekday = page
    .getByRole("button", {
      name: /^(понедельник|вторник|среда|четверг|пятница),/i,
      disabled: false,
    })
    .last();
  const weekdayName = await weekday.getAttribute("aria-label");
  await weekday.click();
  await next.click();
  await expect(next).toBeDisabled();
  await page.getByRole("button", { name: "09:00", exact: true }).click();
  await next.click();
  await expect(page.getByRole("heading", { name: "Осталось рассказать о встрече" })).toBeVisible();
  await expect(summary.getByText("09:00–09:30")).toBeVisible();
  await activate(page, back);
  await expect(page.getByRole("heading", { name: "Выберите свободный старт" })).toBeFocused();
  await expect(page.getByRole("button", { name: "09:00", pressed: true })).toBeVisible();
  await back.click();
  await expect(page.getByRole("button", { name: weekdayName ?? "", pressed: true })).toBeVisible();
  await back.click();
  await page.getByRole("button", { name: "60 минут" }).click();
  await next.click();
  await expect(next).toBeDisabled();
  await expect(summary.getByText("09:00–09:30")).toHaveCount(0);

  await page
    .getByRole("button", { name: /^(суббота|воскресенье),/i, disabled: false })
    .first()
    .click();
  await next.click();
  await expect(page.getByText("На этот день нет свободного времени")).toBeVisible();
  await expect(page.getByRole("button", { name: /^\d{2}:\d{2}$/ })).toHaveCount(0);
  await expect(next).toBeDisabled();
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});

test("Wisher can recover from a failed availability read with the keyboard", async ({
  page,
  request,
}) => {
  const created = await request.post("/api/owner/invitations", { data: invitationInput() });
  expect(created.status()).toBe(201);
  const { publicPath } = await created.json();
  const availability = `**/api/public/invitations/${publicPath.slice(3)}/availability?*`;
  // Hold a real request to inspect loading, then simulate a disconnected client.
  let release!: () => void;
  const loading = new Promise<void>((resolve) => {
    release = resolve;
  });
  await page.route(availability, async (route) => {
    await loading;
    await route.abort("internetdisconnected");
  });
  await page.goto(publicPath);
  await activate(page, page.getByRole("button", { name: "Выбрать время" }));
  await activate(page, page.getByRole("button", { name: "30 минут" }));
  const next = page.getByRole("button", { name: "Продолжить" });
  await activate(page, next);
  await activate(
    page,
    page.getByRole("button", { name: /^(суббота|воскресенье),/i, disabled: false }).last(),
  );
  await activate(page, next);
  const heading = page.getByRole("heading", { name: "Выберите свободный старт" });
  try {
    await expect(heading).toBeFocused();
    await expect(page.getByRole("status")).toHaveText("Загружаем свободное время…");
    await checkPage(page);
  } finally {
    release();
  }
  await expect(page.getByRole("alert")).toHaveText(/Не удалось загрузить свободное время/);
  await checkPage(page);
  await page.unroute(availability);
  await activate(page, page.getByRole("button", { name: "Повторить" }));
  await expect(page.getByText("На этот день нет свободного времени")).toBeVisible();
  await expect(heading).toBeFocused();
  await checkPage(page);
});
