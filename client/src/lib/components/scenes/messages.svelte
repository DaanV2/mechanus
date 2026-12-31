<script lang="ts">
  import { timestampDate } from '@bufbuild/protobuf/wkt';
  import { Heading, Toast, ToastContainer } from 'flowbite-svelte';
  import { onDestroy, untrack } from 'svelte';
  import type { ExternalMessage } from '../../../proto/events/v1/events_pb';

  /** The messages of external clients, oldest first. Undefined until they are read */
  let { messages }: { messages: ExternalMessage[] | undefined } = $props();

  /** How long a popup stays */
  const TOAST_MS = 8000;

  let toasts = $state<ExternalMessage[]>([]);
  let seen: Set<string> | undefined; // Of what was there when the page opened, nothing pops up
  const timers: ReturnType<typeof setTimeout>[] = [];

  const newestFirst = $derived([...(messages ?? [])].reverse());

  const dismiss = (id: string) => (toasts = toasts.filter((toast) => toast.id !== id));

  $effect(() => {
    if (!messages) {
      toasts = []; // Also when they may not be seen anymore
      return;
    }
    const current = messages;
    untrack(() => {
      const fresh = seen ? current.filter((message) => !seen!.has(message.id)) : [];
      seen = new Set(current.map((message) => message.id));
      for (const message of fresh) {
        toasts = [...toasts, message];
        timers.push(setTimeout(() => dismiss(message.id), TOAST_MS));
      }
    });
  });

  onDestroy(() => timers.forEach(clearTimeout));
</script>

{#if newestFirst.length > 0}
  <section class="panel space-y-2" data-testid="external-messages">
    <Heading tag="h3" class="text-xl">Messages</Heading>
    <ul class="max-h-48 space-y-1 overflow-y-auto">
      {#each newestFirst as message (message.id)}
        <li class="text-ink">
          <span class="text-muted">
            {message.sentAt ? timestampDate(message.sentAt).toLocaleTimeString() : ''}
          </span>
          <strong>{message.sender}:</strong>
          {message.text}
        </li>
      {/each}
    </ul>
  </section>
{/if}

<ToastContainer position="bottom-right">
  {#each toasts as toast (toast.id)}
    <Toast onclose={() => dismiss(toast.id)}>
      <strong>{toast.sender}:</strong>
      {toast.text}
    </Toast>
  {/each}
</ToastContainer>
