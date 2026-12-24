import type { JournalEntry } from '../../../proto/campaigns/v1/journal_pb';

/**
 * What a character's journal holds: the notes of the character's player, under the entries they are on. Entries without
 * one are left out. The journal only holds what the caller may see, so neither does the result
 */
export function characterJournal(entries: JournalEntry[], playerId: string): JournalEntry[] {
  return entries
    .map((entry) => ({ ...entry, notes: entry.notes.filter((note) => note.authorId === playerId) }))
    .filter((entry) => entry.notes.length > 0);
}
