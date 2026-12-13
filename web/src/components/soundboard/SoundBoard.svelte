<script lang="ts">
  import Glyph from '$components/ui/Glyph.svelte'
  import { postSoundClip, playSoundClip, createDefaultSoundBoard, addClipToSoundBoard, removeClipFromSoundBoard } from '../../lib/soundboard';
  import type { SoundClip, SoundBoard } from '../../lib/character.types';
  
  let { soundBoard = $bindable(), onSoundBoardChange }: { 
    soundBoard: SoundBoard | null, 
    onSoundBoardChange: (soundBoard: SoundBoard) => void 
  } = $props();
  
  let fileInput: HTMLInputElement;
  let isUploading = $state(false);
  let draggedOver = $state(false);
  let playingClips = $state(new Set<string>());

  $effect(() => {
    if (!soundBoard) {
      const newSoundBoard = createDefaultSoundBoard();
      soundBoard = newSoundBoard;
      onSoundBoardChange(newSoundBoard);
    }
  });

  async function handleFileUpload(files: FileList | null) {
    if (!files || files.length === 0 || !soundBoard) return;
    
    isUploading = true;
    
    try {
      for (const file of Array.from(files)) {
        if (!file.type.startsWith('audio/')) {
          console.warn(`Skipping non-audio file: ${file.name}`);
          continue;
        }
        
        const clip = await postSoundClip('', file);
        const updatedSoundBoard = addClipToSoundBoard(soundBoard, clip);
        soundBoard = updatedSoundBoard;
        onSoundBoardChange(updatedSoundBoard);
      }
    } catch (error) {
      console.error('Error uploading sound files:', error);
    } finally {
      isUploading = false;
    }
  }

  async function playClip(clip: SoundClip) {
    if (playingClips.has(clip.id)) return;
    
    playingClips.add(clip.id);
    
    try {
      await playSoundClip(clip);
    } catch (error) {
      console.error('Error playing sound:', error);
    } finally {
      playingClips.delete(clip.id);
    }
  }

  function removeClip(clipId: string) {
    if (!soundBoard) return;
    
    const updatedSoundBoard = removeClipFromSoundBoard(soundBoard, clipId);
    soundBoard = updatedSoundBoard;
    onSoundBoardChange(updatedSoundBoard);
  }

  function handleDragOver(event: DragEvent) {
    event.preventDefault();
    draggedOver = true;
  }

  function handleDragLeave(event: DragEvent) {
    event.preventDefault();
    draggedOver = false;
  }

  function handleDrop(event: DragEvent) {
    event.preventDefault();
    draggedOver = false;
    handleFileUpload(event.dataTransfer?.files || null);
  }

  function openFileDialog() {
    fileInput?.click();
  }
</script>

<div 
  class="clips-grid" 
  class:dragged-over={draggedOver}
  role="region"
  aria-label="Sound clip drop zone"
  ondragover={handleDragOver}
  ondragleave={handleDragLeave}
  ondrop={handleDrop}
>
  {#if soundBoard?.clips && soundBoard.clips.length > 0}
    {#each soundBoard.clips as clip (clip.id)}
      <div class="clip-tile">
        <button 
          class="clip-button medieval-button"
          class:playing={playingClips.has(clip.id)}
          onclick={() => playClip(clip)}
          disabled={playingClips.has(clip.id)}
        >
          <div class="clip-content">
            <div class="clip-icon">
              <Glyph name={playingClips.has(clip.id) ? 'sound' : 'music'} size="sm" />
            </div>
            <div class="clip-name">{clip.name}</div>
          </div>
        </button>
        <button 
          class="remove-btn"
          onclick={() => removeClip(clip.id)}
          title="Remove sound"
          aria-label="Remove {clip.name}"
        >
          <Glyph name="close" size="sm" />
        </button>
      </div>
    {/each}
  {/if}
  
  <div class="clip-tile add-tile">
    <button 
      class="clip-button add-button medieval-button"
      onclick={openFileDialog}
      disabled={isUploading}
      aria-label="Add sounds"
      title="Add sounds"
    >
      <div class="clip-content">
        <div class="clip-icon">
          <Glyph name={isUploading ? 'upload' : 'add'} size="sm" />
        </div>
      </div>
    </button>
  </div>
</div>

<input 
  bind:this={fileInput}
  type="file" 
  accept="audio/*" 
  multiple
  style="display: none"
  onchange={(e) => handleFileUpload((e.target as HTMLInputElement)?.files)}
/>

<style>
  .clips-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(6.5rem, 100%), 1fr));
    gap: var(--space-2);
    margin-bottom: var(--space-4);
    padding: var(--space-2);
    border-radius: var(--radius-lg);
    transition: background-color var(--speed) var(--ease);
  }

  .clips-grid.dragged-over {
    background: var(--metal-wash);
  }

  .clip-tile {
    position: relative;
    aspect-ratio: 1;
    min-height: 3.75rem;
  }

  .clip-button {
    width: 100%;
    height: 100%;
    padding: var(--space-2);
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    position: relative;
  }

  .clip-content {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-2);
    text-align: center;
  }

  .clip-icon {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 2.25rem;
    aspect-ratio: 1;
    border-radius: var(--radius-pill);
    background: var(--ground-veil);
    color: var(--metal);
  }

  .clip-name {
    font-size: var(--text-xs);
    font-weight: 600;
    line-height: 1.2;
    word-break: break-word;
    max-width: 100%;
    overflow: hidden;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
  }

  .medieval-button.add-button {
    background: transparent;
    border: var(--border-hair) dashed var(--stone-light);
    color: var(--ink-faint);
  }

  .medieval-button.add-button .clip-icon {
    background: transparent;
    color: inherit;
  }

  .medieval-button.add-button:hover:not(:disabled) {
    border-color: var(--metal);
    background: var(--metal-wash);
    color: var(--metal-bright);
  }

  .clip-button.playing,
  .medieval-button.playing:disabled {
    background: var(--metal-wash);
    color: var(--metal-bright);
    opacity: 1;
    cursor: default;
  }

  .clip-button.playing .clip-icon {
    background: var(--metal);
    color: var(--ink-on);
  }

  .remove-btn {
    position: absolute;
    top: var(--space-1);
    right: var(--space-1);
    width: 1.75rem;
    height: 1.75rem;
    padding: 0;
    border: none;
    border-radius: var(--radius-pill);
    background: transparent;
    color: var(--ink-faint);
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    z-index: 1;
    opacity: 0;
    transition: opacity var(--speed) var(--ease), background-color var(--speed) var(--ease), color var(--speed) var(--ease);
  }

  .clip-tile:hover .remove-btn,
  .remove-btn:focus-visible {
    opacity: 1;
  }

  .remove-btn:hover {
    background: color-mix(in srgb, var(--state-bad) 16%, transparent);
    color: var(--state-bad);
  }

  .remove-btn:active {
    transform: scale(0.94);
  }

  .remove-btn:focus-visible,
  .medieval-button:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .medieval-button {
    position: relative;
    cursor: pointer;
    background: var(--ground-lift);
    border: none;
    border-radius: var(--radius-lg);
    padding: var(--space-2) var(--space-3);
    min-height: 2.5rem;
    font-family: var(--font-body);
    color: var(--ink);
    overflow: hidden;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease), transform var(--speed) var(--ease);
  }

  .medieval-button:hover:not(:disabled) {
    background: linear-gradient(color-mix(in srgb, var(--ink) 6%, transparent), color-mix(in srgb, var(--ink) 6%, transparent)), var(--ground-lift);
  }

  .medieval-button:active:not(:disabled) {
    transform: scale(0.98);
  }

  .medieval-button:disabled {
    cursor: not-allowed;
    opacity: 0.6;
  }

  @media (hover: none) {
    .remove-btn {
      opacity: 1;
    }
  }
</style>
