import { ApiError, isAbortError } from "../../api/client";

const fieldMessages: Record<string, string> = {
  required: "Обязательное поле",
  invalid: "Некорректное значение",
  too_short: "Слишком короткое значение",
  too_long: "Слишком длинное значение",
  duplicate: "Значение повторяется",
  not_allowed: "Поле недоступно для выбранных форматов",
  out_of_range: "Недопустимое значение",
};

export function fieldErrorsFrom(error: unknown): Record<string, string[]> {
  if (!(error instanceof ApiError) || error.status !== 422) {
    return {};
  }
  const result: Record<string, string[]> = {};
  for (const field of error.payload.error.fieldErrors ?? []) {
    const messages = result[field.path] ?? [];
    messages.push(fieldMessages[field.code] ?? "Некорректное значение");
    result[field.path] = messages;
  }
  return result;
}

export function fieldErrorMessage(error: unknown, path: string): string | undefined {
  const messages = fieldErrorsFrom(error)[path];
  if (!messages || messages.length === 0) {
    return undefined;
  }
  return messages.join("; ");
}

export function fieldErrorsForPrefix(error: unknown, prefix: string): string | undefined {
  const errors = fieldErrorsFrom(error);
  const messages = Object.entries(errors)
    .filter(([path]) => path === prefix || path.startsWith(`${prefix}/`))
    .flatMap(([, values]) => values);
  if (messages.length === 0) {
    return undefined;
  }
  return [...new Set(messages)].join("; ");
}

export function invitationErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 422) {
      return "Проверьте правильность заполнения полей.";
    }
    if (error.status === 500) {
      return "Внутренняя ошибка сервера. Попробуйте ещё раз.";
    }
    return "Не удалось сохранить приглашение. Попробуйте ещё раз.";
  }
  if (isAbortError(error)) {
    return "Запрос отменён.";
  }
  return "Не удалось связаться с сервером. Проверьте подключение и попробуйте ещё раз.";
}
