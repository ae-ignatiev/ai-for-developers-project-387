import "@typespec/http";
import "@typespec/openapi";
import "@typespec/openapi3";

using TypeSpec.Http;
using TypeSpec.OpenAPI;

@service(#{ title: "Регистратура" })
@info(#{ version: "0.0.0" })
@doc("Booking service API contract. Generated from api/main.tsp; DO NOT EDIT the OpenAPI output.")
@server("/", "Same origin as the frontend")
@tagMetadata("Health", #{ description: "Application availability checks" })
@tagMetadata("Owner Schedule", #{ description: "Owner agenda and Calendar" })
@tagMetadata(
  "Owner Invitations",
  #{ description: "Owner-managed secret Invitations" }
)
@tagMetadata(
  "Public Invitations",
  #{ description: "Public Wisher access by secret token" }
)
namespace Registratura;

@doc("Health of the application process, without external dependency checks.")
@example(#{ status: "ok" })
model Health {
  @doc("The application process is responding.")
  @example("ok")
  status: "ok";
}

@doc("Meeting format offered by an Invitation.")
enum Format {
  @doc("An in-person Meeting at a location.")
  offline,

  @doc("A phone Meeting where the Wisher calls the Owner.")
  online,
}

@doc("Lifecycle state of an Invitation.")
enum InvitationStatus {
  @doc("The Invitation can be opened and used for new bookings.")
  active,

  @doc("The Invitation was permanently withdrawn and only shows its revocation.")
  revoked,
}

@doc("Stable machine-readable API error code.")
enum ErrorCode {
  @doc("Malformed request syntax or unsupported path/query value.")
  bad_request,

  @doc("The requested Invitation does not exist.")
  invitation_not_found,

  @doc("No API resource exists at this path.")
  not_found,

  @doc("The HTTP method is not supported for this resource.")
  method_not_allowed,

  @doc("The Invitation revision changed before this write.")
  invitation_stale,

  @doc("The selected start is unavailable or no longer valid.")
  slot_unavailable,

  @doc("The Invitation was permanently revoked.")
  invitation_revoked,

  @doc("The request body exceeds the 64 KiB limit.")
  request_too_large,

  @doc("The request body is not JSON.")
  unsupported_media_type,

  @doc("Semantic request validation failed.")
  validation_failed,

  @doc("An unexpected internal error occurred.")
  internal_error,
}

@doc("Stable machine-readable validation error code for a field.")
enum FieldErrorCode {
  @doc("A required field is missing or blank.")
  required,

  @doc("The field value has an invalid shape or format.")
  invalid,

  @doc("The field value is below its minimum length.")
  too_short,

  @doc("The field value exceeds its maximum length.")
  too_long,

  @doc("The field value repeats an earlier value.")
  duplicate,

  @doc("The field is not allowed for the selected options.")
  not_allowed,

  @doc("The numeric field is outside its allowed range.")
  out_of_range,
}

@doc("One semantic validation violation at a JSON Pointer path.")
@example(#{ path: "/name", code: FieldErrorCode.required })
model FieldError {
  @doc("JSON Pointer to the invalid field; empty string addresses the whole object.")
  @example("/name")
  path: string;

  @doc("Stable validation failure code.")
  @example(FieldErrorCode.required)
  code: FieldErrorCode;
}

@doc("Human-safe error details shared by every declared API error.")
@example(#{
  code: ErrorCode.validation_failed,
  message: "Request validation failed",
  fieldErrors: #[#{ path: "/name", code: FieldErrorCode.required }],
})
model ErrorDetail {
  ...Record<never>;

  @doc("Stable machine-readable error code.")
  @example(ErrorCode.validation_failed)
  code: ErrorCode;

  @doc("Safe generic description for humans; not intended for machine parsing.")
  @example("Request validation failed")
  message: string;

  @doc("Validation details when the error is a semantic validation failure.")
  @example(#[#{ path: "/name", code: FieldErrorCode.required }])
  fieldErrors?: FieldError[];
}

@doc("Common envelope for every declared API error response.")
@example(#{ error: #{ code: ErrorCode.not_found, message: "Not found" } })
model ErrorEnvelope {
  ...Record<never>;

  @doc("Error details without stack traces, tokens, or personal data.")
  @example(#{ code: ErrorCode.not_found, message: "Not found" })
  error: ErrorDetail;
}

alias NoStore = {
  @doc("Responses must not be stored in a cache.")
  @header("Cache-Control")
  cacheControl: "no-store";
};

alias ReadResponse<T> = {
  ...NoStore;
  @body body: T;
};

@doc("HTTP 400 bad request error.")
@error
model BadRequest {
  ...NoStore;

  @doc("HTTP status code.")
  @example(400)
  @statusCode
  statusCode: 400;

  @doc("Safe error envelope.")
  @body
  body: ErrorEnvelope;
}

@doc("HTTP 404 invitation not found error.")
@error
model InvitationNotFound {
  ...NoStore;

  @doc("HTTP status code.")
  @example(404)
  @statusCode
  statusCode: 404;

  @doc("Safe error envelope.")
  @body
  body: ErrorEnvelope;
}

@doc("HTTP 409 stale invitation revision error.")
@error
model InvitationStale {
  ...NoStore;

  @doc("HTTP status code.")
  @example(409)
  @statusCode
  statusCode: 409;

  @doc("Safe error envelope.")
  @body
  body: ErrorEnvelope;
}

@doc("HTTP 410 invitation revoked error.")
@error
model InvitationRevoked {
  ...NoStore;

  @doc("HTTP status code.")
  @example(410)
  @statusCode
  statusCode: 410;

  @doc("Safe error envelope.")
  @body
  body: ErrorEnvelope;
}

@doc("HTTP 413 request body too large error.")
@error
model RequestTooLarge {
  ...NoStore;

  @doc("HTTP status code.")
  @example(413)
  @statusCode
  statusCode: 413;

  @doc("Safe error envelope.")
  @body
  body: ErrorEnvelope;
}

@doc("HTTP 415 unsupported media type error.")
@error
model UnsupportedMediaType {
  ...NoStore;

  @doc("HTTP status code.")
  @example(415)
  @statusCode
  statusCode: 415;

  @doc("Safe error envelope.")
  @body
  body: ErrorEnvelope;
}

@doc("HTTP 422 semantic validation error.")
@error
model ValidationFailed {
  ...NoStore;

  @doc("HTTP status code.")
  @example(422)
  @statusCode
  statusCode: 422;

  @doc("Safe error envelope.")
  @body
  body: ErrorEnvelope;
}

@doc("HTTP 500 internal error.")
@error
model InternalError {
  ...NoStore;

  @doc("HTTP status code.")
  @example(500)
  @statusCode
  statusCode: 500;

  @doc("Safe error envelope.")
  @body
  body: ErrorEnvelope;
}

@doc("Mutable Invitation parameters supplied by the Owner on create.")
@example(#{
  name: "Подбор времени",
  description: "Короткое описание",
  durationsMinutes: #[30, 60],
  formats: #[Format.offline, Format.online],
  defaultOfflineLocation: "Офис",
  ownerPhone: "+79991234567",
})
model CreateInvitationInput {
  @doc("Internal Owner-facing name, trimmed single-line text of 1 to 100 Unicode code points.")
  @example("Подбор времени")
  name: string;

  @doc("Optional public multiline description of up to 250 Unicode code points.")
  @example("Короткое описание")
  description?: string;

  @doc("Nonempty unique positive fixed durations that are multiples of the start grid.")
  @example(#[30, 60])
  durationsMinutes: int32[];

  @doc("Nonempty subset of supported formats; exactly one or both formats.")
  @example(#[Format.offline, Format.online])
  formats: Format[];

  @doc("Optional default offline location; allowed only when offline format is offered.")
  @example("Офис")
  defaultOfflineLocation?: string;

  @doc("Canonical E.164 Owner phone; required only when online format is offered.")
  @example("+79991234567")
  ownerPhone?: string;
}

@doc("Mutable Invitation parameters supplied by the Owner on edit, fully replacing the previous values.")
@example(#{
  expectedRevision: 3,
  name: "Подбор времени",
  description: "Короткое описание",
  durationsMinutes: #[30, 60],
  formats: #[Format.offline, Format.online],
  defaultOfflineLocation: "Офис",
  ownerPhone: "+79991234567",
})
model UpdateInvitationInput {
  @doc("Revision the Owner last saw; must match the stored revision for the edit to apply.")
  @example(3)
  expectedRevision: int32;

  ...CreateInvitationInput;
}

@doc("Owner-visible Invitation including internal identity and audit timestamps.")
@example(#{
  id: "AAAAAAAAAAAAAAAAAAAAAA",
  status: InvitationStatus.active,
  revision: 1,
  publicPath: "/i/BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB",
  name: "Подбор времени",
  description: "Короткое описание",
  durationsMinutes: #[30, 60],
  formats: #[Format.offline, Format.online],
  defaultOfflineLocation: "Офис",
  ownerPhone: "+79991234567",
  createdAt: utcDateTime.fromISO("2026-12-19T10:00:00Z"),
  updatedAt: utcDateTime.fromISO("2026-12-19T10:00:00Z"),
})
model OwnerInvitation {
  @doc("Opaque internal Invitation identifier.")
  @example("AAAAAAAAAAAAAAAAAAAAAA")
  id: string;

  @doc("Current lifecycle state.")
  @example(InvitationStatus.active)
  status: InvitationStatus;

  @doc("Monotonic Invitation revision starting at 1.")
  @example(1)
  revision: int32;

  @doc("Relative public path formed from the secret token.")
  @example("/i/BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB")
  publicPath: string;

  @doc("Internal Owner-facing name.")
  @example("Подбор времени")
  name: string;

  @doc("Optional public multiline description.")
  @example("Короткое описание")
  description?: string;

  @doc("Offered fixed durations in ascending order.")
  @example(#[30, 60])
  durationsMinutes: int32[];

  @doc("Offered formats in canonical offline/online order.")
  @example(#[Format.offline, Format.online])
  formats: Format[];

  @doc("Optional default offline location when offline is offered.")
  @example("Офис")
  defaultOfflineLocation?: string;

  @doc("Owner phone when online is offered.")
  @example("+79991234567")
  ownerPhone?: string;

  @doc("Creation instant in UTC.")
  @example(utcDateTime.fromISO("2026-12-19T10:00:00Z"))
  createdAt: utcDateTime;

  @doc("Last modification instant in UTC.")
  @example(utcDateTime.fromISO("2026-12-19T10:00:00Z"))
  updatedAt: utcDateTime;

  @doc("Revocation instant in UTC; omitted while active.")
  @example(utcDateTime.fromISO("2026-12-20T10:00:00Z"))
  revokedAt?: utcDateTime;
}

@doc("Owner Invitation collection.")
@example(#{ invitations: #[] })
model InvitationList {
  @doc("All active and revoked Invitations, newest first then by id.")
  @example(#[])
  invitations: OwnerInvitation[];
}

@doc("Inclusive Owner-local booking date window.")
@example(#{
  startDate: plainDate.fromISO("2026-12-19"),
  endDate: plainDate.fromISO("2027-01-01"),
})
model BookingWindow {
  @doc("First bookable Owner-local date.")
  @example(plainDate.fromISO("2026-12-19"))
  startDate: plainDate;

  @doc("Last bookable Owner-local date, inclusive.")
  @example(plainDate.fromISO("2027-01-01"))
  endDate: plainDate;
}

@doc("Public Invitation details exposed to a Wisher by secret token.")
@example(#{
  revision: 1,
  description: "Короткое описание",
  durationsMinutes: #[30, 60],
  formats: #[Format.offline, Format.online],
  defaultOfflineLocation: "Офис",
  ownerPhone: "+79991234567",
  ownerTimeZone: "Europe/Moscow",
  bookingWindow: #{
    startDate: plainDate.fromISO("2026-12-19"),
    endDate: plainDate.fromISO("2027-01-01"),
  },
  startGridMinutes: 15,
})
model PublicInvitation {
  ...Record<never>;

  @doc("Current Invitation revision.")
  @example(1)
  revision: int32;

  @doc("Optional public multiline description.")
  @example("Короткое описание")
  description?: string;

  @doc("Offered fixed durations in ascending order.")
  @example(#[30, 60])
  durationsMinutes: int32[];

  @doc("Offered formats in canonical offline/online order.")
  @example(#[Format.offline, Format.online])
  formats: Format[];

  @doc("Optional default offline location when offline is offered.")
  @example("Офис")
  defaultOfflineLocation?: string;

  @doc("Owner phone when online is offered.")
  @example("+79991234567")
  ownerPhone?: string;

  @doc("Owner IANA timezone for interpreting booking dates and times.")
  @example("Europe/Moscow")
  ownerTimeZone: string;

  @doc("Inclusive Owner-local booking date window.")
  @example(#{
    startDate: plainDate.fromISO("2026-12-19"),
    endDate: plainDate.fromISO("2027-01-01"),
  })
  bookingWindow: BookingWindow;

  @doc("Start grid step in minutes.")
  @example(15)
  startGridMinutes: int32;
}

@route("/api/healthz")
@get
@summary("Check that the application is running")
@doc("Returns the health of the running application; no external dependencies are checked.")
@tag("Health")
@opExample(#{ returnType: #{ status: "ok" } })
op health(): Health;

@route("/api/owner/invitations")
@post
@summary("Create an Invitation")
@doc("Creates an active Invitation with revision 1 and a new secret token.")
@tag("Owner Invitations")
@opExample(#{
  parameters: #{
    body: #{
      name: "Подбор времени",
      description: "Короткое описание",
      durationsMinutes: #[30, 60],
      formats: #[Format.offline, Format.online],
      defaultOfflineLocation: "Офис",
      ownerPhone: "+79991234567",
    },
  },
  returnType: #{
    cacheControl: "no-store",
    statusCode: 201,
    body: #{
      id: "AAAAAAAAAAAAAAAAAAAAAA",
      status: InvitationStatus.active,
      revision: 1,
      publicPath: "/i/BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB",
      name: "Подбор времени",
      description: "Короткое описание",
      durationsMinutes: #[30, 60],
      formats: #[Format.offline, Format.online],
      defaultOfflineLocation: "Офис",
      ownerPhone: "+79991234567",
      createdAt: utcDateTime.fromISO("2026-12-19T10:00:00Z"),
      updatedAt: utcDateTime.fromISO("2026-12-19T10:00:00Z"),
    },
  },
})
op createInvitation(
  @doc("Invitation parameters to store.")
  @body
  body: CreateInvitationInput,
):
  | {
      ...NoStore;

      @doc("Created Invitation.")
      @statusCode
      statusCode: 201;

      @doc("Created Owner Invitation.")
      @body
      body: OwnerInvitation;
    }
  | BadRequest
  | RequestTooLarge
  | UnsupportedMediaType
  | ValidationFailed
  | InternalError;

@doc("An offline Meeting snapshot visible to the Owner.")
model OwnerOfflineMeeting {
  ...OfflineMeetingConfirmation;

  @doc("Opaque identifier of the Invitation used to book this Meeting.")
  @example("BBBBBBBBBBBBBBBBBBBBBB")
  invitationId: string;
}

@doc("A phone Meeting snapshot visible to the Owner.")
model OwnerOnlineMeeting {
  ...Record<never>;
  ...PhoneMeetingSnapshot;

  @doc("Opaque identifier of the Invitation used to book this Meeting.")
  @example("BBBBBBBBBBBBBBBBBBBBBB")
  invitationId: string;
}

@doc("The Owner's Meeting snapshot for the booked format.")
@example(#{
  id: "AAAAAAAAAAAAAAAAAAAAAA",
  invitationId: "BBBBBBBBBBBBBBBBBBBBBB",
  start: offsetDateTime.fromISO("2026-12-22T09:00:00+03:00"),
  end: offsetDateTime.fromISO("2026-12-22T09:30:00+03:00"),
  durationMinutes: 30,
  title: "Обсуждение",
  wisherName: "Анна",
  format: "online",
  ownerPhone: "+79991234567",
  wisherPhone: "+79990000001",
})
@discriminated(#{ envelope: "none", discriminatorPropertyName: "format" })
union OwnerMeeting {
  offline: OwnerOfflineMeeting,
  online: OwnerOnlineMeeting,
}

@doc("Current date and Meetings in the Owner's agenda.")
@example(#{
  ownerTimeZone: "Europe/Moscow",
  currentDate: plainDate.fromISO("2026-12-22"),
  meetings: #[],
})
model Dashboard {
  @doc("Owner IANA time zone for interpreting Meeting dates and times.")
  @example("Europe/Moscow")
  ownerTimeZone: string;

  @doc("Current date in the Owner time zone.")
  @example(plainDate.fromISO("2026-12-22"))
  currentDate: plainDate;

  @doc("Meetings starting on the current Owner-local date, sorted by start instant then id.")
  @example(#[])
  meetings: OwnerMeeting[];
}

@doc("Current date and upcoming Meetings in the Owner's booking window.")
@example(#{
  ownerTimeZone: "Europe/Moscow",
  currentDate: plainDate.fromISO("2026-12-22"),
  meetings: #[],
})
model UpcomingMeetings {
  @doc("Owner IANA time zone for interpreting Meeting dates and times.")
  @example("Europe/Moscow")
  ownerTimeZone: string;

  @doc("Current date in the Owner time zone.")
  @example(plainDate.fromISO("2026-12-22"))
  currentDate: plainDate;

  @doc("Meetings starting on an Owner-local date in the effective upcoming interval, sorted by start instant then id.")
  @example(#[])
  meetings: OwnerMeeting[];
}

@doc("A calendar month in canonical YYYY-MM form, with year from 0001 to 9999.")
@pattern("^[0-9]{4}-(0[1-9]|1[0-2])$")
scalar CalendarMonth extends string;

@doc("Meetings in the requested Calendar month.")
@example(#{
  ownerTimeZone: "Europe/Moscow",
  currentDate: plainDate.fromISO("2026-12-22"),
  month: "2027-01",
  meetings: #[],
})
model Calendar {
  @doc("Owner IANA time zone for interpreting Meeting dates and times.")
  @example("Europe/Moscow")
  ownerTimeZone: string;

  @doc("Current date in the Owner time zone.")
  @example(plainDate.fromISO("2026-12-22"))
  currentDate: plainDate;

  @doc("Selected Owner-local month, independent of the public booking window.")
  @example("2027-01")
  month: CalendarMonth;

  @doc("Meetings with an Owner-local start date in the selected month, sorted by start instant then id.")
  @example(#[])
  meetings: OwnerMeeting[];
}

@route("/api/owner/dashboard")
@get
@summary("Read the Owner's agenda for today")
@doc("Returns Meetings starting on today's date in the Owner time zone.")
@tag("Owner Schedule")
@opExample(#{
  returnType: #{
    cacheControl: "no-store",
    body: #{
      ownerTimeZone: "Europe/Moscow",
      currentDate: plainDate.fromISO("2026-12-22"),
      meetings: #[],
    },
  },
})
op getDashboard(): ReadResponse<Dashboard> | InternalError;

@route("/api/owner/upcoming-meetings")
@get
@summary("Read the Owner's upcoming Meetings")
@doc("Returns Meetings starting from tomorrow through the last day of the current booking window in the Owner time zone, optionally narrowed by inclusive Owner-local dates and limited by the configured upcoming limit.")
@tag("Owner Schedule")
@opExample(#{
  parameters: #{
    from: plainDate.fromISO("2026-12-23"),
    to: plainDate.fromISO("2026-12-31"),
  },
  returnType: #{
    cacheControl: "no-store",
    body: #{
      ownerTimeZone: "Europe/Moscow",
      currentDate: plainDate.fromISO("2026-12-22"),
      meetings: #[],
    },
  },
})
op getUpcomingMeetings(
  @doc("Optional first included Owner-local date; defaults to tomorrow in the Owner time zone.")
  @example(plainDate.fromISO("2026-12-23"))
  @query
  from?: plainDate,

  @doc("Optional last included Owner-local date; defaults to the last day of the current booking window.")
  @example(plainDate.fromISO("2026-12-31"))
  @query
  to?: plainDate,
):
  | ReadResponse<UpcomingMeetings>
  | BadRequest
  | ValidationFailed
  | InternalError;

@route("/api/owner/calendar")
@get
@summary("Read the Owner's Calendar for a month")
@doc("Returns Meetings grouped by their Owner-local start month. Any valid month is allowed; defaults to the current Owner-local month.")
@tag("Owner Schedule")
@opExample(#{
  parameters: #{ month: "2027-01" },
  returnType: #{
    cacheControl: "no-store",
    body: #{
      ownerTimeZone: "Europe/Moscow",
      currentDate: plainDate.fromISO("2026-12-22"),
      month: "2027-01",
      meetings: #[],
    },
  },
})
op getCalendar(
  @doc("Requested month; omit for the current Owner-local month.")
  @example("2027-01")
  @query
  month?: CalendarMonth,
): ReadResponse<Calendar> | BadRequest | InternalError;

@route("/api/owner/invitations")
@get
@summary("List Invitations")
@doc("Returns all active and revoked Invitations ordered by createdAt descending then id.")
@tag("Owner Invitations")
@opExample(#{
  returnType: #{ cacheControl: "no-store", body: #{ invitations: #[] } },
})
op listInvitations(): ReadResponse<InvitationList> | InternalError;

@route("/api/owner/invitations/{invitationId}")
@get
@summary("Read one Invitation")
@doc("Returns one Invitation by internal identifier, including revoked state.")
@tag("Owner Invitations")
@opExample(#{
  parameters: #{ invitationId: "AAAAAAAAAAAAAAAAAAAAAA" },
  returnType: #{
    cacheControl: "no-store",
    body: #{
      id: "AAAAAAAAAAAAAAAAAAAAAA",
      status: InvitationStatus.active,
      revision: 1,
      publicPath: "/i/BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB",
      name: "Подбор времени",
      durationsMinutes: #[30],
      formats: #[Format.offline],
      createdAt: utcDateTime.fromISO("2026-12-19T10:00:00Z"),
      updatedAt: utcDateTime.fromISO("2026-12-19T10:00:00Z"),
    },
  },
})
op getInvitation(
  @doc("Opaque internal Invitation identifier.")
  @example("AAAAAAAAAAAAAAAAAAAAAA")
  @path
  invitationId: string,
): ReadResponse<OwnerInvitation> | InvitationNotFound | InternalError;

@route("/api/owner/invitations/{invitationId}")
@put
@summary("Edit an Invitation")
@doc("Fully replaces the mutable parameters when expectedRevision matches; the token and public link stay unchanged and the revision increments, including for a no-op save.")
@tag("Owner Invitations")
@opExample(#{
  parameters: #{
    invitationId: "AAAAAAAAAAAAAAAAAAAAAA",
    body: #{
      expectedRevision: 3,
      name: "Подбор времени",
      durationsMinutes: #[30, 60],
      formats: #[Format.offline],
    },
  },
  returnType: #{
    cacheControl: "no-store",
    statusCode: 200,
    body: #{
      id: "AAAAAAAAAAAAAAAAAAAAAA",
      status: InvitationStatus.active,
      revision: 4,
      publicPath: "/i/BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB",
      name: "Подбор времени",
      durationsMinutes: #[30, 60],
      formats: #[Format.offline],
      createdAt: utcDateTime.fromISO("2026-12-19T10:00:00Z"),
      updatedAt: utcDateTime.fromISO("2026-12-20T10:00:00Z"),
    },
  },
})
op updateInvitation(
  @doc("Opaque internal Invitation identifier.")
  @example("AAAAAAAAAAAAAAAAAAAAAA")
  @path
  invitationId: string,

  @doc("Full replacement parameters, including the last seen revision.")
  @body
  body: UpdateInvitationInput,
):
  | {
      ...NoStore;

      @doc("Edited Invitation.")
      @statusCode
      statusCode: 200;

      @doc("Edited Owner Invitation with the incremented revision.")
      @body
      body: OwnerInvitation;
    }
  | BadRequest
  | InvitationNotFound
  | InvitationStale
  | InvitationRevoked
  | RequestTooLarge
  | UnsupportedMediaType
  | ValidationFailed
  | InternalError;

@route("/api/owner/invitations/{invitationId}/revoke")
@post
@summary("Revoke an Invitation")
@doc("Permanently revokes an active Invitation; repeating the call keeps the original revocation. The request must carry an empty body.")
@tag("Owner Invitations")
@opExample(#{
  parameters: #{ invitationId: "AAAAAAAAAAAAAAAAAAAAAA" },
  returnType: #{
    cacheControl: "no-store",
    statusCode: 200,
    body: #{
      id: "AAAAAAAAAAAAAAAAAAAAAA",
      status: InvitationStatus.revoked,
      revision: 2,
      publicPath: "/i/BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB",
      name: "Подбор времени",
      durationsMinutes: #[30],
      formats: #[Format.offline],
      createdAt: utcDateTime.fromISO("2026-12-19T10:00:00Z"),
      updatedAt: utcDateTime.fromISO("2026-12-20T10:00:00Z"),
      revokedAt: utcDateTime.fromISO("2026-12-20T10:00:00Z"),
    },
  },
})
op revokeInvitation(
  @doc("Opaque internal Invitation identifier.")
  @example("AAAAAAAAAAAAAAAAAAAAAA")
  @path
  invitationId: string,
):
  | {
      ...NoStore;

      @doc("Revoked Invitation; an already revoked Invitation returns its existing state unchanged.")
      @statusCode
      statusCode: 200;

      @doc("Revoked Owner Invitation.")
      @body
      body: OwnerInvitation;
    }
  | BadRequest
  | InvitationNotFound
  | RequestTooLarge
  | InternalError;

@doc("Read-only Meeting snapshots for one Invitation.")
@example(#{ meetings: #[] })
model InvitationHistory {
  @doc("All Meetings booked through the Invitation, sorted by start instant then id.")
  @example(#[])
  meetings: OwnerMeeting[];
}

@route("/api/owner/invitations/{invitationId}/meetings")
@get
@summary("Read Invitation Meeting history")
@doc("Returns immutable past and future Meeting snapshots for an active or revoked Invitation.")
@tag("Owner Invitations")
@opExample(#{
  parameters: #{ invitationId: "AAAAAAAAAAAAAAAAAAAAAA" },
  returnType: #{ cacheControl: "no-store", body: #{ meetings: #[] } },
})
op getInvitationHistory(
  @doc("Opaque internal Invitation identifier.")
  @example("AAAAAAAAAAAAAAAAAAAAAA")
  @path
  invitationId: string,
): ReadResponse<InvitationHistory> | InvitationNotFound | InternalError;

@route("/api/public/invitations/{token}")
@get
@summary("Read public Invitation details")
@doc("Returns public parameters for an active Invitation, or its missing/revoked state.")
@tag("Public Invitations")
@opExample(#{
  parameters: #{ token: "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB" },
  returnType: #{
    cacheControl: "no-store",
    body: #{
      revision: 1,
      durationsMinutes: #[30],
      formats: #[Format.offline],
      ownerTimeZone: "Europe/Moscow",
      bookingWindow: #{
        startDate: plainDate.fromISO("2026-12-19"),
        endDate: plainDate.fromISO("2027-01-01"),
      },
      startGridMinutes: 15,
    },
  },
})
op getPublicInvitation(
  @doc("Secret Invitation token.")
  @example("BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB")
  @path
  token: string,
):
  | ReadResponse<PublicInvitation>
  | InvitationNotFound
  | InvitationRevoked
  | InternalError;

@doc("Free public starts for one Owner-local date and one offered duration.")
@example(#{
  revision: 1,
  date: plainDate.fromISO("2026-12-22"),
  durationMinutes: 60,
  starts: #[offsetDateTime.fromISO("2026-12-22T09:00:00+03:00")],
})
model PublicAvailability {
  ...Record<never>;

  @doc("Invitation revision the starts were computed for.")
  @example(1)
  revision: int32;

  @doc("Requested Owner-local booking date.")
  @example(plainDate.fromISO("2026-12-22"))
  date: plainDate;

  @doc("Requested offered duration in minutes.")
  @example(60)
  durationMinutes: int32;

  @doc("Free public starts in the Owner time zone, ascending; empty when no start is free.")
  @example(#[offsetDateTime.fromISO("2026-12-22T09:00:00+03:00")])
  starts: offsetDateTime[];
}

@route("/api/public/invitations/{token}/availability")
@get
@summary("Read free starts for a date and duration")
@doc("Returns only free public starts for an active Invitation; unavailable candidates are omitted without reasons.")
@tag("Public Invitations")
@opExample(#{
  parameters: #{
    token: "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB",
    date: plainDate.fromISO("2026-12-22"),
    durationMinutes: 60,
  },
  returnType: #{
    cacheControl: "no-store",
    body: #{
      revision: 1,
      date: plainDate.fromISO("2026-12-22"),
      durationMinutes: 60,
      starts: #[offsetDateTime.fromISO("2026-12-22T09:00:00+03:00")],
    },
  },
})
op getPublicAvailability(
  @doc("Secret Invitation token.")
  @example("BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB")
  @path
  token: string,

  @doc("Owner-local booking date to list free starts for.")
  @example(plainDate.fromISO("2026-12-22"))
  @query
  date: plainDate,

  @doc("Offered Meeting duration in minutes.")
  @example(60)
  @query
  durationMinutes: int32,
):
  | ReadResponse<PublicAvailability>
  | BadRequest
  | InvitationNotFound
  | InvitationRevoked
  | ValidationFailed
  | InternalError;

alias MeetingCreateFields = {
  @doc("Invitation revision used to select the booking parameters.")
  @example(1)
  expectedRevision: int32;

  @doc("Selected instant with an explicit RFC 3339 offset.")
  @example(offsetDateTime.fromISO("2026-12-22T09:00:00+03:00"))
  start: offsetDateTime;

  @doc("Selected fixed duration in elapsed minutes.")
  @example(30)
  durationMinutes: int32;

  @doc("Required single-line Meeting title of up to 100 Unicode code points.")
  @example("Обсуждение")
  title: string;

  @doc("Required single-line Wisher name of up to 100 Unicode code points.")
  @example("Анна")
  wisherName: string;

  @doc("Optional multiline comment of up to 1000 Unicode code points.")
  @example("Буду у входа")
  comment?: string;
};

@doc("Fields a Wisher supplies to book an offline Meeting.")
@example(#{
  expectedRevision: 1,
  start: offsetDateTime.fromISO("2026-12-22T09:00:00+03:00"),
  durationMinutes: 30,
  title: "Обсуждение",
  wisherName: "Анна",
  format: "offline",
  location: "Кафе",
})
model OfflineMeetingCreateInput {
  ...Record<never>;
  ...MeetingCreateFields;

  @doc("One in-person Meeting.")
  @example("offline")
  format: "offline";

  @doc("Final location chosen by the Wisher, within the configured length limit.")
  @example("Кафе")
  location: string;
}

@doc("Fields a Wisher supplies to book a phone Meeting.")
@example(#{
  expectedRevision: 1,
  start: offsetDateTime.fromISO("2026-12-22T09:00:00+03:00"),
  durationMinutes: 30,
  title: "Обсуждение",
  wisherName: "Анна",
  format: "online",
  wisherPhone: "+79990000001",
})
model OnlineMeetingCreateInput {
  ...Record<never>;
  ...MeetingCreateFields;

  @doc("One phone Meeting.")
  @example("online")
  format: "online";

  @doc("Canonical E.164 Wisher phone after trimming outer whitespace, used as a backup contact.")
  @example("+79990000001")
  wisherPhone: string;
}

@doc("Booking details for exactly one Meeting format.")
@example(#{
  expectedRevision: 1,
  start: offsetDateTime.fromISO("2026-12-22T09:00:00+03:00"),
  durationMinutes: 30,
  title: "Обсуждение",
  wisherName: "Анна",
  format: "online",
  wisherPhone: "+79990000001",
})
@discriminated(#{ envelope: "none", discriminatorPropertyName: "format" })
union MeetingCreateInput {
  offline: OfflineMeetingCreateInput,
  online: OnlineMeetingCreateInput,
}

alias MeetingConfirmationFields = {
  @doc("Opaque Meeting identifier.")
  @example("AAAAAAAAAAAAAAAAAAAAAA")
  id: string;

  @doc("Booked start in the Owner time zone.")
  @example(offsetDateTime.fromISO("2026-12-22T09:00:00+03:00"))
  start: offsetDateTime;

  @doc("End computed by the server, in the Owner time zone.")
  @example(offsetDateTime.fromISO("2026-12-22T09:30:00+03:00"))
  end: offsetDateTime;

  @doc("Booked duration in elapsed minutes.")
  @example(30)
  durationMinutes: int32;

  @doc("Saved Meeting title.")
  @example("Обсуждение")
  title: string;

  @doc("Saved Wisher name.")
  @example("Анна")
  wisherName: string;

  @doc("Saved optional comment.")
  @example("Буду у входа")
  comment?: string;
};

@doc("One-time confirmation of an offline Meeting. The id is not a public retrieval key.")
@example(#{
  id: "AAAAAAAAAAAAAAAAAAAAAA",
  start: offsetDateTime.fromISO("2026-12-22T09:00:00+03:00"),
  end: offsetDateTime.fromISO("2026-12-22T09:30:00+03:00"),
  durationMinutes: 30,
  title: "Обсуждение",
  wisherName: "Анна",
  format: "offline",
  location: "Кафе",
})
model OfflineMeetingConfirmation {
  ...Record<never>;
  ...MeetingConfirmationFields;

  @doc("One in-person Meeting.")
  @example("offline")
  format: "offline";

  @doc("Saved snapshot of the final location.")
  @example("Кафе")
  location: string;
}

alias PhoneMeetingSnapshot = {
  ...MeetingConfirmationFields;

  @doc("One phone Meeting.")
  @example("online")
  format: "online";

  @doc("Saved snapshot of the canonical E.164 Owner phone.")
  @pattern("^\\+[1-9][0-9]{7,14}$")
  @example("+79991234567")
  ownerPhone: string;

  @doc("Saved snapshot of the canonical E.164 Wisher phone.")
  @pattern("^\\+[1-9][0-9]{7,14}$")
  @example("+79990000001")
  wisherPhone: string;
};

@doc("One-time confirmation of a phone Meeting. The id is not a public retrieval key.")
@example(#{
  id: "AAAAAAAAAAAAAAAAAAAAAA",
  start: offsetDateTime.fromISO("2026-12-22T09:00:00+03:00"),
  end: offsetDateTime.fromISO("2026-12-22T09:30:00+03:00"),
  durationMinutes: 30,
  title: "Обсуждение",
  wisherName: "Анна",
  format: "online",
  ownerPhone: "+79991234567",
  wisherPhone: "+79990000001",
  phoneInstruction: "wisher_calls_owner",
})
model OnlineMeetingConfirmation {
  ...Record<never>;
  ...PhoneMeetingSnapshot;

  @doc("The Wisher calls the Owner at the booked time. Neither the Owner nor the service initiates the call.")
  @example("wisher_calls_owner")
  phoneInstruction: "wisher_calls_owner";
}

@doc("Direct one-time confirmation with the snapshot for the selected Meeting format.")
@example(#{
  id: "AAAAAAAAAAAAAAAAAAAAAA",
  start: offsetDateTime.fromISO("2026-12-22T09:00:00+03:00"),
  end: offsetDateTime.fromISO("2026-12-22T09:30:00+03:00"),
  durationMinutes: 30,
  title: "Обсуждение",
  wisherName: "Анна",
  format: "online",
  ownerPhone: "+79991234567",
  wisherPhone: "+79990000001",
  phoneInstruction: "wisher_calls_owner",
})
@discriminated(#{ envelope: "none", discriminatorPropertyName: "format" })
union MeetingConfirmation {
  offline: OfflineMeetingConfirmation,
  online: OnlineMeetingConfirmation,
}

@doc("HTTP 409: invitation_stale when the revision changed, or slot_unavailable when the selected start is no longer valid.")
@error
model MeetingConflict {
  ...NoStore;

  @doc("HTTP status code.")
  @example(409)
  @statusCode
  statusCode: 409;

  @doc("Safe error envelope without busy Meeting details.")
  @body
  body: ErrorEnvelope;
}

@route("/api/public/invitations/{token}/meetings")
@post
@summary("Book a Meeting")
@doc("Atomically checks the Invitation revision and availability, creates the Meeting, and returns a one-time confirmation. A repeat does not replay the confirmation.")
@tag("Public Invitations")
op createMeeting(
  @doc("Secret Invitation token.")
  @example("BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB")
  @path
  token: string,

  @doc("Booking details and the revision used to select the start.")
  @body
  body: MeetingCreateInput,
):
  | {
      ...NoStore;

      @doc("Meeting created.")
      @statusCode
      statusCode: 201;

      @doc("One-time confirmation.")
      @body
      body: MeetingConfirmation;
    }
  | BadRequest
  | InvitationNotFound
  | MeetingConflict
  | InvitationRevoked
  | RequestTooLarge
  | UnsupportedMediaType
  | ValidationFailed
  | InternalError;
