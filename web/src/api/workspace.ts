import { get } from "./client";
import type {
  Filters,
  Meta,
  OperationsReport,
  ReturnDetail,
  ReturnsPriorityReport,
  ReturnRow,
} from "./types";

export const fetchMeta = () => get<Meta>("/meta");
export const fetchOperations = (filters: Filters, signal?: AbortSignal) =>
  get<OperationsReport>("/operations", { ...filters }, signal);
export const fetchReturns = (
  filters: Filters,
  page: number,
  signal?: AbortSignal,
) =>
  get<{ items: ReturnRow[]; total: number }>(
    "/returns",
    { ...filters, page, page_size: 25 },
    signal,
  );
export const fetchReturn = (id: string, signal?: AbortSignal) =>
  get<ReturnDetail>(`/returns/${encodeURIComponent(id)}`, {}, signal);
export interface PriorityScope {
  age_bucket?: string;
  reason?: string;
}
export const fetchReturnsPriority = (
  from: string,
  to: string,
  supplierId: string,
  scope: PriorityScope = {},
  signal?: AbortSignal,
) =>
  get<ReturnsPriorityReport>(
    "/returns-priority",
    { from, to, supplier_id: supplierId, ...scope },
    signal,
  );
