<!-- Editor of the presets of a scene: named payloads per custom target. -->
<script lang="ts">
  import { create } from '@bufbuild/protobuf';
  import { Button, Heading, Input, Label, Textarea } from 'flowbite-svelte';
  import {
    PresetConfigSchema,
    PresetListSchema,
    type PresetList
  } from '../../../../proto/scenes/v1/authoring_pb';
  import { isJSON } from '../../../utils/json';

  interface Props {
    presets: { [target: string]: PresetList };
    /** The custom targets of the scene, offered for a new preset */
    targets: string[];
  }
  let { presets = $bindable(), targets }: Props = $props();

  let target = $state('');

  function add() {
    const name = target.trim();
    if (!name) return;
    presets[name] ??= create(PresetListSchema, {});
    presets[name].presets.push(create(PresetConfigSchema, { payloadJson: '{}' }));
    target = '';
  }

  function remove(name: string, i: number) {
    presets[name].presets.splice(i, 1);
    if (presets[name].presets.length === 0) delete presets[name];
  }
</script>

<section class="space-y-2" aria-label="Presets">
  <Heading tag="h3" class="text-xl">Presets</Heading>
  <p class="text-muted text-sm">Buttons on the game master page that send a custom payload.</p>

  {#each Object.keys(presets).sort() as name (name)}
    <div class="border-line space-y-2 rounded-lg border p-3" data-testid={`presets-${name}`}>
      <span class="font-medium">{name}</span>
      {#each presets[name].presets as preset, i (preset)}
        <div class="flex flex-wrap items-end gap-2">
          <Label class="w-40 space-y-1">
            <span>Preset ID</span>
            <Input type="text" size="sm" required bind:value={preset.id} />
          </Label>
          <Label class="w-40 space-y-1">
            <span>Preset name</span>
            <Input type="text" size="sm" bind:value={preset.name} />
          </Label>
          <Label class="min-w-48 grow space-y-1">
            <span>Preset payload (JSON)</span>
            <Textarea
              rows={1}
              class="w-full font-mono text-sm"
              bind:value={preset.payloadJson}
              aria-invalid={!isJSON(preset.payloadJson)}
            />
          </Label>
          <Button size="xs" color="red" outline onclick={() => remove(name, i)}>
            Remove preset
          </Button>
          {#if !isJSON(preset.payloadJson)}
            <p class="w-full text-sm text-red-600 dark:text-red-400">Not valid JSON</p>
          {/if}
        </div>
      {/each}
    </div>
  {/each}

  <div class="flex flex-wrap items-center gap-2">
    <div class="w-48">
      <Input
        type="text"
        size="sm"
        aria-label="Preset target"
        placeholder="Custom target"
        list="preset-targets"
        bind:value={target}
        onkeydown={(event: KeyboardEvent) => {
          if (event.key !== 'Enter') return;
          event.preventDefault();
          add();
        }}
      />
    </div>
    <datalist id="preset-targets">
      {#each targets as name (name)}
        <option value={name}></option>
      {/each}
    </datalist>
    <Button size="xs" color="alternative" onclick={add}>Add preset</Button>
  </div>
</section>
