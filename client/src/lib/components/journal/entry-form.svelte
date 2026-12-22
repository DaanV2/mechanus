<script lang="ts">
  import ActionButton from '$lib/components/buttons/action-button.svelte';
  import { Button, Checkbox, Input, Label, Select, Textarea } from 'flowbite-svelte';

  export interface EntryDraft {
    title: string;
    text: string;
    /** Reference to a shared image, empty for none */
    image: string;
    hidden: boolean;
  }

  interface Props {
    label: string;
    initial: EntryDraft;
    /** References of the shared images that can be picked */
    images: string[];
    /** Only asked for new entries, existing ones are hidden with their own button */
    askHidden?: boolean;
    onsave: (draft: EntryDraft) => Promise<boolean>;
    oncancel: () => void;
  }

  let { label, initial, images, askHidden = false, onsave, oncancel }: Props = $props();

  // A copy taken once, so reading the journal again doesn't overwrite what is being typed
  // svelte-ignore state_referenced_locally
  let draft = $state({ ...initial });
  let saving = $state(false);

  let imageItems = $derived([
    { value: '', name: 'No image' },
    // The current image stays selectable when it was removed from the assets
    ...[...new Set([...images, initial.image].filter(Boolean))].map((ref) => ({
      value: ref,
      name: ref.replace('shared:/', '')
    }))
  ]);

  async function submit(event: Event) {
    event.preventDefault();
    saving = true;
    if (!(await onsave($state.snapshot(draft)))) saving = false;
  }
</script>

<form class="space-y-3" aria-label={label} onsubmit={submit}>
  <Label class="text-ink dark:text-ink space-y-2">
    <span>Title</span>
    <Input maxlength={200} required bind:value={draft.title} />
  </Label>
  <Label class="text-ink dark:text-ink space-y-2">
    <span>Text</span>
    <Textarea class="w-full" rows={5} maxlength={20000} bind:value={draft.text} />
  </Label>
  <Label class="text-ink dark:text-ink space-y-2">
    <span>Image (from the shared assets)</span>
    <Select items={imageItems} placeholder="" bind:value={draft.image} />
  </Label>
  {#if askHidden}
    <Checkbox bind:checked={draft.hidden}>Hidden, only GMs see it</Checkbox>
  {/if}
  <div class="flex gap-2">
    <ActionButton intent="create" type="submit" disabled={saving || draft.title.trim() === ''}
      >Save</ActionButton
    >
    <Button color="alternative" onclick={oncancel}>Cancel</Button>
  </div>
</form>
