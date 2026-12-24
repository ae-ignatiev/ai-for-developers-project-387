import { QueryClientProvider, focusManager, useQuery } from "@tanstack/react-query";
import { act, cleanup, render, screen, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";
import {
  errorEnvelope,
  invitationInput,
  ownerInvitation,
  publicInvitation,
} from "../test/fixtures";
import { ApiError, NetworkError, api, isAbortError } from "./client";
import type { Calendar, Dashboard, MeetingConfirmation, OwnerMeeting } from "./client";
import {
  createQueryClient,
  queryKeys,
  useAvailability,
  useCalendar,
  useCreateInvitation,
  useCreateMeeting,
  useInvitationHistory,
  useDashboard,
  useInvitations,
  usePublicInvitation,
  useRevokeInvitation,
  useUpcomingMeetings,
  useUpdateInvitation,
} from "./query";

const server = setupServer();
beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  focusManager.setFocused(undefined);
  server.resetHandlers();
});
afterAll(() => server.close());

describe("typed API adapter", () => {
  it("unwraps successful responses into generated data types", async () => {
    const invitation = ownerInvitation();
    server.use(
      http.get("/api/owner/invitations", () => HttpResponse.json({ invitations: [invitation] })),
    );
    const result = await api.listInvitations();
    expect(result.invitations).toEqual([invitation]);
  });

  it("unwraps upcoming Meetings and sends only provided range parameters", async () => {
    const urls: URL[] = [];
    const upcoming = {
      ownerTimeZone: "Europe/Moscow",
      currentDate: "2026-12-22",
      meetings: [],
    };
    server.use(
      http.get("/api/owner/upcoming-meetings", ({ request }) => {
        urls.push(new URL(request.url));
        return HttpResponse.json(upcoming);
      }),
    );

    await expect(api.getUpcomingMeetings()).resolves.toEqual(upcoming);
    await expect(
      api.getUpcomingMeetings({ from: "2026-12-23", to: "2026-12-31" }),
    ).resolves.toEqual(upcoming);
    expect(urls[0].search).toBe("");
    expect(urls[1].searchParams.get("from")).toBe("2026-12-23");
    expect(urls[1].searchParams.get("to")).toBe("2026-12-31");
  });

  it("throws ApiError with status and generated error payload", async () => {
    const envelope = errorEnvelope("validation_failed", "Request validation failed", [
      { path: "/name", code: "required" },
    ]);
    server.use(
      http.post("/api/owner/invitations", () => HttpResponse.json(envelope, { status: 422 })),
    );
    let caught: unknown;
    try {
      await api.createInvitation(invitationInput());
    } catch (error) {
      caught = error;
    }
    expect(caught).toBeInstanceOf(ApiError);
    const apiError = caught as ApiError;
    expect(apiError.status).toBe(422);
    expect(apiError.payload).toEqual(envelope);
    expect(apiError.message).toBe("Request validation failed");
  });

  it("keeps network and abort failures distinguishable", async () => {
    server.use(http.get("/api/owner/invitations", () => HttpResponse.error()));
    await expect(api.listInvitations()).rejects.toBeInstanceOf(NetworkError);

    server.use(
      http.get("/api/owner/invitations", async () => {
        await new Promise((resolve) => setTimeout(resolve, 100));
        return HttpResponse.json({ invitations: [] });
      }),
    );
    const controller = new AbortController();
    const request = api.listInvitations({ signal: controller.signal });
    controller.abort();
    let caught: unknown;
    try {
      await request;
    } catch (error) {
      caught = error;
    }
    expect(isAbortError(caught)).toBe(true);
    expect(caught).not.toBeInstanceOf(ApiError);
    expect(caught).not.toBeInstanceOf(NetworkError);
  });
});

function ListProbe() {
  const query = useInvitations();
  if (query.isPending) {
    return <p>loading-list</p>;
  }
  if (query.isError) {
    return (
      <p>
        error:
        {query.error instanceof ApiError ? query.error.status : query.error.name}
      </p>
    );
  }
  return <p>list:{query.data.invitations.length}</p>;
}

function renderWithClient(client: ReturnType<typeof createQueryClient>, ui: ReactNode) {
  return render(<QueryClientProvider client={client}>{ui}</QueryClientProvider>);
}

it("refreshes Owner schedule and history and all active availability after booking without reloading public metadata", async () => {
  const date = "2026-12-21";
  const start = "2026-12-21T09:00:00+03:00";
  const meeting = {
    id: "meeting",
    title: "Забронированная встреча",
    wisherName: "Анна",
    format: "offline",
    start,
    end: "2026-12-21T09:30:00+03:00",
    durationMinutes: 30,
    location: "Кафе",
  } satisfies MeetingConfirmation;
  const ownerMeeting: OwnerMeeting = { ...meeting, invitationId: "invitation" };
  let booked = false;
  let metadataReads = 0;
  let otherAvailabilityReads = 0;
  let upcomingReads = 0;
  let release: () => void = () => undefined;
  const pending = new Promise<void>((resolve) => {
    release = resolve;
  });
  const schedule = (): Dashboard => ({
    currentDate: date,
    ownerTimeZone: "Europe/Moscow",
    meetings: booked ? [ownerMeeting] : [],
  });

  server.use(
    http.get("/api/public/invitations/booking-token", () => {
      metadataReads++;
      return HttpResponse.json(publicInvitation());
    }),
    http.get("/api/public/invitations/:token/availability", async ({ params, request }) => {
      const starts = booked ? [] : [start];
      if (params.token === "other-token" && ++otherAvailabilityReads === 1) {
        await pending;
      }
      const durationMinutes = Number(new URL(request.url).searchParams.get("durationMinutes"));
      return HttpResponse.json({ date, durationMinutes, starts, revision: 1 });
    }),
    http.get("/api/owner/dashboard", () => HttpResponse.json(schedule())),
    http.get("/api/owner/upcoming-meetings", () => {
      upcomingReads++;
      return HttpResponse.json(schedule());
    }),
    http.get("/api/owner/calendar", () =>
      HttpResponse.json<Calendar>({ ...schedule(), month: "2026-12" }),
    ),
    http.get("/api/owner/invitations/invitation/meetings", () =>
      HttpResponse.json({ meetings: schedule().meetings }),
    ),
    http.post("/api/public/invitations/booking-token/meetings", () => {
      booked = true;
      return HttpResponse.json(meeting, { status: 201 });
    }),
  );

  function BookingAndReaders() {
    const metadata = usePublicInvitation("booking-token");
    const first = useAvailability("booking-token", date, 30);
    const second = useAvailability("other-token", date, 60);
    const dashboard = useDashboard();
    const upcoming = useUpcomingMeetings();
    const calendar = useCalendar("2026-12");
    const history = useInvitationHistory("invitation");
    const booking = useCreateMeeting("booking-token");
    return (
      <>
        <p>public:{metadata.data?.revision}</p>
        <p>booked-token:{first.data?.starts.length}</p>
        <p>other-token:{second.data?.starts.length}</p>
        <p>agenda:{dashboard.data?.meetings.length}</p>
        <p>upcoming:{upcoming.data?.meetings.length}</p>
        <p>month:{calendar.data?.meetings.length}</p>
        <p>history:{history.data?.meetings.length}</p>
        <button
          type="button"
          onClick={() =>
            booking.mutate({
              expectedRevision: 1,
              start,
              durationMinutes: 30,
              format: "offline",
              title: meeting.title,
              wisherName: meeting.wisherName,
              location: meeting.location,
            })
          }
        >
          Book
        </button>
      </>
    );
  }

  try {
    renderWithClient(createQueryClient({ retryDelay: 0 }), <BookingAndReaders />);
    for (const text of [
      "public:1",
      "booked-token:1",
      "agenda:0",
      "upcoming:0",
      "month:0",
      "history:0",
    ]) {
      expect(await screen.findByText(text)).toBeVisible();
    }
    expect(upcomingReads).toBe(1);
    await waitFor(() => expect(otherAvailabilityReads).toBe(1));
    await userEvent.click(screen.getByRole("button", { name: "Book" }));
    for (const text of [
      "agenda:1",
      "upcoming:1",
      "month:1",
      "history:1",
      "booked-token:0",
      "other-token:0",
    ]) {
      expect(await screen.findByText(text)).toBeVisible();
    }
    expect(upcomingReads).toBe(2);
    expect(otherAvailabilityReads).toBe(2);
    expect(metadataReads).toBe(1);
  } finally {
    release();
  }
});

describe("GET retry policy", () => {
  it("retries once for a network error", async () => {
    let requests = 0;
    server.use(
      http.get("/api/owner/invitations", () => {
        requests += 1;
        if (requests === 1) {
          return HttpResponse.error();
        }
        return HttpResponse.json({ invitations: [] });
      }),
    );
    const client = createQueryClient({ retryDelay: 0 });
    renderWithClient(client, <ListProbe />);
    expect(await screen.findByText("list:0")).toBeDefined();
    expect(requests).toBe(2);
  });

  it("retries once for a 5xx response", async () => {
    let requests = 0;
    server.use(
      http.get("/api/owner/invitations", () => {
        requests += 1;
        if (requests === 1) {
          return HttpResponse.json(errorEnvelope("internal_error", "Internal server error"), {
            status: 500,
          });
        }
        return HttpResponse.json({ invitations: [] });
      }),
    );
    const client = createQueryClient({ retryDelay: 0 });
    renderWithClient(client, <ListProbe />);
    expect(await screen.findByText("list:0")).toBeDefined();
    expect(requests).toBe(2);
  });

  it("does not retry a 4xx response", async () => {
    let requests = 0;
    server.use(
      http.get("/api/owner/invitations", () => {
        requests += 1;
        return HttpResponse.json(errorEnvelope("not_found", "Not found"), { status: 404 });
      }),
    );
    const client = createQueryClient({ retryDelay: 0 });
    renderWithClient(client, <ListProbe />);
    expect(await screen.findByText("error:404")).toBeDefined();
    await new Promise((resolve) => setTimeout(resolve, 30));
    expect(requests).toBe(1);
  });

  it("does not retry an aborted request", async () => {
    let requests = 0;
    let release = () => {};
    server.use(
      http.get("/api/owner/invitations", async () => {
        requests += 1;
        await new Promise<void>((resolve) => {
          release = resolve;
        });
        return HttpResponse.json({ invitations: [] });
      }),
    );
    const controller = new AbortController();
    function AbortProbe() {
      const query = useQuery({
        queryKey: ["abort-probe"],
        queryFn: () => api.listInvitations({ signal: controller.signal }),
      });
      if (query.isError) {
        return <p>{isAbortError(query.error) ? "error:abort" : "error:other"}</p>;
      }
      return <p>pending-abort</p>;
    }
    const client = createQueryClient({ retryDelay: 0 });
    renderWithClient(client, <AbortProbe />);
    await waitFor(() => expect(requests).toBe(1));
    controller.abort();
    release();
    expect(await screen.findByText("error:abort")).toBeDefined();
    await new Promise((resolve) => setTimeout(resolve, 30));
    expect(requests).toBe(1);
  });

  it("never retries a mutation", async () => {
    let requests = 0;
    server.use(
      http.post("/api/owner/invitations", () => {
        requests += 1;
        return HttpResponse.json(errorEnvelope("internal_error", "Internal server error"), {
          status: 500,
        });
      }),
    );
    function MutationProbe() {
      const mutation = useCreateInvitation();
      return (
        <div>
          <button type="button" onClick={() => mutation.mutate(invitationInput())}>
            mutate
          </button>
          {mutation.isError ? <p>mutation-error</p> : null}
        </div>
      );
    }
    const client = createQueryClient({ retryDelay: 0 });
    renderWithClient(client, <MutationProbe />);
    await userEvent.setup().click(screen.getByRole("button", { name: "mutate" }));
    expect(await screen.findByText("mutation-error")).toBeDefined();
    await new Promise((resolve) => setTimeout(resolve, 30));
    expect(requests).toBe(1);
  });
});

function UpcomingProbe() {
  const query = useUpcomingMeetings();
  if (query.isPending) return <p>upcoming-pending</p>;
  if (query.isError) {
    return (
      <p>
        upcoming-error:
        {query.error instanceof ApiError ? query.error.status : query.error.name}
      </p>
    );
  }
  return <p>upcoming:{query.data.meetings.length}</p>;
}

describe("upcoming Meetings query policy", () => {
  const upcoming = {
    ownerTimeZone: "Europe/Moscow",
    currentDate: "2026-12-22",
    meetings: [],
  };

  it("uses the Owner root key, staleTime 0, and refetches on remount and focus", async () => {
    let requests = 0;
    server.use(
      http.get("/api/owner/upcoming-meetings", () => {
        requests++;
        return HttpResponse.json(upcoming);
      }),
    );
    const client = createQueryClient({ retryDelay: 0 });
    const first = renderWithClient(client, <UpcomingProbe />);
    expect(await screen.findByText("upcoming:0")).toBeVisible();
    expect(queryKeys.upcomingMeetings).toEqual(["owner", "upcoming-meetings"]);
    const query = client.getQueryCache().find({ queryKey: queryKeys.upcomingMeetings });
    expect(query?.isStale()).toBe(true);
    expect(client.getDefaultOptions().queries?.staleTime).toBe(0);
    expect(requests).toBe(1);

    first.unmount();
    const second = renderWithClient(client, <UpcomingProbe />);
    await waitFor(() => expect(requests).toBe(2));
    act(() => focusManager.setFocused(false));
    act(() => focusManager.setFocused(true));
    await waitFor(() => expect(requests).toBe(3));
    second.unmount();
  });

  it("retries a 5xx response once", async () => {
    let requests = 0;
    server.use(
      http.get("/api/owner/upcoming-meetings", () => {
        requests++;
        if (requests === 1) {
          return HttpResponse.json(errorEnvelope("internal_error", "Internal server error"), {
            status: 500,
          });
        }
        return HttpResponse.json(upcoming);
      }),
    );
    renderWithClient(createQueryClient({ retryDelay: 0 }), <UpcomingProbe />);
    expect(await screen.findByText("upcoming:0")).toBeVisible();
    expect(requests).toBe(2);
  });

  it("does not retry a 4xx response", async () => {
    let requests = 0;
    server.use(
      http.get("/api/owner/upcoming-meetings", () => {
        requests++;
        return HttpResponse.json(errorEnvelope("bad_request", "Bad request"), { status: 400 });
      }),
    );
    renderWithClient(createQueryClient({ retryDelay: 0 }), <UpcomingProbe />);
    expect(await screen.findByText("upcoming-error:400")).toBeVisible();
    await new Promise((resolve) => setTimeout(resolve, 30));
    expect(requests).toBe(1);
  });
});

function MutationProbe() {
  const update = useUpdateInvitation();
  const revoke = useRevokeInvitation();
  return (
    <div>
      <button
        type="button"
        onClick={() =>
          update.mutate({
            invitationId: "id-1",
            input: {
              expectedRevision: 1,
              name: "Новое имя",
              durationsMinutes: [30],
              formats: ["offline"],
            },
          })
        }
      >
        update
      </button>
      {update.isSuccess ? <p>update-ok</p> : null}
      {update.isError ? <p>update-error</p> : null}
      <button type="button" onClick={() => revoke.mutate("id-1")}>
        revoke
      </button>
      {revoke.isSuccess ? <p>revoke-ok</p> : null}
      {revoke.isError ? <p>revoke-error</p> : null}
    </div>
  );
}

async function seedCache(client: ReturnType<typeof createQueryClient>) {
  server.use(
    http.get("/api/owner/invitations", () =>
      HttpResponse.json({ invitations: [ownerInvitation()] }),
    ),
    http.get("/api/owner/invitations/id-1", () => HttpResponse.json(ownerInvitation())),
    http.get("/api/public/invitations/token-1", () => HttpResponse.json(publicInvitation())),
    http.get("/api/public/invitations/token-1/availability", () =>
      HttpResponse.json({ revision: 1, date: "2026-12-22", durationMinutes: 30, starts: [] }),
    ),
    http.put("/api/owner/invitations/id-1", () =>
      HttpResponse.json(ownerInvitation({ revision: 2 })),
    ),
    http.post("/api/owner/invitations/id-1/revoke", () =>
      HttpResponse.json(ownerInvitation({ status: "revoked", revision: 2 })),
    ),
  );
  await client.prefetchQuery({
    queryKey: queryKeys.invitations,
    queryFn: () => api.listInvitations(),
  });
  await client.prefetchQuery({
    queryKey: queryKeys.invitation("id-1"),
    queryFn: () => api.getInvitation("id-1"),
  });
  await client.prefetchQuery({
    queryKey: queryKeys.publicInvitation("token-1"),
    queryFn: () => api.getPublicInvitation("token-1"),
  });
  await client.prefetchQuery({
    queryKey: queryKeys.availability("token-1", "2026-12-22", 30),
    queryFn: () => api.getPublicAvailability("token-1", "2026-12-22", 30),
  });
}

describe("Invitation cache maintenance (FE-005)", () => {
  it("refreshes the Owner list and invalidates the new detail on create", async () => {
    let created = false;
    server.use(
      http.get("/api/owner/invitations", () =>
        HttpResponse.json({
          invitations: created ? [ownerInvitation({ name: "Новая встреча" })] : [],
        }),
      ),
      http.get("/api/owner/invitations/id-1", () => HttpResponse.json(ownerInvitation())),
      http.post("/api/owner/invitations", () => {
        created = true;
        return HttpResponse.json(ownerInvitation({ name: "Новая встреча" }), { status: 201 });
      }),
    );
    function CreateProbe() {
      const list = useInvitations();
      const create = useCreateInvitation();
      return (
        <>
          <p>{list.data?.invitations[0]?.name ?? (list.isSuccess ? "Список пуст" : "Загрузка")}</p>
          <button type="button" onClick={() => create.mutate(invitationInput())}>
            Создать
          </button>
        </>
      );
    }
    const client = createQueryClient({ retryDelay: 0 });
    await client.prefetchQuery({
      queryKey: queryKeys.invitation("id-1"),
      queryFn: () => api.getInvitation("id-1"),
    });
    renderWithClient(client, <CreateProbe />);
    expect(await screen.findByText("Список пуст")).toBeVisible();
    await userEvent.setup().click(screen.getByRole("button", { name: "Создать" }));
    expect(await screen.findByText("Новая встреча")).toBeVisible();
    expect(client.getQueryState(queryKeys.invitation("id-1"))?.isInvalidated).toBe(true);
  });

  it("invalidates owner list, owner detail, and public metadata and availability on edit", async () => {
    const client = createQueryClient({ retryDelay: 0 });
    await seedCache(client);
    renderWithClient(client, <MutationProbe />);
    await userEvent.setup().click(screen.getByRole("button", { name: "update" }));
    expect(await screen.findByText("update-ok")).toBeDefined();

    await waitFor(() => {
      expect(client.getQueryState(queryKeys.invitations)?.isInvalidated).toBe(true);
      expect(client.getQueryState(queryKeys.invitation("id-1"))?.isInvalidated).toBe(true);
      expect(client.getQueryState(queryKeys.publicInvitation("token-1"))?.isInvalidated).toBe(true);
      expect(
        client.getQueryState(queryKeys.availability("token-1", "2026-12-22", 30))?.isInvalidated,
      ).toBe(true);
    });
  });

  it("invalidates owner queries and removes cached public state on revoke", async () => {
    const client = createQueryClient({ retryDelay: 0 });
    await seedCache(client);
    renderWithClient(client, <MutationProbe />);
    await userEvent.setup().click(screen.getByRole("button", { name: "revoke" }));
    expect(await screen.findByText("revoke-ok")).toBeDefined();

    await waitFor(() => {
      expect(client.getQueryState(queryKeys.invitations)?.isInvalidated).toBe(true);
      expect(client.getQueryState(queryKeys.invitation("id-1"))?.isInvalidated).toBe(true);
      expect(
        client.getQueryCache().find({ queryKey: queryKeys.publicInvitation("token-1") }),
      ).toBeUndefined();
      expect(
        client.getQueryState(queryKeys.availability("token-1", "2026-12-22", 30)),
      ).toBeUndefined();
    });
  });
});
