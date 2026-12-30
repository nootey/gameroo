import type { Platform, PlaythroughStatus } from "../../domains/game/models.ts";

export interface StatusView {
    label: string;
    icon: string;
    severity: string;
}

export interface Option<T> {
    label: string;
    value: T;
}

export const STATUS_VIEWS: Record<PlaythroughStatus, StatusView> = {
    completed: { label: "Completed", icon: "pi pi-check", severity: "success" },
    replayed: { label: "Replayed", icon: "pi pi-replay", severity: "info" },
    paused: { label: "Paused", icon: "pi pi-pause", severity: "warn" },
    dropped: { label: "Dropped", icon: "pi pi-times", severity: "danger" },
};

export const PLATFORM_LABELS: Record<Platform, string> = { pc: "PC", ps: "PlayStation" };

export const STATUS_OPTIONS = toOptions<PlaythroughStatus>(
    Object.entries(STATUS_VIEWS).map(([value, view]) => [value as PlaythroughStatus, view.label]),
);
export const DEMO_STATUS_OPTIONS = STATUS_OPTIONS.filter(
    (option) => option.value === "completed" || option.value === "dropped",
);
export const PLATFORM_OPTIONS = toOptions<Platform>(Object.entries(PLATFORM_LABELS) as [Platform, string][]);
// One option covers all its decimals: 8 is 8.0 to 8.9.
export const SCORE_OPTIONS = [10, 9, 8, 7, 6, 5, 4, 3, 2, 1];

const DAY = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeZone: "UTC" });
const DAYS_PER_MONTH = 30.44;
const MONTHS_PER_YEAR = 12;

export function toOptions<T>(entries: [T, string][]): Option<T>[] {
    return entries.map(([value, label]) => ({ value, label }));
}

// A date picker works in local time, so these two do the same.
export function parseDay(day: string): Date {
    const [year, month, date] = day.split("-").map(Number);
    return new Date(year, month - 1, date);
}

export function toDay(date: Date): string {
    const year = String(date.getFullYear()).padStart(4, "0");
    const month = String(date.getMonth() + 1).padStart(2, "0");
    return `${year}-${month}-${String(date.getDate()).padStart(2, "0")}`;
}

// The date has no time, so it is shown in UTC. Else it can move by a day.
export function formatDay(date: string): string {
    return DAY.format(new Date(date));
}

export function countLabel(count: number, unit: string): string {
    return `${count.toLocaleString()} ${unit}${count === 1 ? "" : "s"}`;
}

export function formatScore(score: number | null): string {
    return score === null ? "–" : score.toFixed(1);
}

export function formatGap(days: number): string {
    const months = Math.round(days / DAYS_PER_MONTH);
    if (months < 1) return countLabel(days, "day");
    if (months < MONTHS_PER_YEAR) return countLabel(months, "month");

    const rest = months % MONTHS_PER_YEAR;
    const years = countLabel(Math.floor(months / MONTHS_PER_YEAR), "year");
    return rest === 0 ? years : `${years} ${countLabel(rest, "month")}`;
}
