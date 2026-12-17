import { derived, get, readable } from 'svelte/store'
import { userProfile } from './stores/auth.store'

export type DateFormat = 'nb' | 'iso' | 'en' | 'us'
export type TimeFormat = '24' | '12'
export type TimeStyle = 'date' | 'relative'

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

const tick = readable(new Date(), (set) => {
  const beat = setInterval(() => set(new Date()), 30 * 1000)
  return () => clearInterval(beat)
})

/** The one shared moment a relative time is written against while it shows: a new one every half minute while anything reads it, and whenever the player's preferences change. */
export const clock = derived([tick, userProfile], ([now]) => new Date(now.getTime()))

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

/** The time style the player chose in their settings, the date when they chose none. */
export function getTimeStyle(): TimeStyle {
  return get(userProfile)?.preferences?.time_style ?? 'date'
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

/** How long ago a moment was, in words, while it is under a week old; empty for a moment a week or more old, in the future or no date. */
export function getRelativeText(at: Date | string | number, now: Date = new Date()): string {
  const moment = getMoment(at)
  if (!moment) return ''
  const gone = now.getTime() - moment.getTime()
  const minute = 60 * 1000
  if (gone < 0 || gone >= 7 * 24 * 60 * minute) return ''
  if (gone < minute) return 'just now'
  if (gone < 60 * minute) return getCounted(Math.floor(gone / minute), 'minute')
  const today = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  const yesterday = new Date(today.getFullYear(), today.getMonth(), today.getDate() - 1)
  if (moment >= today) return getCounted(Math.floor(gone / (60 * minute)), 'hour')
  if (moment >= yesterday) return 'yesterday'
  const days = Math.round((today.getTime() - new Date(moment.getFullYear(), moment.getMonth(), moment.getDate()).getTime()) / (24 * 60 * minute))
  return getCounted(days, 'day')
}

function getCounted(amount: number, unit: string): string {
  return `${amount} ${unit}${amount === 1 ? '' : 's'} ago`
}

/** A moment as the player chose to see times: how long ago while it is under a week old when they chose that, else the day and the time. */
export function getWhenText(at: Date | string | number, now: Date = new Date(), style: TimeStyle = getTimeStyle()): string {
  return (style === 'relative' && getRelativeText(at, now)) || getDateTimeText(at)
}

/** The full day and time a relative time stands for, for its tooltip; nothing when the time is already written as the date. */
export function getWhenTitle(at: Date | string | number, now: Date = new Date(), style: TimeStyle = getTimeStyle()): string | undefined {
  return style === 'relative' && getRelativeText(at, now) ? getDateTimeText(at) : undefined
}
