import { createClient } from '@connectrpc/connect';
import { createConnectTransport } from '@connectrpc/connect-web';
import { API_URL } from '$app/env/public';
import { GroceryService } from '$lib/gen/pantrywise/grocery/v1/grocery_pb';

const transport = createConnectTransport({ baseUrl: API_URL });
const groceryClient = createClient(GroceryService, transport);

export const getGroceries = async () => {
  const response = await groceryClient.listGroceryLists({});
  return response.groceryLists;
};

export const addGroceryItem = async (listId: string, foodId: string) => {
  return await groceryClient.addGroceryItem({ listId, foodId });
};
