<!-- Editor of one set of instructions: the base of a scene, or what a variant overrides. -->
<script lang="ts">
  import { create } from '@bufbuild/protobuf';
  import { Button, Checkbox, Heading, Input, Label, Select, Textarea } from 'flowbite-svelte';
  import {
    CustomConfigSchema,
    LightConfigSchema,
    MusicConfigSchema,
    OverlayConfigSchema,
    ScreenConfigSchema,
    type InstructionsConfig,
    type ScreenConfig
  } from '../../../../proto/scenes/v1/authoring_pb';

  type Kind = 'screens' | 'lights' | 'music' | 'custom';

  type Props = {
    instructions: InstructionsConfig;
    /** The base instructions, when editing a variant: its targets can be overridden */
    base?: InstructionsConfig;
  };
  let { instructions = $bindable(), base = undefined }: Props = $props();

  const KINDS: { kind: Kind; title: string }[] = [
    { kind: 'screens', title: 'Screens' },
    { kind: 'lights', title: 'Lights' },
    { kind: 'music', title: 'Music' },
    { kind: 'custom', title: 'Custom' }
  ];
  const VIEWS = ['battlemap', 'scenery', 'infoboard', 'custom', 'splash', 'blank'].map((view) => ({
    value: view,
    name: view
  }));
  const ACTIONS = ['play', 'pause', 'stop'].map((action) => ({ value: action, name: action }));
  const OVERLAYS = ['entities', 'initiative'];

  let names = $state<Record<Kind, string>>({ screens: '', lights: '', music: '', custom: '' });

  const fresh = {
    screens: () => create(ScreenConfigSchema, { view: 'blank' }),
    lights: () => create(LightConfigSchema, { on: true, color: '#ffffff', brightness: 1 }),
    music: () => create(MusicConfigSchema, { action: 'play', volume: 0.5 }),
    custom: () => create(CustomConfigSchema, { payloadJson: '{}' })
  };

  function add(kind: Kind) {
    const name = names[kind].trim();
    if (!name || name in instructions[kind]) return;

    // Overriding a base target starts from what the base has
    const from = base?.[kind][name];
    Object.assign(instructions[kind], {
      [name]: from ? $state.snapshot(from) : fresh[kind]()
    });
    names[kind] = '';
  }

  function remove(kind: Kind, target: string) {
    delete instructions[kind][target];
  }

  const overridable = (kind: Kind) =>
    Object.keys(base?.[kind] ?? {}).filter((target) => !(target in instructions[kind]));

  function setOverlay(screen: ScreenConfig, kind: string, on: boolean) {
    if (on) screen.overlays.push(create(OverlayConfigSchema, { kind }));
    else screen.overlays = screen.overlays.filter((overlay) => overlay.kind !== kind);
  }

  function isJSON(text: string) {
    try {
      JSON.parse(text);
      return true;
    } catch {
      return false;
    }
  }
</script>

{#snippet header(kind: Kind, target: string)}
  <div class="flex items-center justify-between gap-2">
    <span class="font-medium">{target}</span>
    <Button size="xs" color="red" outline onclick={() => remove(kind, target)}>Remove</Button>
  </div>
{/snippet}

{#each KINDS as { kind, title } (kind)}
  <section class="space-y-2 py-2" aria-label={title} data-testid={`instructions-${kind}`}>
    <Heading tag="h4" class="text-lg">{title}</Heading>

    {#each Object.keys(instructions[kind]).sort() as target (target)}
      <div class="border-line space-y-2 rounded-lg border p-3" data-testid={`${kind}-${target}`}>
        {@render header(kind, target)}

        {#if kind === 'screens'}
          {@const screen = instructions.screens[target]}
          <div class="flex flex-wrap items-end gap-2">
            <Label class="w-40 space-y-1">
              <span>View</span>
              <Select size="sm" items={VIEWS} bind:value={screen.view} placeholder="" />
            </Label>
            <Label class="min-w-48 grow space-y-1">
              <span>Asset</span>
              <Input type="text" size="sm" placeholder="maps/cave.png" bind:value={screen.asset} />
            </Label>
            {#each OVERLAYS as overlay (overlay)}
              <Checkbox
                checked={screen.overlays.some((o) => o.kind === overlay)}
                onchange={(event) =>
                  setOverlay(screen, overlay, (event.currentTarget as HTMLInputElement).checked)}
                >{overlay} overlay</Checkbox
              >
            {/each}
          </div>
        {:else if kind === 'lights'}
          {@const light = instructions.lights[target]}
          <div class="flex flex-wrap items-end gap-3">
            <Checkbox bind:checked={light.on}>On</Checkbox>
            <Label class="space-y-1">
              <span>Colour</span>
              <Input type="text" size="sm" placeholder="#ffaa55" bind:value={light.color} />
            </Label>
            <Label class="w-28 space-y-1">
              <span>Brightness</span>
              <Input
                type="number"
                size="sm"
                min="0"
                max="1"
                step="any"
                value={light.brightness}
                oninput={(event) =>
                  (light.brightness = Number((event.currentTarget as HTMLInputElement).value))}
              />
            </Label>
          </div>
        {:else if kind === 'music'}
          {@const music = instructions.music[target]}
          <div class="flex flex-wrap items-end gap-2">
            <Label class="w-28 space-y-1">
              <span>Action</span>
              <Select size="sm" items={ACTIONS} bind:value={music.action} placeholder="" />
            </Label>
            <Label class="min-w-48 grow space-y-1">
              <span>Source</span>
              <Input
                type="text"
                size="sm"
                placeholder="spotify:playlist:..."
                bind:value={music.source}
              />
            </Label>
            <Label class="w-24 space-y-1">
              <span>Volume</span>
              <Input
                type="number"
                size="sm"
                min="0"
                max="1"
                step="any"
                value={music.volume}
                oninput={(event) =>
                  (music.volume = Number((event.currentTarget as HTMLInputElement).value))}
              />
            </Label>
          </div>
        {:else}
          {@const custom = instructions.custom[target]}
          <Label class="space-y-1">
            <span>Payload (JSON)</span>
            <Textarea
              rows={3}
              class="w-full font-mono text-sm"
              bind:value={custom.payloadJson}
              aria-invalid={!isJSON(custom.payloadJson)}
            />
          </Label>
          {#if !isJSON(custom.payloadJson)}
            <p class="text-sm text-red-600 dark:text-red-400">Not valid JSON</p>
          {/if}
        {/if}
      </div>
    {/each}

    <div class="flex flex-wrap items-center gap-2">
      <div class="w-48">
        <Input
          type="text"
          size="sm"
          aria-label={`New ${title.toLowerCase()} target`}
          placeholder="Target name"
          list={`targets-${kind}`}
          bind:value={names[kind]}
          onkeydown={(event: KeyboardEvent) => {
            if (event.key !== 'Enter') return;
            event.preventDefault();
            add(kind);
          }}
        />
      </div>
      <datalist id={`targets-${kind}`}>
        {#each overridable(kind) as target (target)}
          <option value={target}></option>
        {/each}
      </datalist>
      <Button size="xs" color="alternative" onclick={() => add(kind)}
        >Add {title.toLowerCase()} target</Button
      >
    </div>
  </section>
{/each}
