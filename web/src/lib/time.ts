export function instantLabel(instant: string) {
  return `${instant.slice(0, 10)} ${instant.slice(11, 16)} (UTC${instant.endsWith("Z") ? "+00:00" : instant.slice(-6)})`;
}
