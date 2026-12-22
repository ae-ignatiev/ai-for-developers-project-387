import type {
  CreateInvitationInput,
  ErrorEnvelope,
  OwnerInvitation,
  PublicInvitation,
} from "../api/client";

export function ownerInvitation(overrides: Partial<OwnerInvitation> = {}): OwnerInvitation {
  return {
    id: "id-1",
    status: "active",
    revision: 1,
    publicPath: "/i/token-1",
    name: "Подбор времени",
    description: "Короткое описание",
    durationsMinutes: [30, 60],
    formats: ["offline", "online"],
    defaultOfflineLocation: "Офис",
    ownerPhone: "+79991234567",
    createdAt: "2026-12-19T10:00:00Z",
    updatedAt: "2026-12-19T10:00:00Z",
    ...overrides,
  };
}

export function publicInvitation(overrides: Partial<PublicInvitation> = {}): PublicInvitation {
  return {
    revision: 1,
    description: "Короткое описание",
    durationsMinutes: [30, 60],
    formats: ["offline", "online"],
    defaultOfflineLocation: "Офис",
    ownerPhone: "+79991234567",
    ownerTimeZone: "Europe/Moscow",
    bookingWindow: { startDate: "2026-12-19", endDate: "2027-01-01" },
    startGridMinutes: 15,
    ...overrides,
  };
}

export function invitationInput(
  overrides: Partial<CreateInvitationInput> = {},
): CreateInvitationInput {
  return {
    name: "Подбор времени",
    description: "Короткое описание",
    durationsMinutes: [30, 60],
    formats: ["offline", "online"],
    defaultOfflineLocation: "Офис",
    ownerPhone: "+79991234567",
    ...overrides,
  };
}

export function errorEnvelope(
  code: ErrorEnvelope["error"]["code"],
  message = "Ошибка",
  fieldErrors?: NonNullable<ErrorEnvelope["error"]["fieldErrors"]>,
): ErrorEnvelope {
  return {
    error: {
      code,
      message,
      ...(fieldErrors ? { fieldErrors } : {}),
    },
  };
}
