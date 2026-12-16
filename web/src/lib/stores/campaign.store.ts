import { getCampaignPresenceStream, type Unsubscribe } from '../api'
import type { Campaign } from '../api/types'
import { writable } from 'svelte/store';

// Current campaign
export const currentCampaign = writable<Campaign | null>(null);
export const currentCampaignId = writable<string | null>(null);

// All user campaigns
export const userCampaigns = writable<Campaign[]>([]);

// Campaign loading states
export const isLoadingCampaigns = writable(false);
export const campaignError = writable<string | null>(null);

// Campaign selection
export const selectedCampaignId = writable<string | null>(null);
export const campaignPresence = writable<Record<string, string[]>>({});

const presenceHolds = new Map<string, { holders: number; stop: Unsubscribe }>();

export function getCampaignPresence(campaignId: string): Unsubscribe {
  const held = presenceHolds.get(campaignId);
  if (held) held.holders += 1;
  else
    presenceHolds.set(campaignId, {
      holders: 1,
      stop: getCampaignPresenceStream(campaignId, (userIds) => campaignPresence.update((all) => ({ ...all, [campaignId]: userIds })))
    });
  return () => {
    const hold = presenceHolds.get(campaignId);
    if (!hold) return;
    hold.holders -= 1;
    if (hold.holders > 0) return;
    hold.stop();
    presenceHolds.delete(campaignId);
    campaignPresence.update(({ [campaignId]: _, ...rest }) => rest);
  };
}
