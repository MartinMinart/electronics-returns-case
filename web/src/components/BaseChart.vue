<script setup lang="ts">
import { computed } from "vue";
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  BarElement,
  Tooltip,
  Legend,
  Filler,
  type ActiveElement,
  type Chart,
  type ChartEvent,
  type TooltipItem,
} from "chart.js";
import { Bar, Line } from "vue-chartjs";
import StateMessage from "./StateMessage.vue";

ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  BarElement,
  Tooltip,
  Legend,
  Filler,
);
const props = withDefaults(
  defineProps<{
    type?: "line" | "bar";
    labels: string[];
    series: { label: string; values: number[]; color?: string }[];
    unit?: "number" | "rubles";
    label: string;
    selectable?: boolean;
    activeIndex?: number | null;
  }>(),
  { type: "bar", unit: "number", selectable: false, activeIndex: null },
);
const emit = defineEmits<{ select: [index: number] }>();
const palette = ["#900000", "#527a91", "#b89c69", "#6c8a72"];

const highlighted = (index: number) =>
  props.selectable && props.activeIndex != null && props.activeIndex !== index;

const data = computed(() => ({
  labels: props.labels,
  datasets: props.series.map((series, seriesIndex) => {
    const base = series.color ?? palette[seriesIndex % palette.length];
    const dimmed = props.labels.map((_, index) => highlighted(index));
    return {
      label: series.label,
      data: series.values,
      borderColor:
        props.type === "line"
          ? base
          : dimmed.map((dim) => (dim ? "transparent" : base)),
      backgroundColor:
        props.type === "line"
          ? "#8a000010"
          : dimmed.map((dim) => (dim ? `${base}33` : base)),
      borderWidth: props.type === "line" ? 2 : props.activeIndex != null ? 2 : 0,
      borderRadius: 3,
      maxBarThickness: 46,
      pointRadius: 2,
      pointHoverRadius: 5,
      tension: 0.25,
      fill: props.type === "line",
    };
  }),
}));
const formatter = (value: number) =>
  props.unit === "rubles"
    ? `${new Intl.NumberFormat("ru-RU", { notation: "compact", maximumFractionDigits: 1 }).format(value)} ₽`
    : new Intl.NumberFormat("ru-RU").format(value);
const ariaLabel = computed(() =>
  props.selectable
    ? `${props.label}. Клик по столбцу фильтрует страницу, повторный клик или клик мимо столбцов сбрасывает фильтр.`
    : props.label,
);
const options = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  animation: false as const,
  interaction: { intersect: false, mode: "index" as const },
  onClick: (event: ChartEvent, _elements: ActiveElement[], chart: Chart) => {
    if (!props.selectable) return;
    const hits = chart.getElementsAtEventForMode(
      event as unknown as Event,
      "nearest",
      { intersect: true },
      true,
    );
    emit("select", hits.length ? hits[0].index : -1);
  },
  plugins: {
    legend: { display: props.series.length > 1, position: "bottom" as const },
    tooltip: {
      callbacks: {
        label: (context: TooltipItem<"line"> | TooltipItem<"bar">) =>
          `${context.dataset.label}: ${formatter(Number(context.parsed.y ?? 0))}`,
      },
    },
  },
  scales: {
    x: {
      grid: { display: false },
      border: { display: false },
      ticks: {
        color: "#64748b",
        font: { family: "system-ui", size: 11 },
        maxTicksLimit: 8,
      },
    },
    y: {
      beginAtZero: true,
      border: { display: false },
      grid: { color: "#f0f2f4" },
      ticks: {
        color: "#64748b",
        font: { family: "system-ui", size: 11 },
        callback: (value: string | number) => formatter(Number(value)),
      },
    },
  },
}));
</script>
<template>
  <div class="chart" :class="{ 'chart--interactive': selectable }">
    <StateMessage
      v-if="!labels.length"
      title="Нет данных для графика"
    /><component
      :is="type === 'line' ? Line : Bar"
      v-else
      :data="data"
      :options="options"
      role="img"
      :aria-label="ariaLabel"
    />
    <table class="sr-only">
      <caption>
        {{
          label
        }}
      </caption>
      <thead>
        <tr>
          <th>Показатель</th>
          <th v-for="seriesItem in series" :key="seriesItem.label">
            {{ seriesItem.label }}
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(item, index) in labels" :key="`${item}-${index}`">
          <th>{{ item }}</th>
          <td v-for="seriesItem in series" :key="seriesItem.label">
            {{ formatter(seriesItem.values[index] ?? 0) }}
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
<style scoped>
.chart--interactive :deep(canvas) {
  cursor: pointer;
}
</style>
