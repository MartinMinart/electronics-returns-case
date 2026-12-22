<script setup lang="ts">
withDefaults(
  defineProps<{
    modelValue: string;
    label: string;
    type?: string;
    placeholder?: string;
  }>(),
  { type: "text", placeholder: "Фильтр" },
);
defineEmits<{ "update:modelValue": [value: string] }>();
</script>
<template>
  <span class="column-filter">
    <input
      class="column-filter__input"
      :type="type"
      :value="modelValue"
      :aria-label="label"
      :placeholder="placeholder"
      @input="
        $emit(
          'update:modelValue',
          ($event.target as HTMLInputElement).value,
        )
      "
    />
    <button
      v-if="modelValue"
      type="button"
      class="column-filter__clear"
      :aria-label="`Сбросить фильтр: ${label}`"
      @click="$emit('update:modelValue', '')"
    >
      ×
    </button>
  </span>
</template>
<style scoped>
.column-filter {
  position: relative;
  display: inline-flex;
  width: 100%;
  min-width: 96px;
}
.column-filter__input {
  width: 100%;
  height: 26px;
  padding: 2px 20px 2px 6px;
  border: 1px solid #d9dfe7;
  border-radius: 4px;
  font-family: inherit;
  font-size: 11px;
}
.column-filter__clear {
  position: absolute;
  top: 50%;
  right: 2px;
  width: 16px;
  height: 16px;
  padding: 0;
  border: 0;
  background: transparent;
  color: #94a3b8;
  font-size: 13px;
  line-height: 1;
  transform: translateY(-50%);
  cursor: pointer;
}
</style>
