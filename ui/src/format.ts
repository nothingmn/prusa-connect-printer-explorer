// The words and the arithmetic every screen repeats, in one place.
//
// Two screens print "read 2 hours ago" and "3 days", and the grid, the details page and the
// live pane all print a duration. A second copy of any of these is a second answer to the same
// question, so there is one file of them (ui §2: durations, dates, relative times, sizes).
import type { Translate } from '@prusa/connect-ui/i18n';

/** An em dash: what a field the module does not have reads as, never a blank or a zero. */
export const DASH = '—';

const pad = (value: number): string => String(value).padStart(2, '0');

/**
 * A span of seconds as a person reads it: `4h 05m`, `42m`, `<1m`. Seconds never appear in a
 * human label, and an absent value is an em dash rather than a zero (ui §2).
 */
export const durationText = (seconds: number | null | undefined): string => {
	if (seconds === null || seconds === undefined || Number.isNaN(seconds)) return DASH;

	const whole = Math.max(0, Math.round(seconds));
	if (whole < 60) return '<1m';

	if (whole < 3600) return `${Math.round(whole / 60)}m`;

	const hours = Math.floor(whole / 3600);
	const minutes = Math.round((whole % 3600) / 60);

	// A span of `4h 60m` is `5h 00m`; the minutes are rounded before they are padded.
	if (minutes === 60) return `${hours + 1}h 00m`;

	return `${hours}h ${pad(minutes)}m`;
};

/** A moment as `YYYY-MM-DD`, in the reader's own zone. */
export const dateText = (instant: string | null | undefined): string => {
	if (!instant) return DASH;

	const at = new Date(instant);
	if (Number.isNaN(at.getTime())) return DASH;

	return `${at.getFullYear()}-${pad(at.getMonth() + 1)}-${pad(at.getDate())}`;
};

/** A moment as `YYYY-MM-DD HH:MM`, in the reader's own zone. */
export const dateTimeText = (instant: string | null | undefined): string => {
	if (!instant) return DASH;

	const at = new Date(instant);
	if (Number.isNaN(at.getTime())) return DASH;

	return `${dateText(instant)} ${pad(at.getHours())}:${pad(at.getMinutes())}`;
};

/** Only the clock, as `19:52`, for a line that already says which day. */
export const clockText = (instant: string | null | undefined): string => {
	if (!instant) return DASH;

	const at = new Date(instant);
	if (Number.isNaN(at.getTime())) return DASH;

	return `${pad(at.getHours())}:${pad(at.getMinutes())}`;
};

const relative = (then: number, now: number, t: Translate): string => {
	const seconds = Math.max(0, Math.round((now - then) / 1000));

	if (seconds < 60) return t('time.just_now');

	const minutes = Math.round(seconds / 60);
	if (minutes < 60) return t('time.minutes_ago', { count: Math.max(1, minutes) });

	const hours = Math.round(minutes / 60);
	if (hours < 24) return t('time.hours_ago', { count: hours });

	const days = Math.round(hours / 24);
	if (days < 30) return t('time.days_ago', { count: days });

	return t('time.months_ago', { count: Math.round(days / 30) });
};

/**
 * How long ago one instant was, in the words a row carries: "just now", "5 minutes ago",
 * "3 days ago", "2 months ago". An absent or unreadable instant answers an em dash, so a cell
 * says it has nothing rather than inventing a time.
 */
export const agoText = (t: Translate, instant: string | null | undefined, now: number = Date.now()): string => {
	if (!instant) return DASH;

	const then = Date.parse(instant);
	if (Number.isNaN(then)) return DASH;

	return relative(then, now, t);
};

/** How long ago one epoch-millisecond moment was, for a clock this page already reads. */
export const agoFrom = (t: Translate, milliseconds: number | null, now: number = Date.now()): string =>
	milliseconds === null ? DASH : relative(milliseconds, now, t);

/** A size a person reads: `1.4 GiB`, `742 KiB`, `691 MiB`. */
export const sizeText = (bytes: number | null | undefined): string => {
	if (bytes === null || bytes === undefined || Number.isNaN(bytes)) return DASH;

	const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB'];
	let value = Math.max(0, bytes);
	let unit = 0;

	while (value >= 1024 && unit < units.length - 1) {
		value /= 1024;
		unit += 1;
	}

	if (unit === 0) return `${Math.round(value)} B`;

	const rounded = value >= 100 ? Math.round(value) : Math.round(value * 10) / 10;

	return `${rounded} ${units[unit]}`;
};

/** A count with the reader's separators: 1,248. */
export const countText = (value: number): string => new Intl.NumberFormat().format(value);

/** One decimal place without a trailing `.0`: `0.4 mm`, `1 mm`. */
export const mmText = (value: number | null | undefined): string => {
	if (value === null || value === undefined || Number.isNaN(value)) return DASH;

	return `${Math.round(value * 100) / 100} mm`;
};

/** A weight in grams as the slicer wrote it: `3.1 g`. */
export const gramsText = (value: number | null | undefined): string => {
	if (value === null || value === undefined || Number.isNaN(value)) return DASH;

	return `${Math.round(value * 10) / 10} g`;
};

/** How long a download of one size takes at the measured 128 KB/s (FR-87). */
export const costSeconds = (bytes: number): number => Math.round(bytes / (128 * 1024));

/**
 * That download, in words: "about 3 seconds", "about 90 minutes", "about 2 hours". It is the
 * cost line's own phrasing, so it takes the catalogue and not a bare number.
 */
export const costText = (t: Translate, seconds: number): string => {
	const whole = Math.max(1, Math.round(seconds));

	if (whole < 90) return t('slicer.cost.seconds', { count: whole });

	const minutes = Math.round(whole / 60);
	if (minutes < 90) return t('slicer.cost.minutes', { count: minutes });

	return t('slicer.cost.hours', { count: Math.round(minutes / 60) });
};

/** The first `length` characters of a hash, and its last four: `3f9a2b7c…21d4`. */
export const shortHash = (hash: string): string => (hash.length <= 14 ? hash : `${hash.slice(0, 8)}…${hash.slice(-4)}`);

/**
 * A long value cut in the middle rather than at its end, so the part that tells two files apart —
 * the layer height, the material, the printer — survives. The whole value travels in the cell's
 * title (FR-33).
 */
export const middleCut = (value: string, head = 34, tail = 20): string =>
	value.length <= head + tail + 1 ? value : `${value.slice(0, head)}…${value.slice(-tail)}`;

/** Every part of one line that has a value, joined: the identity block's slicer summary. */
export const joinPresent = (parts: (string | null | undefined)[]): string =>
	parts.filter((part): part is string => typeof part === 'string' && part.trim() !== '').join(' · ');
