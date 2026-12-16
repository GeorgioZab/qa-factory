import { useCallback, useEffect, useState } from "react";
import { ApiError, type ApiClient } from "../api/client";
import type { Decision, Finding } from "../api/types";
import { FindingCard } from "./FindingCard";

interface Props {
  api: ApiClient;
  runId: number;
}

type Banner = { kind: "error" | "info" | "success"; text: string } | null;

/** UC-14: QA просматривает черновики багов прогона и принимает решение по каждому. */
export function ReviewPage({ api, runId }: Props) {
  const [findings, setFindings] = useState<Finding[] | null>(null);
  const [busyId, setBusyId] = useState<number | null>(null);
  const [banner, setBanner] = useState<Banner>(null);

  const load = useCallback(async () => {
    try {
      setFindings(await api.listFindings(runId));
    } catch (e) {
      setBanner({ kind: "error", text: describe(e) });
    }
  }, [api, runId]);

  useEffect(() => {
    void load();
  }, [load]);

  async function decide(f: Finding, d: Decision) {
    setBusyId(f.id);
    setBanner(null);
    try {
      const res = await api.decide(runId, f.id, d);
      setFindings((list) =>
        list?.map((x) =>
          x.id === f.id
            ? { ...x, status: res.status, title: d.decision === "confirm" && d.edited_title ? d.edited_title : x.title }
            : x,
        ) ?? null,
      );
      setBanner(
        res.pipeline_resumed
          ? { kind: "success", text: "Все решения приняты — конвейер продолжает работу." }
          : { kind: "info", text: `Осталось решить: ${res.pending_findings}.` },
      );
    } catch (e) {
      setBanner({ kind: "error", text: describe(e) });
      if (e instanceof ApiError && e.code === "AlreadyDecided") void load();
    } finally {
      setBusyId(null);
    }
  }

  const pending = findings?.filter((f) => f.status === "draft").length ?? 0;

  return (
    <main className="page">
      <header className="page__head">
        <h1>Ревью баг-репортов</h1>
        <p className="muted">
          Прогон #{runId}
          {findings && ` · черновиков: ${pending} из ${findings.length}`}
        </p>
      </header>

      {banner && (
        <div role={banner.kind === "error" ? "alert" : "status"} className={`banner banner--${banner.kind}`}>
          {banner.text}
        </div>
      )}

      {findings === null && !banner && <p className="muted">Загрузка…</p>}
      {findings?.length === 0 && <p className="muted">У этого прогона нет находок.</p>}

      <section className="list">
        {findings?.map((f) => (
          <FindingCard key={f.id} finding={f} busy={busyId === f.id} onDecide={(d) => decide(f, d)} />
        ))}
      </section>
    </main>
  );
}

const messages: Partial<Record<ApiError["code"], string>> = {
  Unauthorized: "Нужно войти: токен не передан или устарел.",
  Forbidden: "Решения по багам принимают только QA и лиды.",
  NotFound: "Прогон или находка не найдены.",
  InvalidState: "Прогон сейчас не ждёт решения QA.",
  AlreadyDecided: "По этой находке уже приняли решение — список обновлён.",
};

function describe(e: unknown): string {
  if (e instanceof ApiError) return messages[e.code] ?? e.message;
  return "Сервер недоступен. Попробуйте ещё раз.";
}
