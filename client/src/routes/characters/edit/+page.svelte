<script lang="ts">
  import { goto } from '$app/navigation';
  import ActionButton from '#lib/components/buttons/action-button.svelte';
  import CharacterToken from '#lib/components/campaigns/character-token.svelte';
  import ErrorMessage from '#lib/components/error-message.svelte';
  import type { MechanusError } from '#lib/components/errors.ts';
  import Footer from '#lib/components/footer.svelte';
  import NavBar from '#lib/components/nav-bar.svelte';
  import Page from '#lib/components/page.svelte';
  import { userHandler } from '#lib/handlers/user.ts';
  import { createCampaignClient, createCharacterClient } from '#lib/stores/clients.ts';
  import { Code, ConnectError } from '@connectrpc/connect';
  import { Button, Heading, Input, Label } from 'flowbite-svelte';
  import { onMount } from 'svelte';
  import type { Character } from '../../../proto/campaigns/v1/character_pb';

  let character = $state<Character | undefined>(undefined);
  let campaignName = $state('');
  let name = $state('');
  let isGM = $state(false);
  let loadError = $state<MechanusError>(null);
  let actionError = $state<MechanusError>(null);
  let renamed = $state(false);

  function toError(err: unknown): MechanusError {
    if (err instanceof ConnectError) return err.rawMessage;

    return err instanceof Error ? err : new Error('An unexpected error occurred.');
  }

  async function rename(event: Event) {
    event.preventDefault();
    if (!character) return;
    actionError = null;
    renamed = false;
    try {
      const resp = await createCharacterClient().rename({ id: character.id, name: name.trim() });
      character = resp.character;
      name = character?.name ?? '';
      renamed = true;
    } catch (err) {
      actionError = toError(err);
    }
  }

  async function remove() {
    if (!character) return;
    actionError = null;
    try {
      await createCharacterClient().delete({ id: character.id });
      await goto('/characters/');
    } catch (err) {
      actionError = toError(err);
    }
  }

  /** Reads the character again, after a change of its token */
  async function reload() {
    if (!character) return;
    character = (await createCharacterClient().get({ id: character.id })).character;
  }

  onMount(async () => {
    const current = await userHandler.restore();
    if (!current.loggedin) return goto('/users/login');
    isGM = userHandler.isGM;

    // The page is prerendered, so the id is read client side from the query string
    const id = new URLSearchParams(window.location.search).get('id') ?? '';
    if (id === '') {
      loadError = 'No character selected';
      return;
    }

    try {
      const found = (await createCharacterClient().get({ id })).character;
      if (!found) return;
      campaignName =
        (await createCampaignClient().get({ id: found.campaignId })).campaign?.name ?? '';
      name = found.name;
      character = found;
    } catch (err) {
      loadError =
        err instanceof ConnectError && err.code === Code.NotFound
          ? 'This character does not exist'
          : toError(err);
    }
  });
</script>

<svelte:head>
  <title>{character ? `Character - ${character.name}` : 'Character'}</title>
</svelte:head>

<NavBar />

<Page>
  <a href="/characters/" class="link mb-4 inline-block text-sm">&larr; Back to your characters</a>
  <Heading tag="h2" class="text-ink dark:text-ink pb-3 break-words">
    {character ? character.name : 'Character'}
  </Heading>

  <ErrorMessage title="Character" error={loadError} />

  {#if character}
    <div class="space-y-6">
      <div class="space-y-3">
        <p class="text-muted">{campaignName}</p>
        <Button
          color="alternative"
          href="/journals/character/?campaign={encodeURIComponent(
            character.campaignId
          )}&id={encodeURIComponent(character.id)}"
        >
          Open journal
        </Button>
      </div>

      {#if character.canManage}
        <form class="panel space-y-3" aria-label="Rename character" onsubmit={rename}>
          <Label class="text-ink dark:text-ink space-y-2">
            <span>Name</span>
            <Input maxlength={64} required bind:value={name} oninput={() => (renamed = false)} />
          </Label>
          <ActionButton intent="create" type="submit" disabled={name.trim() === ''}>
            Rename
          </ActionButton>
          {#if renamed}
            <p class="text-muted text-sm" role="status">Character renamed</p>
          {/if}
        </form>

        <section class="panel">
          <Heading tag="h3" class="text-ink dark:text-ink text-lg">Token</Heading>
          <CharacterToken {character} {isGM} onsaved={reload} />
        </section>

        <section class="panel border-error-300 dark:border-error-900 space-y-2">
          <Heading tag="h3" class="text-ink dark:text-ink text-lg">Danger zone</Heading>
          <ActionButton intent="delete" onclick={remove}>Delete character</ActionButton>
        </section>
      {/if}

      <ErrorMessage title="Character" error={actionError} />
    </div>
  {/if}
</Page>

<Footer />
