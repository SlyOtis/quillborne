<script lang="ts">
  import { AUTO, MIXED, type Field as InspectorField, type FieldValue } from '$lib/nimap'
  import Glyph, { ACTION_GLYPHS } from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Field from '$components/ui/Field.svelte'
  import Dropdown from '$components/ui/Dropdown.svelte'
  import NumberField from './NumberField.svelte'

  const {
    field,
    onchange
  }: {
    /** One field of the inspector, drawn by its control's type. */
    field: InspectorField
    /** Runs with the new value, for the caller to turn into an edit through the field. */
    onchange: (value: FieldValue) => void
  } = $props()

  const id = $props.id()
  const mixed = $derived(field.value === MIXED)
  const control = $derived(field.control)
  const shown = $derived(mixed ? '' : String(field.value))
  const options = $derived(control.type === 'choice' || control.type === 'segment' || control.type === 'tiles' ? control.options : [])
</script>

{#if control.type === 'number'}
  <NumberField label={field.label} value={mixed ? null : (field.value as number)} min={control.min} max={control.max} step={control.step} unit={control.unit} {onchange} />
{:else if control.type === 'count'}
  <NumberField
    label={field.label}
    value={typeof field.value === 'number' ? field.value : null}
    min={control.min}
    max={control.max}
    unit={control.unit}
    placeholder={field.value === AUTO ? (control.auto ?? 'Auto') : 'Mixed'}
    {onchange}
  >
    {#snippet action()}
      <IconBtn title={`Set to ${(control.auto ?? 'Auto').toLowerCase()}`} active={field.value === AUTO} disabled={field.value === AUTO} onclick={() => onchange(AUTO)}><Glyph name={ACTION_GLYPHS.revert} /></IconBtn>
    {/snippet}
  </NumberField>
{:else if control.type === 'text'}
  <Field label={field.label} {id}>
    <input {id} type="text" value={shown} placeholder={mixed ? 'Mixed' : control.placeholder} onchange={e => onchange(e.currentTarget.value)} />
  </Field>
{:else if control.type === 'toggle'}
  <label class="dnd-field-control">
    <input type="checkbox" checked={field.value === true} indeterminate={mixed} onchange={e => onchange(e.currentTarget.checked)} />
    <span>{field.label}</span>
  </label>
{:else}
  <Field label={field.label} {id}>
    <Dropdown
      {id}
      label={field.label}
      value={shown}
      options={[...(mixed ? [{ value: '', label: 'Mixed', disabled: true }] : []), ...options.map((option) => ({ value: String(option.value), label: option.label }))]}
      {onchange}
    />
  </Field>
{/if}

<style>
  .dnd-field-control {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }
</style>
