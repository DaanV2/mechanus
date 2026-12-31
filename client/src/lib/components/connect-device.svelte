<script lang="ts">
  import { connectUrls } from '#lib/devices/connect-urls.ts';
  import { deviceHandler } from '#lib/handlers/devices.ts';
  import { Radio } from 'flowbite-svelte';
  import QRCode from 'qrcode';
  import { onMount } from 'svelte';

  let urls = $state<string[]>([]);
  let selected = $state('');
  let qrCode = $state('');
  let failed = $state(false);

  onMount(async () => {
    try {
      urls = connectUrls(await deviceHandler.addresses(), window.location);
      selected = urls[0] ?? '';
    } catch {
      failed = true;
    }
  });

  $effect(() => {
    const url = selected;
    if (!url) return;

    QRCode.toDataURL(url, { margin: 1, width: 192 }).then((data) => {
      // A slower, earlier code may not replace the one of the address picked since
      if (url === selected) qrCode = data;
    });
  });
</script>

<section class="panel flex flex-wrap items-center gap-6">
  <div class="space-y-2">
    <h2 class="text-ink text-lg font-bold">Connect a device</h2>
    {#if failed}
      <p class="text-muted">The addresses of the server couldn't be loaded.</p>
    {:else}
      <p class="text-muted">Scan the code, or type the address on a device on the same network.</p>
      {#each urls as url (url)}
        <Radio name="connect-url" value={url} bind:group={selected}>
          <code class="text-ink">{url}</code>
        </Radio>
      {/each}
      <p class="text-muted text-sm">
        If a device can't open the name (some older phones and TVs), use the number.
      </p>
    {/if}
  </div>

  {#if qrCode}
    <img src={qrCode} alt={`QR code of ${selected}`} width="192" height="192" />
  {/if}
</section>
