import { guardedFetch } from '@nimling/samna-auth-middleware'
import { getProfileDetails } from './api'
import { derived, get, type Readable } from "svelte/store";
import { userDetails } from "./stores/auth.store";

export interface AIRequest {
  prompt: string;
  image?: string;
  model?: string;
  temperature?: number;
  maxTokens?: number;
}

export interface AIResponse {
  text: string;
}

export interface CharacterImport {
  name?: string;
  level?: number;
  class?: string;
  race?: string;
  background?: string;
  abilityScores?: Record<string, number>;
  classes?: ClassOption[];
  notes?: string;
}

export interface ClassOption {
  name: string;
  description: string;
  hitDie: string;
  primaryAbility: string;
  savingThrows: string;
}

/** What a model reads in a picture kept in a character's gallery. */
export interface PictureReading {
  isMap?: boolean;
  title?: string;
  description?: string;
  tags?: string[];
}

const MODEL = "anthropic/claude-4-sonnet";
const ENDPOINT = "/api/ai";
const POLL_ATTEMPTS = 40;
const POLL_DELAY = 1500;

export const hasReplicateKey: Readable<boolean> = derived(
  userDetails,
  ($details) => Boolean($details?.replicate_api_key)
);

class AIService {
  async getKeyHeld(): Promise<void> {
    const details = get(userDetails) ?? (await getProfileDetails());

    if (!details?.replicate_api_key) {
      throw new Error("No Replicate key is on your account. Add one on your profile page.");
    }
  }

  async postPrediction(request: AIRequest): Promise<AIResponse> {
    await this.getKeyHeld();
    const model = request.model || MODEL;

    const input: Record<string, unknown> = {
      prompt: request.prompt,
      max_tokens: request.maxTokens || 4096,
      temperature: request.temperature ?? 0.3
    };

    if (request.image) input.image = request.image;

    const started = await guardedFetch(`${ENDPOINT}/models/${model}/predictions`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ stream: false, input })
    });

    if (!started.ok) {
      throw new Error(`Replicate answered ${started.status}: ${await started.text()}`);
    }

    const prediction = await started.json();
    const pollUrl = (prediction?.urls?.get as string | undefined)?.replace(
      "https://api.replicate.com/v1",
      ENDPOINT
    );

    if (!pollUrl) {
      throw new Error("Replicate returned no polling address.");
    }

    return { text: await this.pollPrediction(pollUrl) };
  }

  private async pollPrediction(pollUrl: string): Promise<string> {
    for (let attempt = 0; attempt < POLL_ATTEMPTS; attempt++) {
      await new Promise((resolve) => setTimeout(resolve, POLL_DELAY));

      const answer = await guardedFetch(pollUrl, {
        method: "GET",
        headers: { "Content-Type": "application/json" }
      });

      if (!answer.ok) continue;

      const body = await answer.json();

      if (body.status === "succeeded") {
        const output = Array.isArray(body.output) ? body.output.join("") : body.output;
        if (!output) throw new Error("Replicate returned an empty answer.");
        return output;
      }

      if (body.status === "failed" || body.status === "canceled") {
        throw new Error(`Replicate did not finish: ${body.error ?? body.status}`);
      }
    }

    throw new Error("Replicate did not answer in time.");
  }

  async postJson<T>(request: AIRequest): Promise<T> {
    const { text } = await this.postPrediction(request);
    const match = text.match(/\{[\s\S]*\}/);

    if (!match) {
      throw new Error("The model answered without any JSON.");
    }

    return JSON.parse(match[0]) as T;
  }

  async postPictureReading(address: string): Promise<PictureReading> {
    return this.postJson<PictureReading>({
      image: await getPictureData(address),
      maxTokens: 600,
      prompt: `This is an image kept in a fantasy tabletop character sheet. Look at it and answer with JSON only: {"isMap": true if the image is a map of any kind (world map, region map, city map, dungeon map, battle map, floor plan, treasure map, star chart), otherwise false, "title": a short name of two to five words, "description": one or two plain sentences describing what the image shows, "tags": up to eight lowercase tags of one or two words each, covering the subject, setting, mood, colours and notable items. If it is a map, include the tag map and a second tag for its kind.}`
    });
  }

  async postImageReading(image: string): Promise<string> {
    const { text } = await this.postPrediction({
      image,
      prompt: `Read this image. It is a D&D character sheet, a sourcebook page, or a screenshot of one.

Write out everything legible as plain text: the character name, level, class, race, background, ability scores, proficiencies, features, equipment and spells. Keep the labels next to their values. Do not summarise and do not invent anything that is not written in the image.`
    });

    return text;
  }

  async postCharacterImport(sources: string[]): Promise<CharacterImport> {
    return this.postJson<CharacterImport>({
      prompt: `Read the D&D source material below and pull out one character.

Source material:
${sources.join("\n\n---\n\n")}

Answer with JSON and nothing else, in this shape:
{
  "name": "the character name, or null",
  "level": 1,
  "class": "the class name, or null",
  "race": "the race, or null",
  "background": "the background, or null",
  "abilityScores": { "strength": 10, "dexterity": 10, "constitution": 10, "intelligence": 10, "wisdom": 10, "charisma": 10 },
  "classes": [
    { "name": "any class named in the source that is not in the 5e Player's Handbook", "description": "one line", "hitDie": "d8", "primaryAbility": "Intelligence", "savingThrows": "Constitution, Intelligence" }
  ],
  "notes": "anything else worth carrying over"
}

Use 5e rules. Leave a field null when the source does not say. Return an empty classes array when every class named is already in the Player's Handbook.`
    });
  }

  async analyzeCharacterSources(
    sources: string[],
    characterName: string,
    level: number
  ): Promise<CharacterImport> {
    return this.postJson<CharacterImport>({
      prompt: `Read the D&D source material below for ${characterName}, a level ${level} character, and name the classes they could take.

Source material:
${sources.join("\n\n---\n\n")}

Answer with JSON and nothing else, in this shape:
{
  "classes": [
    { "name": "Class Name", "description": "one line", "hitDie": "d8", "primaryAbility": "Intelligence", "savingThrows": "Constitution, Intelligence" }
  ],
  "race": "race named in the source, or null",
  "background": "background named in the source, or null",
  "notes": "anything the player should know before choosing"
}

Use 5e rules. List only classes the source adds beyond the Player's Handbook, and return an empty array when it adds none.`
    });
  }
}

export const aiService = new AIService();

/** A stored picture drawn down to at most 640 pixels on its long side, as a JPEG data address a model can read. */
async function getPictureData(address: string): Promise<string> {
  const answer = await guardedFetch(address);
  if (!answer.ok) throw new Error(`The picture could not be read: ${answer.status}`);
  const bitmap = await createImageBitmap(await answer.blob());
  const scale = Math.min(1, 640 / Math.max(bitmap.width, bitmap.height));
  const canvas = document.createElement("canvas");
  canvas.width = Math.max(1, Math.round(bitmap.width * scale));
  canvas.height = Math.max(1, Math.round(bitmap.height * scale));
  canvas.getContext("2d")?.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
  bitmap.close();
  return canvas.toDataURL("image/jpeg", 0.8);
}

/** Lays what a model read in a picture over the picture: its title and description where it has none or when told to, its tags added to its own, a map leading with the map tag. */
export function getReadPicture<T extends { title?: string; description?: string; tags?: string[] }>(picture: T, reading: PictureReading, force: boolean, clean: (word: string) => string, most: number): T {
  const title = reading.title && (force || !picture.title) ? String(reading.title).slice(0, 60) : picture.title;
  const description = reading.description && (force || !picture.description) ? String(reading.description).slice(0, 400) : picture.description;
  const words = [...(reading.isMap ? ["map"] : []), ...(picture.tags ?? []).filter((one) => !reading.isMap || one !== "map"), ...(reading.tags ?? []).map(clean)];
  const tags = words.filter((one, at) => one && words.indexOf(one) === at).slice(0, most);
  return { ...picture, title, description, tags };
}

