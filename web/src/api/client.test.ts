import { ApiError, createClient } from "./client";

function fakeFetch(status: number, body: unknown) {
  return vi.fn(async (_url: RequestInfo | URL, _init?: RequestInit) =>
    new Response(JSON.stringify(body), { status }),
  );
}

test("decide отправляет POST с токеном и JSON-телом", async () => {
  const f = fakeFetch(200, { finding_id: 11, status: "rejected", pending_findings: 0, pipeline_resumed: true });
  const api = createClient(() => "qa-token", f);

  const res = await api.decide(1, 11, { decision: "reject", reason: "так задумано" });

  expect(res.pipeline_resumed).toBe(true);
  const [url, init] = f.mock.calls[0];
  expect(url).toBe("/api/runs/1/findings/11/decision");
  expect(init?.method).toBe("POST");
  expect(init?.headers).toMatchObject({ Authorization: "Bearer qa-token", "Content-Type": "application/json" });
  expect(JSON.parse(String(init?.body))).toEqual({ decision: "reject", reason: "так задумано" });
});

test("ошибка API превращается в ApiError с кодом", async () => {
  const api = createClient(() => "t", fakeFetch(409, { error: "AlreadyDecided", detail: "уже решено" }));

  const err = await api.decide(1, 10, { decision: "confirm" }).catch((e) => e);

  expect(err).toBeInstanceOf(ApiError);
  expect(err).toMatchObject({ status: 409, code: "AlreadyDecided", message: "уже решено" });
});
