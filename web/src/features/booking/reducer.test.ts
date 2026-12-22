import { expect, it } from "vitest";
import {
  bookingWizardReducer,
  initialBookingWizardState,
  type BookingWizardAction,
} from "./reducer";

it("keeps selections on Back and clears dependent selections when an upstream choice changes", () => {
  const date = "2026-12-21";
  const start = "2026-12-21T09:00:00+03:00";
  const actions: BookingWizardAction[] = [
    { type: "continue" },
    { type: "selectDuration", durationMinutes: 30 },
    { type: "continue" },
    { type: "selectDate", date },
    { type: "continue" },
    { type: "selectStart", start },
    { type: "continue" },
  ];
  const details = actions.reduce(bookingWizardReducer, initialBookingWizardState);
  expect(details).toEqual({ stage: "details", durationMinutes: 30, date, start });

  const startStep = bookingWizardReducer(details, { type: "back" });
  const day = bookingWizardReducer(startStep, { type: "back" });
  expect(day).toEqual({ stage: "day", durationMinutes: 30, date, start });
  expect(bookingWizardReducer(day, { type: "selectDate", date })).toEqual(day);
  const changedDay = bookingWizardReducer(day, { type: "selectDate", date: "2026-12-22" });
  expect(changedDay).toEqual({ stage: "day", durationMinutes: 30, date: "2026-12-22" });
  const duration = bookingWizardReducer(day, { type: "back" });
  expect(bookingWizardReducer(duration, { type: "selectDuration", durationMinutes: 60 })).toEqual({
    stage: "duration",
    durationMinutes: 60,
  });
});
