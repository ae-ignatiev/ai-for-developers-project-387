import { focusManager, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, expect, it } from "vitest";
import { createQueryClient, queryKeys } from "../../api/query";
import { publicInvitation } from "../../test/fixtures";
import { BookingWizard } from "./wizard";

const server = setupServer();
const endpoint = "/api/public/invitations/:token/availability";
const firstDate = "2026-12-21";
const secondDate = "2026-12-22";

beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  focusManager.setFocused(undefined);
  server.resetHandlers();
});
afterAll(() => server.close());

function availability(date: string, starts: string[]) {
  return HttpResponse.json({ revision: 1, durationMinutes: 30, date, starts });
}

function deferredStarts() {
  let resolve!: (starts: string[]) => void;
  const promise = new Promise<string[]>((complete) => {
    resolve = complete;
  });
  return { promise, resolve };
}

function openWizard(
  client = createQueryClient({ retryDelay: 0 }),
  invitation = publicInvitation(),
) {
  const view = render(
    <QueryClientProvider client={client}>
      <BookingWizard
        token="secret-token"
        invitation={invitation}
        onExit={() => {}}
        onBooked={() => {}}
        onInvitationStale={() => {}}
        onInvitationUnavailable={() => {}}
        refreshingInvitation={false}
      />
    </QueryClientProvider>,
  );
  const user = userEvent.setup();
  return {
    ...view,
    client,
    click: (name: string | RegExp) => user.click(screen.getByRole("button", { name })),
  };
}

it("aborts obsolete availability and renders only the current token, date and duration", async () => {
  const requests: Request[] = [];
  const lateFirst = deferredStarts();
  const lateThird = deferredStarts();
  server.use(
    http.get(endpoint, async ({ request }) => {
      requests.push(request);
      const date = new URL(request.url).searchParams.get("date") ?? "";
      if (date === firstDate) {
        return availability(date, await lateFirst.promise);
      }
      if (date === secondDate) {
        return availability(date, [`${date}T11:00:00+03:00`]);
      }
      return availability(date, await lateThird.promise);
    }),
  );
  const { click, client, unmount } = openWizard();
  expect(screen.getByRole("button", { name: "Продолжить" })).toBeDisabled();
  await click("30 минут");
  await click("Продолжить");
  expect(requests).toHaveLength(0);
  expect(screen.getByRole("button", { name: /18 декабря/ })).toBeDisabled();
  await click(/21 декабря/);
  await waitFor(() => expect(requests).toHaveLength(1));
  await click(/22 декабря/);
  await click("Продолжить");
  expect(await screen.findByRole("button", { name: "11:00" })).toBeVisible();
  expect(requests[0].signal.aborted).toBe(true);
  expect(new URL(requests[1].url).pathname).toBe(endpoint.replace(":token", "secret-token"));
  expect(new URL(requests[1].url).searchParams.get("durationMinutes")).toBe("30");
  expect(queryKeys.availability("secret-token", secondDate, 30)).toEqual([
    "public",
    "availability",
    "secret-token",
    secondDate,
    30,
  ]);
  expect(
    client.getQueryData(["public", "availability", "secret-token", secondDate, 30]),
  ).toMatchObject({ date: secondDate });
  await act(async () => lateFirst.resolve([`${firstDate}T09:00:00+03:00`]));
  expect(screen.queryByRole("button", { name: "09:00" })).not.toBeInTheDocument();
  expect(screen.getByRole("button", { name: "11:00" })).toBeVisible();

  await click("Назад");
  await click(/23 декабря/);
  await waitFor(() => expect(requests).toHaveLength(3));
  unmount();
  expect(requests[2].signal.aborted).toBe(true);
  lateThird.resolve([]);
});

it("refetches cached availability on remount and handles an offered duration with no starts", async () => {
  const client = createQueryClient({ retryDelay: 0 });
  const invitation = publicInvitation({ durationsMinutes: [600] });
  let requests = 0;
  server.use(
    http.get(endpoint, ({ request }) => {
      requests++;
      const params = new URL(request.url).searchParams;
      expect(params.get("durationMinutes")).toBe("600");
      expect(params.get("date")).toBe(firstDate);
      return HttpResponse.json({ revision: 1, durationMinutes: 600, date: firstDate, starts: [] });
    }),
  );
  for (const expected of [1, 2]) {
    const { click, unmount } = openWizard(client, invitation);
    await click("600 минут");
    await click("Продолжить");
    await click(/21 декабря/);
    await click("Продолжить");
    expect(await screen.findByText("На этот день нет свободного времени")).toBeVisible();
    expect(requests).toBe(expected);
    expect(screen.getByRole("button", { name: "Продолжить" })).toBeDisabled();
    unmount();
  }
});

it("refetches on focus and prevents continuing with a start that is no longer free", async () => {
  let requests = 0;
  server.use(
    http.get(endpoint, () =>
      availability(firstDate, requests++ === 0 ? [`${firstDate}T09:00:00+03:00`] : []),
    ),
  );
  const { click } = openWizard();
  await click("30 минут");
  await click("Продолжить");
  await click(/21 декабря/);
  await click("Продолжить");
  await screen.findByRole("button", { name: "09:00" });
  await click("09:00");
  expect(screen.getByRole("button", { name: "Продолжить" })).toBeEnabled();

  act(() => focusManager.setFocused(true));
  expect(await screen.findByText("На этот день нет свободного времени")).toBeVisible();
  expect(screen.getByRole("button", { name: "Продолжить" })).toBeDisabled();
  expect(screen.queryByText("09:00–09:30")).not.toBeInTheDocument();
});

it("offers retry for a failed availability request and distinguishes a successful empty day", async () => {
  let failing = true;
  server.use(
    http.get(endpoint, () =>
      failing ? new HttpResponse(null, { status: 500 }) : availability(firstDate, []),
    ),
  );
  const { click } = openWizard();
  await click("30 минут");
  await click("Продолжить");
  await click(/21 декабря/);
  await click("Продолжить");
  expect(await screen.findByRole("alert")).toHaveTextContent(
    "Не удалось загрузить свободное время",
  );
  expect(screen.queryByText("На этот день нет свободного времени")).not.toBeInTheDocument();
  failing = false;
  await click("Повторить");
  expect(await screen.findByText("На этот день нет свободного времени")).toBeVisible();
  expect(screen.queryByRole("alert")).not.toBeInTheDocument();
});
