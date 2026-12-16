import type { Snippet } from 'svelte';
import { writable } from 'svelte/store';
import type { CharacterContext } from '$lib/types';
import type { GlyphName } from '$components/ui/Glyph.svelte';

interface UIState {
  isSearchDialogOpen: boolean;
  searchSeed: string;
  menuOpen: boolean;
  menuView: 'menu' | 'soundboard' | 'music';
  chatOpen: boolean;
  chatView: 'chat' | 'aside';
  anyDialogOpen: boolean;
}

const initialState: UIState = {
  isSearchDialogOpen: false,
  searchSeed: '',
  menuOpen: false,
  menuView: 'menu',
  chatOpen: false,
  chatView: 'chat',
  anyDialogOpen: false
};

function createUIStore() {
  const { subscribe, set, update } = writable<UIState>(initialState);

  return {
    subscribe,
    
    // Search dialog management
    openSearchDialog: (seed = '') => update(state => ({ ...state, isSearchDialogOpen: true, searchSeed: seed })),
    closeSearchDialog: () => update(state => ({ ...state, isSearchDialogOpen: false, searchSeed: '' })),
    toggleSearchDialog: () => update(state => ({ ...state, isSearchDialogOpen: !state.isSearchDialogOpen, searchSeed: '' })),
    
    toggleMenu: () => update(state => ({ ...state, menuOpen: !state.menuOpen, chatOpen: state.menuOpen && state.chatOpen })),
    openSoundboard: () => update(state => ({ ...state, menuOpen: true, menuView: 'soundboard', chatOpen: false })),
    openMusic: () => update(state => {
      const menuOpen = !(state.menuOpen && state.menuView === 'music');
      return { ...state, menuOpen, menuView: 'music', chatOpen: !menuOpen && state.chatOpen };
    }),
    openMenu: () => update(state => ({ ...state, menuOpen: true, menuView: 'menu', chatOpen: false })),
    toggleChat: () => update(state => {
      const chatOpen = !(state.chatOpen && state.chatView === 'chat');
      return { ...state, chatOpen, chatView: 'chat', menuOpen: !chatOpen && state.menuOpen };
    }),
    openAside: () => update(state => {
      const chatOpen = !(state.chatOpen && state.chatView === 'aside');
      return { ...state, chatOpen, chatView: 'aside', menuOpen: !chatOpen && state.menuOpen };
    }),
    openChat: () => update(state => ({ ...state, chatOpen: true, chatView: 'chat', menuOpen: false })),

    // General dialog state management
    setDialogState: (isOpen: boolean) => update(state => ({ ...state, anyDialogOpen: isOpen })),
    
    // Reset all UI state
    reset: () => set(initialState)
  };
}

export const uiStore = createUIStore();

// Derived stores for convenient access
import { derived } from 'svelte/store';

export const isSearchDialogOpen = derived(uiStore, $ui => $ui.isSearchDialogOpen);
export const searchSeed = derived(uiStore, $ui => $ui.searchSeed);
export const anyDialogOpen = derived(uiStore, $ui => $ui.anyDialogOpen);
export const menuOpen = derived(uiStore, $ui => $ui.menuOpen);
export const menuView = derived(uiStore, $ui => $ui.menuView);
export const chatOpen = derived(uiStore, $ui => $ui.chatOpen);
export const chatView = derived(uiStore, $ui => $ui.chatView);

/** What the page on screen asks of the frame that stays mounted around every page. */
export interface ShellParts {
  title: string;
  width: 'narrow' | 'wide' | 'full';
  flush: boolean;
  drawers: boolean;
  backdrop?: Snippet;
  nav?: Snippet;
  crown?: Snippet;
  band?: Snippet;
  tools?: Snippet;
  aside?: Snippet;
}

export const shell = writable<ShellParts>({ title: '', width: 'wide', flush: false, drawers: false });

/** The sound board of the character sheet on screen, which the menu drawer plays from. */
export const soundBoard = writable<CharacterContext['soundBoard'] | null>(null);

/** The views of the character sheet on screen, which the menu drawer lists under that character. */
export interface SheetViews {
  characterId: string;
  views: { id: string; label: string; glyph: GlyphName }[];
}

export const sheetViews = writable<SheetViews | null>(null);

/**
 * A line the frame shows as a toast in the bottom right: `bad`, a fault, stays until it is dismissed; `good`, a thing
 * done, goes by itself.
 */
export interface Notice {
  id: number;
  text: string;
  tone: 'bad' | 'good';
}

let noticeCount = 0;

const NOTICE_GOOD_MS = 4000;

export const notices = writable<Notice[]>([]);

export function postNotice(text: string, tone: Notice['tone'] = 'bad') {
  noticeCount += 1;
  const id = noticeCount;
  notices.update((held) => [...held, { id, text, tone }]);
  if (tone === 'good') setTimeout(() => deleteNotice(id), NOTICE_GOOD_MS);
}

export function deleteNotice(id: number) {
  notices.update((held) => held.filter((one) => one.id !== id));
}
