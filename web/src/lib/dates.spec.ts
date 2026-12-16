import { afterEach, describe, expect, it } from 'vitest'
import { userProfile } from './stores/auth.store'
import type { Profile } from './api/types'
import { getDateText, getDateTimeText, getTimeText, getWeeklyCounts } from './dates'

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
