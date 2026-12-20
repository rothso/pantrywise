import { fail } from '@sveltejs/kit';
import type { Actions } from './$types';
import { getGroceries } from '$lib/api/grocery';

export const load = async () => {
  return {
    groceryLists: await getGroceries(),
  };
};

export const actions: Actions = {
  addItem: async ({ request }) => {
    const formData = await request.formData();
    const listId = formData.get('listId');
    const itemId = formData.get('itemId');

    if (
      typeof listId !== 'string' ||
      !listId.trim() ||
      typeof itemId !== 'string' ||
      !itemId.trim()
    ) {
      return fail(400, { error: 'Select a food to add.' });
    }

    // The AddGroceryItem RPC is still unimplemented upstream — log the payload
    // instead of calling addGroceryItem(listId, itemId) until it lands.
    console.log('[addItem] payload:', { listId, itemId });

    return { success: true };
  },
};
