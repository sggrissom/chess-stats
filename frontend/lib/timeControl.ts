export function formatTimeControl(timeControl: string): string {
  const match = timeControl.match(/^(\d+)(?:\+(\d+))?$/);
  if (!match) return timeControl;

  const baseSeconds = Number(match[1]);
  const incrementSeconds = match[2] ? Number(match[2]) : 0;

  if (!Number.isFinite(baseSeconds) || !Number.isFinite(incrementSeconds)) {
    return timeControl;
  }

  const baseLabel = baseSeconds >= 60
    ? Number.isInteger(baseSeconds / 60)
      ? String(baseSeconds / 60)
      : (baseSeconds / 60).toFixed(1).replace(/\.0$/, "")
    : `${baseSeconds}s`;

  return `${baseLabel}+${incrementSeconds}`;
}
