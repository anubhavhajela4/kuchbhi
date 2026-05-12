export const apiBaseUrl = process.env.NEXT_PUBLIC_API_BASE_URL?.replace(
  /\/$/,
  "",
);

if (!apiBaseUrl) {
  throw new Error("NEXT_PUBLIC_API_BASE_URL is required");
}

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

export async function apiPost<TResponse, TBody = unknown>(
  path: string,
  body: TBody,
  accessToken?: string,
): Promise<TResponse> {
  return apiRequest<TResponse, TBody>("POST", path, { accessToken, body });
}

export async function apiPatch<TResponse, TBody = unknown>(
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

  const token = options.accessToken || (typeof window !== "undefined" ? localStorage.getItem("auth_token") : null);
  if (token) {
    headers.set("Authorization", `Bearer ${token}`);
  }

  const response = await fetch(`${apiBaseUrl}${path}`, {
    method,
    headers,
    body:
      options.body === undefined ? undefined : JSON.stringify(options.body),
    cache: "no-store",
    credentials: "include",
  });

  if (!response.ok) {
    const errorPayload = await readErrorPayload(response);
    const details = errorPayload ? `: ${errorPayload}` : "";

    throw new Error(
      `${method} ${path} failed with status ${response.status}${details}`,
    );
  }

  if (response.status === 204) {
    return undefined as TResponse;
  }

  return response.json() as Promise<TResponse>;
}

async function readErrorPayload(response: Response): Promise<string | null> {
  const text = await response.text();

  if (!text) {
    return null;
  }

  try {
    return JSON.stringify(JSON.parse(text));
  } catch {
    return text;
  }
}
