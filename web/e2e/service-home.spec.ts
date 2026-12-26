import { expect } from "@playwright/test";
import { invitationInput } from "../src/test/fixtures";
import { activate, checkPage } from "./accessibility";
import { test } from "./fixtures";

test(
  "service name links to the home page from Owner and Wisher flows",
  { tag: "@service-home" },
  async ({ page, request }) => {
    const created = await request.post("/api/owner/invitations", { data: invitationInput() });
    expect(created.status()).toBe(201);
    const { id, publicPath } = await created.json();

    await page.goto("/owner/invitations/new");
    await expect(page.getByRole("heading", { name: "Новое приглашение" })).toBeVisible();
    const ownerServiceLink = page.getByRole("link", { name: "Регистратура" });
    await expect(ownerServiceLink).toHaveAttribute("href", "/");
    await checkPage(page);
    await activate(page, ownerServiceLink);
    expect(new URL(page.url()).pathname).toBe("/");
    await expect(page.getByRole("heading", { name: "Регистратура", level: 1 })).toBeVisible();

    await page.goto(publicPath);
    await expect(page.getByRole("heading", { name: "Запись на встречу" })).toBeVisible();
    await activate(page, page.getByRole("button", { name: "Выбрать время" }));
    await expect(page.getByRole("heading", { name: "Сколько времени нужно?" })).toBeFocused();
    const wisherServiceLink = page.getByRole("link", { name: "Регистратура" });
    await expect(wisherServiceLink).toHaveAttribute("href", "/");
    await checkPage(page);
    await activate(page, wisherServiceLink);
    expect(new URL(page.url()).pathname).toBe("/");
    await expect(page.getByRole("heading", { name: "Регистратура", level: 1 })).toBeVisible();

    const revoked = await request.post(`/api/owner/invitations/${id}/revoke`);
    expect(revoked.status()).toBe(200);
    await page.goto(publicPath);
    await expect(page.getByRole("heading", { name: "Приглашение отозвано" })).toBeVisible();
    await expect(page.getByRole("link", { name: "Регистратура" })).toHaveAttribute("href", "/");

    await page.goto(`/i/${"x".repeat(43)}`);
    await expect(page.getByRole("heading", { name: "Приглашение не найдено" })).toBeVisible();
    await expect(page.getByRole("link", { name: "Регистратура" })).toHaveAttribute("href", "/");
  },
);
