<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import DashboardLayout from "../layouts/DashboardLayout.vue";
import Panel from "../components/Panel.vue";
import FilterBar from "../components/FilterBar.vue";
import StatCard from "../components/StatCard.vue";
import BaseChart from "../components/BaseChart.vue";
import DataTable from "../components/DataTable.vue";
import StateMessage from "../components/StateMessage.vue";
import StatusBadge from "../components/StatusBadge.vue";
import BaseButton from "../components/BaseButton.vue";
import { useMeta } from "../composables/useMeta";
import { fetchReturnsPriority } from "../api/workspace";
import type { PriorityScope } from "../api/workspace";
import type { Filters, PriorityCase, ReturnsPriorityReport } from "../api/types";
import { date, money, number, percent, reasons } from "../utils/format";

const { meta, load } = useMeta();
const filters = ref<Filters>({ from: "", to: "", supplier_id: "" });
const scope = ref<PriorityScope>({});
const report = ref<ReturnsPriorityReport | null>(null);
const busy = ref(true);
const error = ref("");
const sortBy = ref<"amount" | "age">("amount");
let controller: AbortController | undefined;

async function refresh() {
  controller?.abort();
  const request = new AbortController();
  controller = request;
  busy.value = true;
  error.value = "";
  try {
    report.value = await fetchReturnsPriority(
      filters.value.from,
      filters.value.to,
      filters.value.supplier_id,
      { ...scope.value },
      request.signal,
    );
  } catch (cause) {
    if (!request.signal.aborted)
      error.value =
        cause instanceof Error ? cause.message : "Не удалось загрузить возвраты";
  } finally {
    if (!request.signal.aborted) busy.value = false;
  }
}

async function initialize() {
  try {
    busy.value = true;
    error.value = "";
    const data = await load();
    const from = data.manifest.default_to.slice(0, 7) + "-01";
    filters.value = {
      from,
      to: data.manifest.default_to,
      supplier_id: "",
    };
    await refresh();
  } catch (cause) {
    busy.value = false;
    error.value =
      cause instanceof Error ? cause.message : "Не удалось загрузить данные";
  }
}

onMounted(initialize);
onBeforeUnmount(() => controller?.abort());

const decisionValue = computed(() => percent(report.value?.decisions.share));
const decisionNote = computed(() => {
  const value = report.value?.decisions;
  if (!value || !value.received)
    return "Нужны даты поступления и событий; за выбранный период поступлений нет.";
  return (
    number(value.within_48) +
    " из " +
    number(value.received) +
    " позиций решены за 48 ч; " +
    number(value.decided) +
    " позиций с решением. Нужны даты поступления и событий."
  );
});

const rejectionValue = computed(() =>
  percent(report.value?.rejections.share_of_dispatched),
);
const rejectionNote = computed(() => {
  const value = report.value?.rejections;
  if (!value) return "Нет данных об отправках.";
  return (
    "От отправок: " +
    percent(value.share_of_dispatched) +
    " (" +
    number(value.rejected) +
    " из " +
    number(value.dispatched) +
    "); от всех возвратов: " +
    percent(value.share_of_received) +
    " (" +
    number(value.rejected) +
    " из " +
    number(value.received) +
    "). Знаменатели разные: отказ возможен только по отправленным."
  );
});

const capitalValue = computed(() => {
  const value = report.value?.capital;
  if (!value || !value.lines) return "н/д";
  return money(value.value_minor);
});
const capitalNote = computed(() => {
  const value = report.value?.capital;
  if (!value || !value.lines) return "Складских остатков на срез нет.";
  const over30Share = value.value_minor
    ? percent((value.over_30_value_minor / value.value_minor) * 100)
    : "н/д";
  return (
    "Свыше 30 дней: " +
    money(value.over_30_value_minor) +
    " (" +
    number(value.over_30_lines) +
    " из " +
    number(value.lines) +
    " позиций, " +
    over30Share +
    "). Срез на " +
    date(report.value?.as_of) +
    "."
  );
});

const ageBucketKeys = ["0-30", "31-60", "61-90", "90+"] as const;
const ageLabels = computed(
  () => report.value?.capital.buckets.map((bucket) => bucket.label) ?? [],
);
const ageSeries = computed(() => [
  {
    label: "Позиции, шт.",
    values: report.value?.capital.buckets.map((bucket) => bucket.lines) ?? [],
  },
]);
const ageSubtitle = computed(
  () =>
    "Позиции, шт. · срез на " +
    date(report.value?.as_of) +
    ". Клик по столбцу выбирает корзину возраста, повторный клик или клик мимо столбцов сбрасывает.",
);
const activeAgeIndex = computed(() =>
  ageBucketKeys.findIndex((key) => key === scope.value.age_bucket),
);

const reasonOrder = ["deadline", "packaging", "policy", "other"] as const;
const reasonTotal = computed(() => {
  const value = report.value?.rejections.reasons;
  return value
    ? value.deadline + value.packaging + value.policy + value.other
    : 0;
});
const reasonLabels = computed(() =>
  reasonTotal.value ? reasonOrder.map((key) => reasons[key] ?? key) : [],
);
const reasonSeries = computed(() => [
  {
    label: "Отказы, шт.",
    values: reasonTotal.value
      ? reasonOrder.map((key) => report.value?.rejections.reasons[key] ?? 0)
      : [],
  },
]);
const reasonKeys: readonly string[] = reasonOrder;
const activeReasonIndex = computed(() =>
  reasonKeys.findIndex((key) => key === scope.value.reason),
);
const reasonSubtitle =
  "Видимые отказы за период, шт. Клик по столбцу выбирает причину, повторный сбрасывает.";

const columns = [
  { key: "id", label: "Возврат и позиция" },
  { key: "supplier_name", label: "Поставщик" },
  { key: "amount_minor", label: "Сумма", numeric: true },
  { key: "age_days", label: "Возраст, дней", numeric: true },
  { key: "reason_label", label: "Причина приоритета" },
  { key: "next_action", label: "Следующее действие" },
];
const cases = computed<PriorityCase[]>(() => {
  const rows = [...(report.value?.cases ?? [])];
  if (sortBy.value === "age") {
    rows.sort(
      (left, right) =>
        right.age_days - left.age_days ||
        right.amount_minor - left.amount_minor ||
        left.id.localeCompare(right.id),
    );
  } else {
    rows.sort(
      (left, right) =>
        right.amount_minor - left.amount_minor ||
        right.age_days - left.age_days ||
        left.id.localeCompare(right.id),
    );
  }
  return rows;
});
const casesSubtitle = computed(() => {
  const value = report.value;
  if (!value) return "";
  const order = sortBy.value === "age" ? "по возрасту" : "по сумме";
  const base =
    "Приоритетные позиции: " +
    number(value.cases.length) +
    " · сортировка " +
    order +
    " · срез на " +
    date(value.as_of);
  const labels: string[] = [];
  const ageBucket = scope.value.age_bucket;
  if (ageBucket) {
    const bucket = value.capital.buckets.find(
      (item) => item.key === ageBucket,
    );
    labels.push(bucket?.label ?? ageBucket);
  }
  const reason = scope.value.reason;
  if (reason) {
    labels.push(reasons[reason] ?? reason);
  }
  return labels.length ? base + " · фильтр: " + labels.join(", ") : base;
});
const empty = computed(() => {
  const value = report.value;
  if (!value) return false;
  return (
    value.decisions.received === 0 &&
    value.rejections.dispatched === 0 &&
    value.capital.lines === 0
  );
});

function toggleAgeBucket(index: number) {
  const value = report.value;
  if (!value) return;
  if (index < 0) {
    if (scope.value.age_bucket) {
      delete scope.value.age_bucket;
      void refresh();
    }
    return;
  }
  const key = ageBucketKeys[index];
  if (!key) return;
  if (scope.value.age_bucket === key) {
    delete scope.value.age_bucket;
    void refresh();
    return;
  }
  if ((value.capital.buckets[index]?.lines ?? 0) === 0) return;
  scope.value.age_bucket = key;
  void refresh();
}

function toggleReason(index: number) {
  const value = report.value;
  if (!value) return;
  if (index < 0) {
    if (scope.value.reason) {
      delete scope.value.reason;
      void refresh();
    }
    return;
  }
  const key = reasonOrder[index];
  if (!key) return;
  if (scope.value.reason === key) {
    delete scope.value.reason;
    void refresh();
    return;
  }
  if ((value.rejections.reasons[key] ?? 0) === 0) return;
  scope.value.reason = key;
  void refresh();
}

function clearAge() {
  if (!scope.value.age_bucket) return;
  delete scope.value.age_bucket;
  void refresh();
}

function clearReason() {
  if (!scope.value.reason) return;
  delete scope.value.reason;
  void refresh();
}

function clearScope() {
  if (!scope.value.age_bucket && !scope.value.reason) return;
  delete scope.value.age_bucket;
  delete scope.value.reason;
  void refresh();
}

function reasonTone(reason: string): "neutral" | "warning" {
  return reason === "old" ? "warning" : "neutral";
}
</script>
<template>
  <DashboardLayout
    title="Возвраты"
    description="Приоритетные случаи на складе: просроченные решения, отказы поставщиков и замороженный капитал."
  >
    <Panel>
      <FilterBar
        v-model="filters"
        :suppliers="meta?.suppliers ?? []"
        :busy="busy"
        @apply="refresh"
      />
    </Panel>
    <StateMessage
      v-if="error"
      title="Не удалось загрузить показатели возвратов"
      :detail="error"
      error
      @retry="meta ? refresh() : initialize()"
    />
    <StateMessage v-else-if="busy" title="Загружаем возвраты" loading />
    <template v-else-if="empty">
      <StateMessage
        v-if="scope.age_bucket || scope.reason"
        title="По выбранному фильтру графиков нет данных"
        detail="Сбросьте фильтр столбца графика или выберите другой период и поставщика."
      />
      <StateMessage
        v-else
        title="Нет данных за выбранный период"
        detail="За выбранный период нет поступлений, отправок и складских остатков. Измените период или выберите другого поставщика."
      />
      <BaseButton v-if="scope.age_bucket || scope.reason" @click="clearScope">
        Сбросить фильтры графиков
      </BaseButton>
    </template>
    <template v-else-if="report">
      <div class="stats-grid">
        <StatCard
          label="Доля решений за 48ч"
          :value="decisionValue"
          :note="decisionNote"
        />
        <StatCard
          label="Доля отказов поставщиков"
          :value="rejectionValue"
          :note="rejectionNote"
        />
        <StatCard
          label="Замороженный капитал"
          :value="capitalValue"
          :note="capitalNote"
        />
      </div>
      <div class="charts-grid">
        <Panel title="Возраст складских позиций" :subtitle="ageSubtitle">
          <template #actions>
            <BaseButton v-if="scope.age_bucket" @click="clearAge">
              Сбросить фильтр возраста
            </BaseButton>
          </template>
          <BaseChart
            :labels="ageLabels"
            :series="ageSeries"
            unit="number"
            label="Распределение складских позиций по возрасту"
            selectable
            :active-index="activeAgeIndex >= 0 ? activeAgeIndex : null"
            @select="toggleAgeBucket"
          />
        </Panel>
        <Panel
          title="Причины отказов поставщиков"
          :subtitle="reasonSubtitle"
        >
          <template #actions>
            <BaseButton v-if="scope.reason" @click="clearReason">
              Сбросить фильтр причины
            </BaseButton>
          </template>
          <BaseChart
            :labels="reasonLabels"
            :series="reasonSeries"
            unit="number"
            label="Причины отказов поставщиков по коду"
            selectable
            :active-index="activeReasonIndex >= 0 ? activeReasonIndex : null"
            @select="toggleReason"
          />
        </Panel>
      </div>
      <Panel title="Приоритетные случаи" :subtitle="casesSubtitle">
        <template #actions>
          <div class="sort-controls">
            <BaseButton
              :variant="sortBy === 'amount' ? 'primary' : 'secondary'"
              @click="sortBy = 'amount'"
            >
              По сумме
            </BaseButton>
            <BaseButton
              :variant="sortBy === 'age' ? 'primary' : 'secondary'"
              @click="sortBy = 'age'"
            >
              По возрасту
            </BaseButton>
          </div>
        </template>
        <StateMessage
          v-if="!cases.length"
          title="Нет приоритетных позиций"
          detail="На дату среза все складские позиции по выбранному поставщику уже имеют решение поставщика или положительных остатков нет."
        />
        <DataTable
          v-else
          :rows="cases"
          :columns="columns"
          caption="Приоритетные возвраты на складе"
        >
          <template #id="{ row }">
            <strong>{{ row.return_id }}</strong>
            <span class="row-id">{{ row.id }} · {{ row.product }}</span>
          </template>
          <template #supplier_name="{ row }">{{ row.supplier_name }}</template>
          <template #amount_minor="{ row }">
            <strong>{{ money(row.amount_minor) }}</strong>
          </template>
          <template #age_days="{ row }">{{ row.age_days }} дн.</template>
          <template #reason_label="{ row }">
            <StatusBadge :tone="reasonTone(row.reason)">
              {{ row.reason_label }}
            </StatusBadge>
          </template>
          <template #next_action="{ row }">{{ row.next_action }}</template>
        </DataTable>
        <template #footer>
          <span class="small muted"
            >Сумма – учётная стоимость остатка на складе, рубли. Возраст – дней
            с даты приёма на складе до даты среза. Позиции с решением поставщика
            (принят, отказ, частичный отказ) входят в складской срез и капитал, но
            в приоритетный список не попадают. Складской срез не зависит от
            периода, только от поставщика.</span
          >
        </template>
      </Panel>
      <Panel title="Как считаются показатели">
        <ul class="method-list">
          <li>
            <strong>Доля решений за 48ч.</strong> Доля позиций, принятых на
            складе за выбранный период, по которым первая отправка поставщику
            или событие принятия/отказа наступили не позже 48 ч после приёмки.
            Нужны даты поступления и событий; позиции без решения считаются
            нерешёнными за 48 ч.
          </li>
          <li>
            <strong>Доля отказов поставщиков.</strong> Отказы – видимые события
            rejected за период с учётом отмен. «От отправок» – отправки
            поставщикам с posted=1; «от всех возвратов» – разные return_id,
            поступившие за период. 24 / 130 ≈ 18,5% и 24 / 240 = 10%:
            знаменатели разные, отказ возможен только по отправленным возвратам.
          </li>
          <li>
            <strong>Замороженный капитал.</strong> Сумма положительных остатков
            по складским движениям на дату среза (as_of). Возраст – дней с даты
            приёмки. Складской срез не зависит от выбранного периода.
          </li>
          <li>
            <strong>Приоритетные случаи.</strong> В список входят неразрешённые
            складские позиции: не отправлены поставщику, ожидают ответа или не
            решены более 90 дней. Позиции с решением поставщика (accepted,
            rejected, partial) остаются в складском срезе и в сумме капитала, но
            из приоритетного списка исключены: стоимость считается по остатку на
            складе, а действие – только по неразрешённым позициям.
          </li>
          <li>
            <strong>Фильтр столбца графика.</strong> Клик по столбцу графика
            задаёт срез по возрасту или причине отказа и пересчитывает
            показатели, таблицу и оба графика на отобранных позициях.
            Повторный клик или клик мимо столбцов сбрасывает срез.
          </li>
          <li>
            <strong>Ограничения.</strong> Нет данных о внутреннем времени
            обработки склада: решение определяется по отправке и событиям.
            Причина «прочая» не расшифрована. Данные учебные, выводы требуют
            проверки на реальных процессах.
          </li>
        </ul>
      </Panel>
    </template>
  </DashboardLayout>
</template>

<style scoped>
.sort-controls {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
.method-list {
  margin: 0;
  padding-left: 18px;
  display: grid;
  gap: 10px;
  font-size: 13px;
  color: #475569;
}
</style>
