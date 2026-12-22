<script setup lang="ts" generic="T extends { id: string }">
import StateMessage from "./StateMessage.vue";
const props = withDefaults(
  defineProps<{
    rows: T[];
    columns: { key: string; label: string; numeric?: boolean }[];
    caption: string;
    sortable?: boolean;
    sortKey?: string;
    sortDir?: "asc" | "desc";
    emptyDetail?: string;
  }>(),
  {
    sortable: false,
    sortKey: "",
    sortDir: "asc",
    emptyDetail: "Измените период или условия поиска.",
  },
);
const emit = defineEmits<{ sort: [key: string] }>();
function cell(row: T, key: string) {
  return (row as Record<string, unknown>)[key];
}
function ariaSort(key: string): "ascending" | "descending" | "none" {
  if (props.sortKey !== key) return "none";
  return props.sortDir === "asc" ? "ascending" : "descending";
}
function arrow(key: string) {
  if (props.sortKey !== key) return "↕";
  return props.sortDir === "asc" ? "▲" : "▼";
}
</script>
<template>
  <div class="table-scroll">
    <table class="data-table">
      <caption class="sr-only">
        {{
          caption
        }}
      </caption>
      <thead>
        <tr>
          <th
            v-for="column in columns"
            :key="column.key"
            :class="{ numeric: column.numeric }"
            :aria-sort="sortable ? ariaSort(column.key) : undefined"
            scope="col"
          >
            <button
              v-if="sortable"
              type="button"
              class="th-sort"
              @click="emit('sort', column.key)"
            >
              {{ column.label }}<span
                class="sort-arrow"
                :class="{ 'sort-arrow--active': sortKey === column.key }"
                aria-hidden="true"
                >{{ arrow(column.key) }}</span
              >
            </button>
            <span v-else>{{ column.label }}</span>
            <slot :name="`head-${column.key}`" />
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in rows" :key="row.id">
          <td
            v-for="column in columns"
            :key="column.key"
            :class="{ numeric: column.numeric }"
          >
            <slot :name="column.key" :row="row">{{
              cell(row, column.key)
            }}</slot>
          </td>
        </tr>
      </tbody>
    </table>
    <StateMessage
      v-if="!rows.length"
      title="Ничего не найдено"
      :detail="emptyDetail"
    />
  </div>
</template>
<style scoped>
th {
  vertical-align: top;
}
.th-sort {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 0;
  border: 0;
  background: transparent;
  color: inherit;
  font: inherit;
  cursor: pointer;
}
th.numeric .th-sort {
  justify-content: flex-end;
}
.sort-arrow {
  color: #94a3b8;
  font-size: 11px;
}
.sort-arrow--active {
  color: var(--primary);
}
</style>
