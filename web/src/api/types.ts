// Контракт с Go API (backend/internal/httpapi). Поля 1:1 с JSON-тегами DTO.

export type FindingStatus = "draft" | "confirmed" | "rejected";

export interface Finding {
  id: number;
  title: string;
  steps: string;
  expected: string;
  actual: string;
  status: FindingStatus;
}

export type Decision =
  | { decision: "confirm"; edited_title?: string }
  | { decision: "reject"; reason: string };

export interface DecisionResult {
  finding_id: number;
  status: FindingStatus;
  pending_findings: number;
  pipeline_resumed: boolean;
}

/** Коды ошибок, которые отдаёт API (httpapi/errors.go). */
export type ApiErrorCode =
  | "Unauthorized"
  | "Forbidden"
  | "BadRequest"
  | "NotFound"
  | "InvalidState"
  | "AlreadyDecided"
  | "InvalidDecision"
  | "Internal";
