import { useState } from "react";
import type { Decision, Finding } from "../api/types";

interface Props {
  finding: Finding;
  busy: boolean;
  onDecide: (d: Decision) => void;
}

const statusLabel = { draft: "черновик", confirmed: "подтверждён", rejected: "отклонён" } as const;

/** Карточка одного черновика бага: подтвердить (с правкой заголовка) или отклонить с причиной. */
export function FindingCard({ finding, busy, onDecide }: Props) {
  const [title, setTitle] = useState(finding.title);
  const [rejecting, setRejecting] = useState(false);
  const [reason, setReason] = useState("");
  const decided = finding.status !== "draft";

  const confirm = () =>
    onDecide(title.trim() && title !== finding.title
      ? { decision: "confirm", edited_title: title.trim() }
      : { decision: "confirm" });

  return (
    <article className={`card card--${finding.status}`} aria-label={finding.title}>
      <header className="card__head">
        <span className="badge">#{finding.id}</span>
        <span className={`status status--${finding.status}`}>{statusLabel[finding.status]}</span>
      </header>

      {decided ? (
        <h2 className="card__title">{finding.title}</h2>
      ) : (
        <label className="field">
          <span>Заголовок</span>
          <input value={title} onChange={(e) => setTitle(e.target.value)} disabled={busy} />
        </label>
      )}

      <dl className="card__body">
        <dt>Шаги</dt>
        <dd className="pre">{finding.steps}</dd>
        <dt>Ожидалось</dt>
        <dd>{finding.expected}</dd>
        <dt>Фактически</dt>
        <dd>{finding.actual}</dd>
      </dl>

      {!decided && !rejecting && (
        <div className="actions">
          <button className="btn btn--primary" onClick={confirm} disabled={busy}>
            Подтвердить
          </button>
          <button className="btn" onClick={() => setRejecting(true)} disabled={busy}>
            Отклонить…
          </button>
        </div>
      )}

      {!decided && rejecting && (
        <form
          className="actions actions--reject"
          onSubmit={(e) => {
            e.preventDefault();
            onDecide({ decision: "reject", reason: reason.trim() });
          }}
        >
          <label className="field">
            <span>Причина отклонения</span>
            <textarea value={reason} onChange={(e) => setReason(e.target.value)} disabled={busy} rows={2} />
          </label>
          <div className="actions">
            <button type="submit" className="btn btn--danger" disabled={busy || !reason.trim()}>
              Отклонить
            </button>
            <button type="button" className="btn" onClick={() => setRejecting(false)} disabled={busy}>
              Отмена
            </button>
          </div>
        </form>
      )}
    </article>
  );
}
