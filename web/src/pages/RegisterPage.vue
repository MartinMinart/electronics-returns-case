<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import DashboardLayout from "../layouts/DashboardLayout.vue";
import Panel from "../components/Panel.vue";
import FilterBar from "../components/FilterBar.vue";
import ColumnFilter from "../components/ColumnFilter.vue";
import DataTable from "../components/DataTable.vue";
import StateMessage from "../components/StateMessage.vue";
import StatusBadge from "../components/StatusBadge.vue";
import BaseButton from "../components/BaseButton.vue";
import ReturnDialog from "../components/ReturnDialog.vue";
import { useMeta } from "../composables/useMeta";
import { fetchReturns, fetchReturn } from "../api/workspace";
import type { Filters, ReturnDetail, ReturnRow } from "../api/types";
import { date, money, number, statuses } from "../utils/format";

const route = useRoute();
const { meta, load } = useMeta();
const filters = ref<Filters>({ from: "", to: "", supplier_id: "", q: "" });
const rows = ref<ReturnRow[]>([]),
  total = ref(0),
  page = ref(1);
const busy = ref(true),
  error = ref("");
const selected = ref(""),
  detail = ref<ReturnDetail | null>(null),
  detailError = ref("");
let controller: AbortController | undefined;
let detailController: AbortController | undefined;
async function refresh(resetPage = true) {
  if (resetPage) page.value = 1;
  controller?.abort();
  const request = new AbortController();
  controller = request;
  busy.value = true;
  error.value = "";
  try {
    const result = await fetchReturns(
      filters.value,
      page.value,
      request.signal,
    );
    rows.value = result.items;
    total.value = result.total;
  } catch (cause) {
    if (!request.signal.aborted)
      error.value =
        cause instanceof Error
          ? cause.message
          : "Не удалось загрузить возвраты";
  } finally {
    if (!request.signal.aborted) busy.value = false;
  }
}
async function initialize() {
  try {
    busy.value = true;
    error.value = "";
    const data = await load();
    filters.value = {
      from: data.manifest.default_from,
      to: data.manifest.default_to,
      supplier_id: "",
      q: String(route.query.q ?? ""),
    };
    await refresh();
  } catch (cause) {
    busy.value = false;
    error.value =
      cause instanceof Error ? cause.message : "Не удалось загрузить данные";
  }
}
async function showDetail(id: string) {
  detailController?.abort();
  const request = new AbortController();
  detailController = request;
  selected.value = id;
  detail.value = null;
  detailError.value = "";
  try {
    const result = await fetchReturn(id, request.signal);
    if (selected.value === id) detail.value = result;
  } catch (cause) {
    if (selected.value === id && !request.signal.aborted)
      detailError.value =
        cause instanceof Error ? cause.message : "Ошибка загрузки";
  }
}
function closeDetail() {
  detailController?.abort();
  detailController = undefined;
  detail.value = null;
  detailError.value = "";
  selected.value = "";
}
function nextPage(delta: number) {
  page.value += delta;
  void refresh(false);
}
onMounted(initialize);
onBeforeUnmount(() => {
  controller?.abort();
  detailController?.abort();
});
const columns = [
  { key: "return_id", label: "Возврат" },
  { key: "product", label: "Товар" },
  { key: "supplier_name", label: "Поставщик" },
  { key: "warehouse_received_at", label: "Принят на складе" },
  { key: "quantity", label: "Кол-во", numeric: true },
  { key: "book_value_minor", label: "Учётная сумма", numeric: true },
  { key: "status", label: "Состояние" },
];
const columnKeys = [
  "return_id",
  "product",
  "supplier_name",
  "warehouse_received_at",
  "quantity",
  "book_value_minor",
  "status",
];
const emptyDetail = "Измените фильтры столбцов, период или условия поиска.";
const descendingFirst = new Set([
  "warehouse_received_at",
  "quantity",
  "book_value_minor",
]);
const moscowDay = new Intl.DateTimeFormat("en-CA", {
  timeZone: "Europe/Moscow",
});
const sortKey = ref("");
const sortDir = ref<"asc" | "desc">("asc");
const columnFilters = ref<Record<string, string>>(emptyColumnFilters());
function emptyColumnFilters(): Record<string, string> {
  return Object.fromEntries(columnKeys.map((key) => [key, ""]));
}
function dayKey(value: string | null | undefined): string {
  if (!value) return "";
  const parsed = new Date(
    value.length === 10 ? value + "T12:00:00+03:00" : value,
  );
  return Number.isNaN(parsed.getTime()) ? "" : moscowDay.format(parsed);
}
function matchText(value: string, filter: string): boolean {
  const needle = filter.trim().toLowerCase();
  return !needle || value.toLowerCase().includes(needle);
}
function matchNumber(value: number, filter: string): boolean {
  const text = filter
    .trim()
    .replace(/,/g, ".")
    .replace(/\u2013/g, "-")
    .replace(/\s+/g, "");
  if (!text) return true;
  const exact = Number(text);
  if (Number.isFinite(exact)) return value === exact;
  const comparison = /^(>=|<=|>|<)([0-9.]+)$/.exec(text);
  if (comparison) {
    const bound = Number(comparison[2]);
    if (!Number.isFinite(bound)) return false;
    if (comparison[1] === ">=") return value >= bound;
    if (comparison[1] === ">") return value > bound;
    if (comparison[1] === "<=") return value <= bound;
    return value < bound;
  }
  const range = /^([0-9.]+)-([0-9.]+)$/.exec(text);
  if (range) {
    const low = Number(range[1]);
    const high = Number(range[2]);
    if (!Number.isFinite(low) || !Number.isFinite(high)) return false;
    return value >= Math.min(low, high) && value <= Math.max(low, high);
  }
  return false;
}
function matchDay(value: string, filter: string): boolean {
  const day = filter.trim();
  return !day || dayKey(value) === day;
}
function compareRows(key: string, left: ReturnRow, right: ReturnRow): number {
  if (key === "quantity") return left.quantity - right.quantity;
  if (key === "book_value_minor")
    return left.book_value_minor - right.book_value_minor;
  if (key === "warehouse_received_at") {
    const first = left.warehouse_received_at;
    const second = right.warehouse_received_at;
    if (first === second) return 0;
    return first < second ? -1 : 1;
  }
  const text = (row: ReturnRow) => {
    if (key === "return_id") return row.return_id;
    if (key === "product") return row.product;
    if (key === "supplier_name") return row.supplier_name;
    if (key === "status") return statuses[row.status]?.label ?? row.status;
    return "";
  };
  return text(left).localeCompare(text(right), "ru");
}
function toggleSort(key: string) {
  if (sortKey.value === key) {
    sortDir.value = sortDir.value === "asc" ? "desc" : "asc";
    return;
  }
  sortKey.value = key;
  sortDir.value = descendingFirst.has(key) ? "desc" : "asc";
}
function resetColumnFilters() {
  columnFilters.value = emptyColumnFilters();
  sortKey.value = "";
  sortDir.value = "asc";
}
const visibleRows = computed(() => {
  const current = columnFilters.value;
  const filtered = rows.value.filter(
    (row) =>
      matchText(row.return_id, current.return_id) &&
      matchText(row.product, current.product) &&
      matchText(row.supplier_name, current.supplier_name) &&
      matchText(statuses[row.status]?.label ?? row.status, current.status) &&
      matchNumber(row.quantity, current.quantity) &&
      matchNumber(row.book_value_minor / 100, current.book_value_minor) &&
      matchDay(row.warehouse_received_at, current.warehouse_received_at),
  );
  if (!sortKey.value) return filtered;
  const direction = sortDir.value === "asc" ? 1 : -1;
  return [...filtered].sort(
    (left, right) => direction * compareRows(sortKey.value, left, right),
  );
});
const hasColumnFilters = computed(
  () =>
    Boolean(sortKey.value) ||
    Object.values(columnFilters.value).some((value) => value.trim() !== ""),
);
const subtitle = computed(() => {
  const summary = `Найдено строк: ${number(total.value)}. На странице: ${visibleRows.value.length} из ${rows.value.length}.`;
  return hasColumnFilters.value
    ? `${summary} Фильтры столбцов сужают текущую страницу; пагинация считает все строки.`
    : summary;
});
</script>
<template>
  <DashboardLayout
    title="Реестр возвратов"
    description="Клиентские возвраты и история работы с поставщиками."
    ><Panel
      ><FilterBar
        v-model="filters"
        :suppliers="meta?.suppliers ?? []"
        :busy="busy"
        search
        @apply="refresh()" /></Panel
    ><StateMessage
      v-if="error"
      title="Не удалось загрузить реестр"
      :detail="error"
      error
      @retry="meta ? refresh() : initialize()" /><StateMessage
      v-else-if="busy"
      title="Загружаем возвраты"
      loading /><Panel
      v-else
      title="Клиентские возвраты"
      :subtitle="subtitle"
      ><template #actions
        ><BaseButton
          v-if="hasColumnFilters"
          class="reset-filters"
          @click="resetColumnFilters"
          >Сбросить фильтры</BaseButton
        ></template
      ><DataTable
        :rows="visibleRows"
        :columns="columns"
        caption="Реестр клиентских возвратов"
        :sortable="true"
        :sort-key="sortKey"
        :sort-dir="sortDir"
        :empty-detail="emptyDetail"
        @sort="toggleSort"
        ><template #head-return_id
          ><ColumnFilter
            v-model="columnFilters.return_id"
            class="th-filter"
            label="Фильтр по номеру возврата"
            placeholder="Номер" /></template
        ><template #head-product
          ><ColumnFilter
            v-model="columnFilters.product"
            class="th-filter"
            label="Фильтр по товару"
            placeholder="Товар" /></template
        ><template #head-supplier_name
          ><ColumnFilter
            v-model="columnFilters.supplier_name"
            class="th-filter"
            label="Фильтр по поставщику"
            placeholder="Поставщик" /></template
        ><template #head-warehouse_received_at
          ><ColumnFilter
            v-model="columnFilters.warehouse_received_at"
            class="th-filter"
            label="Фильтр по дате приёма на складе"
            type="date" /></template
        ><template #head-quantity
          ><ColumnFilter
            v-model="columnFilters.quantity"
            class="th-filter"
            label="Фильтр по количеству"
            placeholder="5-10 или >=5" /></template
        ><template #head-book_value_minor
          ><ColumnFilter
            v-model="columnFilters.book_value_minor"
            class="th-filter"
            label="Фильтр по учётной сумме в рублях"
            placeholder="5-10 или >=5" /></template
        ><template #head-status
          ><ColumnFilter
            v-model="columnFilters.status"
            class="th-filter"
            label="Фильтр по состоянию"
            placeholder="На складе" /></template
        ><template #return_id="{ row }"
          ><button class="text-link document-link" @click="showDetail(row.id)">
            {{ row.return_id }}</button
          ><span class="row-id">{{ row.id }}</span></template
        ><template #product="{ row }"
          ><span class="product-name">{{ row.product }}</span></template
        ><template #warehouse_received_at="{ row }">{{
          date(row.warehouse_received_at)
        }}</template
        ><template #quantity="{ row }">{{ row.quantity }} шт.</template
        ><template #book_value_minor="{ row }">{{
          money(row.book_value_minor)
        }}</template
        ><template #status="{ row }"
          ><StatusBadge :tone="statuses[row.status]?.tone">{{
            statuses[row.status]?.label
          }}</StatusBadge></template
        ></DataTable
      ><template #footer
        ><div class="pagination">
          <span class="small muted"
            >{{ total ? (page - 1) * 25 + 1 : 0 }}–{{
              Math.min(page * 25, total)
            }}
            из {{ number(total) }}</span
          >
          <div class="pagination__buttons">
            <BaseButton :disabled="page === 1 || busy" @click="nextPage(-1)"
              >Назад</BaseButton
            ><BaseButton
              :disabled="page * 25 >= total || busy"
              @click="nextPage(1)"
              >Далее</BaseButton
            >
          </div>
        </div></template
      ></Panel
    ><ReturnDialog
      :open="Boolean(selected)"
      :detail="detail"
      :error="detailError"
      @close="closeDetail"
      @retry="showDetail(selected)"
  /></DashboardLayout>
</template>
<style scoped>
:deep(.data-table th) {
  vertical-align: top;
}
.th-filter {
  min-width: 110px;
  max-width: 150px;
  margin-top: 4px;
}
.reset-filters {
  align-self: flex-start;
}
</style>
