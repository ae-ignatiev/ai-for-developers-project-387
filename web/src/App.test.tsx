import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { MemoryRouter } from "react-router-dom";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";
import App from "./App";

const server = setupServer(
  http.get("/api/owner/dashboard", () =>
    HttpResponse.json({ ownerTimeZone: "Europe/Moscow", currentDate: "2026-12-19", meetings: [] }),
  ),
  http.get("/api/owner/calendar", () =>
    HttpResponse.json({
      ownerTimeZone: "Europe/Moscow",
      currentDate: "2026-12-19",
      month: "2026-12",
      meetings: [],
    }),
  ),
  http.get("/api/owner/invitations", () => HttpResponse.json({ invitations: [] })),
  http.get("/api/owner/invitations/:id", () =>
    HttpResponse.json(
      { error: { code: "invitation_not_found", message: "Invitation not found" } },
      { status: 404 },
    ),
  ),
  http.get("/api/public/invitations/:token", () =>
    HttpResponse.json(
      { error: { code: "invitation_not_found", message: "Invitation not found" } },
      { status: 404 },
    ),
  ),
);
beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

function open(path: string) {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <App />
    </MemoryRouter>,
  );
}

describe("Owner and Invitation routes", () => {
  it("shows the informational banner with Wisher instructions and Owner cabinet link", () => {
    open("/");
    expect(screen.getByRole("heading", { name: "Регистратура" })).toBeDefined();
    expect(screen.getByText(/Сервис записи на встречи/)).toBeDefined();
    expect(screen.getByText(/нужна ссылка-приглашение от Владельца/)).toBeDefined();
    expect(screen.getByRole("link", { name: "Кабинет владельца" }).getAttribute("href")).toBe(
      "/owner",
    );
  });
  it("opens Owner dashboard and navigates to nested Calendar", async () => {
    const user = userEvent.setup();
    open("/owner");
    expect(screen.getByRole("heading", { name: "Главная" })).toBeDefined();
    await user.click(screen.getByRole("link", { name: "Календарь" }));
    expect(screen.getByRole("heading", { name: "Календарь" })).toBeDefined();
  });

  it.each([
    ["/owner/calendar", "Календарь"],
    ["/owner/invitations", "Приглашения"],
    ["/owner/invitations/abc", "Приглашение"],
    ["/i/token", "Запись на встречу"],
    ["/nothing/here", "Страница не найдена"],
    ["/owner/unknown", "Страница не найдена"],
  ])("opens %s directly", (path, title) => {
    open(path);
    expect(screen.getByRole("heading", { name: title })).toBeDefined();
  });
});
