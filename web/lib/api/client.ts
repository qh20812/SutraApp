export const API_PREFIX = "/api/v1";
export const DEFAULT_ERROR_MESSAGE = "Có lỗi xảy ra. Vui lòng thử lại.";

export interface ApiErrorInit {
  status: number;
  code?: string;
  message?: string;
  details?: unknown;
  requestId?: string;
}

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly details?: unknown;
  readonly requestId?: string;

  constructor(init: ApiErrorInit) {
    super(init.message || DEFAULT_ERROR_MESSAGE);
    this.name = "ApiError";
    this.status = init.status;
    this.code = init.code || "UNKNOWN_ERROR";
    this.details = init.details;
    this.requestId = init.requestId;
  }
}

export class ApiRedirectError extends Error {
  readonly status: number;
  readonly location: string | null;

  constructor(status: number, location: string | null) {
    super(`API trả redirect ${status}`);
    this.name = "ApiRedirectError";
    this.status = status;
    this.location = location;
  }
}

export interface ApiCallInit extends Omit<RequestInit, "body" | "headers"> {
  body?: unknown;
  headers?: Record<string, string>;
  fetchImpl?: typeof fetch;
  baseUrl?: string;
  cookie?: string;
}

function joinUrl(base: string, path: string): string {
  const cleanBase = base.replace(/\/+$/, "");
  const cleanPath = path.replace(/^\/+/, "");
  if (!cleanPath) return cleanBase || "/";
  return `${cleanBase}/${cleanPath}`;
}

function isFormData(value: unknown): value is FormData {
  return typeof FormData !== "undefined" && value instanceof FormData;
}

function internalBaseUrl(): string {
  if (typeof process !== "undefined" && process.env?.API_INTERNAL_URL) {
    return process.env.API_INTERNAL_URL;
  }
  return "http://server:8080/api/v1";
}

function prepareRequest(
  headersInit: Record<string, string> | undefined,
  body: unknown,
  options: { includeRequestedWith: boolean; cookie?: string }
): { headers: Record<string, string>; body?: BodyInit } {
  const headers: Record<string, string> = { ...(headersInit ?? {}) };
  headers["Accept"] = "application/json";
  if (options.includeRequestedWith) {
    headers["X-Requested-With"] = "sutraapp-web";
  }
  if (options.cookie) {
    headers["Cookie"] = options.cookie;
  }
  if (body === undefined) {
    return { headers };
  }
  if (isFormData(body)) {
    return { headers, body };
  }
  if (typeof body === "string") {
    return { headers, body };
  }
  headers["Content-Type"] = headers["Content-Type"] ?? "application/json";
  return { headers, body: JSON.stringify(body) };
}

function errorFromResponse(status: number, parsed: unknown): ApiError {
  if (parsed && typeof parsed === "object" && "error" in parsed) {
    const err = (parsed as { error?: Record<string, unknown> }).error;
    if (err && typeof err === "object") {
      return new ApiError({
        status,
        code: typeof err.code === "string" ? err.code : "UNKNOWN_ERROR",
        message: typeof err.message === "string" && err.message ? err.message : DEFAULT_ERROR_MESSAGE,
        details: err.details,
        requestId: typeof err.requestId === "string" ? err.requestId : undefined,
      });
    }
  }
  return new ApiError({ status, code: "UNKNOWN_ERROR", message: DEFAULT_ERROR_MESSAGE });
}

async function parseResponse<T>(response: Response): Promise<T> {
  if (response.status === 204) {
    return undefined as T;
  }
  const text = await response.text();
  let parsed: unknown;
  if (text) {
    try {
      parsed = JSON.parse(text);
    } catch {
      parsed = undefined;
    }
  }
  if (response.status >= 300 && response.status < 400) {
    throw new ApiRedirectError(response.status, response.headers.get("Location"));
  }
  if (!response.ok) {
    throw errorFromResponse(response.status, parsed);
  }
  return parsed as T;
}

/**
 * Gọi API từ trình duyệt: cùng origin `/api/v1`, gửi cookie, header chống CSRF và JSON body.
 */
export async function apiFetch<T>(path: string, init: ApiCallInit = {}): Promise<T> {
  const { body, headers, fetchImpl, baseUrl, cookie, ...rest } = init;
  const prepared = prepareRequest(headers, body, { includeRequestedWith: true, cookie });
  const doFetch = fetchImpl ?? fetch;
  const response = await doFetch(joinUrl(baseUrl ?? API_PREFIX, path), {
    ...rest,
    credentials: "include",
    headers: prepared.headers,
    body: prepared.body,
  });
  return parseResponse<T>(response);
}

/**
 * Gọi Go API nội bộ từ Next.js SSR/RSC: dùng API_INTERNAL_URL, chuyển tiếp Cookie,
 * cache no-store và redirect manual để page tự xử lý 301/307.
 */
export async function serverApi<T>(path: string, init: ApiCallInit = {}): Promise<T> {
  const { body, headers, fetchImpl, baseUrl, cookie, ...rest } = init;
  const prepared = prepareRequest(headers, body, { includeRequestedWith: false, cookie });
  const doFetch = fetchImpl ?? fetch;
  const response = await doFetch(joinUrl(baseUrl ?? internalBaseUrl(), path), {
    ...rest,
    cache: rest.cache ?? "no-store",
    redirect: rest.redirect ?? "manual",
    headers: prepared.headers,
    body: prepared.body,
  });
  return parseResponse<T>(response);
}
