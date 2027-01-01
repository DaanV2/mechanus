<script lang="ts">
  import Page from '#lib/components/page.svelte';
  import Characters from '#lib/components/campaigns/characters.svelte';
  import Definitions from '#lib/components/campaigns/definitions.svelte';
  import ActionButton from '#lib/components/buttons/action-button.svelte';
  import { goto } from '$app/navigation';
  import ErrorMessage from '#lib/components/error-message.svelte';
  import type { MechanusError } from '#lib/components/errors.ts';
  import Footer from '#lib/components/footer.svelte';
  import NavBar from '#lib/components/nav-bar.svelte';
  import { userHandler } from '#lib/handlers/user.ts';
  import { createCampaignClient } from '#lib/stores/clients.ts';
  import { timestampDate } from '@bufbuild/protobuf/wkt';
  import { Code, ConnectError } from '@connectrpc/connect';
  import {
    Button,
    Heading,
    Input,
    Select,
    Label,
    Listgroup,
    ListgroupItem,
    Modal,
    Textarea
  } from 'flowbite-svelte';
  import { onMount } from 'svelte';
  import type { Campaign, CampaignMember } from '../../../proto/campaigns/v1/campaign_pb';
  import { DiagonalRule } from '../../../proto/screens/v1/state_pb';

  let campaign = $state<Campaign | undefined>(undefined);
  let errorObj = $state<MechanusError>(null);
  let currentUserId = $state('');
  let isGM = $state(false);

  // Edit form state
  let editName = $state('');
  let editDescription = $state('');
  let editDiagonalRule = $state(DiagonalRule.ONE_SQUARE);
  let editFeetPerSquare = $state(5);
  let editError = $state<MechanusError>(null);
  let editSuccess = $state('');
  let isEditValid = $derived(editName.trim() !== '' && editFeetPerSquare > 0);

  const diagonalRules = [
    { value: DiagonalRule.ONE_SQUARE, name: 'Every diagonal is one square (D&D 5e)' },
    { value: DiagonalRule.ALTERNATING, name: 'Diagonals count 1, 2, 1, 2' },
    { value: DiagonalRule.STRAIGHT, name: 'Straight line' }
  ];

  // Players state
  let addUsername = $state('');
  let playersError = $state<MechanusError>(null);
  let isAddValid = $derived(addUsername.trim() !== '');

  // Delete dialog state
  let deleteOpen = $state(false);
  let deleteError = $state<MechanusError>(null);

  function toError(err: unknown): MechanusError {
    if (err instanceof ConnectError) {
      return err.rawMessage;
    }
    return err instanceof Error ? err : new Error('An unexpected error occurred.');
  }

  function setCampaign(value: Campaign | undefined) {
    campaign = value;
    editName = value?.name ?? '';
    editDescription = value?.description ?? '';
    editDiagonalRule = value?.diagonalRule || DiagonalRule.ONE_SQUARE;
    editFeetPerSquare = value?.feetPerSquare || 5;
  }

  async function reload() {
    if (!campaign) return;
    const resp = await createCampaignClient().get({ id: campaign.id });
    setCampaign(resp.campaign);
  }

  async function handleSave(event: Event) {
    event.preventDefault();
    editError = null;
    editSuccess = '';
    if (!campaign || !isEditValid) return;

    try {
      const resp = await createCampaignClient().update({
        id: campaign.id,
        name: editName.trim(),
        description: editDescription.trim(),
        diagonalRule: Number(editDiagonalRule),
        feetPerSquare: Number(editFeetPerSquare)
      });
      setCampaign(resp.campaign);
      editSuccess = 'Campaign saved';
    } catch (err) {
      editError = toError(err);
    }
  }

  async function handleAddPlayer(event: Event) {
    event.preventDefault();
    playersError = null;
    if (!campaign || !isAddValid) return;

    try {
      await createCampaignClient().addPlayer({
        campaignId: campaign.id,
        username: addUsername.trim()
      });
      addUsername = '';
      await reload();
    } catch (err) {
      if (err instanceof ConnectError && err.code === Code.NotFound) {
        playersError = `No user named "${addUsername.trim()}"`;
      } else {
        playersError = toError(err);
      }
    }
  }

  async function handleRemovePlayer(member: CampaignMember) {
    playersError = null;
    if (!campaign) return;

    try {
      await createCampaignClient().removePlayer({ campaignId: campaign.id, userId: member.id });
      if (member.id === currentUserId) {
        // Left the campaign, it can't be seen anymore
        return goto('/campaigns/');
      }
      await reload();
    } catch (err) {
      playersError = toError(err);
    }
  }

  async function handleDelete() {
    deleteError = null;
    if (!campaign) return;

    try {
      await createCampaignClient().delete({ id: campaign.id });
      deleteOpen = false;
      await goto('/campaigns/');
    } catch (err) {
      deleteError = toError(err);
    }
  }

  /** Whenever the current user may remove the given member: managers remove players, players can leave, nobody removes the owner */
  function canRemove(member: CampaignMember): boolean {
    if (!campaign || member.id === campaign.ownerId) return false;

    return campaign.canManage || member.id === currentUserId;
  }

  onMount(async () => {
    const current = userHandler.current;
    if (!current.loggedin) {
      return goto('/users/login');
    }
    currentUserId = current.data.user.id;
    isGM = userHandler.isGM;

    // The page is prerendered, so the id is read client side from the query string
    const id = new URLSearchParams(window.location.search).get('id') ?? '';
    if (id === '') {
      errorObj = 'No campaign selected';
      return;
    }

    try {
      const resp = await createCampaignClient().get({ id });
      setCampaign(resp.campaign);
    } catch (err) {
      if (err instanceof ConnectError && err.code === Code.NotFound) {
        errorObj = 'Campaign not found';
      } else {
        errorObj = err instanceof Error ? err : new Error('An unexpected error occurred.');
      }
    }
  });
</script>

<svelte:head>
  {#if campaign}
    <title>Campaign - {campaign.name}</title>
  {:else}
    <title>Campaign</title>
  {/if}
</svelte:head>

<NavBar />

<Page>
  <a href="/campaigns" class="link mb-4 inline-block text-sm">&larr; Back to campaigns</a>

  {#if campaign}
    <Heading tag="h2" class="text-ink dark:text-ink pb-3">{campaign.name}</Heading>

    <div class="space-y-6">
      <div class="panel space-y-4">
        {#if campaign.description}
          <p class="text-ink whitespace-pre-line" data-testid="campaign-description">
            {campaign.description}
          </p>
        {/if}

        <a href="/campaigns/journal/?id={campaign.id}" class="link inline-block">Open journal</a>

        {#if campaign.createdAt}
          <div class="space-y-1">
            <p class="text-muted text-sm">Created</p>
            <p class="text-ink font-medium">{timestampDate(campaign.createdAt).toLocaleString()}</p>
          </div>
        {/if}
      </div>

      <section class="panel space-y-3">
        <Heading tag="h3" class="text-ink dark:text-ink text-lg">Members</Heading>
        <Listgroup
          aria-label="Members"
          class="bg-surface border-line dark:bg-surface dark:border-line"
        >
          {#each campaign.members as member (member.id)}
            <ListgroupItem class="text-ink">
              <div class="flex w-full items-center justify-between gap-2">
                <span>
                  <span>{member.name}</span>
                  {#if member.id === campaign.ownerId}
                    <span class="text-muted text-sm">(owner)</span>
                  {/if}
                </span>
                {#if canRemove(member)}
                  <ActionButton
                    intent="delete"
                    size="xs"
                    aria-label={member.id === currentUserId
                      ? 'Leave campaign'
                      : `Remove ${member.name}`}
                    onclick={() => handleRemovePlayer(member)}
                  >
                    {member.id === currentUserId ? 'Leave' : 'Remove'}
                  </ActionButton>
                {/if}
              </div>
            </ListgroupItem>
          {/each}
        </Listgroup>

        {#if campaign.canManage}
          <form class="flex flex-wrap items-end gap-2" onsubmit={handleAddPlayer}>
            <Label class="text-ink dark:text-ink min-w-48 grow space-y-2">
              <span>Username</span>
              <Input placeholder="Username of an existing user" bind:value={addUsername} />
            </Label>
            <ActionButton intent="create" type="submit" disabled={!isAddValid}>
              Add player
            </ActionButton>
          </form>
          <p class="text-muted text-sm">
            {#if isGM}
              New to Mechanus? <a href="/users/invites" class="link">Create an invite link</a>, then
              add them here once they have signed up.
            {:else}
              New to Mechanus? Ask a GM for an invite link, then add them here once they have signed
              up.
            {/if}
          </p>
        {/if}
        <ErrorMessage title="Players" error={playersError} />
      </section>

      <Characters {campaign} {currentUserId} {isGM} />

      {#if isGM}
        <Definitions campaignId={campaign.id} />
      {/if}

      {#if campaign.canManage}
        <form class="panel space-y-4" onsubmit={handleSave}>
          <Heading tag="h3" class="text-ink dark:text-ink text-lg">Edit campaign</Heading>
          <Label class="text-ink dark:text-ink space-y-2">
            <span>Name</span>
            <Input required bind:value={editName} />
          </Label>
          <Label class="text-ink dark:text-ink space-y-2">
            <span>Description</span>
            <Textarea class="w-full" rows={4} bind:value={editDescription} />
          </Label>
          <Label class="text-ink dark:text-ink space-y-2">
            <span>Measuring distance</span>
            <Select items={diagonalRules} bind:value={editDiagonalRule} />
          </Label>
          <Label class="text-ink dark:text-ink space-y-2">
            <span>Feet per square</span>
            <Input type="number" min="0.1" max="5280" step="any" bind:value={editFeetPerSquare} />
          </Label>
          <ActionButton intent="create" type="submit" disabled={!isEditValid}>Save</ActionButton>
          {#if editSuccess}
            <p class="text-ok-700 dark:text-ok-400 text-sm" role="status">{editSuccess}</p>
          {/if}
          <ErrorMessage title="Edit campaign" error={editError} />
        </form>

        {#if campaign.canDelete}
          <section class="panel border-error-300 dark:border-error-900 space-y-2">
            <Heading tag="h3" class="text-ink dark:text-ink text-lg">Danger zone</Heading>
            <ActionButton
              intent="delete"
              onclick={() => ((deleteError = null), (deleteOpen = true))}
            >
              Delete campaign
            </ActionButton>
          </section>
        {/if}
      {/if}
    </div>

    <Modal title="Delete campaign" bind:open={deleteOpen} size="sm">
      <p>
        Delete <strong>{campaign.name}</strong>? Its players lose access to it. This can't be undone
        from the app.
      </p>
      <div class="flex gap-2">
        <ActionButton intent="delete" onclick={handleDelete}>Delete</ActionButton>
        <Button color="alternative" onclick={() => (deleteOpen = false)}>Cancel</Button>
      </div>
      <ErrorMessage error={deleteError} />
    </Modal>
  {:else}
    <ErrorMessage title="Campaign" error={errorObj} />
  {/if}
</Page>

<Footer />
