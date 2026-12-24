import type { Platform, PlaythroughStatus } from "../../domains/game/models.ts";

export interface StatusView {
    label: string;
    icon: string;
    severity: string;
}

export const STATUS_VIEWS: Record<PlaythroughStatus, StatusView> = {
    completed: { label: "Completed", icon: "pi pi-check", severity: "success" },
    replayed: { label: "Replayed", icon: "pi pi-replay", severity: "info" },
    paused: { label: "Paused", icon: "pi pi-pause", severity: "warn" },
    dropped: { label: "Dropped", icon: "pi pi-times", severity: "danger" },
};

export const PLATFORM_LABELS: Record<Platform, string> = { pc: "PC", ps: "PlayStation" };

const DAY = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeZone: "UTC" });
const DAYS_PER_MONTH = 30.44;
const MONTHS_PER_YEAR = 12;

// The date has no time, so it is shown in UTC. Else it can move by a day.
export function formatDay(date: string): string {
    return DAY.format(new Date(date));
}

export function countLabel(count: number, unit: string): string {
    return `${count.toLocaleString()} ${unit}${count === 1 ? "" : "s"}`;
}

export function formatGap(days: number): string {
    const months = Math.round(days / DAYS_PER_MONTH);
    if (months < 1) return countLabel(days, "day");
    if (months < MONTHS_PER_YEAR) return countLabel(months, "month");

    const rest = months % MONTHS_PER_YEAR;
    const years = countLabel(Math.floor(months / MONTHS_PER_YEAR), "year");
    return rest === 0 ? years : `${years} ${countLabel(rest, "month")}`;
}
