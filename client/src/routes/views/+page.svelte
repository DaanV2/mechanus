<script lang="ts">
  import Page from '#lib/components/page.svelte';
  import SimpleCard from '#lib/components/cards/simple.svelte';
  import Fluid from '#lib/components/collections/fluid.svelte';
  import Footer from '#lib/components/footer.svelte';
  import NavBar from '#lib/components/nav-bar.svelte';
  import { hasRole } from '#lib/authentication/roles.ts';
  import { userHandler, UserState } from '#lib/handlers/user.ts';
  import { onMount } from 'svelte';

  let userData: UserState = $state(UserState.LOGGED_OUT);

  onMount(() => {
    userData = userHandler.current;
  });
</script>

<svelte:head>
  <title>Mechanus</title>
</svelte:head>

<NavBar />

<Page width="wide" title="Views">
  <Fluid>
    {#if userData}
      {#if hasRole(userData.data?.user.roles, 'gm')}
        <SimpleCard href="/views/game-master" title="Game Master" />
      {/if}
      <SimpleCard href="/views/players" title="Player" />
    {/if}
    <SimpleCard href="/views/devices" title="Devices" />
  </Fluid>
</Page>

<Footer />
