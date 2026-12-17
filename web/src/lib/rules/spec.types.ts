export type Expression = string

export type ProficiencyTier = {
  id: string
  title: string
  multiplier: number
}

export type AttributeSpec = {
  id: string
  title: string
  short: string
  default: number
  min: number
  max: number
  modifier: Expression
  /** What the attribute stands for, shown when its name is opened. */
  description?: string
  /** The glyph a line drawn from the attribute carries, such as its share of armor class. */
  glyph?: string
}

export type SkillSpec = {
  id: string
  title: string
  attribute: string
  modifier?: Expression
  /** What the skill covers, shown when its name is opened. */
  description?: string
}

export type SaveSpec = {
  id: string
  title: string
  attribute: string
  modifier?: Expression
}

export type SenseSpec = {
  id: string
  title: string
  value: Expression
  unit?: string
  /** What the sense does, shown when its name is opened. */
  description?: string
}

export type TitledSpec = {
  id: string
  title: string
  description?: string
}

/** A term the sheet defines when it is opened: a language, an armor, weapon or tool proficiency, or a creature type. */
export type GlossarySpec = TitledSpec & {
  /** The sheet row the term is written in: `languages`, `armor`, `weapons`, `tools` or `creatureTypes`. */
  kind: string
  /** Other ways the term is written. */
  aliases?: string[]
}

export type MeasureSpec = TitledSpec & {
  unit?: string
}

export type SpeedSpec = MeasureSpec & {
  /** What the speed is before anything worn reaches it, zero when it names nothing. */
  value?: Expression
}

/** A coin of the system and what one is worth in the coin its prices are written in. */
export type CoinSpec = TitledSpec & {
  value: number
  /** The colour token its symbol is drawn in, named without the leading `--`, such as `metal` or `ember`. */
  tone?: string
}

/** A load past which carrying slows or hinders. */
export type EncumbranceSpec = TitledSpec & {
  /** The pounds past which it applies, against the resolved character. */
  over: Expression
  /** What it does, as the table reads it. */
  effect: string
}

/** A quick filter of the inventory, by item category and, for armor, whether it is a shield; one naming no categories takes what no other does. */
export type InventoryFilterSpec = TitledSpec & {
  categories?: string[]
  shield?: boolean
}

/** A kind of item, with the glyph its row draws. */
export type ItemCategorySpec = TitledSpec & {
  glyph?: string
  /** The picture an item of this kind shows when it has none of its own. */
  art?: string
  /** The figures an item of this kind is written with beside the ones every item has. */
  stats?: 'weapon' | 'armor' | 'container'
  /** An item of this kind is used up when it is used, unless it says otherwise. */
  consumable?: boolean
  /** The body slot an item of this kind is worn in when it names none, one of the system's `slots`. */
  slot?: string
}

/** A body slot an equipped item is worn in, and the point of the figure its pin leads to, as a share of the figure's width and height. */
export type SlotSpec = TitledSpec & {
  glyph?: string
  x: number
  y: number
}

/** A property a weapon may carry. */
export type WeaponPropertySpec = TitledSpec & {
  /** The item category one attack with the weapon uses up. */
  spends?: string
}

/** A kind of armor, and what of Dexterity reaches the armor class while it is worn. */
export type ArmorCategorySpec = TitledSpec & {
  dex?: boolean
  /** The most Dexterity adds, zero for no limit. */
  cap?: number
  /** Worn beside armor and adds to it, rather than being armor. */
  shield?: boolean
  /** The body slot armor of this kind is worn in when it names none, before its item category's. */
  slot?: string
}

/**
 * How an attack with a weapon is worked out, against the resolved scope and, as 1 or 0, `ranged`, `proficient` and
 * each of the weapon's properties, with `magic` its bonus and `ability` what `ability` came to.
 */
export type AttackSpec = {
  /** The feet a melee attack reaches. */
  reach: Expression
  ability: Expression
  hit: Expression
  damage: Expression
}

/** How a character carries items. */
export type ItemRules = {
  /** How many items the character may be attuned to at once, against the resolved character. */
  attunement: Expression
  /** Whether an item's grants reach the character, against `equipped`, `attuned` and `attunement`, each 1 or 0. */
  applies: Expression
  categories?: ItemCategorySpec[]
  /** The body slots an equipped item is worn in, in order. */
  slots?: SlotSpec[]
  weaponProperties?: WeaponPropertySpec[]
  /** What a character's weapon proficiencies name. */
  weaponCategories?: TitledSpec[]
  armorCategories?: ArmorCategorySpec[]
  attack?: AttackSpec
  /** What using an item that rolls may do with the roll: `heal`, `temporary` hit points or `damage`. */
  uses?: TitledSpec[]
  filters?: InventoryFilterSpec[]
  /** What carried coins weigh in pounds, against `coins`, how many are carried. */
  coinWeight?: Expression
  /** The loads, lightest first. */
  encumbrance?: EncumbranceSpec[]
}

/** A recharge, and the rests that bring back what spends it; one without rests, such as dawn, is called for at the table. */
export type RechargeSpec = TitledSpec & {
  rests?: Rest[]
}

export type Rest = 'short' | 'long'

/** Read against the resolved scope with `casting.mod`, the class ability's modifier, and `casting.bonus`, the class's own bonus with what worn items add to spellcasting. */
export type SpellcastingSpec = {
  saveDc: Expression
  attack: Expression
}

export type ConcentrationSpec = {
  /** The save rolled, one of the system's `saves`. */
  save: string
  /** The DC against `damage`, the damage taken. */
  dc: Expression
}

/** A die and a bonus read against the resolved scope, such as `1d8` and `mod.wis`. */
export type DiceSpec = {
  dice: string
  bonus: Expression
}

/** The least a d20 counts as on the rolls it names: `check.<attribute>` for an ability check, `concentration` for a concentration save; a lower roll counts as `value`. */
export type LeastSpec = {
  value: Expression
  rolls: string[]
}

export type FormSpec = TitledSpec & {
  /** How long it is held before it ends on its own. */
  minutes: number
  /** Healing added to every healing spell cast with a slot while it is held. */
  healing?: DiceSpec
  least?: LeastSpec
}

export type ConditionSpec = TitledSpec & {
  levels?: number
}

export type PoolRegain = 'short' | 'long' | 'turn' | 'never'

export type PoolView = 'plate' | 'pips'

export type PoolSpec = {
  id: string
  title: string
  description?: string
  max: Expression
  regainedAt: PoolRegain
  regainAmount?: Expression
  tiered?: boolean
  view?: PoolView
}

export type DerivedSpec = {
  id: string
  title: string
  value: Expression
  unit?: string
  hidden?: boolean
  /** The glyph a line drawn from the value carries, such as its share of armor class. */
  glyph?: string
}

export type ProgressionStep = {
  level: number
  values: Record<string, number>
}

export type ProgressionSpec = {
  maxLevel: number
  proficiency: Expression
  steps: ProgressionStep[]
}

export type ImprovementSpec = {
  levels: number[]
  points: number
  cap: number
}

export type AdvancementSpec = {
  firstHitPoints: Expression
  hitPoints: Expression
  improvement: ImprovementSpec
  slots: Record<string, number[][]>
}

export type PanelField = {
  source: 'attribute' | 'skill' | 'save' | 'sense' | 'pool' | 'derived'
  id: string
}

export type PanelSpec = {
  id: string
  title: string
  layout: 'grid' | 'list' | 'row'
  fields: PanelField[]
}

/** One reading of an omen: `when` is `odd`, `even` or the least and the most it covers on the die. */
export type OmenReading = {
  when: 'odd' | 'even' | [number, number]
  title: string
  tone: 'good' | 'bad'
  text: string
}

export type OmenSpec = {
  id: string
  title: string
  /** The id of the feature on the sheet that makes the character roll it. */
  feat: string
  rest: Rest
  die: number
  readings: OmenReading[]
}

export type RuleSystem = {
  id: string
  title: string
  version: string
  description?: string
  extends?: string[]
  attributes: AttributeSpec[]
  proficiencyTiers: ProficiencyTier[]
  skills: SkillSpec[]
  saves: SaveSpec[]
  senses: SenseSpec[]
  pools: PoolSpec[]
  derived: DerivedSpec[]
  progression: ProgressionSpec
  advancement?: AdvancementSpec
  panels: PanelSpec[]
  conditions?: ConditionSpec[]
  damageTypes?: TitledSpec[]
  defences?: TitledSpec[]
  /** The `bonus.<id>` names the formulas read, titled so a choice can name them. */
  bonuses?: TitledSpec[]
  speeds?: SpeedSpec[]
  /** When a thing that spends charges gets them back. */
  recharges?: RechargeSpec[]
  items?: ItemRules
  /** How a spellcasting class reaches its save DC and attack. */
  spellcasting?: SpellcastingSpec
  /** How a spell held by concentration is kept when the caster is hurt. */
  concentration?: ConcentrationSpec
  /** The forms a feature can put a character in, and what each changes while held. */
  forms?: FormSpec[]
  /** What rolls by itself on a rest and holds until the next, such as an omen, for a character with the feature it names. */
  omens?: OmenSpec[]
  /** The coins, worth the most first. */
  coins?: CoinSpec[]
  /** What any creature can do in a fight, each with the rule it follows. */
  combat?: TitledSpec[]
  /** The terms the sheet defines when they are opened. */
  glossary?: GlossarySpec[]
}

export type RuleSystemOverlay = Partial<Omit<RuleSystem, 'id' | 'title' | 'version'>> & {
  id: string
  title: string
  version: string
}

export type CharacterProficiencyMap = Record<string, string>

export type CharacterSheet = {
  systems: string[]
  overlay?: RuleSystemOverlay
  level: number
  attributes: Record<string, number>
  proficiencies: CharacterProficiencyMap
  pools: Record<string, number>
  bonuses: Record<string, number>
  /** The least a `sense.<id>` or a `speed.<id>` reaches, from the range the character stores and what it wears. */
  reaches?: Record<string, number>
  /** The armor worn, on `armor.<id>`. */
  armor?: Record<string, number>
}

export type ResolvedValue = {
  id: string
  title: string
  value: number
  unit?: string
}

export type ResolvedSkill = ResolvedValue & {
  attribute: string
  tier: string
  multiplier: number
}

export type ResolvedPool = {
  id: string
  title: string
  description?: string
  max: number
  spent: number
  remaining: number
  regainedAt: PoolRegain
  regain: number
  view: PoolView
}

export type ResolvedAttribute = ResolvedValue & {
  score: number
  short: string
}

export type ResolvedCharacter = {
  system: RuleSystem
  level: number
  proficiency: number
  attributes: ResolvedAttribute[]
  skills: ResolvedSkill[]
  saves: ResolvedSkill[]
  senses: ResolvedValue[]
  speeds: ResolvedValue[]
  pools: ResolvedPool[]
  derived: ResolvedValue[]
  panels: PanelSpec[]
  scope: Record<string, number>
}
