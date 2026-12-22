export type WizardStage = "duration" | "day" | "start" | "details";

export type BookingWizardState = {
  stage: WizardStage;
  durationMinutes?: number;
  date?: string;
  start?: string;
};

export type BookingWizardAction =
  | { type: "selectDuration"; durationMinutes: number }
  | { type: "selectDate"; date: string }
  | { type: "selectStart"; start: string }
  | { type: "back" }
  | { type: "continue" }
  | { type: "clearUnavailableStart" };

export const initialBookingWizardState: BookingWizardState = { stage: "duration" };

const previousStage: Record<WizardStage, WizardStage> = {
  duration: "duration",
  day: "duration",
  start: "day",
  details: "start",
};

const nextStage: Record<WizardStage, WizardStage> = {
  duration: "day",
  day: "start",
  start: "details",
  details: "details",
};

// A stage may only be left forward when every choice it needs exists, so the
// Wisher can never skip duration, day, or start.
export function canContinueBooking(state: BookingWizardState): boolean {
  switch (state.stage) {
    case "duration":
      return state.durationMinutes !== undefined;
    case "day":
      return state.durationMinutes !== undefined && state.date !== undefined;
    case "start":
      return (
        state.durationMinutes !== undefined && state.date !== undefined && state.start !== undefined
      );
    case "details":
      return false;
  }
}

// Pure Variant B reducer: upstream edits clear downstream choices, Back keeps
// everything, and Continue never skips a missing choice.
export function bookingWizardReducer(
  state: BookingWizardState,
  action: BookingWizardAction,
): BookingWizardState {
  switch (action.type) {
    case "selectDuration":
      if (state.durationMinutes === action.durationMinutes) {
        return state;
      }
      return {
        ...state,
        durationMinutes: action.durationMinutes,
        date: undefined,
        start: undefined,
      };
    case "selectDate":
      if (state.date === action.date) {
        return state;
      }
      return { ...state, date: action.date, start: undefined };
    case "selectStart":
      if (state.start === action.start) {
        return state;
      }
      return { ...state, start: action.start };
    case "back":
      return { ...state, stage: previousStage[state.stage] };
    case "continue":
      return canContinueBooking(state) ? { ...state, stage: nextStage[state.stage] } : state;
    case "clearUnavailableStart":
      return {
        ...state,
        stage: state.stage === "details" ? "start" : state.stage,
        start: undefined,
      };
  }
}
