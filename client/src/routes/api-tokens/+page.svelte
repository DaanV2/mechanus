<script lang="ts">
  import { goto } from '$app/navigation';
  import ActionButton from '#lib/components/buttons/action-button.svelte';
  import ErrorMessage from '#lib/components/error-message.svelte';
  import type { MechanusError } from '#lib/components/errors.ts';
  import Footer from '#lib/components/footer.svelte';
  import NavBar from '#lib/components/nav-bar.svelte';
  import Page from '#lib/components/page.svelte';
  import { userHandler } from '#lib/handlers/user.ts';
  import { createEventApiClient } from '#lib/stores/clients.ts';
  import { timestampDate, timestampFromDate } from '@bufbuild/protobuf/wkt';
  import {
    Checkbox,
    Input,
    Label,
    Table,
    TableBody,
    TableBodyCell,
    TableBodyRow,
    TableHead,
    TableHeadCell
  } from 'flowbite-svelte';
  import { onMount } from 'svelte';
  import { Scope, type ApiToken } from '../../proto/events/v1/events_pb';

  // A record, so the type check fails when a scope has no label
  const SCOPE_LABELS: Record<Exclude<Scope, Scope.UNSPECIFIED>, string> = {
    [Scope.ALL_EVENTS]: 'Receive every event',
    [Scope.SCENES_EVENTS]: 'Receive scene events',
    [Scope.CAMPAIGNS_EVENTS]: 'Receive campaign events',
    [Scope.CHARACTERS_EVENTS]: 'Receive character events',
    [Scope.JOURNALS_EVENTS]: 'Receive journal events',
    [Scope.SESSIONS_EVENTS]: 'Receive session events',
    [Scope.MESSAGES_EVENTS]: 'Receive messages',
    [Scope.SCENES_EXECUTE]: 'Change the scene',
    [Scope.MESSAGES_EXECUTE]: 'Send messages to the GM'
  };
  const SCOPES = Object.entries(SCOPE_LABELS).map(([value, label]) => ({
    value: Number(value) as keyof typeof SCOPE_LABELS,
    label
  }));
  const scopeLabel = (scope: Scope) =>
    scope === Scope.UNSPECIFIED ? 'Unknown' : SCOPE_LABELS[scope];

  const toDateInput = (date: Date) => date.toISOString().slice(0, 10);
  const DAY_MS = 24 * 60 * 60 * 1000;
  const daysFromNow = (days: number) => new Date(Date.now() + days * DAY_MS);
  // A day short of 2 years, so the end of the chosen day is still within what the server allows
  const latest = daysFromNow(729);

  let tokens = $state<ApiToken[]>([]);
  let name = $state('');
  let scopes = $state<Scope[]>([]);
  let expires = $state(toDateInput(daysFromNow(365)));
  let created = $state(''); // The new token, only shown now
  let errorObj = $state<MechanusError>(null);

  function toError(err: unknown): MechanusError {
    return err instanceof Error ? err : new Error('An unexpected error occurred.');
  }

  async function load() {
    try {
      tokens = (await createEventApiClient().listTokens({})).tokens;
    } catch (err) {
      errorObj = toError(err);
    }
  }

  async function create(event: Event) {
    event.preventDefault();
    errorObj = null;
    created = '';

    try {
      const response = await createEventApiClient().createToken({
        name,
        scopes,
        expiresAt: timestampFromDate(new Date(`${expires}T23:59:59`))
      });
      created = response.token;
      name = '';
      scopes = [];
      await load();
    } catch (err) {
      errorObj = toError(err);
    }
  }

  async function revoke(token: ApiToken) {
    errorObj = null;

    try {
      await createEventApiClient().revokeToken({ id: token.id });
      await load();
    } catch (err) {
      errorObj = toError(err);
    }
  }

  onMount(async () => {
    if (!(await userHandler.restore()).loggedin) {
      goto('/users/login');

      return;
    }
    if (!userHandler.isAdmin) {
      goto('/users/profile');

      return;
    }
    await load();
  });
</script>

<svelte:head>
  <title>API tokens</title>
</svelte:head>

<NavBar />

<Page width="wide">
  <div class="space-y-4">
    <h1 class="text-ink text-2xl font-bold">API tokens</h1>
    <p class="text-muted">
      For stream overlays, home automation and props that follow or control the game over the event
      API.
    </p>

    <form class="panel space-y-3" onsubmit={create}>
      <div class="flex flex-wrap items-end gap-3">
        <Label class="space-y-2">
          <span class="text-ink">Token name</span>
          <Input type="text" maxlength={64} required placeholder="Fog machine" bind:value={name} />
        </Label>
        <Label class="space-y-2">
          <span class="text-ink">Expires on</span>
          <Input
            type="date"
            required
            min={toDateInput(new Date())}
            max={toDateInput(latest)}
            bind:value={expires}
          />
        </Label>
      </div>
      <fieldset class="flex flex-wrap gap-4">
        <legend class="text-ink mb-2 text-sm">What it may do</legend>
        {#each SCOPES as scope (scope.value)}
          <Checkbox value={scope.value} bind:group={scopes}>{scope.label}</Checkbox>
        {/each}
      </fieldset>
      <ActionButton intent="create" type="submit" disabled={scopes.length === 0}>
        Create token
      </ActionButton>
    </form>

    {#if created}
      <div class="panel space-y-2" role="status">
        <p class="text-ink">Copy the token now, it is not shown again.</p>
        <code class="bg-surface text-ink block rounded p-2 break-all" data-testid="new-token">
          {created}
        </code>
      </div>
    {/if}

    <ErrorMessage error={errorObj} title="API token error" />

    <Table class="border-line overflow-hidden rounded-lg border">
      <TableHead>
        <TableHeadCell>Name</TableHeadCell>
        <TableHeadCell>Scopes</TableHeadCell>
        <TableHeadCell>Expires</TableHeadCell>
        <TableHeadCell><span class="sr-only">Actions</span></TableHeadCell>
      </TableHead>
      <TableBody>
        {#each tokens as token (token.id)}
          <TableBodyRow>
            <TableBodyCell>{token.name}</TableBodyCell>
            <TableBodyCell>{token.scopes.map(scopeLabel).join(', ')}</TableBodyCell>
            <TableBodyCell>
              {token.expiresAt ? timestampDate(token.expiresAt).toLocaleDateString() : ''}
            </TableBodyCell>
            <TableBodyCell class="text-right">
              <ActionButton intent="delete" size="xs" onclick={() => revoke(token)}>
                Revoke
              </ActionButton>
            </TableBodyCell>
          </TableBodyRow>
        {:else}
          <TableBodyRow>
            <TableBodyCell colspan={4}>No API tokens yet</TableBodyCell>
          </TableBodyRow>
        {/each}
      </TableBody>
    </Table>
  </div>
</Page>

<Footer />
