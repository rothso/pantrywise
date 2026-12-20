<script lang="ts" generics="T">
  import { Combobox as ComboboxPrimitive } from 'bits-ui';
  import LoaderCircleIcon from '@lucide/svelte/icons/loader-circle';
  import SearchIcon from '@lucide/svelte/icons/search';
  import { onMount, tick } from 'svelte';
  import { cn } from '$lib/utils';

  interface Props<T> {
    search: (query: string, signal: AbortSignal) => Promise<T[]>;
    getKey: (item: T) => string;
    getLabel: (item: T) => string;
    getMeta?: (item: T) => string;
    onselect?: (item: T) => void;
    id?: string;
    placeholder?: string;
    disabled?: boolean;
    class?: string;
  }

  let {
    search,
    getKey,
    getLabel,
    getMeta,
    onselect,
    id,
    placeholder = 'Search',
    disabled = false,
    class: className,
  }: Props<T> = $props();

  const DEBOUNCE_MS = 180;

  let open = $state(false);
  let query = $state('');
  let value = $state('');
  let items = $state.raw<T[]>([]);
  let loading = $state(false);
  let debouncing = $state(false);
  let failed = $state(false);
  let highlightedId: string | null = null;

  let inputEl = $state<HTMLInputElement | null>(null);
  let debounceTimer: ReturnType<typeof setTimeout> | undefined;
  let request: AbortController | undefined;

  const trimmedQuery = $derived(query.trim());
  // True while a search is scheduled or in flight. The current list stays on
  // screen during this window — bold match hints update live via trimmedQuery —
  // so a loading row only appears when there is nothing to show yet.
  const searching = $derived(debouncing || loading);

  onMount(() => {
    void runSearch('');

    return () => {
      clearTimeout(debounceTimer);
      request?.abort();
    };
  });

  async function runSearch(term: string) {
    request?.abort();
    const current = new AbortController();
    request = current;
    debouncing = false;
    loading = true;
    failed = false;

    try {
      const results = await search(term, current.signal);
      if (current.signal.aborted) return;
      items = results;
    } catch {
      if (current.signal.aborted) return;
      failed = true;
      items = [];
    } finally {
      if (!current.signal.aborted) loading = false;
    }

    // bits-ui re-highlights its first candidate on every input event, but our
    // results arrive asynchronously — without this, nothing stays highlighted
    // after a result swap until the next keystroke. Re-run its own handler
    // (via a synthetic 'input' event) against the fresh DOM instead.
    if (current.signal.aborted || !open) return;
    await tick();
    inputEl?.dispatchEvent(new Event('input', { bubbles: true }));
  }

  function scheduleLoad(term: string) {
    clearTimeout(debounceTimer);
    debouncing = true;
    const delay = term.trim() === '' ? 0 : DEBOUNCE_MS;
    debounceTimer = setTimeout(() => void runSearch(term.trim()), delay);
  }

  function handleInput(event: Event & { currentTarget: EventTarget & HTMLInputElement }) {
    // Synthetic 'input' events (our own re-highlight dispatch) are not user edits.
    if (!event.isTrusted) return;
    query = event.currentTarget.value;
    scheduleLoad(query);
  }

  function handleOpen() {
    if (!open) open = true;
  }

  async function handleValueChange(next: string) {
    if (!next) return;

    const selected = items.find((item) => getKey(item) === next);
    if (!selected) return;

    value = '';
    query = '';
    clearTimeout(debounceTimer);
    // resetInput's synthetic 'input' event is untrusted and no longer triggers a
    // reload, so refresh the unfiltered list explicitly for the next open.
    void runSearch('');
    onselect?.(selected);

    await tick();
    resetInput();
  }

  function resetInput() {
    if (!inputEl) return;

    inputEl.value = '';
    // Keep bits-ui's internal input value in sync so the selected label doesn't reappear.
    inputEl.dispatchEvent(new Event('input', { bubbles: true }));
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key !== 'Enter') return;

    // Enter drives selection in the open menu; it must never implicitly submit
    // the surrounding form, which would race with selection-driven state updates.
    event.preventDefault();

    if (!open) return;

    // Select the highlighted candidate ourselves: bits-ui's combobox has no
    // Enter handling, so relying on it would leave Enter a no-op.
    if (highlightedId !== null && items.some((item) => getKey(item) === highlightedId)) {
      open = false;
      void handleValueChange(highlightedId);
      return;
    }

    // Fall back to the first result — e.g. when the highlighted item was
    // removed by a result update and nothing is highlighted anymore.
    const first = items[0];
    if (!first) return;

    open = false;
    void handleValueChange(getKey(first));
  }

  function matchParts(name: string, term: string) {
    if (!term) return [{ text: name, match: false }];

    const index = name.toLowerCase().indexOf(term.toLowerCase());
    if (index === -1) return [{ text: name, match: false }];

    return [
      { text: name.slice(0, index), match: false },
      { text: name.slice(index, index + term.length), match: true },
      { text: name.slice(index + term.length), match: false },
    ];
  }
</script>

<ComboboxPrimitive.Root
  type="single"
  bind:open
  bind:value
  {disabled}
  onValueChange={handleValueChange}
>
  <div class={cn('relative w-full', className)}>
    <ComboboxPrimitive.Input
      bind:ref={inputEl}
      {id}
      class="w-full rounded-md bg-gray-800/60 p-5 pr-12 text-sm text-gray-300 shadow-md outline-none placeholder:text-gray-500 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500 disabled:cursor-not-allowed disabled:opacity-50"
      {placeholder}
      aria-label={placeholder}
      autocomplete="off"
      onclick={handleOpen}
      oninput={handleInput}
      onkeydown={handleKeydown}
    />
    <span class="pointer-events-none absolute inset-y-0 right-4 flex items-center text-gray-500">
      {#if searching}
        <LoaderCircleIcon class="size-5 animate-spin" />
      {:else}
        <SearchIcon class="size-5" />
      {/if}
    </span>
  </div>

  <ComboboxPrimitive.Portal>
    <ComboboxPrimitive.Content
      class="z-50 w-[var(--bits-combobox-anchor-width)] min-w-[var(--bits-combobox-anchor-width)] rounded-md border border-gray-700 bg-gray-800 p-2 shadow-xl outline-none"
      sideOffset={8}
      align="start"
    >
      <ComboboxPrimitive.Viewport class="max-h-72 overflow-y-auto">
        <ComboboxPrimitive.Group>
          <ComboboxPrimitive.GroupHeading
            class="px-2 pt-1 pb-2 text-xs font-medium tracking-wide text-gray-500"
          >
            Results
          </ComboboxPrimitive.GroupHeading>
          {#if failed}
            <p class="px-3 py-6 text-center text-sm text-gray-500">Couldn't load options.</p>
          {:else if items.length === 0 && searching}
            <p class="px-3 py-6 text-center text-sm text-gray-500">Searching…</p>
          {:else if items.length === 0}
            <p class="px-3 py-6 text-center text-sm text-gray-500">No options found.</p>
          {:else}
            {#each items as item (getKey(item))}
              <ComboboxPrimitive.Item
                value={getKey(item)}
                label={getLabel(item)}
                class="flex w-full cursor-pointer items-center justify-between gap-3 rounded-sm px-3 py-2.5 text-sm text-gray-300 outline-none select-none data-highlighted:bg-gray-700/50"
                onHighlight={() => (highlightedId = getKey(item))}
                onUnhighlight={() => {
                  if (highlightedId === getKey(item)) highlightedId = null;
                }}
              >
                <span class="truncate">
                  {#each matchParts(getLabel(item), trimmedQuery) as part, index (index)}
                    {#if part.match}
                      <span class="font-semibold text-white">{part.text}</span>
                    {:else}
                      {part.text}
                    {/if}
                  {/each}
                </span>
                {#if getMeta}
                  <span class="shrink-0 text-xs text-gray-500">{getMeta(item)}</span>
                {/if}
              </ComboboxPrimitive.Item>
            {/each}
          {/if}
        </ComboboxPrimitive.Group>
      </ComboboxPrimitive.Viewport>
    </ComboboxPrimitive.Content>
  </ComboboxPrimitive.Portal>
</ComboboxPrimitive.Root>
