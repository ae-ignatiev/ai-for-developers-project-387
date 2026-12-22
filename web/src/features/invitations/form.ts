import type {
  CreateInvitationInput,
  Format,
  OwnerInvitation,
  UpdateInvitationInput,
} from "../../api/client";

export type InvitationFormState = {
  name: string;
  description: string;
  durations: string[];
  offline: boolean;
  online: boolean;
  defaultOfflineLocation: string;
  ownerPhone: string;
};

export type InvitationFormAction =
  | { type: "setName"; value: string }
  | { type: "setDescription"; value: string }
  | { type: "setDuration"; index: number; value: string }
  | { type: "addDuration" }
  | { type: "removeDuration"; index: number }
  | { type: "setOffline"; checked: boolean }
  | { type: "setOnline"; checked: boolean }
  | { type: "setDefaultOfflineLocation"; value: string }
  | { type: "setOwnerPhone"; value: string };

export const initialInvitationFormState: InvitationFormState = {
  name: "",
  description: "",
  durations: ["30"],
  offline: true,
  online: false,
  defaultOfflineLocation: "",
  ownerPhone: "",
};

export function invitationFormReducer(
  state: InvitationFormState,
  action: InvitationFormAction,
): InvitationFormState {
  switch (action.type) {
    case "setName":
      return { ...state, name: action.value };
    case "setDescription":
      return { ...state, description: action.value };
    case "setDuration":
      return {
        ...state,
        durations: state.durations.map((duration, index) =>
          index === action.index ? action.value : duration,
        ),
      };
    case "addDuration":
      return { ...state, durations: [...state.durations, ""] };
    case "removeDuration":
      return {
        ...state,
        durations: state.durations.filter((_, index) => index !== action.index),
      };
    case "setOffline":
      return {
        ...state,
        offline: action.checked,
        defaultOfflineLocation: action.checked ? state.defaultOfflineLocation : "",
      };
    case "setOnline":
      return {
        ...state,
        online: action.checked,
        ownerPhone: action.checked ? state.ownerPhone : "",
      };
    case "setDefaultOfflineLocation":
      return { ...state, defaultOfflineLocation: action.value };
    case "setOwnerPhone":
      return { ...state, ownerPhone: action.value };
  }
}

function parseDuration(value: string): number {
  const trimmed = value.trim();
  if (!/^-?\d+$/.test(trimmed)) {
    return 0;
  }
  const parsed = Number(trimmed);
  return Number.isSafeInteger(parsed) ? parsed : 0;
}

export function invitationFormStateFrom(invitation: OwnerInvitation): InvitationFormState {
  return {
    name: invitation.name,
    description: invitation.description ?? "",
    durations: invitation.durationsMinutes.map((duration) => String(duration)),
    offline: invitation.formats.includes("offline"),
    online: invitation.formats.includes("online"),
    defaultOfflineLocation: invitation.defaultOfflineLocation ?? "",
    ownerPhone: invitation.ownerPhone ?? "",
  };
}

export function toUpdateInvitationInput(
  state: InvitationFormState,
  expectedRevision: number,
): UpdateInvitationInput {
  return { ...toCreateInvitationInput(state), expectedRevision };
}

export function toCreateInvitationInput(state: InvitationFormState): CreateInvitationInput {
  const formats: Format[] = [];
  if (state.offline) {
    formats.push("offline");
  }
  if (state.online) {
    formats.push("online");
  }
  const input: CreateInvitationInput = {
    name: state.name,
    durationsMinutes: state.durations.map(parseDuration),
    formats,
  };
  if (state.description.trim() !== "") {
    input.description = state.description;
  }
  if (state.offline && state.defaultOfflineLocation.trim() !== "") {
    input.defaultOfflineLocation = state.defaultOfflineLocation;
  }
  if (state.online && state.ownerPhone.trim() !== "") {
    input.ownerPhone = state.ownerPhone;
  }
  return input;
}
