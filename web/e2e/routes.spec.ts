import AxeBuilder from "@axe-core/playwright";
import { expect } from "@playwright/test";
import { activate, checkPage } from "./accessibility";
import { test } from "./fixtures";
import { invitationInput } from "../src/test/fixtures";

test("Owner navigation, history, and public deep links use the embedded SPA", async ({ page }) => {
  await page.goto("/owner");
  await expect(page.getByRole("heading", { name: "Главная" })).toBeVisible();
  await expect(page.getByRole("navigation", { name: "Кабинет владельца" })).toBeVisible();
  await expect(page.getByRole("link", { name: "Регистратура" })).toHaveAttribute("href", "/");
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);

  await activate(page, page.getByRole("link", { name: "Календарь" }));
  await expect(page).toHaveURL(/\/owner\/calendar$/);
  await expect(page.getByRole("heading", { name: "Календарь", level: 1 })).toBeFocused();
  await expect(page.getByText("На этот день встреч нет.")).toBeVisible();
  await checkPage(page);

  await page.goBack();
  await expect(page.getByRole("heading", { name: "Главная" })).toBeVisible();
  await page.goForward();
  await expect(page.getByRole("heading", { name: "Календарь" })).toBeVisible();

  await page.reload();
  await expect(page.getByRole("heading", { name: "Календарь" })).toBeVisible();

  await page.goto("/owner/invitations/abc");
  await expect(page.getByText("Приглашение не найдено.")).toBeVisible();
  await checkPage(page);
  await page.goto("/i/exampleToken");
  await expect(page.getByRole("heading", { name: "Запись на встречу" })).toBeVisible();
  await expect(page.getByRole("link", { name: "Регистратура" })).toHaveAttribute("href", "/");
  await page.goto("/missing/page");
  await expect(page.getByRole("heading", { name: "Страница не найдена" })).toBeVisible();
  const topLevelHomeLink = page.getByRole("link", { name: "На главную" });
  await expect(topLevelHomeLink).toHaveAttribute("href", "/");
  await checkPage(page);
  await activate(page, topLevelHomeLink);
  expect(new URL(page.url()).pathname).toBe("/");
  await expect(page.getByRole("heading", { name: "Регистратура", level: 1 })).toBeVisible();
  await page.goto("/owner/missing/page");
  await expect(page.getByRole("heading", { name: "Страница не найдена" })).toBeFocused();
  await expect(page.getByRole("link", { name: "На главную" })).toHaveAttribute("href", "/");
  await checkPage(page);

  await page.goto("/owner/calendar?month=invalid");
  await expect(page.getByRole("alert")).toHaveText("Не удалось загрузить календарь.");
  await checkPage(page);
  await activate(page, page.getByRole("link", { name: "К текущему месяцу" }));
  await expect(page.getByRole("heading", { name: "Календарь", level: 1 })).toBeFocused();
});

test("the public Invitation load failure is announced and allows keyboard recovery", async ({
  page,
  request,
}) => {
  const created = await request.post("/api/owner/invitations", { data: invitationInput() });
  expect(created.status()).toBe(201);
  const { publicPath } = await created.json();
  const resource = `**/api/public/invitations/${publicPath.slice(3)}`;
  let release!: () => void;
  const loading = new Promise<void>((resolve) => {
    release = resolve;
  });
  await page.route(resource, async (route) => {
    await loading;
    await route.abort("internetdisconnected");
  });
  await page.goto(publicPath);
  try {
    await expect(page.getByRole("status")).toHaveText("Загружаем приглашение…");
    await expect(page.getByRole("link", { name: "Регистратура" })).toHaveAttribute("href", "/");
    await checkPage(page);
  } finally {
    release();
  }
  await expect(page.getByRole("alert")).toHaveText(/Не удалось загрузить приглашение/);
  await expect(page.getByRole("link", { name: "Регистратура" })).toHaveAttribute("href", "/");
  await checkPage(page);
  await page.unroute(resource);
  await activate(page, page.getByRole("button", { name: "Повторить" }));
  await expect(page.getByRole("button", { name: "Выбрать время" })).toBeVisible();
  await expect(page.getByRole("link", { name: "Регистратура" })).toHaveAttribute("href", "/");
  await expect(page.getByRole("heading", { name: "Запись на встречу" })).toBeFocused();
  await checkPage(page);
});

test("first screen is keyboard accessible and has no axe violations", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "Регистратура" })).toBeVisible();
  await expect(page.getByText(/Сервис записи на встречи/)).toBeVisible();
  await expect(page.getByText(/нужна ссылка-приглашение от Владельца/)).toBeVisible();
  await expect(page.getByText("Сервис доступен")).toHaveCount(0);
  await expect(page.getByRole("button")).toHaveCount(0);
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
  await page.keyboard.press("Tab");
  await expect(page.getByRole("link", { name: "Кабинет владельца" })).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("heading", { name: "Главная" })).toBeVisible();
});

test("fallback does not mask API errors or missing assets", async ({ page }) => {
  await page.goto("/owner");
  const api = await page.request.get("/api/missing");
  expect(api.status()).toBe(404);
  expect(api.headers()["content-type"]).toContain("application/json");
  expect((await api.json()).error.code).toBe("not_found");

  const asset = await page.request.get("/assets/missing.js");
  expect(asset.status()).toBe(404);
  expect(await asset.text()).not.toContain("Регистратура");
});
