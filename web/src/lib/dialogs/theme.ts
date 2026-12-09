import { get, readonly, writable } from 'svelte/store';
import { userProfile } from '../stores/auth.store';

const THEME_KEY = 'dnd_theme';
const DEFAULT_THEME = 'medieval';
const GROUND_TOKEN = '--ground-deep';

export type Design = 'carved' | 'plain';

export interface ThemeOption {
  id: string;
  name: string;
  description: string;
  colors: string[];
  design: Design;
}

export interface ThemeState {
  isOpen: boolean;
  currentTheme: string;
}

export const availableThemes: ThemeOption[] = [
  { id: 'medieval', name: 'Alliance', description: 'Midnight blue, gilded trim and starlight', colors: ['#dcb672', '#ff9f2e', '#10182d'], design: 'carved' },
  { id: 'forest', name: 'Night Elf', description: 'Moonlit violet wood and silver leaf', colors: ['#b39be6', '#7fe6d4', '#2c1f3d'], design: 'carved' },
  { id: 'fire', name: 'Horde', description: 'Scorched timber, riveted iron and war paint', colors: ['#c2874a', '#ff4a1c', '#452414'], design: 'carved' },
  { id: 'arcane', name: 'Scourge', description: 'Bone, black iron and plague light', colors: ['#cfc6a2', '#8fe04a', '#383c32'], design: 'carved' },
  { id: 'ocean', name: 'Frozen Throne', description: 'Rimed steel under a cold glow', colors: ['#9ccbe6', '#6fdcff', '#2f3c48'], design: 'carved' },
  { id: 'vellum', name: 'Vellum', description: 'Warm parchment, ember red ink and plain surfaces', colors: ['#8a2b33', '#365f91', '#f7f0dd'], design: 'plain' },
  { id: 'grove', name: 'Golden Wood', description: 'Deep green shade, gold leaf and plain surfaces', colors: ['#d2ad5f', '#7fa7d6', '#14201a'], design: 'plain' }
];

const worn = writable<Design>('carved', (set) => set(getDesign()));

export const design = readonly(worn);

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

export function getDesign(): Design {
  const theme = getTheme();
  return availableThemes.some((candidate) => candidate.id === theme && candidate.design === 'plain') ? 'plain' : 'carved';
}

export function setTheme(id: string): void {
  const theme = availableThemes.some((candidate) => candidate.id === id) ? id : DEFAULT_THEME;
  const root = document.documentElement;
  localStorage.setItem(THEME_KEY, theme);
  root.setAttribute('data-theme', theme);
  root.setAttribute('data-design', getDesign());
  document.querySelector('meta[name="theme-color"]')?.setAttribute('content', getComputedStyle(root).getPropertyValue(GROUND_TOKEN).trim());
  worn.set(getDesign());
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
