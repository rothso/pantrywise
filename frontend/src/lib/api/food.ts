import { createClient } from '@connectrpc/connect';
import { createConnectTransport } from '@connectrpc/connect-web';
import { API_URL } from '$app/env/public';
import { FoodService, type Food } from '$lib/gen/pantrywise/grocery/v1/food_pb';

const transport = createConnectTransport({ baseUrl: API_URL });
const foodClient = createClient(FoodService, transport);

export type FoodOption = Pick<Food, 'foodId' | 'name'>;

export const searchFoods = async (query: string, signal?: AbortSignal): Promise<FoodOption[]> => {
  const response = await foodClient.searchFoods({ query, excludedFoodIds: [] }, { signal });
  return response.foods.map(({ foodId, name }) => ({ foodId, name }));
};
