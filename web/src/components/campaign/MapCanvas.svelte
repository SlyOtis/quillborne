<script lang="ts">
  import { getFileUrl } from '$lib/api'
  import type { CampaignMap, MapAreaFields, MapAreaShape, MapMark, MapMarker } from '$lib/api/types'
  import { onDestroy, untrack, type Snippet } from 'svelte'
  import { putQuery, query } from '$lib/navigation'
  import { getZoomFactor, ZOOM_STEP } from '$lib/zoom'
  import MapIcon from './MapIcon.svelte'
  import Card from '$components/ui/Card.svelte'
  import StoredImage from '$components/ui/StoredImage.svelte'
  import Glyph from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Drawer from '$components/ui/Drawer.svelte'
  import Button from '$components/ui/Button.svelte'

  const {
    map,
    canEdit = false,
    addressed = false,
    inline = false,
    placing = null,
    onPlace,
    onEdit,
    edits = false,
    focus = null,
    marks = [],
    shaping = null,
    onShape,
    onArea,
    onDescend,
    lookup,
    onOpen,
    controls
  }: {
    /** The map being drawn, with its layers and markers. */
    map: CampaignMap
    /** Turns clicking into placing and shows markers the players cannot see. */
    canEdit?: boolean
    /** Reads the zoom and the centre from the address on load and writes them back as the view moves, so a link opens the same view. */
    addressed?: boolean
    /** Drawn inside a page: the zoom bar shows only while the map is hovered or holds focus. */
    inline?: boolean
    /** The marker kind the next click places, or null to pan only. */
    placing?: MapMarker['kind'] | null
    /** Receives the relative coordinates of a placing click. */
    onPlace?: (x: number, y: number) => void
    /** Opens the pin editor on a marker; given, the pin's detail carries its edit act. */
    onEdit?: (marker: MapMarker) => void
    /** Pressing a pin opens its editor rather than its detail, while the tools stand open or edit mode is on. */
    edits?: boolean
    /** A marker to bring to the middle of the view and show its card, as the legend picks it. */
    focus?: string | null
    /** The areas drawn over the picture, each as its shape. */
    marks?: MapMark[]
    /** The area shape the next presses draw, or null to pan only. */
    shaping?: MapAreaShape | null
    /** Receives a drawn shape: two points for a rect, an oval or a circle (its centre, then its edge), three or more for a free one. */
    onShape?: (shape: MapAreaShape, points: [number, number][]) => void
    /** Receives a pressed area. */
    onArea?: (mark: MapMark) => void
    /** Receives a linked marker the viewer zoomed past, to open the map it stands for. */
    onDescend?: (marker: MapMarker) => void
    /** Answers what a pin stands for, drawn in the card that opens on hover. */
    lookup?: (marker: MapMarker) => { name: string; note: string; body: string; image?: string; href?: string } | null
    /** Follows a marker to the record or page it stands for, from its detail. */
    onOpen?: (marker: MapMarker) => void
    /** The host's glyph controls, drawn at the end of the bar after the zoom. */
    controls?: Snippet
  } = $props()

  let hovered = $state<string | null>(null)
  let detailId = $state<string | null>(untrack(() => (addressed ? new URLSearchParams(location.search).get('detail') : null)))
  const detail = $derived(map.markers.find((marker) => marker.id === detailId) ?? null)
  const told = $derived(detail ? lookup?.(detail) ?? null : null)

  function openDetail(marker: MapMarker) {
    hovered = null
    detailId = marker.id
    if (addressed) putQuery({ detail: marker.id })
  }

  function closeDetail() {
    detailId = null
    if (addressed) putQuery({ detail: null })
  }
  let sheet = $state<HTMLCanvasElement>()
  let inked = $state(0)

  const SQUARE = 1.524
  const LINE = 16
  const asked = untrack(() => (addressed ? new URLSearchParams(location.search) : null))
  const askedX = Number(asked?.get('x') ?? NaN)
  const askedY = Number(asked?.get('y') ?? NaN)

  let zoom = $state(untrack(() => clampZoom(Number(asked?.get('zoom')) || map.min_zoom)))
  let aim = $state<{ x: number; y: number } | null>(
    Number.isFinite(askedX) && Number.isFinite(askedY) ? { x: hold(askedX), y: hold(askedY) } : null
  )
  let drawn = $state(untrack(() => map.id))
  let vw = $state(0)
  let vh = $state(0)
  let panX = $state(0)
  let panY = $state(0)
  let dragging = $state(false)
  let moved = $state(false)
  let viewport = $state<HTMLDivElement>()

  let lastX = 0
  let lastY = 0
  let held = false

  const lit = $derived(
    [...map.layers]
      .filter((entry) => zoom >= entry.min_zoom && zoom <= entry.max_zoom)
      .sort((a, b) => a.min_zoom - b.min_zoom)
  )

  const whole = $derived(lit.filter((entry) => entry.width === undefined))
  const areas = $derived(lit.filter((entry) => entry.width !== undefined))

  const layer = $derived(whole[whole.length - 1] ?? null)
  const image = $derived(layer?.image_url ?? map.image_url)

  const sheets = new Map<string, HTMLImageElement>()

  const picture = $derived.by(() => {
    void inked
    const base = sheets.get(image)
    if (!base?.naturalWidth || !vw || !vh) return { left: 0, top: 0, width: vw, height: vh }
    const fit = Math.min(vw / base.naturalWidth, vh / base.naturalHeight)
    const width = base.naturalWidth * fit
    const height = base.naturalHeight * fit
    return { left: (vw - width) / 2, top: (vh - height) / 2, width, height }
  })

  async function fetchSheet(address: string) {
    if (!address || sheets.has(address)) return
    const url = await getFileUrl(address).catch(() => '')
    if (!url) return
    const picture = new Image()
    picture.src = url
    await picture.decode().catch(() => undefined)
    sheets.set(address, picture)
    inked += 1
  }

  function paint() {
    const ground = sheet?.getContext('2d')
    if (!sheet || !ground || vw === 0 || vh === 0) return

    const grain = window.devicePixelRatio || 1
    sheet.width = Math.round(vw * grain)
    sheet.height = Math.round(vh * grain)

    ground.setTransform(grain, 0, 0, grain, 0, 0)
    ground.clearRect(0, 0, vw, vh)
    ground.imageSmoothingEnabled = true
    ground.imageSmoothingQuality = 'high'

    ground.translate(vw / 2 + panX, vh / 2 + panY)
    ground.scale(zoom, zoom)
    ground.translate(-vw / 2, -vh / 2)

    const base = sheets.get(image)
    if (base?.naturalWidth) ground.drawImage(base, picture.left, picture.top, picture.width, picture.height)

    for (const area of areas) {
      const over = sheets.get(area.image_url)
      if (!over?.naturalWidth) continue
      ground.drawImage(
        over,
        picture.left + (area.x ?? 0) * picture.width,
        picture.top + (area.y ?? 0) * picture.height,
        (area.width ?? 1) * picture.width,
        (area.height ?? 1) * picture.height
      )
    }
  }

  const markers = $derived(
    map.markers.filter(
      (marker) =>
        (canEdit || marker.is_visible) && zoom >= marker.min_zoom && zoom <= marker.max_zoom
    )
  )

  const shown = $derived(markers.find((marker) => marker.id === hovered) ?? null)

  function screen(marker: MapMarker) {
    return {
      x: vw / 2 + (picture.left + marker.x * picture.width - vw / 2) * zoom + panX,
      y: vh / 2 + (picture.top + marker.y * picture.height - vh / 2) * zoom + panY
    }
  }

  const gate = $derived(
    map.markers.find(
      (marker) =>
        marker.link_map_id && (canEdit || marker.is_visible) && zoom > marker.max_zoom
    ) ?? null
  )

  $effect(() => {
    if (map.id !== drawn) {
      drawn = map.id
      zoom = map.min_zoom
      panX = 0
      panY = 0
      aim = null
      return
    }
    if (gate) onDescend?.(gate)
  })

  function hold(value: number): number {
    return Math.min(Math.max(value, 0), 1)
  }

  const frame = $derived({
    left: picture.width ? hold((vw / 2 - (vw / 2 + panX) / zoom - picture.left) / picture.width) : 0,
    right: picture.width ? hold((vw / 2 + (vw / 2 - panX) / zoom - picture.left) / picture.width) : 1,
    top: picture.height ? hold((vh / 2 - (vh / 2 + panY) / zoom - picture.top) / picture.height) : 0,
    bottom: picture.height ? hold((vh / 2 + (vh / 2 - panY) / zoom - picture.top) / picture.height) : 1
  })

  const centre = $derived({ x: (frame.left + frame.right) / 2, y: (frame.top + frame.bottom) / 2 })

  const windowInset = $derived(
    `${frame.top * 100}% ${(1 - frame.right) * 100}% ${(1 - frame.bottom) * 100}% ${frame.left * 100}%`
  )

  const share = $derived(map.max_zoom > map.min_zoom ? Math.log(zoom / map.min_zoom) / Math.log(map.max_zoom / map.min_zoom) : 0)

  const cover = $derived(vw && vh ? (picture.width * picture.height) / (vw * vh) : 1)

  const traced = $derived(
    map.plan?.levels.find((level) => level.reference?.calibrated && level.reference.url === image)?.reference ?? null
  )

  const natural = $derived.by(() => {
    void inked
    return sheets.get(image)?.naturalWidth ?? 0
  })

  const scale = $derived.by(() => {
    if (!picture.width) return null
    if (map.unit_per_px > 0 && natural) return { per: (map.unit_per_px * natural) / picture.width, unit: map.unit || 'units' }
    if (traced) return { per: (traced.metresPerPixel * traced.widthPx) / picture.width / 0.3048, unit: 'ft' }
    return null
  })

  const gridOn = $derived($query.get('grid') !== 'off')
  const measuring = $derived($query.get('ruler') === map.id)
  let ruler = $state<{ x: number; y: number }[]>([])

  const grid = $derived.by(() => {
    if (!gridOn) return null
    const base = scale && map.grid > 0 ? map.grid / scale.per : scale && scale.unit === 'ft' ? 5 / scale.per : picture.width / 24
    let cell = base * zoom
    if (!(cell > 0)) return null
    while (cell < 8) cell *= 5
    return {
      cell,
      x: vw / 2 + (picture.left - vw / 2) * zoom + panX,
      y: vh / 2 + (picture.top - vh / 2) * zoom + panY
    }
  })

  function spot(point: { x: number; y: number }) {
    return {
      x: vw / 2 + (picture.left + point.x * picture.width - vw / 2) * zoom + panX,
      y: vh / 2 + (picture.top + point.y * picture.height - vh / 2) * zoom + panY
    }
  }

  const measure = $derived.by(() => {
    if (ruler.length < 2) return null
    const [a, b] = ruler
    const run = Math.hypot((b.x - a.x) * picture.width, (b.y - a.y) * picture.height)
    const cellBase = grid ? grid.cell / zoom : 0
    const told = scale ? `${(run * scale.per).toFixed(1)} ${scale.unit}` : cellBase ? `${(run / cellBase).toFixed(1)} squares` : ''
    return { from: spot(a), to: spot(b), told }
  })

  $effect(() => {
    if (!measuring) ruler = []
  })

  let sketch = $state<{ x: number; y: number }[]>([])
  let reach = $state<{ x: number; y: number } | null>(null)

  $effect(() => {
    if (!shaping) untrack(() => (sketch = []))
  })

  type Outline =
    | { form: 'rect'; x: number; y: number; width: number; height: number }
    | { form: 'ellipse'; cx: number; cy: number; rx: number; ry: number }
    | { form: 'polygon'; points: string }
    | { form: 'line'; points: string }

  function outline(shape: MapAreaShape, points: { x: number; y: number }[], open = false): Outline | null {
    const at = points.map(spot)
    if (shape === 'free') {
      if (at.length < 2) return null
      const joined = at.map((one) => `${one.x},${one.y}`).join(' ')
      return open ? { form: 'line', points: joined } : { form: 'polygon', points: joined }
    }
    if (at.length < 2) return null
    const [a, b] = at
    if (shape === 'circle') {
      const r = Math.hypot(b.x - a.x, b.y - a.y)
      return { form: 'ellipse', cx: a.x, cy: a.y, rx: r, ry: r }
    }
    if (shape === 'oval') return { form: 'ellipse', cx: (a.x + b.x) / 2, cy: (a.y + b.y) / 2, rx: Math.abs(b.x - a.x) / 2, ry: Math.abs(b.y - a.y) / 2 }
    return { form: 'rect', x: Math.min(a.x, b.x), y: Math.min(a.y, b.y), width: Math.abs(b.x - a.x), height: Math.abs(b.y - a.y) }
  }

  function getAreaOutline(fields: MapAreaFields): Outline | null {
    return outline(fields.shape, fields.points.map(([x, y]) => ({ x, y })))
  }

  const drafted = $derived(shaping ? outline(shaping, reach ? [...sketch, reach] : sketch, shaping === 'free') : null)

  function shapeAt(point: { x: number; y: number }) {
    if (!shaping) return
    const pairs = (list: { x: number; y: number }[]) => list.map((one) => [one.x, one.y] as [number, number])
    if (shaping !== 'free') {
      if (sketch.length === 0) sketch = [point]
      else {
        onShape?.(shaping, pairs([sketch[0], point]))
        sketch = []
      }
      return
    }
    const near = (a: { x: number; y: number }, b: { x: number; y: number }) => {
      const sa = spot(a)
      const sb = spot(b)
      return Math.hypot(sa.x - sb.x, sa.y - sb.y) < 10
    }
    if (sketch.length >= 3 && near(point, sketch[0])) {
      onShape?.('free', pairs(sketch))
      sketch = []
      return
    }
    if (sketch.length > 0 && near(point, sketch[sketch.length - 1])) return
    sketch = [...sketch, point]
  }

  function onCatcherMove(event: PointerEvent) {
    reach = shaping && sketch.length > 0 ? where(event) : null
  }

  function onCatcherKey(event: KeyboardEvent) {
    if (event.key === 'Escape') sketch = []
    if (event.key === 'Enter' && shaping === 'free' && sketch.length >= 3) {
      onShape?.('free', sketch.map((one) => [one.x, one.y] as [number, number]))
      sketch = []
    }
  }

  $effect(() => {
    const marker = map.markers.find((one) => one.id === focus)
    const area = marks.find((one) => one.id === focus && one.kind === 'area')
    const points = area?.kind === 'area' ? (area.fields.shape === 'circle' ? area.fields.points.slice(0, 1) : area.fields.points) : []
    const at = marker ?? (points.length > 0 ? { x: points.reduce((sum, [x]) => sum + x, 0) / points.length, y: points.reduce((sum, [, y]) => sum + y, 0) / points.length } : null)
    if (!at || !vw || !vh) return
    untrack(() => {
      panX = zoom * (vw / 2 - picture.left - at.x * picture.width)
      panY = zoom * (vh / 2 - picture.top - at.y * picture.height)
      if (marker) hovered = marker.id
    })
  })

  const zoomKey = navigator.userAgent.includes('Mac') ? 'Cmd' : 'Ctrl'

  $effect(() => {
    if (!aim || !vw || !vh || !sheets.get(image)?.naturalWidth) return
    panX = zoom * (vw / 2 - picture.left - aim.x * picture.width)
    panY = zoom * (vh / 2 - picture.top - aim.y * picture.height)
    aim = null
  })

  let writing: ReturnType<typeof setTimeout> | undefined

  $effect(() => {
    if (!addressed || aim) return
    const resting = zoom === map.min_zoom && panX === 0 && panY === 0
    const changes = resting
      ? { zoom: null, x: null, y: null }
      : { zoom: String(Number(zoom.toFixed(2))), x: centre.x.toFixed(3), y: centre.y.toFixed(3) }
    clearTimeout(writing)
    writing = setTimeout(() => putQuery(changes), 250)
  })

  onDestroy(() => clearTimeout(writing))

  $effect(() => {
    void fetchSheet(image)
    for (const area of areas) void fetchSheet(area.image_url)
  })

  $effect(() => {
    void inked
    void image
    void areas
    void zoom
    void panX
    void panY
    void vw
    void vh
    paint()
  })

  function clampZoom(value: number): number {
    return Math.min(Math.max(value, map.min_zoom), map.max_zoom)
  }

  function onWheel(event: WheelEvent) {
    if (!event.ctrlKey && !event.metaKey) return
    event.preventDefault()
    const box = viewport?.getBoundingClientRect()
    if (!box) return

    const delta = event.deltaY * (event.deltaMode === 1 ? LINE : event.deltaMode === 2 ? box.height : 1)
    const next = clampZoom(zoom * getZoomFactor(delta, cover))
    const ratio = next / zoom

    const pointerX = event.clientX - box.left - box.width / 2
    const pointerY = event.clientY - box.top - box.height / 2

    panX = pointerX - (pointerX - panX) * ratio
    panY = pointerY - (pointerY - panY) * ratio
    zoom = next
  }

  function onPointerDown(event: PointerEvent) {
    dragging = true
    moved = false
    held = false
    lastX = event.clientX
    lastY = event.clientY
  }

  function onPointerMove(event: PointerEvent) {
    if (!dragging) return
    const dx = event.clientX - lastX
    const dy = event.clientY - lastY

    if (Math.abs(dx) + Math.abs(dy) > 3) {
      moved = true
      if (!held) {
        ;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId)
        held = true
      }
    }

    panX += dx
    panY += dy
    lastX = event.clientX
    lastY = event.clientY
  }

  function onPointerUp(event: PointerEvent) {
    dragging = false
    if (!held) return
    ;(event.currentTarget as HTMLElement).releasePointerCapture(event.pointerId)
    held = false
  }

  function where(event: MouseEvent): { x: number; y: number } | null {
    const box = viewport?.getBoundingClientRect()
    if (!box || !vw || !vh) return null
    const sx = event.clientX - box.left
    const sy = event.clientY - box.top
    return {
      x: hold(((sx - panX - vw / 2) / zoom + vw / 2 - picture.left) / picture.width),
      y: hold(((sy - panY - vh / 2) / zoom + vh / 2 - picture.top) / picture.height)
    }
  }

  function onClick(event: MouseEvent) {
    if (moved) return
    const point = where(event)
    if (!point) return
    if (measuring) {
      ruler = ruler.length === 1 ? [ruler[0], point] : [point]
      return
    }
    if (shaping) return shapeAt(point)
    onPlace?.(point.x, point.y)
  }

  function reset() {
    zoom = map.min_zoom
    panX = 0
    panY = 0
  }

  function step(direction: 1 | -1) {
    zoom = clampZoom(zoom * getZoomFactor(-direction * ZOOM_STEP, cover))
  }
</script>

<div class="dnd-map" class:dnd-map-inline={inline}>
  <div
    class="dnd-map-viewport"
    class:dnd-map-placing={canEdit && Boolean(placing)}
    class:dnd-map-hovering={Boolean(shown)}
    bind:this={viewport}
    bind:clientWidth={vw}
    bind:clientHeight={vh}
    style:--map-cell={grid ? `${grid.cell}px` : null}
    style:--map-x={grid ? `${grid.x}px` : null}
    style:--map-y={grid ? `${grid.y}px` : null}
    role="group"
    aria-label="{map.title} map, zoom {zoom.toFixed(1)} times. Hold {zoomKey} and scroll to zoom."
    onwheel={onWheel}
    onpointerdown={onPointerDown}
    onpointermove={onPointerMove}
    onpointerup={onPointerUp}
    onpointercancel={onPointerUp}
  >
    <canvas class="dnd-map-sheet" bind:this={sheet} aria-label={layer?.title ?? map.title}></canvas>

    {#snippet outlined(shape: Outline, label: string, onpress?: () => void)}
      {#if shape.form === 'rect'}
        <rect x={shape.x} y={shape.y} width={shape.width} height={shape.height} role={onpress ? 'button' : undefined} aria-label={onpress ? label : undefined} onclick={onpress}><title>{label}</title></rect>
      {:else if shape.form === 'ellipse'}
        <ellipse cx={shape.cx} cy={shape.cy} rx={shape.rx} ry={shape.ry} role={onpress ? 'button' : undefined} aria-label={onpress ? label : undefined} onclick={onpress}><title>{label}</title></ellipse>
      {:else if shape.form === 'polygon'}
        <polygon points={shape.points} role={onpress ? 'button' : undefined} aria-label={onpress ? label : undefined} onclick={onpress}><title>{label}</title></polygon>
      {:else}
        <polyline points={shape.points}><title>{label}</title></polyline>
      {/if}
    {/snippet}

    {#if marks.length > 0 || drafted}
      <svg class="dnd-map-areas" aria-label="Areas">
        {#each marks as mark (mark.id)}
          {#if mark.kind === 'area'}
            {@const shape = getAreaOutline(mark.fields)}
            {#if shape}
              <g class="dnd-map-area" class:dnd-map-area-guarded={Boolean(mark.guard)}>
                {@render outlined(shape, mark.title, onArea ? () => onArea(mark) : undefined)}
              </g>
            {/if}
          {/if}
        {/each}
        {#if drafted}
          <g class="dnd-map-area dnd-map-area-draft">{@render outlined(drafted, 'The area being drawn')}</g>
        {/if}
      </svg>
    {/if}

    {#each markers as marker (marker.id)}
      <button
        type="button"
        class="dnd-map-pin dnd-map-pin-{marker.kind}"
        class:dnd-map-pin-hidden={!marker.is_visible}
        class:dnd-map-pin-lit={marker.id === hovered}
        style="left: {screen(marker).x}px; top: {screen(marker).y}px"
        onclick={(event) => { event.stopPropagation(); if (edits && onEdit) onEdit(marker); else openDetail(marker) }}
        onpointerenter={() => (hovered = marker.id)}
        onpointerleave={() => (hovered = hovered === marker.id ? null : hovered)}
        onfocus={() => (hovered = marker.id)}
        onblur={() => (hovered = hovered === marker.id ? null : hovered)}
      >
        <span class="dnd-map-drop">
          <span class="dnd-map-drop-face"><MapIcon kind={marker.kind} size={15} /></span>
        </span>
      </button>
    {/each}

    {#if shown}
      {@const card = lookup?.(shown) ?? null}
      <div
        class="dnd-map-card"
        role="presentation"
        style:left="{screen(shown).x}px"
        style:top="{screen(shown).y}px"
        onpointerenter={() => (hovered = shown.id)}
        onpointerleave={() => (hovered = null)}
      >
        <Card
          layout="pin"
          corner="compass"
          title={card?.name ?? shown.title}
          kind={card?.note ?? shown.kind}
          sub={card?.body || shown.description}
          image={card?.image || undefined}
          onclick={() => openDetail(shown)}
        >
          {#snippet mark()}<MapIcon kind={shown.kind} />{/snippet}
        </Card>
      </div>
    {/if}

    {#if measure}
      <svg class="dnd-map-ruler" aria-hidden="true">
        <line x1={measure.from.x} y1={measure.from.y} x2={measure.to.x} y2={measure.to.y} />
      </svg>
      <span class="dnd-map-ruler-told" role="status" style:left="{(measure.from.x + measure.to.x) / 2}px" style:top="{(measure.from.y + measure.to.y) / 2}px">{measure.told}</span>
    {/if}

    {#if (canEdit && (placing || shaping)) || measuring}
      <button
        type="button"
        class="dnd-map-catcher"
        aria-label={measuring
          ? 'Press a point to measure from or to'
          : shaping === 'free'
            ? 'Press each corner of the area; press the first again or Enter to close it, Escape to start over'
            : shaping
              ? `Press two points to draw a ${shaping} area; Escape starts over`
              : `Place a ${placing} pin`}
        onclick={onClick}
        onpointermove={onCatcherMove}
        onkeydown={onCatcherKey}
      ></button>
    {/if}

    <div class="dnd-map-dial">
      <div class="dnd-map-bar" role="group" aria-label="Zoom">
        <IconBtn title="Zoom out" disabled={zoom <= map.min_zoom} onclick={() => step(-1)}><Glyph name="zoomout" /></IconBtn>
        <input
          class="dnd-map-slider"
          type="range"
          min="0"
          max="1"
          step="0.01"
          style:--map-share="{share * 100}%"
          value={share}
          oninput={(event) => (zoom = clampZoom(map.min_zoom * Math.pow(map.max_zoom / map.min_zoom, Number(event.currentTarget.value))))}
          aria-label="Zoom level"
          aria-valuetext="{zoom.toFixed(1)} times"
        />
        <IconBtn title="Zoom in" disabled={zoom >= map.max_zoom} onclick={() => step(1)}><Glyph name="zoomin" /></IconBtn>
        <IconBtn title="Whole map" onclick={reset}><Glyph name="fit" /></IconBtn>
        {@render controls?.()}
        <span class="dnd-map-where">
          {zoom.toFixed(1)}x{#if zoom > map.min_zoom}&nbsp;&middot; {Math.round(centre.x * 100)}, {Math.round(centre.y * 100)}{/if}{#if layer}&nbsp;&middot; {layer.title}{/if}
        </span>
      </div>
      {#if zoom > map.min_zoom}
        <div class="dnd-map-minimap" aria-hidden="true">
          <StoredImage src={map.image_url} alt="" draggable={false} />
          <span class="dnd-map-window" style:inset={windowInset}></span>
        </div>
      {/if}
    </div>
  </div>
</div>

<Drawer bind:open={() => Boolean(detail), (next) => { if (!next) closeDetail() }} title={detail?.title ?? ''} description="A pin on {map.title}, and what it stands for.">
  {#snippet head()}
    {#if detail}
      <span class="dnd-map-detail-head">
        <span class="dnd-map-detail-mark"><MapIcon kind={detail.kind} size={18} /></span>
        <h2 class="dnd-map-detail-name">{detail.title}</h2>
        {#if onEdit}
          <IconBtn title="Edit {detail.title}" onclick={() => detail && onEdit?.(detail)}><Glyph name="edit" /></IconBtn>
        {/if}
      </span>
    {/if}
  {/snippet}
  {#if detail}
    <div class="dnd-map-detail">
      <span class="dnd-label">{detail.kind}</span>
      {#if told?.image}
        <span class="dnd-map-detail-picture"><StoredImage src={told.image} alt="" /></span>
      {/if}
      {#if told?.body}<p class="dnd-map-detail-text">{told.body}</p>{/if}
      <div class="dnd-map-detail-acts">
        {#if told?.href && onOpen}
          <Button variant="secondary" size="sm" onclick={() => detail && onOpen?.(detail)}>Open its page</Button>
        {/if}
        {#if detail.link_map_id && onDescend}
          <Button variant="secondary" size="sm" onclick={() => { const pin = detail; closeDetail(); if (pin) onDescend?.(pin) }}>Open the map</Button>
        {/if}
      </div>
    </div>
  {/if}
</Drawer>

<style>
  .dnd-map {
    display: flex;
    flex-direction: column;
    flex: 1;
    min-height: 0;
  }

  .dnd-map-viewport {
    --map-line: color-mix(in srgb, var(--ink) 6%, transparent);
    --map-line-coarse: color-mix(in srgb, var(--ink) 12%, transparent);
    position: relative;
    flex: 1;
    height: 100%;
    min-height: 20rem;
    overflow: hidden;
    background-color: var(--ground-deep);
    background-image:
      linear-gradient(to right, var(--map-line-coarse) var(--border-hair), transparent var(--border-hair)),
      linear-gradient(to bottom, var(--map-line-coarse) var(--border-hair), transparent var(--border-hair)),
      linear-gradient(to right, var(--map-line) var(--border-hair), transparent var(--border-hair)),
      linear-gradient(to bottom, var(--map-line) var(--border-hair), transparent var(--border-hair));
    background-size:
      calc(var(--map-cell, 0px) * 5) calc(var(--map-cell, 0px) * 5),
      calc(var(--map-cell, 0px) * 5) calc(var(--map-cell, 0px) * 5),
      var(--map-cell, 0px) var(--map-cell, 0px),
      var(--map-cell, 0px) var(--map-cell, 0px);
    background-position: var(--map-x, 0) var(--map-y, 0);
    cursor: grab;
    touch-action: none;
  }

  .dnd-map-viewport:active {
    cursor: grabbing;
  }

  .dnd-map-placing {
    cursor: crosshair;
  }

  .dnd-map-sheet {
    position: absolute;
    inset: 0;
    display: block;
    width: 100%;
    height: 100%;
    user-select: none;
    pointer-events: none;
  }

  .dnd-map-sheet,
  .dnd-map-pin {
    transition: filter var(--speed) var(--ease), opacity var(--speed) var(--ease);
  }

  .dnd-map-hovering .dnd-map-sheet {
    filter: brightness(0.8);
  }

  .dnd-map-hovering .dnd-map-pin:not(.dnd-map-pin-lit) {
    opacity: 0.55;
  }

  .dnd-map-pin {
    position: absolute;
    z-index: 2;
    transform: translate(-50%, -100%);
    transform-origin: bottom center;
    display: block;
    padding: 0;
    border: none;
    background: none;
    cursor: pointer;
    line-height: 0;
  }

  .dnd-map-drop {
    display: block;
    width: 1.9rem;
    height: 1.9rem;
    border: var(--border-width) solid var(--metal);
    border-radius: 50% 50% 50% 0;
    background: var(--ground-raised);
    transform: rotate(-45deg);
    box-shadow: var(--shadow-sm);
    transition: border-color var(--speed) var(--ease), transform var(--speed) var(--ease);
  }

  .dnd-map-drop-face {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 100%;
    height: 100%;
    transform: rotate(45deg);
    color: var(--metal);
  }

  .dnd-map-pin:hover .dnd-map-drop,
  .dnd-map-pin:focus-visible .dnd-map-drop {
    border-color: var(--metal-bright);
    transform: rotate(-45deg) scale(1.08);
  }

  .dnd-map-pin:focus-visible {
    outline: none;
    border-radius: var(--radius-pill);
    box-shadow: var(--focus-ring);
  }

  .dnd-map-pin-hidden .dnd-map-drop {
    border-style: dashed;
    opacity: 0.55;
  }

  .dnd-map-pin:hover,
  .dnd-map-pin:focus-visible {
    z-index: 4;
    border-color: var(--metal-bright);
  }

  .dnd-map-card {
    position: absolute;
    z-index: 5;
    transform: translate(-50%, calc(-100% - var(--space-6)));
  }

  .dnd-map-pin-label {
    font-size: var(--text-xs);
    color: var(--ink);
  }

  .dnd-map-pin-danger {
    color: var(--state-bad);
    border-color: var(--state-bad);
  }

  .dnd-map-pin-treasure {
    color: var(--metal);
  }

  .dnd-map-pin-npc {
    color: var(--ember);
    border-color: var(--ember);
  }

  .dnd-map-catcher {
    position: absolute;
    inset: 0;
    border: 0;
    background: transparent;
    cursor: crosshair;
  }

  .dnd-map-catcher:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-map-dial {
    position: absolute;
    right: var(--space-3);
    bottom: var(--space-3);
    z-index: 3;
    display: flex;
    flex-direction: column-reverse;
    align-items: flex-end;
    gap: var(--space-2);
    max-width: calc(100% - var(--space-6));
  }

  .dnd-map-inline .dnd-map-dial {
    opacity: 0;
    pointer-events: none;
    transition: opacity var(--speed) var(--ease);
  }

  .dnd-map-inline:hover .dnd-map-dial,
  .dnd-map-inline:focus-within .dnd-map-dial {
    opacity: 1;
    pointer-events: auto;
  }

  @media (prefers-reduced-motion: reduce) {
    .dnd-map-inline .dnd-map-dial {
      transition: none;
    }
  }

  .dnd-map-bar {
    display: flex;
    align-items: center;
    gap: var(--space-0);
    inline-size: max-content;
    max-inline-size: 100%;
    padding: var(--space-0) var(--space-3) var(--space-0) var(--space-0);
    background: var(--ground-raised);
    border-radius: var(--radius-pill);
    box-shadow: var(--shadow-md);
    white-space: nowrap;
  }

  .dnd-map-minimap {
    position: relative;
    width: min(11.25rem, 45vw);
    overflow: hidden;
    border-radius: var(--radius-md);
    background: var(--ground-deep);
    box-shadow: var(--shadow-md);
    pointer-events: none;
  }

  .dnd-map-minimap :global(img) {
    display: block;
    width: 100%;
    height: auto;
    opacity: 0.75;
  }

  .dnd-map-window {
    position: absolute;
    border: var(--border-width) solid var(--metal-bright);
    box-shadow: 0 0 0 100vmax color-mix(in srgb, var(--shade-hard) 55%, transparent);
    pointer-events: none;
  }

  .dnd-map-where {
    flex: none;
    padding-inline-start: var(--space-2);
    font-family: var(--font-body);
    font-variant-numeric: lining-nums tabular-nums;
    font-size: var(--text-xs);
    color: var(--ink-dim);
  }

  .dnd-map-slider {
    --map-rail: color-mix(in srgb, var(--ink) 18%, transparent);
    flex: none;
    inline-size: 6em;
    height: var(--space-4);
    margin: 0 var(--space-1);
    padding: 0;
    background: transparent;
    cursor: pointer;
    appearance: none;
    -webkit-appearance: none;
  }

  .dnd-map-slider::-webkit-slider-runnable-track {
    height: var(--border-width);
    border-radius: var(--radius-pill);
    background: linear-gradient(to right, var(--metal) var(--map-share), var(--map-rail) var(--map-share));
  }

  .dnd-map-slider::-moz-range-track {
    height: var(--border-width);
    border-radius: var(--radius-pill);
    background: var(--map-rail);
  }

  .dnd-map-slider::-moz-range-progress {
    height: var(--border-width);
    border-radius: var(--radius-pill);
    background: var(--metal);
  }

  .dnd-map-slider::-webkit-slider-thumb {
    width: var(--space-3);
    height: var(--space-3);
    margin-top: calc((var(--border-width) - var(--space-3)) / 2);
    border: var(--border-width) solid var(--metal);
    border-radius: var(--radius-pill);
    background: var(--ground-raised);
    box-shadow: var(--shadow-sm);
    transition: box-shadow var(--speed) var(--ease);
    appearance: none;
    -webkit-appearance: none;
  }

  .dnd-map-slider::-moz-range-thumb {
    box-sizing: border-box;
    width: var(--space-3);
    height: var(--space-3);
    border: var(--border-width) solid var(--metal);
    border-radius: var(--radius-pill);
    background: var(--ground-raised);
    box-shadow: var(--shadow-sm);
    transition: box-shadow var(--speed) var(--ease);
  }

  .dnd-map-slider:hover::-webkit-slider-thumb {
    border-color: var(--metal-bright);
  }

  .dnd-map-slider:hover::-moz-range-thumb {
    border-color: var(--metal-bright);
  }

  .dnd-map-slider:focus-visible {
    outline: none;
  }

  .dnd-map-slider:focus-visible::-webkit-slider-thumb {
    box-shadow: var(--focus-ring);
  }

  .dnd-map-slider:focus-visible::-moz-range-thumb {
    box-shadow: var(--focus-ring);
  }

  .dnd-map-layer {
    font-size: var(--text-xs);
    color: var(--ink-dim);
  }

  .dnd-map-detail-head {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    flex: 1;
    min-width: 0;
  }

  .dnd-map-detail-mark {
    display: inline-flex;
    color: var(--metal);
  }

  .dnd-map-detail-name {
    flex: 1;
    min-width: 0;
    margin: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-lg);
    font-weight: 600;
    color: var(--ink);
  }

  .dnd-map-detail {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }

  .dnd-map-detail-picture {
    display: block;
    overflow: hidden;
    border-radius: var(--radius-md);
  }

  .dnd-map-detail-picture :global(img) {
    display: block;
    width: 100%;
  }

  .dnd-map-detail-text {
    margin: 0;
    font-family: var(--font-prose);
    font-size: var(--text-md);
    line-height: 1.6;
    color: var(--ink-dim);
  }

  .dnd-map-detail-acts {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }

  .dnd-map-ruler {
    position: absolute;
    inset: 0;
    z-index: 3;
    width: 100%;
    height: 100%;
    pointer-events: none;
    overflow: visible;
  }

  .dnd-map-ruler line {
    stroke: var(--metal-bright);
    stroke-width: var(--border-width);
    stroke-dasharray: 6 4;
  }

  .dnd-map-ruler-told {
    position: absolute;
    z-index: 3;
    transform: translate(-50%, calc(-100% - var(--space-1)));
    padding: var(--space-0) var(--space-2);
    border-radius: var(--radius-pill);
    background: var(--ground-raised);
    box-shadow: var(--shadow-md);
    font-size: var(--text-xs);
    font-variant-numeric: tabular-nums;
    color: var(--ink);
    pointer-events: none;
    white-space: nowrap;
  }

  .dnd-map-areas {
    position: absolute;
    inset: 0;
    z-index: 1;
    width: 100%;
    height: 100%;
    pointer-events: none;
    overflow: visible;
  }

  .dnd-map-area :is(rect, ellipse, polygon) {
    fill: color-mix(in oklab, var(--metal-bright) 18%, transparent);
    stroke: var(--metal-bright);
    stroke-width: var(--border-width);
    pointer-events: visiblePainted;
    cursor: pointer;
    transition: fill var(--speed) var(--ease);
  }

  .dnd-map-area :is(rect, ellipse, polygon):hover {
    fill: color-mix(in oklab, var(--metal-bright) 30%, transparent);
  }

  .dnd-map-area-guarded :is(rect, ellipse, polygon) {
    stroke-dasharray: 6 4;
  }

  .dnd-map-area-draft :is(rect, ellipse, polygon, polyline) {
    fill: color-mix(in oklab, var(--metal-bright) 12%, transparent);
    stroke: var(--metal-bright);
    stroke-width: var(--border-width);
    stroke-dasharray: 4 4;
    pointer-events: none;
  }
</style>
