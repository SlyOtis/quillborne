import { derived, get, writable } from 'svelte/store';
import type { DetailView, SheetLayout } from '../api/types';
import { userProfile } from '../stores/auth.store';

const THEME_KEY = 'dnd_theme';
const DEFAULT_THEME = 'hearth';
const GROUND_TOKEN = '--ground';
const DISPLAY_KEY = 'dnd_display';

export interface ThemeOption {
  id: string;
  name: string;
  description: string;
  colors: string[];
}

export interface ThemeState {
  isOpen: boolean;
  currentTheme: string;
}

export const availableThemes: ThemeOption[] = [
  { id: 'hearth', name: 'Hearth', description: 'Forest night, candle gold and a warm ember', colors: ['#d2ad5f', '#e0735c', '#14201a'] },
  { id: 'ember', name: 'Ember', description: 'Banked coals, rosewood and copper', colors: ['#d28f60', '#e86a4f', '#211614'] },
  { id: 'dusk', name: 'Dusk', description: 'Plum twilight over lamplit gold', colors: ['#d8b06a', '#e48a70', '#1b141f'] },
  { id: 'grove', name: 'Grove', description: 'Deep forest, gold leaf and sage', colors: ['#d6b067', '#8fc2a2', '#112117'] },
  { id: 'vellum', name: 'Vellum', description: 'Warm parchment, sepia ink and wine', colors: ['#8a2b33', '#a8432f', '#f7f0dd'] }
];

export const SHEET_LAYOUTS: { id: SheetLayout; title: string; note: string }[] = [
  { id: 'tabs', title: 'Tabs', note: 'One part at a time: overview, actions, spells and the rest' },
  { id: 'sheet', title: 'One page', note: 'The whole sheet on one page, with actions, spells and gear in a tabbed panel beside it' }
];

export const sheetLayout = derived(userProfile, ($profile): SheetLayout =>
  SHEET_LAYOUTS.find((one) => one.id === $profile?.preferences?.sheet_layout)?.id ?? 'tabs'
);

export const DETAIL_VIEWS: { id: DetailView; title: string; note: string }[] = [
  { id: 'panel', title: 'Panel', note: 'What you open for more slides in from the side' },
  { id: 'dialog', title: 'Dialog', note: 'What you open for more opens over the page' },
  { id: 'scroll', title: 'Scroll to it', note: 'What you open for more is scrolled to where it stands on the page, its group opened' }
];

export const detailView = derived(userProfile, ($profile): DetailView =>
  DETAIL_VIEWS.find((one) => one.id === $profile?.preferences?.detail_view)?.id ?? 'panel'
);

export function getTheme(): string {
  const saved = localStorage.getItem(THEME_KEY);
  if (saved && availableThemes.some((theme) => theme.id === saved)) return saved;
  return getDefaultTheme();
}

export function getDefaultTheme(): string {
  const held = get(userProfile)?.preferences?.theme;
  if (held && availableThemes.some((theme) => theme.id === held)) return held;
  return DEFAULT_THEME;
}

export interface Display {
  text: 'sm' | 'md' | 'lg';
  motion: boolean;
  flourish: boolean;
}

export const TEXT_SIZES: { id: Display['text']; title: string }[] = [
  { id: 'sm', title: 'Small' },
  { id: 'md', title: 'Normal' },
  { id: 'lg', title: 'Large' }
];

const DEFAULT_DISPLAY: Display = { text: 'md', motion: true, flourish: true };

export function getDisplay(): Display {
  const held = JSON.parse(localStorage.getItem(DISPLAY_KEY) || '{}') as Partial<Display>;
  return {
    text: TEXT_SIZES.some((one) => one.id === held.text) ? held.text as Display['text'] : DEFAULT_DISPLAY.text,
    motion: typeof held.motion === 'boolean' ? held.motion : DEFAULT_DISPLAY.motion,
    flourish: typeof held.flourish === 'boolean' ? held.flourish : DEFAULT_DISPLAY.flourish
  };
}

export function setDisplay(next: Display): void {
  const root = document.documentElement;
  localStorage.setItem(DISPLAY_KEY, JSON.stringify(next));
  root.setAttribute('data-text', next.text);
  root.setAttribute('data-motion', next.motion ? 'on' : 'off');
  root.setAttribute('data-flourish', next.flourish ? 'on' : 'off');
}

export function setTheme(id: string): void {
  const theme = availableThemes.some((candidate) => candidate.id === id) ? id : DEFAULT_THEME;
  const root = document.documentElement;
  localStorage.setItem(THEME_KEY, theme);
  root.setAttribute('data-theme', theme);
  setDisplay(getDisplay());
  document.querySelector('meta[name="theme-color"]')?.setAttribute('content', getComputedStyle(root).getPropertyValue(GROUND_TOKEN).trim());
}

export function createThemeStore() {
  const state = writable<ThemeState>({
    isOpen: false,
    currentTheme: getTheme()
  });

  return {
    ...state,

    open() {
      state.update(s => ({ ...s, isOpen: true }));
    },

    close() {
      state.update(s => ({ ...s, isOpen: false }));
    },

    setTheme(id: string) {
      setTheme(id);
      state.update(s => ({ ...s, currentTheme: getTheme() }));
    }
  };
}
