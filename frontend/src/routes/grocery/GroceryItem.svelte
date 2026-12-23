<script lang="ts">
  import type { GroceryListItem } from '$lib/gen/pantrywise/grocery/v1/grocery_pb';
  import CheckIcon from '@lucide/svelte/icons/check';

  interface Props {
    item: GroceryListItem;
  }

  const { item }: Props = $props();

  let checked = $state(false);
</script>

<label
  class={[
    'flex cursor-pointer gap-4 rounded-md bg-gray-800 p-5 shadow-md select-none',
    checked && 'line-through opacity-30',
  ]}
>
  <input type="checkbox" bind:checked class="peer sr-only" />
  <span
    class={[
      'mt-0.5 flex size-5 shrink-0 items-center justify-center rounded-lg border shadow-xs transition-shadow',
      'peer-focus-visible:border-ring peer-focus-visible:ring-3 peer-focus-visible:ring-ring/50',
      {
        'border-primary bg-primary text-primary-foreground': checked,
        'border-input dark:bg-input/30': !checked,
      },
    ]}
  >
    {#if checked}
      <CheckIcon class="size-4.5" />
    {/if}
  </span>
  <span class="flex grow flex-col">
    <span class="flex items-center justify-between gap-2">
      <span>{item.foodName}</span>
      <span class="text-sm text-gray-400">{item.quantity} {item.unit}</span>
    </span>
    {#if item.relatedRecipes.length > 0}
      <span class="text-sm text-gray-400 italic">
        {item.relatedRecipes.map((recipe) => recipe.name).join(', ')}
      </span>
    {/if}
  </span>
</label>
