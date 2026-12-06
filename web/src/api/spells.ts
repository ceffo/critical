import type {
  CastResult,
  ExposureRequest,
  ExposureResult,
  PreparationInfo,
  ReceivedRoll,
  SpellSlot,
} from "../types/spells";
import type { LearnResult, SpellAdded } from "../types/character";
import { post, request } from "./http";

export function fetchSpellSlots(): Promise<SpellSlot[]> {
  return request<SpellSlot[]>("/api/spells/slots");
}

/** What a cast can carry besides the slot (all optional). */
export interface CastOptions {
  /** Whether a buff spell lands on the Bard (omitted: the spell's default). */
  onSelf?: boolean;
  /** The spell cast from a blank extra slot. */
  spellId?: string;
  /** A spell that grants slots: one of its slot_splits (omitted: the first). */
  extraSlots?: number[];
  /** A spell that consumes an item: the item spent (omitted: the only one of its type left). */
  itemId?: string;
  /** A spell with an attack roll: the target's AC. */
  targetAc?: number;
  /** A spell with cast-time modes: the mode's key (omitted: the first). */
  mode?: string;
}

/** Spend slot `index`. */
export function castSpell(
  index: number,
  opts: CastOptions = {},
): Promise<CastResult> {
  return post<CastResult>(`/api/spells/${index}/cast`, opts);
}

/** Apply a spell a party member cast on the Bard, at their caster level (`mode`: the mode they picked). */
export function receiveSpell(
  spellId: string,
  casterLevel: number,
  mode?: string,
  rollTotals?: number[],
): Promise<CastResult> {
  return post<CastResult>("/api/spells/receive", {
    spellId,
    casterLevel,
    mode,
    rollTotals,
  });
}

/** Find the next total needed to apply a received spell, without changing the character. */
export function previewReceivedSpell(
  spellId: string,
  casterLevel: number,
  mode: string | undefined,
  rollTotals: number[],
): Promise<{ nextRoll: ReceivedRoll | null }> {
  return post("/api/spells/receive", {
    spellId,
    casterLevel,
    mode,
    rollTotals,
    preview: true,
  });
}

/** Add a spell that adds a buff as an effect on the Bard, at his level (no slot, no damage). */
export function addSpellEffect(spellId: string): Promise<CastResult> {
  return post<CastResult>("/api/spells/effect", { spellId });
}

/** Roll one round of exposure to a spell's area (logged; on the Bard, off his HP). */
export function rollExposure(req: ExposureRequest): Promise<ExposureResult> {
  return post<ExposureResult>("/api/spells/exposure", req);
}

export function resetSpellSlots(): Promise<SpellSlot[]> {
  return post<SpellSlot[]>("/api/spells/reset");
}

/** The spellbook and limits of the spellcasting entry `cls` (ADR 0042 step 14; absent: the first). */
export function fetchPreparationInfo(cls?: string): Promise<PreparationInfo> {
  return request<PreparationInfo>(
    cls
      ? `/api/spells/preparation?class=${encodeURIComponent(cls)}`
      : "/api/spells/preparation",
  );
}

/** Replace today's preparation of the entry `cls` with these spell ids (duplicates allowed). */
export function prepareSpells(
  spells: string[],
  cls?: string,
): Promise<SpellSlot[]> {
  return request<SpellSlot[]>("/api/spells/prepared", {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(cls ? { spells, class: cls } : { spells }),
  });
}

/** Roll the chance to learn `spellId` on the server (ADR 0030 step 20); a refusal is an ApiError. */
export function learnSpell(spellId: string): Promise<LearnResult> {
  return post<LearnResult>("/api/character/spellbook/learn", { spellId });
}

/** Write `spellId` in the spellbook with no roll (Ajouter, ADR 0030 step 20.6); a refusal is an ApiError. */
export function addSpell(
  spellId: string,
  grantLevel?: number,
): Promise<SpellAdded> {
  return post<SpellAdded>(
    "/api/character/spellbook/add",
    grantLevel ? { spellId, grantLevel } : { spellId },
  );
}
