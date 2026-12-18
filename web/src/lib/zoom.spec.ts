import { describe, expect, it } from 'vitest'
import { getZoomFactor, ZOOM_STEP } from './zoom'

describe('the zoom factor of a wheel or a pinch', () => {
  it('steps a picture that fills the stage by 1.4 and a quarter of it more gently', () => {
    expect(getZoomFactor(-ZOOM_STEP, 1)).toBeCloseTo(1.4, 5)
    expect(getZoomFactor(ZOOM_STEP, 1)).toBeCloseTo(1 / 1.4, 5)
    expect(getZoomFactor(-ZOOM_STEP, 0.25)).toBeCloseTo(Math.pow(1.4, 0.25), 5)
    expect(getZoomFactor(-100, 1)).toBeLessThan(getZoomFactor(-ZOOM_STEP, 1))
  })

  it('never stalls on a tiny picture, never leaps on a huge delta, and holds still on none', () => {
    expect(getZoomFactor(-ZOOM_STEP, 0.01)).toBeCloseTo(Math.pow(1.4, 0.2), 5)
    expect(getZoomFactor(-10 * ZOOM_STEP, 1)).toBeCloseTo(1.4, 5)
    expect(getZoomFactor(0, 0.5)).toBe(1)
    expect(getZoomFactor(-4, 1) * getZoomFactor(4, 1)).toBeCloseTo(1, 10)
  })
})
