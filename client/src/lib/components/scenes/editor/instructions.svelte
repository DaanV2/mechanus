<!-- Editor of one set of instructions: the base of a scene, or what a variant overrides. -->
<script lang="ts">
  import { create } from '@bufbuild/protobuf';
  import { durationFromMs, durationMs, type Duration } from '@bufbuild/protobuf/wkt';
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
  import { isJSON } from '../../../utils/json';
  import AssetSelect from './asset-select.svelte';
  import KeyValue from './key-value.svelte';

  type Kind = 'screens' | 'lights' | 'music' | 'custom';

  interface Props {
    instructions: InstructionsConfig;
    /** The base instructions, when editing a variant: its targets can be overridden */
    base?: InstructionsConfig;
    /** The files a screen can show */
    assets: string[];
  }
  let { instructions = $bindable(), base = undefined, assets }: Props = $props();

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

  const addOverlay = (screen: ScreenConfig) =>
    screen.overlays.push(create(OverlayConfigSchema, { kind: 'custom' }));

  // Fades are edited in seconds, no duration means none
  const seconds = (duration: Duration | undefined) => (duration ? durationMs(duration) / 1000 : '');
  function duration(event: Event): Duration | undefined {
    const value = Number((event.currentTarget as HTMLInputElement).value);
    return value > 0 ? durationFromMs(Math.round(value * 1000)) : undefined;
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
              <AssetSelect bind:value={screen.asset} options={assets} />
            </Label>
            <Label class="w-40 space-y-1">
              <span>Component</span>
              <Input type="text" size="sm" bind:value={screen.component} />
            </Label>
            <Label class="w-40 space-y-1">
              <span>Handout</span>
              <Input type="text" size="sm" bind:value={screen.handout} />
            </Label>
            {#each OVERLAYS as overlay (overlay)}
              <Checkbox
                checked={screen.overlays.some((o) => o.kind === overlay)}
                onchange={(event) =>
                  setOverlay(screen, overlay, (event.currentTarget as HTMLInputElement).checked)}
              >
                {overlay} overlay
              </Checkbox>
            {/each}
          </div>
          <KeyValue bind:values={screen.params} label="Params" />
          {#each screen.overlays as overlay (overlay)}
            {#if overlay.kind === 'custom'}
              <div class="border-line space-y-2 rounded-lg border p-2">
                <div class="flex flex-wrap items-end gap-2">
                  <Label class="w-48 space-y-1">
                    <span>Overlay component</span>
                    <Input type="text" size="sm" bind:value={overlay.component} />
                  </Label>
                  <Button
                    size="xs"
                    color="red"
                    outline
                    onclick={() => screen.overlays.splice(screen.overlays.indexOf(overlay), 1)}
                  >
                    Remove overlay
                  </Button>
                </div>
                <KeyValue bind:values={overlay.params} label="Overlay params" />
              </div>
            {/if}
          {/each}
          <Button size="xs" color="alternative" onclick={() => addOverlay(screen)}>
            Add custom overlay
          </Button>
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
            <Label class="w-40 space-y-1">
              <span>Effect</span>
              <Input type="text" size="sm" placeholder="candle" bind:value={light.effect} />
            </Label>
            <Label class="w-28 space-y-1">
              <span>Fade (seconds)</span>
              <Input
                type="number"
                size="sm"
                min="0"
                step="any"
                value={seconds(light.fade)}
                onchange={(event) => (light.fade = duration(event))}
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
            <Label class="w-32 space-y-1">
              <span>Cross fade (seconds)</span>
              <Input
                type="number"
                size="sm"
                min="0"
                step="any"
                value={seconds(music.crossFade)}
                onchange={(event) => (music.crossFade = duration(event))}
              />
            </Label>
            <Checkbox bind:checked={music.shuffle}>Shuffle</Checkbox>
            <Checkbox bind:checked={music.loop}>Loop</Checkbox>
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
      <Button size="xs" color="alternative" onclick={() => add(kind)}>
        Add {title.toLowerCase()} target
      </Button>
    </div>
  </section>
{/each}
