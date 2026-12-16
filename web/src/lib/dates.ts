import { get } from 'svelte/store'
import { userProfile } from './stores/auth.store'

export type DateFormat = 'nb' | 'iso' | 'en' | 'us'
export type TimeFormat = '24' | '12'

export const DATE_FORMATS: { value: DateFormat; label: string }[] = [
  { value: 'nb', label: 'Norwegian' },
  { value: 'iso', label: 'ISO' },
  { value: 'en', label: 'English' },
  { value: 'us', label: 'US' }
]

export const TIME_FORMATS: { value: TimeFormat; label: string }[] = [
  { value: '24', label: '24-hour' },
  { value: '12', label: '12-hour' }
]

const DATES: Record<Exclude<DateFormat, 'iso'>, Intl.DateTimeFormat> = {
  nb: new Intl.DateTimeFormat('nb-NO', { day: '2-digit', month: '2-digit', year: 'numeric' }),
  en: new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'short', year: 'numeric' }),
  us: new Intl.DateTimeFormat('en-US', { month: '2-digit', day: '2-digit', year: 'numeric' })
}

const TIMES: Record<TimeFormat, Intl.DateTimeFormat> = {
  '24': new Intl.DateTimeFormat('nb-NO', { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }),
  '12': new Intl.DateTimeFormat('en-US', { hour: 'numeric', minute: '2-digit', hour12: true })
}

function getMoment(at: Date | string | number): Date | null {
  const moment = at instanceof Date ? at : new Date(at)
  return Number.isNaN(moment.getTime()) ? null : moment
}

/** The date format the player chose in their settings, Norwegian when they chose none. */
export function getDateFormat(): DateFormat {
  return get(userProfile)?.preferences?.date_format ?? 'nb'
}

/** The time format the player chose in their settings, 24-hour when they chose none. */
export function getTimeFormat(): TimeFormat {
  return get(userProfile)?.preferences?.time_format ?? '24'
}

/** The day of a moment, written in the given format or the player's own; empty for a moment that is no date. */
export function getDateText(at: Date | string | number, format: DateFormat = getDateFormat()): string {
  const moment = getMoment(at)
  if (!moment) return ''
  if (format !== 'iso') return DATES[format].format(moment)
  const pad = (value: number) => String(value).padStart(2, '0')
  return `${moment.getFullYear()}-${pad(moment.getMonth() + 1)}-${pad(moment.getDate())}`
}

/** The time of day of a moment, written in the given format or the player's own; empty for a moment that is no date. */
export function getTimeText(at: Date | string | number, format: TimeFormat = getTimeFormat()): string {
  const moment = getMoment(at)
  return moment ? TIMES[format].format(moment) : ''
}

/** The day and the time of a moment, each in the given format or the player's own; empty for a moment that is no date. */
export function getDateTimeText(
  at: Date | string | number,
  dates: DateFormat = getDateFormat(),
  times: TimeFormat = getTimeFormat()
): string {
  const moment = getMoment(at)
  return moment ? `${getDateText(moment, dates)} ${getTimeText(moment, times)}` : ''
}

/** How many of the moments fell in each of the last weeks, oldest week first, the last week ending now; a moment that is no date or falls outside is left out. */
export function getWeeklyCounts(moments: (Date | string | number)[], weeks: number, now: Date = new Date()): number[] {
  const counts = new Array<number>(weeks).fill(0)
  const week = 7 * 24 * 60 * 60 * 1000
  for (const at of moments) {
    const moment = getMoment(at)
    if (!moment) continue
    const back = Math.floor((now.getTime() - moment.getTime()) / week)
    if (back >= 0 && back < weeks) counts[weeks - 1 - back] += 1
  }
  return counts
}
