import { afterEach, describe, expect, it } from 'vitest'
import { userProfile } from './stores/auth.store'
import type { Profile } from './api/types'
import { getDateText, getDateTimeText, getRelativeText, getTimeText, getWeeklyCounts, getWhenText, getWhenTitle } from './dates'

const at = new Date(2026, 11, 16, 14, 5)

function setPreferences(preferences: Partial<Profile['preferences']>) {
  userProfile.set({ preferences } as Profile)
}

afterEach(() => userProfile.set(null))

describe('a date', () => {
  it('is Norwegian when the player chose nothing', () => {
    expect(getDateText(at)).toBe('16.12.2026')
  })

  it('is written in each format the settings offer', () => {
    expect(getDateText(at, 'nb')).toBe('16.12.2026')
    expect(getDateText(at, 'iso')).toBe('2026-12-16')
    expect(getDateText(at, 'en')).toBe('16 Dec 2026')
    expect(getDateText(at, 'us')).toBe('12/16/2026')
  })

  it('follows the format the player saved', () => {
    setPreferences({ date_format: 'iso' })
    expect(getDateText(at)).toBe('2026-12-16')
  })

  it('pads a one digit day and month the Norwegian way', () => {
    expect(getDateText(new Date(2026, 0, 5), 'nb')).toBe('05.01.2026')
  })

  it('is empty for a moment that is no date', () => {
    expect(getDateText('not a date')).toBe('')
  })
})

describe('a time', () => {
  it('is 24-hour when the player chose nothing', () => {
    expect(getTimeText(at)).toBe('14:05')
  })

  it('is 12-hour when the player saved it so', () => {
    setPreferences({ time_format: '12' })
    expect(getTimeText(at)).toBe('2:05 PM')
  })

  it('writes midnight as 00 on the 24-hour clock', () => {
    expect(getTimeText(new Date(2026, 11, 16, 0, 7), '24')).toBe('00:07')
  })
})

describe('a date and a time', () => {
  it('joins the day and the time in the player formats', () => {
    expect(getDateTimeText(at)).toBe('16.12.2026 14:05')
    setPreferences({ date_format: 'us', time_format: '12' })
    expect(getDateTimeText(at)).toBe('12/16/2026 2:05 PM')
  })

  it('reads a stored timestamp', () => {
    expect(getDateTimeText(at.toISOString(), 'iso', '24')).toBe('2026-12-16 14:05')
  })
})

describe('the weekly counts behind a spark line', () => {
  const now = new Date(2026, 11, 16, 12, 0)
  const daysBack = (days: number) => new Date(now.getTime() - days * 24 * 60 * 60 * 1000)

  it('counts each moment in its week, the oldest week first', () => {
    expect(getWeeklyCounts([daysBack(1), daysBack(2), daysBack(8), daysBack(20)], 4, now)).toEqual([0, 1, 1, 2])
  })

  it('leaves out a moment older than the weeks, in the future or no date at all', () => {
    expect(getWeeklyCounts([daysBack(40), daysBack(-3), 'not a date'], 4, now)).toEqual([0, 0, 0, 0])
  })
})

describe('a time written as how long ago', () => {
  const now = new Date(2026, 11, 16, 14, 5)
  const back = (ms: number) => new Date(now.getTime() - ms)
  const minute = 60 * 1000

  it('is just now under a minute', () => {
    expect(getRelativeText(back(59 * 1000), now)).toBe('just now')
  })

  it('counts minutes from the first minute', () => {
    expect(getRelativeText(back(minute), now)).toBe('1 minute ago')
    expect(getRelativeText(back(59 * minute), now)).toBe('59 minutes ago')
  })

  it('counts hours from the first hour while the moment is today', () => {
    expect(getRelativeText(back(60 * minute), now)).toBe('1 hour ago')
    expect(getRelativeText(new Date(2026, 11, 16, 0, 1), now)).toBe('14 hours ago')
  })

  it('says yesterday for any moment on the calendar day before, however few hours back', () => {
    expect(getRelativeText(new Date(2026, 11, 15, 23, 0), now)).toBe('yesterday')
    expect(getRelativeText(new Date(2026, 11, 15, 0, 0), now)).toBe('yesterday')
  })

  it('counts calendar days from the day before yesterday', () => {
    expect(getRelativeText(new Date(2026, 11, 14, 23, 59), now)).toBe('2 days ago')
    expect(getRelativeText(back((6 * 24 + 23) * 60 * minute), now)).toBe('7 days ago')
  })

  it('writes the date and time once the moment is a week old', () => {
    expect(getRelativeText(back(7 * 24 * 60 * minute), now)).toBe('')
    expect(getWhenText(back(7 * 24 * 60 * minute), now, 'relative')).toBe('09.12.2026 14:05')
  })

  it('writes the date and time for a moment in the future and nothing for no date', () => {
    expect(getWhenText(new Date(2026, 11, 17, 9, 0), now, 'relative')).toBe('17.12.2026 09:00')
    expect(getWhenText('not a date', now, 'relative')).toBe('')
  })

  it('always writes the date and time in the date style', () => {
    expect(getWhenText(back(minute), now, 'date')).toBe('16.12.2026 14:04')
  })

  it('follows the time style the player saved and carries the full date in the title', () => {
    setPreferences({ time_style: 'relative' })
    expect(getWhenText(back(2 * minute), now)).toBe('2 minutes ago')
    expect(getWhenTitle(back(2 * minute), now)).toBe('16.12.2026 14:03')
    setPreferences({ time_style: 'date' })
    expect(getWhenTitle(back(2 * minute), now)).toBeUndefined()
  })
})
