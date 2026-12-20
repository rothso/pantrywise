<script lang="ts">
  import type { GroceryList } from '$lib/gen/pantrywise/grocery/v1/grocery_pb';
  import { ServerCombobox } from '$lib/components/ui/server-combobox';
  import { searchFoods } from '$lib/api/food';
  import GroceryItem from './GroceryItem.svelte';

  interface Props {
    groceryLists: GroceryList[];
  }

  const { groceryLists }: Props = $props();

  let addingByListId = $state<Record<string, boolean>>({});
  let errorByListId = $state<Record<string, string>>({});
  const META_PLACEHOLDER = 'In pantry';

  async function requestAddItem(listId: string, itemId: string) {
    addingByListId[listId] = true;
    errorByListId[listId] = '';

    try {
      const body = new FormData();
      body.set('listId', listId);
      body.set('itemId', itemId);

      const response = await fetch(`?/addItem`, {
        method: 'POST',
        body,
      });

      if (!response.ok) {
        errorByListId[listId] = 'Unable to add grocery item.';
      }
    } finally {
      addingByListId[listId] = false;
    }
  }
</script>

<div class="flex w-full flex-col gap-4 p-4">
  {#each groceryLists as groceryList (groceryList.listId)}
    <section class="w-full">
      <div class="mb-4 flex items-center gap-2">
        <div class="flex items-center gap-2">
          <h2 class="text-2xl font-semibold">{groceryList.name}</h2>
          <span class="rounded-md bg-gray-800 px-2 py-1 text-sm text-gray-400">
            {groceryList.items.length} items
          </span>
        </div>
      </div>
      <div class="mb-4">
        <label class="sr-only" for="new-item-{groceryList.listId}">
          New item for {groceryList.name}
        </label>
        <ServerCombobox
          id="new-item-{groceryList.listId}"
          disabled={addingByListId[groceryList.listId]}
          placeholder="Search for a food"
          search={searchFoods}
          getKey={(food) => food.foodId}
          getLabel={(food) => food.name}
          getMeta={() => META_PLACEHOLDER}
          onselect={(food) => void requestAddItem(groceryList.listId, food.foodId)}
        />
      </div>
      {#if errorByListId[groceryList.listId]}
        <p class="mb-4 text-sm text-red-400" role="alert">
          {errorByListId[groceryList.listId]}
        </p>
      {/if}
      <div class="mb-4 flex flex-col gap-2">
        {#each groceryList.items as item (item.itemId)}
          <GroceryItem {item} />
        {/each}
        {#if groceryList.items.length === 0}
          <p class="text-gray-500">No items yet.</p>
        {/if}
      </div>
    </section>
  {/each}
  {#if groceryLists.length === 0}
    <p class="text-gray-500">No grocery lists yet.</p>
  {/if}
</div>
