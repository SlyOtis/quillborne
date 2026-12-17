import type { GlyphName } from '$components/ui/Glyph.svelte'

export type TagTone = 'metal' | 'ember' | 'verdigris' | 'bane' | 'ink'

export type TagMark = { tag: string; glyph: GlyphName; tone: TagTone }

const MARKS: { words: string[]; glyph: GlyphName; tone: TagTone }[] = [
  { words: ['combat', 'damage', 'attack', 'weapon'], glyph: 'weapon', tone: 'ember' },
  { words: ['healing', 'healer', 'heal', 'restoration', 'medicine'], glyph: 'heart', tone: 'verdigris' },
  { words: ['defence', 'defense', 'warding', 'protection', 'shield', 'armor', 'armour', 'medium', 'resistance'], glyph: 'shield', tone: 'metal' },
  { words: ['buff', 'magic', 'enchanted', 'arcane'], glyph: 'sparkles', tone: 'metal' },
  { words: ['debuff', 'poison', 'curse', 'cursed', 'necrotic'], glyph: 'skull', tone: 'bane' },
  { words: ['control', 'restraint'], glyph: 'bullseye', tone: 'ember' },
  { words: ['detection', 'divination', 'sight', 'vision'], glyph: 'eye', tone: 'verdigris' },
  { words: ['movement', 'travel', 'speed'], glyph: 'wind', tone: 'verdigris' },
  { words: ['exploration', 'navigation', 'map'], glyph: 'map', tone: 'metal' },
  { words: ['communication', 'social', 'language'], glyph: 'comments', tone: 'ink' },
  { words: ['light', 'illumination'], glyph: 'lightbulb', tone: 'metal' },
  { words: ['tool', 'tools', 'utility', 'crafting'], glyph: 'wrench', tone: 'ink' },
  { words: ['summoning', 'creation'], glyph: 'paw', tone: 'verdigris' },
  { words: ['shapechanging', 'transformation'], glyph: 'leaf', tone: 'verdigris' },
  { words: ['consumable', 'potion'], glyph: 'potion', tone: 'verdigris' }
]

/** The glyph and tone a tag is drawn with, the one table every tag mark on the sheet reads; a weapon property the rule system names is drawn as a weapon, and a word it does not know is a plain tag. */
export function getTagMark(tag: string, properties: string[] = []): TagMark {
  const word = tag.replace(/^#/, '').trim().toLowerCase()
  const found = properties.includes(word) ? MARKS.find((one) => one.glyph === 'weapon') : MARKS.find((one) => one.words.includes(word))
  return { tag: word, glyph: found?.glyph ?? 'tag', tone: found?.tone ?? 'ink' }
}

/** The tags of an item as marks, each word once, in the order they are given, with the rule system's weapon property ids. */
export function getTagMarks(tags: string[], properties: string[] = []): TagMark[] {
  const words = [...new Set(tags.map((one) => one.replace(/^#/, '').trim().toLowerCase()).filter(Boolean))]
  return words.map((word) => getTagMark(word, properties))
}
