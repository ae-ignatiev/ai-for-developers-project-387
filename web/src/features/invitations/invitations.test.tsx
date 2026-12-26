import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { MemoryRouter } from "react-router-dom";
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest";
import App from "../../App";
import type { components } from "../../api.generated";
import { errorEnvelope, ownerInvitation, publicInvitation } from "../../test/fixtures";

const server = setupServer(
  http.get("/api/owner/invitations", () => HttpResponse.json({ invitations: [] })),
  http.get("/api/owner/invitations/:id/meetings", () => HttpResponse.json({ meetings: [] })),
);
beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  server.resetHandlers();
  Reflect.deleteProperty(navigator, "clipboard");
});
afterAll(() => server.close());

let writeText: ReturnType<typeof vi.fn<(text: string) => Promise<void>>>;

beforeEach(() => {
  writeText = vi.fn<(text: string) => Promise<void>>().mockResolvedValue(undefined);
});

function installClipboard() {
  Object.defineProperty(navigator, "clipboard", {
    configurable: true,
    value: { writeText },
  });
}

function renderAt(path: string) {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <App />
    </MemoryRouter>,
  );
}

describe("Owner invitations list and detail", () => {
  it("copies the origin plus publicPath from the master list", async () => {
    server.use(
      http.get("/api/owner/invitations", () =>
        HttpResponse.json({ invitations: [ownerInvitation({ publicPath: "/i/list-token" })] }),
      ),
    );
    const user = userEvent.setup();
    installClipboard();
    renderAt("/owner/invitations");
    expect(await screen.findByRole("link", { name: "Подбор времени" })).toBeDefined();
    const expected = `${window.location.origin}/i/list-token`;
    expect(screen.getByText(expected)).toBeDefined();

    await user.click(
      screen.getByRole("button", { name: "Скопировать ссылку для «Подбор времени»" }),
    );
    expect(await screen.findByText("Ссылка скопирована")).toBeDefined();
    expect(writeText).toHaveBeenCalledWith(expected);
  });

  it("keeps revoke confirmation tied to its Invitation when switching between details", async () => {
    const first = ownerInvitation();
    const second = ownerInvitation({ id: "id-2", name: "Второе приглашение" });
    server.use(
      http.get("/api/owner/invitations", () => HttpResponse.json({ invitations: [first, second] })),
      http.get("/api/owner/invitations/id-1", () => HttpResponse.json(first)),
      http.get("/api/owner/invitations/id-2", () => HttpResponse.json(second)),
    );
    const user = userEvent.setup();
    renderAt("/owner/invitations/id-1");
    await screen.findByRole("heading", { name: first.name });
    await user.click(await screen.findByRole("link", { name: second.name }));
    await screen.findByRole("heading", { name: second.name });
    await user.click(screen.getByRole("button", { name: "Отозвать приглашение" }));
    await user.click(screen.getByRole("link", { name: first.name }));
    await screen.findByRole("heading", { name: first.name });
    expect(screen.queryByRole("button", { name: "Да, отозвать" })).not.toBeInTheDocument();
  });

  it("reports copy failure and offers the exact URL", async () => {
    writeText.mockRejectedValueOnce(new Error("permission denied"));
    server.use(
      http.get("/api/owner/invitations", () =>
        HttpResponse.json({ invitations: [ownerInvitation({ publicPath: "/i/detail-token" })] }),
      ),
      http.get("/api/owner/invitations/id-1", () =>
        HttpResponse.json(ownerInvitation({ publicPath: "/i/detail-token" })),
      ),
    );
    const user = userEvent.setup();
    installClipboard();
    renderAt("/owner/invitations/id-1");
    expect(await screen.findByRole("heading", { name: "Подбор времени" })).toBeDefined();
    await user.click(screen.getByRole("button", { name: "Скопировать ссылку" }));
    const message = await screen.findByText(/Не удалось скопировать ссылку/);
    expect(message.textContent).toContain(`${window.location.origin}/i/detail-token`);
  });

  it("shows a revoked invitation without an active copy action", async () => {
    server.use(
      http.get("/api/owner/invitations/id-1", () =>
        HttpResponse.json(
          ownerInvitation({
            status: "revoked",
            revision: 2,
            revokedAt: "2026-12-20T10:00:00Z",
          }),
        ),
      ),
    );
    renderAt("/owner/invitations/id-1");
    expect(await screen.findByText("Отозвано")).toBeDefined();
    expect(
      screen.getByText("Приглашение отозвано: желающие не могут открыть его по ссылке."),
    ).toBeDefined();
    expect(screen.queryByRole("button", { name: "Скопировать ссылку" })).toBeNull();
    expect(await screen.findByText("По этому приглашению пока нет встреч.")).toBeVisible();
  });

  it("shows read-only history with the booked details of both formats after revocation", async () => {
    const history: components["schemas"]["InvitationHistory"] = {
      meetings: [
        {
          id: "offline",
          invitationId: "id-1",
          format: "offline",
          title: "Утреннее обсуждение",
          wisherName: "Анна",
          start: "2026-12-21T09:00:00+03:00",
          end: "2026-12-21T09:30:00+03:00",
          durationMinutes: 30,
          location: "Кафе",
          comment: "У входа",
        },
        {
          id: "online",
          invitationId: "id-1",
          format: "online",
          title: "Дневной звонок",
          wisherName: "Иван",
          start: "2026-12-21T12:00:00+03:00",
          end: "2026-12-21T13:00:00+03:00",
          durationMinutes: 60,
          ownerPhone: "+79991234568",
          wisherPhone: "+79990000001",
        },
      ],
    };
    server.use(
      http.get("/api/owner/invitations/id-1", () =>
        HttpResponse.json(ownerInvitation({ status: "revoked" })),
      ),
      http.get("/api/owner/invitations/id-1/meetings", () => HttpResponse.json(history)),
    );
    renderAt("/owner/invitations/id-1");
    const region = within(await screen.findByRole("region", { name: "История встреч" }));
    await region.findByRole("heading", { name: "Дневной звонок" });
    const [offline, online] = region.getAllByRole("listitem").map((row) => within(row));
    for (const value of ["Утреннее обсуждение", "Анна", "Офлайн", "Кафе", "У входа", "30 мин"]) {
      expect(offline.getByText(value)).toBeVisible();
    }
    expect(offline.getByText("2026-12-21 09:00 (UTC+03:00)")).toBeVisible();
    for (const value of [
      "Дневной звонок",
      "Иван",
      "Онлайн",
      "Телефон владельца: +79991234568",
      "Телефон желающего: +79990000001",
    ]) {
      expect(online.getByText(value)).toBeVisible();
    }
    expect(region.queryByRole("button")).not.toBeInTheDocument();
    expect(region.queryByRole("link")).not.toBeInTheDocument();
  });

  it("shows a clear missing state for an unknown invitation", async () => {
    server.use(
      http.get("/api/owner/invitations/id-1", () =>
        HttpResponse.json(errorEnvelope("invitation_not_found", "Invitation not found"), {
          status: 404,
        }),
      ),
    );
    renderAt("/owner/invitations/id-1");
    expect(await screen.findByText("Приглашение не найдено.")).toBeDefined();
  });
});

describe("Create Invitation form", () => {
  it("directs the Owner to the list when the create response is lost", async () => {
    let attempts = 0;
    const created = ownerInvitation({ name: "Консультация" });
    server.use(
      http.post("/api/owner/invitations", () => {
        attempts++;
        return HttpResponse.error();
      }),
      http.get("/api/owner/invitations", () => HttpResponse.json({ invitations: [created] })),
    );
    const user = userEvent.setup();
    renderAt("/owner/invitations/new");
    const name = screen.getByLabelText("Название (только для владельца)");
    await user.type(name, created.name);
    await user.click(screen.getByRole("button", { name: "Создать приглашение" }));
    expect(await screen.findByRole("alert")).toHaveTextContent(/Приглашение могло быть создано/);
    expect(name).toHaveValue(created.name);
    expect(screen.getByRole("button", { name: "Создать приглашение" })).toBeDisabled();
    await user.click(screen.getByRole("link", { name: "Проверить список приглашений" }));
    expect(await screen.findByRole("link", { name: created.name })).toBeVisible();
    expect(attempts).toBe(1);
  });

  it("shows conditional format fields and clears them when disabled", async () => {
    const user = userEvent.setup();
    renderAt("/owner/invitations/new");
    expect(screen.getByRole("heading", { name: "Новое приглашение" })).toBeDefined();
    expect(screen.getByLabelText("Место по умолчанию (необязательно)")).toBeDefined();
    expect(screen.queryByLabelText("Телефон владельца")).toBeNull();

    await user.type(screen.getByLabelText("Место по умолчанию (необязательно)"), "Офис");
    await user.click(screen.getByRole("checkbox", { name: "Онлайн" }));
    expect(screen.getByLabelText("Телефон владельца")).toBeDefined();
    expect(screen.getByLabelText("Место по умолчанию (необязательно)")).toHaveValue("Офис");

    await user.click(screen.getByRole("checkbox", { name: "Офлайн" }));
    expect(screen.queryByLabelText("Место по умолчанию (необязательно)")).toBeNull();
    await user.click(screen.getByRole("checkbox", { name: "Офлайн" }));
    expect(screen.getByLabelText("Место по умолчанию (необязательно)")).toHaveValue("");

    await user.type(screen.getByLabelText("Телефон владельца"), "+79991234567");
    await user.click(screen.getByRole("checkbox", { name: "Онлайн" }));
    expect(screen.queryByLabelText("Телефон владельца")).toBeNull();
    await user.click(screen.getByRole("checkbox", { name: "Онлайн" }));
    expect(screen.getByLabelText("Телефон владельца")).toHaveValue("");
  });

  it("submits the form payload and opens the created invitation", async () => {
    const created = ownerInvitation({ id: "created-id", publicPath: "/i/created-token" });
    let posted: unknown;
    server.use(
      http.post("/api/owner/invitations", async ({ request }) => {
        posted = await request.json();
        return HttpResponse.json(created, { status: 201 });
      }),
      http.get("/api/owner/invitations/created-id", () => HttpResponse.json(created)),
    );
    const user = userEvent.setup();
    renderAt("/owner/invitations/new");

    await user.type(screen.getByLabelText("Название (только для владельца)"), "Подбор времени");
    await user.type(
      screen.getByLabelText("Описание для желающих (необязательно)"),
      "Короткое описание",
    );
    await user.type(screen.getByLabelText("Место по умолчанию (необязательно)"), "Офис");
    await user.click(screen.getByRole("button", { name: "Добавить длительность" }));
    const durationInputs = screen.getAllByLabelText(/Длительность \d+, минут/);
    expect(durationInputs).toHaveLength(2);
    await user.type(durationInputs[1], "60");
    await user.click(screen.getByRole("checkbox", { name: "Онлайн" }));
    await user.type(screen.getByLabelText("Телефон владельца"), "+79991234567");
    await user.click(screen.getByRole("button", { name: "Создать приглашение" }));

    expect(await screen.findByRole("heading", { name: "Подбор времени" })).toBeDefined();
    expect(posted).toEqual({
      name: "Подбор времени",
      description: "Короткое описание",
      durationsMinutes: [30, 60],
      formats: ["offline", "online"],
      defaultOfflineLocation: "Офис",
      ownerPhone: "+79991234567",
    });
  });

  it("maps server field errors and keeps entered input without retrying", async () => {
    let requests = 0;
    server.use(
      http.post("/api/owner/invitations", () => {
        requests += 1;
        return HttpResponse.json(
          errorEnvelope("validation_failed", "Request validation failed", [
            { path: "/description", code: "too_long" },
            { path: "/durationsMinutes/0", code: "invalid" },
            { path: "/formats", code: "required" },
            { path: "/name", code: "too_long" },
            { path: "/ownerPhone", code: "invalid" },
            { path: "/defaultOfflineLocation", code: "too_long" },
          ]),
          { status: 422 },
        );
      }),
    );
    const user = userEvent.setup();
    renderAt("/owner/invitations/new");

    const name = screen.getByLabelText("Название (только для владельца)");
    const description = screen.getByLabelText("Описание для желающих (необязательно)");
    const duration = screen.getByLabelText("Длительность 1, минут");
    const location = screen.getByLabelText("Место по умолчанию (необязательно)");
    await user.type(name, "Слишком длинное имя");
    await user.type(description, "Слишком длинное описание");
    await user.clear(duration);
    await user.type(duration, "22");
    await user.type(location, "Очень длинное место");
    await user.click(screen.getByRole("checkbox", { name: "Онлайн" }));
    const phone = screen.getByLabelText("Телефон владельца");
    await user.type(phone, "+7");
    await user.click(screen.getByRole("button", { name: "Создать приглашение" }));

    expect(await screen.findByText("Проверьте правильность заполнения полей.")).toBeDefined();
    expect(name).toHaveValue("Слишком длинное имя");
    expect(name.getAttribute("aria-invalid")).toBe("true");
    expect(document.getElementById("invitation-name-error")?.textContent).toBe(
      "Слишком длинное значение",
    );
    expect(document.getElementById("invitation-description-error")?.textContent).toBe(
      "Слишком длинное значение",
    );
    expect(document.getElementById("duration-0-error")?.textContent).toBe("Некорректное значение");
    expect(document.getElementById("formats-error")?.textContent).toBe("Обязательное поле");
    expect(document.getElementById("invitation-location-error")?.textContent).toBe(
      "Слишком длинное значение",
    );
    expect(document.getElementById("invitation-owner-phone-error")?.textContent).toBe(
      "Некорректное значение",
    );
    expect(description).toHaveValue("Слишком длинное описание");
    expect(duration).toHaveValue(22);
    expect(location).toHaveValue("Очень длинное место");
    expect(phone).toHaveValue("+7");
    await new Promise((resolve) => setTimeout(resolve, 30));
    expect(requests).toBe(1);
  });
});

describe("Public Invitation landing", () => {
  it("shows only public parameters and hides internal Invitation data", async () => {
    server.use(
      http.get("/api/public/invitations/secret-token", () =>
        HttpResponse.json(
          publicInvitation({
            description: "Публичное описание",
            durationsMinutes: [30, 60],
            formats: ["offline", "online"],
            defaultOfflineLocation: "Офис",
            ownerPhone: "+79991234567",
          }),
        ),
      ),
    );
    renderAt("/i/secret-token");
    expect(await screen.findByText("Публичное описание")).toBeDefined();
    expect(screen.getByRole("heading", { name: "Запись на встречу" })).toBeDefined();
    const homeLink = screen.getByRole("link", { name: "Регистратура" });
    expect(homeLink.getAttribute("href")).toBe("/");
    expect(screen.getByText("30 мин")).toBeDefined();
    expect(screen.getByText("60 мин")).toBeDefined();
    expect(screen.getByText("Офлайн")).toBeDefined();
    expect(screen.getByText("Онлайн")).toBeDefined();
    expect(screen.getByText(/место по умолчанию: Офис/)).toBeDefined();
    expect(screen.getByText(/желающий звонит владельцу: \+79991234567/)).toBeDefined();
    expect(screen.queryByText("Подбор времени")).toBeNull();
    expect(screen.queryByText(/id-1/)).toBeNull();
    expect(screen.queryByText(/secret-token/)).toBeNull();
  });

  it("shows missing and revoked states without active content", async () => {
    server.use(
      http.get("/api/public/invitations/missing-token", () =>
        HttpResponse.json(errorEnvelope("invitation_not_found", "Invitation not found"), {
          status: 404,
        }),
      ),
      http.get("/api/public/invitations/revoked-token", () =>
        HttpResponse.json(errorEnvelope("invitation_revoked", "Invitation revoked"), {
          status: 410,
        }),
      ),
    );
    const missing = renderAt("/i/missing-token");
    expect(await screen.findByText("Приглашение не найдено")).toBeDefined();
    expect(screen.getByRole("link", { name: "Регистратура" }).getAttribute("href")).toBe("/");
    expect(screen.queryByText("Публичное описание")).toBeNull();
    missing.unmount();

    renderAt("/i/revoked-token");
    expect(await screen.findByText("Приглашение отозвано")).toBeDefined();
    expect(screen.getByRole("link", { name: "Регистратура" }).getAttribute("href")).toBe("/");
    expect(screen.queryByText("Публичное описание")).toBeNull();
  });

  it("keeps the service name link visible while the Invitation is loading or fails", async () => {
    let release!: () => void;
    const loading = new Promise<void>((resolve) => {
      release = resolve;
    });
    server.use(
      http.get("/api/public/invitations/slow-token", async () => {
        await loading;
        return HttpResponse.json(errorEnvelope("validation_failed", "Invalid request"), {
          status: 400,
        });
      }),
    );
    renderAt("/i/slow-token");
    expect(screen.getByRole("status").textContent).toBe("Загружаем приглашение…");
    expect(screen.getByRole("link", { name: "Регистратура" }).getAttribute("href")).toBe("/");
    release();
    expect(await screen.findByRole("alert")).toHaveTextContent("Не удалось загрузить приглашение.");
    expect(screen.getByRole("link", { name: "Регистратура" }).getAttribute("href")).toBe("/");
  });
});

describe("Edit Invitation", () => {
  it("opens the editor prefilled and saves the full replacement with expectedRevision", async () => {
    let putBody: unknown;
    let puts = 0;
    server.use(
      http.get("/api/owner/invitations/id-1", () => HttpResponse.json(ownerInvitation())),
      http.put("/api/owner/invitations/id-1", async ({ request }) => {
        puts += 1;
        putBody = await request.json();
        return HttpResponse.json(ownerInvitation({ revision: 2, name: "Новое имя" }));
      }),
    );
    const user = userEvent.setup();
    renderAt("/owner/invitations/id-1/edit");

    expect(
      await screen.findByRole("heading", { name: "Редактирование приглашения" }),
    ).toBeDefined();
    expect(await screen.findByLabelText("Название (только для владельца)")).toHaveValue(
      "Подбор времени",
    );
    expect(screen.getByLabelText("Описание для желающих (необязательно)")).toHaveValue(
      "Короткое описание",
    );
    expect(screen.getByLabelText("Длительность 1, минут")).toHaveValue(30);
    expect(screen.getByLabelText("Длительность 2, минут")).toHaveValue(60);
    expect(screen.getByRole("checkbox", { name: "Офлайн" })).toBeChecked();
    expect(screen.getByRole("checkbox", { name: "Онлайн" })).toBeChecked();
    expect(screen.getByLabelText("Место по умолчанию (необязательно)")).toHaveValue("Офис");
    expect(screen.getByLabelText("Телефон владельца")).toHaveValue("+79991234567");

    const name = screen.getByLabelText("Название (только для владельца)");
    await user.clear(name);
    await user.type(name, "Новое имя");
    await user.click(screen.getByRole("button", { name: "Сохранить" }));

    expect(await screen.findByRole("heading", { name: /^Приглашение$/ })).toBeDefined();
    expect(puts).toBe(1);
    expect(putBody).toEqual({
      expectedRevision: 1,
      name: "Новое имя",
      description: "Короткое описание",
      durationsMinutes: [30, 60],
      formats: ["offline", "online"],
      defaultOfflineLocation: "Офис",
      ownerPhone: "+79991234567",
    });
  });

  it("clears conditional fields when formats change in the editor", async () => {
    server.use(http.get("/api/owner/invitations/id-1", () => HttpResponse.json(ownerInvitation())));
    const user = userEvent.setup();
    renderAt("/owner/invitations/id-1/edit");
    await screen.findByLabelText("Название (только для владельца)");

    const location = screen.getByLabelText("Место по умолчанию (необязательно)");
    const phone = screen.getByLabelText("Телефон владельца");
    expect(location).toHaveValue("Офис");
    expect(phone).toHaveValue("+79991234567");

    await user.click(screen.getByRole("checkbox", { name: "Офлайн" }));
    expect(screen.queryByLabelText("Место по умолчанию (необязательно)")).toBeNull();
    expect(phone).toHaveValue("+79991234567");
    await user.click(screen.getByRole("checkbox", { name: "Офлайн" }));
    expect(screen.getByLabelText("Место по умолчанию (необязательно)")).toHaveValue("");

    await user.click(screen.getByRole("checkbox", { name: "Онлайн" }));
    expect(screen.queryByLabelText("Телефон владельца")).toBeNull();
    expect(screen.getByLabelText("Место по умолчанию (необязательно)")).toHaveValue("");
    await user.click(screen.getByRole("checkbox", { name: "Онлайн" }));
    expect(screen.getByLabelText("Телефон владельца")).toHaveValue("");
  });

  it("keeps entered values and maps field errors on a failed save without retrying", async () => {
    let puts = 0;
    server.use(
      http.get("/api/owner/invitations/id-1", () => HttpResponse.json(ownerInvitation())),
      http.put("/api/owner/invitations/id-1", () => {
        puts += 1;
        return HttpResponse.json(
          errorEnvelope("validation_failed", "Request validation failed", [
            { path: "/name", code: "too_long" },
            { path: "/durationsMinutes/0", code: "invalid" },
          ]),
          { status: 422 },
        );
      }),
    );
    const user = userEvent.setup();
    renderAt("/owner/invitations/id-1/edit");
    await screen.findByLabelText("Название (только для владельца)");

    const name = screen.getByLabelText("Название (только для владельца)");
    const duration = screen.getByLabelText("Длительность 1, минут");
    await user.clear(name);
    await user.type(name, "Слишком длинное имя");
    await user.clear(duration);
    await user.type(duration, "22");
    await user.click(screen.getByRole("button", { name: "Сохранить" }));

    expect(await screen.findByText("Проверьте правильность заполнения полей.")).toBeDefined();
    expect(name).toHaveValue("Слишком длинное имя");
    expect(name.getAttribute("aria-invalid")).toBe("true");
    expect(document.getElementById("invitation-name-error")?.textContent).toBe(
      "Слишком длинное значение",
    );
    expect(document.getElementById("duration-0-error")?.textContent).toBe("Некорректное значение");
    expect(duration).toHaveValue(22);
    await new Promise((resolve) => setTimeout(resolve, 30));
    expect(puts).toBe(1);
  });

  it("refetches current detail and resets the form after a stale save", async () => {
    let gets = 0;
    let puts = 0;
    server.use(
      http.get("/api/owner/invitations/id-1", () => {
        gets += 1;
        if (gets === 1) {
          return HttpResponse.json(ownerInvitation({ revision: 1, name: "Подбор времени" }));
        }
        return HttpResponse.json(ownerInvitation({ revision: 2, name: "Обновлённое имя" }));
      }),
      http.put("/api/owner/invitations/id-1", () => {
        puts += 1;
        return HttpResponse.json(errorEnvelope("invitation_stale", "Invitation revision changed"), {
          status: 409,
        });
      }),
    );
    const user = userEvent.setup();
    renderAt("/owner/invitations/id-1/edit");
    await screen.findByLabelText("Название (только для владельца)");

    const name = screen.getByLabelText("Название (только для владельца)");
    await user.clear(name);
    await user.type(name, "Моё решение");
    await user.click(screen.getByRole("button", { name: "Сохранить" }));

    expect(await screen.findByText(/Приглашение изменилось, пока вы редактировали/)).toBeDefined();
    expect(screen.getByLabelText("Название (только для владельца)")).toHaveValue("Обновлённое имя");
    await new Promise((resolve) => setTimeout(resolve, 30));
    expect(puts).toBe(1);
    expect(gets).toBe(2);
  });

  it("shows a missing and a revoked invitation without an editable form", async () => {
    server.use(
      http.get("/api/owner/invitations/missing-id", () =>
        HttpResponse.json(errorEnvelope("invitation_not_found", "Invitation not found"), {
          status: 404,
        }),
      ),
      http.get("/api/owner/invitations/revoked-id", () =>
        HttpResponse.json(ownerInvitation({ id: "revoked-id", status: "revoked", revision: 2 })),
      ),
    );
    const missing = renderAt("/owner/invitations/missing-id/edit");
    expect(await screen.findByText("Приглашение не найдено.")).toBeDefined();
    missing.unmount();

    renderAt("/owner/invitations/revoked-id/edit");
    expect(await screen.findByText("Отозванное приглашение редактировать нельзя.")).toBeDefined();
    expect(screen.queryByRole("button", { name: "Сохранить" })).toBeNull();
  });
});

describe("Revoke Invitation", () => {
  it("revokes only after explicit confirmation", async () => {
    let posts = 0;
    server.use(
      http.get("/api/owner/invitations/id-1", () =>
        HttpResponse.json(
          posts === 0 ? ownerInvitation() : ownerInvitation({ status: "revoked", revision: 2 }),
        ),
      ),
      http.post("/api/owner/invitations/id-1/revoke", () => {
        posts += 1;
        return HttpResponse.json(
          ownerInvitation({
            status: "revoked",
            revision: 2,
            revokedAt: "2026-12-20T10:00:00Z",
          }),
        );
      }),
    );
    const user = userEvent.setup();
    renderAt("/owner/invitations/id-1");
    expect(await screen.findByRole("heading", { name: "Подбор времени" })).toBeDefined();

    await user.click(screen.getByRole("button", { name: "Отозвать приглашение" }));
    expect(screen.getByRole("group", { name: "Подтверждение отзова приглашения" })).toBeDefined();
    expect(posts).toBe(0);

    await user.click(screen.getByRole("button", { name: "Да, отозвать" }));
    expect(await screen.findByText("Отозвано")).toBeDefined();
    expect(
      await screen.findByText("Приглашение отозвано: желающие не могут открыть его по ссылке."),
    ).toBeDefined();
    expect(posts).toBe(1);
    expect(screen.queryByRole("button", { name: "Отозвать приглашение" })).toBeNull();
    expect(screen.queryByRole("link", { name: "Изменить" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Да, отозвать" })).toBeNull();
  });

  it("keeps the invitation active when confirmation is cancelled", async () => {
    let posts = 0;
    server.use(
      http.get("/api/owner/invitations/id-1", () => HttpResponse.json(ownerInvitation())),
      http.post("/api/owner/invitations/id-1/revoke", () => {
        posts += 1;
        return HttpResponse.json(ownerInvitation({ status: "revoked", revision: 2 }));
      }),
    );
    const user = userEvent.setup();
    renderAt("/owner/invitations/id-1");
    expect(await screen.findByRole("heading", { name: "Подбор времени" })).toBeDefined();

    await user.click(screen.getByRole("button", { name: "Отозвать приглашение" }));
    await user.click(screen.getByRole("button", { name: "Оставить активным" }));

    expect(screen.queryByRole("group", { name: "Подтверждение отзова приглашения" })).toBeNull();
    expect(screen.getByText("Активно")).toBeDefined();
    expect(screen.getByRole("link", { name: "Изменить" })).toBeDefined();
    await new Promise((resolve) => setTimeout(resolve, 30));
    expect(posts).toBe(0);
  });

  it("hides edit and revoke actions on a revoked invitation", async () => {
    server.use(
      http.get("/api/owner/invitations/id-1", () =>
        HttpResponse.json(
          ownerInvitation({
            status: "revoked",
            revision: 2,
            revokedAt: "2026-12-20T10:00:00Z",
          }),
        ),
      ),
    );
    renderAt("/owner/invitations/id-1");
    expect(await screen.findByText("Отозвано")).toBeDefined();
    expect(screen.queryByRole("link", { name: "Изменить" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Отозвать приглашение" })).toBeNull();
  });
});
