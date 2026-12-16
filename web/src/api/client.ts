import type { ApiErrorCode, Decision, DecisionResult, Finding } from "./types";

export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: ApiErrorCode,
    detail: string,
  ) {
    super(detail);
    this.name = "ApiError";
  }
}

type Fetch = typeof fetch;

/** Типизированный клиент API. fetch и токен передаются снаружи — так его легко тестировать. */
export function createClient(getToken: () => string, fetchImpl: Fetch = (...a) => fetch(...a)) {
  async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
    const res = await fetchImpl(path, {
      ...init,
      headers: {
        Authorization: `Bearer ${getToken()}`,
        ...(init.body ? { "Content-Type": "application/json" } : {}),
      },
    });
    const body = await res.json().catch(() => ({}));
    if (!res.ok) {
      throw new ApiError(res.status, body.error ?? "Internal", body.detail ?? res.statusText);
    }
    return body as T;
  }

  return {
    listFindings: (runId: number) => request<Finding[]>(`/api/runs/${runId}/findings`),
    decide: (runId: number, findingId: number, d: Decision) =>
      request<DecisionResult>(`/api/runs/${runId}/findings/${findingId}/decision`, {
        method: "POST",
        body: JSON.stringify(d),
      }),
  };
}

export type ApiClient = ReturnType<typeof createClient>;
