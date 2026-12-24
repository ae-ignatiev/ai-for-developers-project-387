import createClient from "openapi-fetch";
import type { components, paths } from "../api.generated";

export type CreateInvitationInput = components["schemas"]["CreateInvitationInput"];
export type UpdateInvitationInput = components["schemas"]["UpdateInvitationInput"];
export type ErrorEnvelope = components["schemas"]["ErrorEnvelope"];
export type Format = components["schemas"]["Format"];
export type InvitationList = components["schemas"]["InvitationList"];
export type InvitationHistory = components["schemas"]["InvitationHistory"];
export type OwnerInvitation = components["schemas"]["OwnerInvitation"];
export type PublicInvitation = components["schemas"]["PublicInvitation"];
export type PublicAvailability = components["schemas"]["PublicAvailability"];
export type MeetingCreateInput = components["schemas"]["MeetingCreateInput"];
export type MeetingConfirmation = components["schemas"]["MeetingConfirmation"];
export type Dashboard = components["schemas"]["Dashboard"];
export type UpcomingMeetings = components["schemas"]["UpcomingMeetings"];
export type Calendar = components["schemas"]["Calendar"];
export type OwnerMeeting = components["schemas"]["OwnerMeeting"];

export class ApiError extends Error {
  readonly status: number;
  readonly payload: ErrorEnvelope;

  constructor(status: number, payload: ErrorEnvelope) {
    super(payload.error.message);
    this.name = "ApiError";
    this.status = status;
    this.payload = payload;
  }
}

export class NetworkError extends Error {
  constructor(options?: ErrorOptions) {
    super("Не удалось связаться с сервером", options);
    this.name = "NetworkError";
  }
}

export function isAbortError(error: unknown): boolean {
  return error instanceof Error && error.name === "AbortError";
}

export function isUncertainMutationError(error: unknown): boolean {
  return !(error instanceof ApiError) || error.status >= 500;
}

function fallbackEnvelope(status: number): ErrorEnvelope {
  return {
    error: {
      code: "internal_error",
      message: `HTTP ${status}`,
    },
  };
}

function isErrorEnvelope(value: unknown): value is ErrorEnvelope {
  if (typeof value !== "object" || value === null || !("error" in value)) {
    return false;
  }
  const detail = value.error;
  return (
    typeof detail === "object" &&
    detail !== null &&
    "code" in detail &&
    typeof detail.code === "string" &&
    "message" in detail &&
    typeof detail.message === "string"
  );
}

type RequestOptions = {
  signal?: AbortSignal;
};

type TransportResult<T> = {
  data?: T;
  error?: unknown;
  response: Response;
};

async function unwrap<T>(request: Promise<TransportResult<T>>): Promise<T> {
  let result: TransportResult<T>;
  try {
    result = await request;
  } catch (error) {
    if (isAbortError(error)) {
      throw error;
    }
    throw new NetworkError({ cause: error });
  }

  if (!result.response.ok || result.error !== undefined) {
    const payload = isErrorEnvelope(result.error)
      ? result.error
      : fallbackEnvelope(result.response.status);
    throw new ApiError(result.response.status, payload);
  }
  if (result.data === undefined) {
    throw new NetworkError();
  }
  return result.data;
}

const baseUrl = typeof window === "undefined" ? "" : window.location.origin;
const client = createClient<paths>({
  baseUrl,
  fetch: (request) => globalThis.fetch(request),
});

export const api = {
  health(options?: RequestOptions): Promise<components["schemas"]["Health"]> {
    return unwrap(client.GET("/api/healthz", options));
  },

  getDashboard(options?: RequestOptions): Promise<Dashboard> {
    return unwrap(client.GET("/api/owner/dashboard", options));
  },

  getUpcomingMeetings(
    options: RequestOptions & { from?: string; to?: string } = {},
  ): Promise<UpcomingMeetings> {
    const { from, to, signal } = options;
    return unwrap(
      client.GET("/api/owner/upcoming-meetings", {
        signal,
        params: { query: { from, to } },
      }),
    );
  },

  getCalendar(month?: string, options?: RequestOptions): Promise<Calendar> {
    return unwrap(client.GET("/api/owner/calendar", { ...options, params: { query: { month } } }));
  },

  listInvitations(options?: RequestOptions): Promise<InvitationList> {
    return unwrap(client.GET("/api/owner/invitations", options));
  },

  createInvitation(
    input: CreateInvitationInput,
    options?: RequestOptions,
  ): Promise<OwnerInvitation> {
    return unwrap(client.POST("/api/owner/invitations", { ...options, body: input }));
  },

  getInvitation(invitationId: string, options?: RequestOptions): Promise<OwnerInvitation> {
    return unwrap(
      client.GET("/api/owner/invitations/{invitationId}", {
        ...options,
        params: { path: { invitationId } },
      }),
    );
  },

  getInvitationHistory(invitationId: string, options?: RequestOptions): Promise<InvitationHistory> {
    return unwrap(
      client.GET("/api/owner/invitations/{invitationId}/meetings", {
        ...options,
        params: { path: { invitationId } },
      }),
    );
  },

  updateInvitation(
    invitationId: string,
    input: UpdateInvitationInput,
    options?: RequestOptions,
  ): Promise<OwnerInvitation> {
    return unwrap(
      client.PUT("/api/owner/invitations/{invitationId}", {
        ...options,
        params: { path: { invitationId } },
        body: input,
      }),
    );
  },

  revokeInvitation(invitationId: string, options?: RequestOptions): Promise<OwnerInvitation> {
    return unwrap(
      client.POST("/api/owner/invitations/{invitationId}/revoke", {
        ...options,
        params: { path: { invitationId } },
      }),
    );
  },

  getPublicInvitation(token: string, options?: RequestOptions): Promise<PublicInvitation> {
    return unwrap(
      client.GET("/api/public/invitations/{token}", {
        ...options,
        params: { path: { token } },
      }),
    );
  },

  getPublicAvailability(
    token: string,
    date: string,
    durationMinutes: number,
    options?: RequestOptions,
  ): Promise<PublicAvailability> {
    return unwrap(
      client.GET("/api/public/invitations/{token}/availability", {
        ...options,
        params: { path: { token }, query: { date, durationMinutes } },
      }),
    );
  },

  createMeeting(token: string, input: MeetingCreateInput): Promise<MeetingConfirmation> {
    return unwrap(
      client.POST("/api/public/invitations/{token}/meetings", {
        params: { path: { token } },
        body: input,
      }),
    );
  },
};
