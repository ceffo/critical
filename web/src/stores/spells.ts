import { create } from "zustand";
import type { PreparationInfo, SpellSlot } from "../types/spells";
import * as api from "../api/spells";
import { useRollStore } from "./roll";

interface SpellStore {
  slots: SpellSlot[];
  info: PreparationInfo;
  /** Whether a panel has read the spellbook (the action module reads it again only then). */
  infoLoaded: boolean;
  /** The spellcasting entry the spellbook and the preparation are of (ADR 0042 step 14); "" for
   * the first one. Only a character with two casting classes picks. */
  entry: string;
  loading: boolean;
  fetchSlots: () => Promise<void>;
  fetchInfo: () => Promise<void>;
  /** Picks the entry and reads its spellbook. */
  pickEntry: (cls: string) => Promise<void>;
  /** Mutations throw on failure; call them through useTableStore.run to surface errors. */
  /** Cast from slot `index`; the result goes to the result card. */
  castSpell: (index: number, opts?: api.CastOptions) => Promise<void>;
  /** Apply a spell a party member cast on the Bard; the result goes to the result card. */
  receiveSpell: (
    spellId: string,
    casterLevel: number,
    mode?: string,
    rollTotals?: number[],
  ) => Promise<void>;
  /** Add a spell as an effect at the Bard's level (ADR 0004 step 19). */
  addSpellEffect: (spellId: string) => Promise<void>;
  resetSlots: () => Promise<void>;
  prepare: (spells: string[]) => Promise<void>;
}

/**
 * The picked entry when the slots still have it, else "" (the first one): the pick belongs to the
 * character that was read, so slots of another character, or of one class, never prepare it.
 */
export function validEntry(slots: SpellSlot[], entry: string): string {
  return entry && slots.some((s) => s.class === entry) ? entry : "";
}

export const useSpellStore = create<SpellStore>((set, get) => ({
  slots: [],
  info: { spellbook: [], limits: [] },
  infoLoaded: false,
  entry: "",
  loading: false,
  fetchSlots: async () => {
    set({ loading: true });
    try {
      const slots = (await api.fetchSpellSlots()) ?? [];
      // A pick the slots no longer have is dropped with the spellbook read for it.
      const kept = validEntry(slots, get().entry);
      set(
        kept === get().entry
          ? { slots }
          : { slots, entry: "", infoLoaded: false },
      );
    } finally {
      set({ loading: false });
    }
  },
  fetchInfo: async () => {
    set({
      info: await api.fetchPreparationInfo(
        validEntry(get().slots, get().entry) || undefined,
      ),
      infoLoaded: true,
    });
  },
  pickEntry: async (cls) => {
    // The entry and its spellbook change together, so the editor never shows one with the other's.
    const info = await api.fetchPreparationInfo(cls);
    set({ entry: cls, info, infoLoaded: true });
  },
  castSpell: async (index, opts) => {
    const result = await api.castSpell(index, opts);
    set({ slots: result.slots ?? [] });
    useRollStore.setState({ last: { kind: "cast", result } });
  },
  receiveSpell: async (spellId, casterLevel, mode, rollTotals) => {
    const result = await api.receiveSpell(
      spellId,
      casterLevel,
      mode,
      rollTotals,
    );
    useRollStore.setState({ last: { kind: "cast", result } });
  },
  addSpellEffect: async (spellId) => {
    const result = await api.addSpellEffect(spellId);
    useRollStore.setState({ last: { kind: "cast", result } });
  },
  resetSlots: async () => {
    set({ slots: (await api.resetSpellSlots()) ?? [] });
  },
  prepare: async (spells) => {
    const entry = validEntry(get().slots, get().entry);
    set({ slots: (await api.prepareSpells(spells, entry || undefined)) ?? [] });
  },
}));
