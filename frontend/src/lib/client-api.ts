import { fetchApi } from "./api";

export async function clientFetchApi(endpoint: string, options: any = {}) {
  return fetchApi(endpoint, options);
}
