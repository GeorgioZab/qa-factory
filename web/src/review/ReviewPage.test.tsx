import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { ApiError, type ApiClient } from "../api/client";
import type { Finding } from "../api/types";
import { ReviewPage } from "./ReviewPage";

const drafts: Finding[] = [
  { id: 10, title: "Кнопка не активна", steps: "1. Открыть", expected: "активна", actual: "серая", status: "draft" },
  { id: 11, title: "Сдвиг шапки", steps: "1. 375px", expected: "в строку", actual: "перенос", status: "draft" },
];

function fakeApi(overrides: Partial<ApiClient> = {}): ApiClient {
  return {
    listFindings: vi.fn(async () => structuredClone(drafts)),
    decide: vi.fn(async (_run, id, d) => ({
      finding_id: id,
      status: d.decision === "confirm" ? ("confirmed" as const) : ("rejected" as const),
      pending_findings: 1,
      pipeline_resumed: false,
    })),
    ...overrides,
  };
}

test("подтверждение с правкой заголовка отправляет edited_title", async () => {
  const api = fakeApi();
  render(<ReviewPage api={api} runId={1} />);
  const card = await screen.findByRole("article", { name: "Кнопка не активна" });

  const input = within(card).getByLabelText("Заголовок");
  await userEvent.clear(input);
  await userEvent.type(input, "Publish неактивна");
  await userEvent.click(within(card).getByRole("button", { name: "Подтвердить" }));

  expect(api.decide).toHaveBeenCalledWith(1, 10, { decision: "confirm", edited_title: "Publish неактивна" });
  expect(await within(card).findByText("подтверждён")).toBeInTheDocument();
  expect(screen.getByRole("status")).toHaveTextContent("Осталось решить: 1");
});

test("отклонить без причины нельзя — кнопка неактивна", async () => {
  const api = fakeApi();
  render(<ReviewPage api={api} runId={1} />);
  const card = await screen.findByRole("article", { name: "Сдвиг шапки" });

  await userEvent.click(within(card).getByRole("button", { name: "Отклонить…" }));
  const submit = within(card).getByRole("button", { name: "Отклонить" });
  expect(submit).toBeDisabled();

  await userEvent.type(within(card).getByLabelText("Причина отклонения"), "так задумано");
  await userEvent.click(submit);
  expect(api.decide).toHaveBeenCalledWith(1, 11, { decision: "reject", reason: "так задумано" });
});

test("последнее решение показывает, что конвейер продолжился", async () => {
  const api = fakeApi({
    decide: vi.fn(async () => ({ finding_id: 10, status: "confirmed" as const, pending_findings: 0, pipeline_resumed: true })),
  });
  render(<ReviewPage api={api} runId={1} />);
  const card = await screen.findByRole("article", { name: "Кнопка не активна" });

  await userEvent.click(within(card).getByRole("button", { name: "Подтвердить" }));
  expect(await screen.findByRole("status")).toHaveTextContent("конвейер продолжает работу");
});

test("ошибка 409 InvalidState показывается понятным текстом", async () => {
  const api = fakeApi({
    decide: vi.fn(async () => {
      throw new ApiError(409, "InvalidState", "прогон в executed");
    }),
  });
  render(<ReviewPage api={api} runId={2} />);
  const card = await screen.findByRole("article", { name: "Кнопка не активна" });

  await userEvent.click(within(card).getByRole("button", { name: "Подтвердить" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("Прогон сейчас не ждёт решения QA");
});
