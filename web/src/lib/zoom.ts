/** The wheel delta that steps the zoom once, as a button press does: a factor of 1.4 on a picture that fills the stage. */
export const ZOOM_STEP = 240

const FILLED = Math.log(1.4) / ZOOM_STEP
const LEAST_COVER = 0.2

/** The factor a wheel or pinch delta zooms by, gentler the less of the stage the picture covers at its fit zoom. */
export function getZoomFactor(delta: number, cover: number): number {
  const reach = Math.min(Math.max(cover, LEAST_COVER), 1)
  const held = Math.min(Math.max(delta, -ZOOM_STEP), ZOOM_STEP)
  return Math.exp(-held * FILLED * reach)
}
