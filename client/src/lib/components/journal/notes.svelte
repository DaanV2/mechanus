<script lang="ts">
  import ActionButton from '#lib/components/buttons/action-button.svelte';
  import { createJournalClient } from '#lib/stores/clients.ts';
  import { Badge, Button, Checkbox, Textarea } from 'flowbite-svelte';
  import type { JournalEntry, JournalNote } from '../../../proto/campaigns/v1/journal_pb';

  interface Props {
    entry: JournalEntry;
    canWrite: boolean;
    /** Runs a change and reads the journal again, false when it failed */
    run: (action: () => Promise<unknown>) => Promise<boolean>;
  }

  let { entry, canWrite, run }: Props = $props();

  let text = $state('');
  let shared = $state(false);
  let editing = $state('');
  let editText = $state('');
  let editShared = $state(false);
  let saving = $state(false);

  async function add(event: Event) {
    event.preventDefault();
    saving = true;
    const added = await run(() =>
      createJournalClient().createNote({ entryId: entry.id, text: text.trim(), shared })
    );
    if (added) {
      text = '';
      shared = false;
    }
    saving = false;
  }

  function edit(note: JournalNote) {
    editing = note.id;
    editText = note.text;
    editShared = note.shared;
  }

  async function save(event: Event) {
    event.preventDefault();
    const saved = await run(() =>
      createJournalClient().updateNote({ id: editing, text: editText.trim(), shared: editShared })
    );
    if (saved) editing = '';
  }
</script>

<div class="space-y-2">
  <ul class="space-y-2" aria-label="Notes on {entry.title}">
    {#each entry.notes as note (note.id)}
      <li class="border-line text-ink border-l-4 pl-3">
        {#if editing === note.id}
          <form class="space-y-2" onsubmit={save}>
            <Textarea
              class="w-full"
              rows={3}
              maxlength={5000}
              aria-label="Edit note"
              bind:value={editText}
            />
            <Checkbox bind:checked={editShared}>Share with the party</Checkbox>
            <div class="flex gap-2">
              <Button size="xs" type="submit" disabled={editText.trim() === ''}>Save note</Button>
              <Button size="xs" color="alternative" onclick={() => (editing = '')}>Cancel</Button>
            </div>
          </form>
        {:else}
          <p class="break-words whitespace-pre-line">{note.text}</p>
          <div class="flex flex-wrap items-center gap-2">
            <span class="text-muted text-sm">{note.authorName}</span>
            <Badge color={note.shared ? 'green' : 'gray'}>
              {note.shared ? 'Shared' : 'Private'}
            </Badge>
            {#if note.canEdit}
              <Button size="xs" color="alternative" onclick={() => edit(note)}>Edit note</Button>
            {/if}
            {#if note.canDelete}
              <ActionButton
                intent="delete"
                size="xs"
                onclick={() => run(() => createJournalClient().deleteNote({ id: note.id }))}
              >
                Delete note
              </ActionButton>
            {/if}
          </div>
        {/if}
      </li>
    {/each}
  </ul>

  {#if canWrite}
    <form class="space-y-2" onsubmit={add}>
      <Textarea
        class="w-full"
        rows={2}
        maxlength={5000}
        aria-label="New note on {entry.title}"
        placeholder="Write a note"
        bind:value={text}
      />
      <div class="flex flex-wrap items-center justify-between gap-2">
        <Checkbox bind:checked={shared}>Share with the party</Checkbox>
        <ActionButton
          intent="create"
          size="xs"
          type="submit"
          disabled={saving || text.trim() === ''}
        >
          Add note
        </ActionButton>
      </div>
    </form>
  {/if}
</div>
