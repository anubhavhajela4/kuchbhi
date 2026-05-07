const apiBaseUrl =
  process.env.NEXT_PUBLIC_API_BASE_URL?.replace(/\/$/, "") ??
  "http://localhost:8080";

type RequestOptions<TBody> = {
  accessToken?: string;
  body?: TBody;
};

export async function apiGet<TResponse>(
  path: string,
  accessToken?: string,
): Promise<TResponse> {
  return apiRequest<TResponse, never>("GET", path, { accessToken });
}

export async function apiPost<TResponse, TBody>(
  path: string,
  body: TBody,
  accessToken?: string,
): Promise<TResponse> {
  return apiRequest<TResponse, TBody>("POST", path, { accessToken, body });
}

export async function apiPatch<TResponse, TBody>(
  path: string,
  body: TBody,
  accessToken?: string,
): Promise<TResponse> {
  return apiRequest<TResponse, TBody>("PATCH", path, { accessToken, body });
}

export async function apiDelete<TResponse>(
  path: string,
  accessToken?: string,
): Promise<TResponse> {
  return apiRequest<TResponse, never>("DELETE", path, { accessToken });
}

async function apiRequest<TResponse, TBody>(
  method: string,
  path: string,
  options: RequestOptions<TBody>,
): Promise<TResponse> {
  const headers = new Headers({
    Accept: "application/json",
  });

  if (options.body !== undefined) {
    headers.set("Content-Type", "application/json");
  }

  if (options.accessToken) {
    headers.set("Authorization", `Bearer ${options.accessToken}`);
  }

  const response = await fetch(`${apiBaseUrl}${path}`, {
    method,
    headers,
    body:
      options.body === undefined ? undefined : JSON.stringify(options.body),
    cache: "no-store",
  });

  if (!response.ok) {
    throw new Error(`API request failed with status ${response.status}`);
  }

  return response.json() as Promise<TResponse>;
}
