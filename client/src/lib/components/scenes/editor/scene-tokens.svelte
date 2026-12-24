<!-- Editor of the tokens only this scene has. -->
<script lang="ts">
  import LookFields from '#lib/components/tokens/look-fields.svelte';
  import type { TokenImage } from '#lib/components/tokens/token.ts';
  import { create } from '@bufbuild/protobuf';
  import { Button, Heading, Input, Label } from 'flowbite-svelte';
  import { TokenConfigSchema, type TokenConfig } from '../../../../proto/scenes/v1/authoring_pb';

  interface Props {
    tokens: TokenConfig[];
    images: TokenImage[];
    onremove: (id: string) => void;
  }
  let { tokens = $bindable(), images, onremove }: Props = $props();

  let newId = $state('');

  function add() {
    const id = newId.trim();
    if (!id || tokens.some((t) => t.id === id)) return;
    tokens.push(create(TokenConfigSchema, { id, name: id }));
    newId = '';
  }

  function remove(i: number) {
    const [token] = tokens.splice(i, 1);
    onremove(token.id);
  }
</script>

<section class="space-y-2" aria-label="Scene tokens">
  <Heading tag="h3" class="text-xl">Scene tokens</Heading>
  <p class="text-muted text-sm">Tokens only the entities of this scene can use.</p>

  {#each tokens as token, i (token)}
    <div
      class="border-line space-y-2 rounded-lg border p-3"
      data-testid={`scene-token-${token.id}`}
    >
      <div class="flex flex-wrap items-end gap-2">
        <span class="font-medium">{token.id}</span>
        <Label class="space-y-1">
          <span>Token name</span>
          <Input type="text" size="sm" required bind:value={token.name} />
        </Label>
        <Button size="xs" color="red" outline onclick={() => remove(i)}>Remove token</Button>
      </div>
      <LookFields bind:looks={token.looks} {images} />
    </div>
  {/each}

  <div class="flex flex-wrap items-center gap-2">
    <div class="w-48">
      <Input
        type="text"
        size="sm"
        aria-label="New token ID"
        placeholder="goblin"
        bind:value={newId}
        onkeydown={(event: KeyboardEvent) => {
          if (event.key !== 'Enter') return;
          event.preventDefault();
          add();
        }}
      />
    </div>
    <Button size="xs" color="alternative" onclick={add}>Add token</Button>
  </div>
</section>
