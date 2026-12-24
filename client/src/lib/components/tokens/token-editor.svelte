<script lang="ts">
  import ActionButton from '#lib/components/buttons/action-button.svelte';
  import LookFields from './look-fields.svelte';
  import type { TokenImage, TokenLookDraft } from './token';

  interface Props {
    /** What the token is of, used in the labels */
    subject: string;
    /** The looks being edited, the first one is used unless another is picked */
    looks: TokenLookDraft[];
    /** The images a look can use */
    images: TokenImage[];
    busy?: boolean;
    onsave: () => void;
  }

  let { subject, looks = $bindable(), images, busy = false, onsave }: Props = $props();

  function save(event: SubmitEvent) {
    event.preventDefault();
    onsave();
  }
</script>

<form class="space-y-2" aria-label={`Token of ${subject}`} onsubmit={save}>
  <LookFields bind:looks {images} />

  <div>
    <ActionButton intent="create" size="xs" type="submit" disabled={busy}>Save token</ActionButton>
  </div>
</form>
