import { onlineManager, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { afterAll, afterEach, beforeAll, beforeEach, expect, it, vi } from "vitest";
import type { components } from "../../api.generated";
import { createQueryClient } from "../../api/query";
import { errorEnvelope, publicInvitation } from "../../test/fixtures";
import { PublicInvitationPage } from "../invitations/pages";

type MeetingInput = components["schemas"]["OfflineMeetingCreateInput"];
type MeetingConfirmation = components["schemas"]["OfflineMeetingConfirmation"];

const publicPath = "/api/public/invitations/secret-token";
const firstStart = "2026-12-21T09:00:00+03:00";
const nextStart = "2026-12-21T10:00:00+03:00";

const server = setupServer(http.get(publicPath, () => HttpResponse.json(publicInvitation())));
const writeLocalStorage = vi.fn();
const writeSessionStorage = vi.fn();
beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
beforeEach(() => {
  writeLocalStorage.mockClear();
  writeSessionStorage.mockClear();
  vi.stubGlobal("localStorage", { setItem: writeLocalStorage, getItem: () => null });
  vi.stubGlobal("sessionStorage", { setItem: writeSessionStorage, getItem: () => null });
});
afterEach(() => {
  cleanup();
  onlineManager.setOnline(true);
  server.resetHandlers();
  vi.unstubAllGlobals();
});
afterAll(() => server.close());

function openPublicPage(queryClient = createQueryClient({ retryDelay: 0 })) {
  const view = render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={["/i/secret-token"]}>
        <Routes>
          <Route path="/i/:token" element={<PublicInvitationPage />} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  );
  return { ...view, queryClient };
}

const unavailableCases = [
  { status: 404, code: "invitation_not_found", heading: "Приглашение не найдено" },
  { status: 410, code: "invitation_revoked", heading: "Приглашение отозвано" },
] as const;

it.each(unavailableCases)(
  "withholds cached terms while a revisit waits for $status",
  async ({ status, code, heading }) => {
    const first = openPublicPage();
    await screen.findByText("Короткое описание");
    first.unmount();
    let release!: () => void;
    const pending = new Promise<void>((resolve) => {
      release = resolve;
    });
    server.use(
      http.get(publicPath, async () => {
        await pending;
        return HttpResponse.json(errorEnvelope(code), { status });
      }),
    );
    openPublicPage(first.queryClient);
    try {
      expect(screen.queryByText("Короткое описание")).not.toBeInTheDocument();
      expect(screen.queryByRole("button", { name: "Выбрать время" })).not.toBeInTheDocument();
    } finally {
      release();
    }
    expect(await screen.findByRole("heading", { name: heading })).toBeVisible();
  },
);

it.each(unavailableCases)(
  "discards the open wizard when availability returns $status",
  async ({ status, code, heading }) => {
    server.use(
      http.get(`${publicPath}/availability`, () =>
        HttpResponse.json(errorEnvelope(code), { status }),
      ),
    );
    openPublicPage();
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: "Выбрать время" }));
    await user.click(screen.getByRole("button", { name: "30 минут" }));
    await user.click(screen.getByRole("button", { name: "Продолжить" }));
    await user.click(screen.getByRole("button", { name: /21 декабря/ }));
    await waitFor(() => expect(screen.getByRole("heading", { name: heading })).toHaveFocus());
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
    expect(screen.queryByText("Короткое описание")).not.toBeInTheDocument();
  },
);

function freeStarts(starts: string[]) {
  return HttpResponse.json<components["schemas"]["PublicAvailability"]>({
    revision: 1,
    durationMinutes: 30,
    date: "2026-12-21",
    starts,
  });
}

async function enterDetails() {
  const user = userEvent.setup();
  await user.click(await screen.findByRole("button", { name: "Выбрать время" }));
  await user.click(screen.getByRole("button", { name: "30 минут" }));
  await user.click(screen.getByRole("button", { name: "Продолжить" }));
  await user.click(screen.getByRole("button", { name: /21 декабря/ }));
  await user.click(screen.getByRole("button", { name: "Продолжить" }));
  await user.click(await screen.findByRole("button", { name: "09:00" }));
  await user.click(screen.getByRole("button", { name: "Продолжить" }));
  await user.type(screen.getByRole("textbox", { name: "Название встречи" }), "Обсуждение");
  await user.type(screen.getByRole("textbox", { name: "Ваше имя" }), "Анна");
  await user.type(screen.getByRole("textbox", { name: "Комментарий" }), "У входа");
  return user;
}

async function enterOfflineDetails() {
  const user = await enterDetails();
  const location = screen.getByRole("textbox", { name: "Место встречи" });
  expect(location).toHaveValue("Офис");
  await user.clear(location);
  await user.type(location, "Кафе");
  return user;
}

it("submits only the selected phone format, announces a noncanonical number and confirms both snapshots once", async () => {
  type OnlineInput = components["schemas"]["OnlineMeetingCreateInput"];
  type OnlineConfirmation = components["schemas"]["OnlineMeetingConfirmation"];
  const attempts: OnlineInput[] = [];
  server.use(
    http.get(`${publicPath}/availability`, () => freeStarts([firstStart])),
    http.post(`${publicPath}/meetings`, async ({ request }) => {
      const input = (await request.json()) as OnlineInput;
      attempts.push(input);
      if (attempts.length === 1) {
        return HttpResponse.json(
          errorEnvelope("validation_failed", "Ошибка", [{ path: "/wisherPhone", code: "invalid" }]),
          { status: 422 },
        );
      }
      const confirmation: OnlineConfirmation = {
        id: "meeting-id",
        title: input.title,
        wisherName: input.wisherName,
        comment: input.comment,
        format: "online",
        start: input.start,
        end: "2026-12-21T09:30:00+03:00",
        durationMinutes: input.durationMinutes,
        ownerPhone: "+79991234567",
        wisherPhone: input.wisherPhone,
        phoneInstruction: "wisher_calls_owner",
      };
      return HttpResponse.json(confirmation, { status: 201 });
    }),
  );
  const view = openPublicPage();
  const user = await enterDetails();
  const offline = screen.getByRole("radio", { name: "Офлайн" });
  const online = screen.getByRole("radio", { name: "Онлайн — телефонный звонок" });
  await user.click(online);
  expect(online).toBeChecked();
  expect(offline).not.toBeChecked();
  expect(screen.queryByRole("textbox", { name: "Место встречи" })).not.toBeInTheDocument();
  expect(screen.getByText(/Вы сами звоните владельцу/)).toBeVisible();
  expect(screen.getByText("+79991234567")).toBeVisible();
  const phone = screen.getByRole("textbox", { name: "Ваш телефон" });
  expect(phone).toHaveAccessibleDescription(/запасной контакт.*\+79990000001/);
  await user.type(phone, "89990000001");
  const submit = screen.getByRole("button", { name: "Записаться" });
  await user.click(submit);
  expect(await screen.findByRole("alert")).toHaveTextContent(/Проверьте данные/);
  expect(phone).toHaveFocus();
  expect(phone).toHaveAccessibleDescription(/Некорректное значение/);
  await user.clear(phone);
  await user.type(phone, "+79990000001");
  await user.click(submit);
  expect(await screen.findByRole("heading", { name: "Встреча назначена" })).toHaveFocus();
  for (const value of ["Обсуждение", "Анна", "У входа", "+79991234567", "+79990000001"]) {
    expect(screen.getByText(value, { exact: true })).toBeVisible();
  }
  expect(screen.getByText(/Владелец и сервис не звонят/)).toBeVisible();
  expect(screen.getByText(/Сохраните детали/)).toBeVisible();
  expect(screen.queryByText("Место встречи")).not.toBeInTheDocument();
  expect(attempts).toEqual([
    {
      expectedRevision: 1,
      start: firstStart,
      durationMinutes: 30,
      title: "Обсуждение",
      wisherName: "Анна",
      comment: "У входа",
      format: "online",
      wisherPhone: "89990000001",
    },
    { ...attempts[0], wisherPhone: "+79990000001" },
  ]);
  expect(writeLocalStorage).not.toHaveBeenCalled();
  expect(writeSessionStorage).not.toHaveBeenCalled();
  view.unmount();
  openPublicPage();
  expect(await screen.findByRole("button", { name: "Выбрать время" })).toBeVisible();
  expect(screen.queryByRole("heading", { name: "Встреча назначена" })).not.toBeInTheDocument();
  expect(screen.queryByText("+79990000001")).not.toBeInTheDocument();
});

it("refreshes the starts on conflict, resubmits the preserved offline draft and shows a one-time confirmation", async () => {
  const attempts: MeetingInput[] = [];
  server.use(
    http.get(`${publicPath}/availability`, () =>
      freeStarts(attempts.length === 0 ? [firstStart, nextStart] : [nextStart]),
    ),
    http.post(`${publicPath}/meetings`, async ({ request }) => {
      const input = (await request.json()) as MeetingInput;
      attempts.push(input);
      if (attempts.length === 1) {
        return HttpResponse.json(errorEnvelope("slot_unavailable"), { status: 409 });
      }
      const confirmation: MeetingConfirmation = {
        id: "meeting-id",
        title: input.title,
        wisherName: input.wisherName,
        comment: input.comment,
        format: input.format,
        location: input.location,
        start: input.start,
        end: "2026-12-21T10:30:00+03:00",
        durationMinutes: input.durationMinutes,
      };
      return HttpResponse.json(confirmation, { status: 201 });
    }),
  );
  const view = openPublicPage();
  const user = await enterOfflineDetails();
  expect(writeLocalStorage).not.toHaveBeenCalled();
  expect(writeSessionStorage).not.toHaveBeenCalled();
  await user.click(screen.getByRole("button", { name: "Записаться" }));
  expect(await screen.findByRole("alert")).toHaveTextContent(/Старт уже недоступен/);
  const next = await screen.findByRole("button", { name: "10:00" });
  expect(screen.queryByRole("button", { name: "09:00" })).not.toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Продолжить" })).toBeDisabled();
  await user.click(next);
  await user.click(screen.getByRole("button", { name: "Продолжить" }));
  expect(screen.getByRole("textbox", { name: "Название встречи" })).toHaveValue("Обсуждение");
  expect(screen.getByRole("textbox", { name: "Ваше имя" })).toHaveValue("Анна");
  expect(screen.getByRole("textbox", { name: "Комментарий" })).toHaveValue("У входа");
  expect(screen.getByRole("textbox", { name: "Место встречи" })).toHaveValue("Кафе");
  expect(screen.getByRole("radio", { name: "Офлайн" })).toBeChecked();
  await user.click(screen.getByRole("button", { name: "Записаться" }));
  expect(await screen.findByRole("heading", { name: "Встреча назначена" })).toBeVisible();
  expect(screen.getByText("Кафе")).toBeVisible();
  expect(screen.getByText(/Сохраните детали/)).toBeVisible();
  expect(attempts).toEqual([
    {
      expectedRevision: 1,
      start: firstStart,
      durationMinutes: 30,
      title: "Обсуждение",
      wisherName: "Анна",
      comment: "У входа",
      format: "offline",
      location: "Кафе",
    },
    { ...attempts[0], start: nextStart },
  ]);
  expect(writeLocalStorage).not.toHaveBeenCalled();
  expect(writeSessionStorage).not.toHaveBeenCalled();
  view.unmount();
  openPublicPage();
  expect(await screen.findByRole("button", { name: "Выбрать время" })).toBeVisible();
  expect(screen.queryByRole("heading", { name: "Встреча назначена" })).not.toBeInTheDocument();
  expect(screen.queryByText("Кафе")).not.toBeInTheDocument();
});

it("keeps the start and draft after a lost response and never retries on reconnect", async () => {
  let posts = 0;
  server.use(
    http.get(`${publicPath}/availability`, () => freeStarts([firstStart])),
    http.post(`${publicPath}/meetings`, () => {
      posts++;
      return HttpResponse.error();
    }),
  );
  openPublicPage();
  const user = await enterOfflineDetails();
  act(() => onlineManager.setOnline(false));
  await user.click(screen.getByRole("button", { name: "Записаться" }));
  expect(await screen.findByRole("alert")).toHaveTextContent(/Встреча могла быть создана/);
  expect(screen.getByRole("alert")).toHaveFocus();
  expect(posts).toBe(1);
  expect(screen.getByText("09:00–09:30")).toBeVisible();
  expect(screen.getByRole("textbox", { name: "Место встречи" })).toHaveValue("Кафе");
  await act(async () => onlineManager.setOnline(true));
  expect(posts).toBe(1);
});

it("announces field errors and keeps the selected start and draft after a server error", async () => {
  const attempts: MeetingInput[] = [];
  server.use(
    http.get(`${publicPath}/availability`, () => freeStarts([firstStart])),
    http.post(`${publicPath}/meetings`, async ({ request }) => {
      attempts.push((await request.json()) as MeetingInput);
      return attempts.length === 1
        ? HttpResponse.json(
            errorEnvelope("validation_failed", "Ошибка", [
              { path: "/comment", code: "too_long" },
              { path: "/location", code: "too_long" },
            ]),
            { status: 422 },
          )
        : HttpResponse.json(errorEnvelope("internal_error"), { status: 500 });
    }),
  );
  openPublicPage();
  const user = await enterOfflineDetails();
  const submit = screen.getByRole("button", { name: "Записаться" });
  const location = screen.getByRole("textbox", { name: "Место встречи" });
  await user.click(submit);
  expect(await screen.findByRole("alert")).toHaveTextContent("Проверьте данные в полях формы");
  expect(screen.getByRole("textbox", { name: "Комментарий" })).toHaveAccessibleDescription(
    "Слишком длинное значение",
  );
  expect(location).toHaveAccessibleDescription("Слишком длинное значение");
  expect(location).toHaveValue("Кафе");
  await user.clear(location);
  await user.type(location, "Зал");
  await user.click(submit);
  expect(await screen.findByRole("alert")).toHaveTextContent(/Встреча могла быть создана/);
  expect(attempts).toHaveLength(2);
  expect(screen.getByText("09:00–09:30")).toBeVisible();
  expect(screen.getByRole("textbox", { name: "Название встречи" })).toHaveValue("Обсуждение");
  expect(screen.getByRole("textbox", { name: "Ваше имя" })).toHaveValue("Анна");
  expect(screen.getByRole("textbox", { name: "Комментарий" })).toHaveValue("У входа");
  expect(screen.getByRole("radio", { name: "Офлайн" })).toBeChecked();
  expect(location).toHaveValue("Зал");
  expect(submit).toBeEnabled();
  await user.click(submit);
  expect(await screen.findByRole("alert")).toHaveTextContent(/Встреча могла быть создана/);
  const expected = {
    expectedRevision: 1,
    start: firstStart,
    durationMinutes: 30,
    title: "Обсуждение",
    wisherName: "Анна",
    comment: "У входа",
    format: "offline",
    location: "Зал",
  };
  expect(attempts).toEqual([{ ...expected, location: "Кафе" }, expected, expected]);
});

it("submits the open draft against its original revision after a background refresh", async () => {
  let edited = false;
  const attempts: MeetingInput[] = [];
  server.use(
    http.get(publicPath, () =>
      HttpResponse.json(
        edited ? publicInvitation({ revision: 2, durationsMinutes: [60] }) : publicInvitation(),
      ),
    ),
    http.get(`${publicPath}/availability`, () => freeStarts([firstStart])),
    http.post(`${publicPath}/meetings`, async ({ request }) => {
      attempts.push((await request.json()) as MeetingInput);
      return HttpResponse.json(errorEnvelope("invitation_stale"), { status: 409 });
    }),
  );
  const { queryClient } = openPublicPage();
  const user = await enterOfflineDetails();
  edited = true;
  await act(async () => queryClient.refetchQueries({ type: "active" }));
  await user.click(screen.getByRole("button", { name: "Записаться" }));

  expect(await screen.findByRole("button", { name: "60 минут" })).toBeVisible();
  expect(screen.getByRole("alert")).toHaveTextContent(/Условия приглашения изменились/);
  expect(screen.getByRole("button", { name: "Продолжить" })).toBeDisabled();
  expect(screen.queryByRole("button", { name: "30 минут" })).not.toBeInTheDocument();
  expect(attempts.map(({ expectedRevision }) => expectedRevision)).toEqual([1]);
});

it("shows only the revocation after a revoked submit even if metadata becomes unavailable", async () => {
  let revoked = false;
  let posts = 0;
  server.use(
    http.get(publicPath, () =>
      revoked
        ? HttpResponse.json(errorEnvelope("internal_error"), { status: 500 })
        : HttpResponse.json(publicInvitation()),
    ),
    http.get(`${publicPath}/availability`, () => freeStarts([firstStart])),
    http.post(`${publicPath}/meetings`, () => {
      revoked = true;
      posts++;
      return HttpResponse.json(errorEnvelope("invitation_revoked"), { status: 410 });
    }),
  );
  const { queryClient } = openPublicPage();
  const user = await enterDetails();
  await user.click(screen.getByRole("radio", { name: "Онлайн — телефонный звонок" }));
  await user.type(screen.getByRole("textbox", { name: "Ваш телефон" }), "+79990000001");
  expect(screen.getByText("+79991234567")).toBeVisible();
  await user.click(screen.getByRole("button", { name: "Записаться" }));
  expect(await screen.findByRole("heading", { name: "Приглашение отозвано" })).toBeVisible();
  await act(async () => queryClient.refetchQueries({ type: "active" }));
  expect(screen.getByRole("heading", { name: "Приглашение отозвано" })).toBeVisible();
  expect(screen.queryByText("+79991234567")).not.toBeInTheDocument();
  expect(screen.queryByRole("textbox")).not.toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Записаться" })).not.toBeInTheDocument();
  expect(posts).toBe(1);
});
