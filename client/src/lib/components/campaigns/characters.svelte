<script lang="ts">
  import ActionButton from '#lib/components/buttons/action-button.svelte';
  import ErrorMessage from '#lib/components/error-message.svelte';
  import type { MechanusError } from '#lib/components/errors.ts';
  import { createCharacterClient } from '#lib/stores/clients.ts';
  import { ConnectError } from '@connectrpc/connect';
  import { Heading, Input, Label, Listgroup, ListgroupItem, Select } from 'flowbite-svelte';
  import { onMount } from 'svelte';
  import type { Campaign } from '../../../proto/campaigns/v1/campaign_pb';
  import type { Character } from '../../../proto/campaigns/v1/character_pb';

  interface Props {
    campaign: Campaign;
    currentUserId: string;
    /** GMs may create characters for any member */
    isGM: boolean;
  }

  let { campaign, currentUserId, isGM }: Props = $props();

  let characters = $state<Character[]>([]);
  let errorObj = $state<MechanusError>(null);
  let name = $state('');
  let ownerId = $state('');

  let isMember = $derived(campaign.members.some((member) => member.id === currentUserId));
  let owners = $derived(
    campaign.members.map((member) => ({ value: member.id, name: member.name }))
  );
  const playerName = (id: string) =>
    campaign.members.find((member) => member.id === id)?.name ?? 'left the campaign';

  async function run(action: () => Promise<unknown>) {
    errorObj = null;
    try {
      await action();
      characters = (await createCharacterClient().list({ campaignId: campaign.id })).characters;
    } catch (err) {
      errorObj =
        err instanceof ConnectError
          ? err.rawMessage
          : err instanceof Error
            ? err
            : new Error('An unexpected error occurred.');
    }
  }

  async function create(event: Event) {
    event.preventDefault();
    await run(async () => {
      await createCharacterClient().create({
        campaignId: campaign.id,
        name: name.trim(),
        ownerId: isGM ? ownerId : ''
      });
      name = '';
    });
  }

  onMount(() => {
    ownerId = isMember ? currentUserId : (campaign.members[0]?.id ?? '');

    run(async () => {});
  });
</script>

<section class="panel space-y-3">
  <Heading tag="h3" class="text-ink dark:text-ink text-lg">Characters</Heading>
  <Listgroup
    aria-label="Characters"
    class="bg-surface border-line dark:bg-surface dark:border-line"
  >
    {#each characters as character (character.id)}
      <ListgroupItem class="text-ink block min-w-0">
        <span class="min-w-0 break-words">
          {#if character.canManage}
            <a href="/characters/edit/?id={encodeURIComponent(character.id)}" class="link">
              {character.name}
            </a>
          {:else}
            <span>{character.name}</span>
          {/if}
          <span class="text-muted text-sm">({playerName(character.ownerId)})</span>
        </span>
      </ListgroupItem>
    {:else}
      <ListgroupItem class="text-muted">No characters yet</ListgroupItem>
    {/each}
  </Listgroup>

  {#if isMember || isGM}
    <form class="flex flex-wrap items-end gap-2" aria-label="Add character" onsubmit={create}>
      <Label class="text-ink dark:text-ink min-w-48 grow space-y-2">
        <span>Character name</span>
        <Input maxlength={64} required bind:value={name} />
      </Label>
      {#if isGM}
        <Label class="text-ink dark:text-ink space-y-2">
          <span>Player</span>
          <Select items={owners} bind:value={ownerId} />
        </Label>
      {/if}
      <ActionButton intent="create" type="submit" disabled={name.trim() === ''}>
        Add character
      </ActionButton>
    </form>
  {/if}
  <ErrorMessage title="Characters" error={errorObj} />
</section>
