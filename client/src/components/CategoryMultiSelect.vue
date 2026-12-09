<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, useId } from 'vue'
import type { Category } from '../api'
import { categoryMenuPosition } from '../category-menu'

const props = defineProps<{ modelValue: number[]; categories: Category[] }>()
const emit = defineEmits<{
  'update:modelValue': [value: number[]]
  create: []
}>()
const id = useId()
const root = ref<HTMLElement>()
const trigger = ref<HTMLButtonElement>()
const menu = ref<HTMLElement>()
const open = ref(false)
const query = ref('')
const menuStyle = ref<Record<string, string>>({})
const choices = computed(() =>
  props.categories.filter((category) =>
    category.name
      .toLocaleLowerCase()
      .includes(query.value.trim().toLocaleLowerCase()),
  ),
)
function close(restoreFocus = false) {
  open.value = false
  if (restoreFocus) trigger.value?.focus({ preventScroll: true })
}
function position(event?: Event) {
  if (
    !open.value ||
    !trigger.value ||
    (event?.target instanceof Node && menu.value?.contains(event.target))
  )
    return
  const rect = trigger.value.getBoundingClientRect()
  if (rect.bottom <= 0 || rect.top >= window.innerHeight) return close()
  const placement = categoryMenuPosition(rect, {
    width: window.innerWidth,
    height: window.innerHeight,
  })
  menuStyle.value = {
    left: `${placement.left}px`,
    top: `${placement.top}px`,
    width: `${placement.width}px`,
    maxHeight: `${placement.maxHeight}px`,
    transform: placement.opensAbove ? 'translateY(-100%)' : 'none',
  }
}
async function show() {
  query.value = ''
  open.value = true
  position()
  await nextTick()
  menu.value?.querySelector('input')?.focus({ preventScroll: true })
}
function toggle(categoryId: number) {
  emit(
    'update:modelValue',
    props.modelValue.includes(categoryId)
      ? props.modelValue.filter((id) => id !== categoryId)
      : [...props.modelValue, categoryId],
  )
}
function outside(event: Event) {
  if (
    event.target instanceof Node &&
    !root.value?.contains(event.target) &&
    !menu.value?.contains(event.target)
  )
    close()
}
function escape(event: KeyboardEvent) {
  if (event.key === 'Escape' && open.value) {
    event.preventDefault()
    event.stopPropagation()
    close(true)
  }
}
function create() {
  close()
  emit('create')
}
onMounted(() => {
  document.addEventListener('pointerdown', outside, true)
  document.addEventListener('focusin', outside)
  document.addEventListener('scroll', position, true)
  window.addEventListener('resize', position)
})
onUnmounted(() => {
  document.removeEventListener('pointerdown', outside, true)
  document.removeEventListener('focusin', outside)
  document.removeEventListener('scroll', position, true)
  window.removeEventListener('resize', position)
})
</script>

<template>
  <div
    ref="root"
    class="category-picker management-category-filter"
    @keydown="escape"
  >
    <button
      ref="trigger"
      type="button"
      class="category-trigger"
      aria-haspopup="dialog"
      :aria-controls="`${id}-categories`"
      :aria-expanded="open"
      @click="open ? close() : show()"
      @keydown.down.prevent="show"
    >
      <span>{{
        modelValue.length
          ? `Categories (${modelValue.length})`
          : 'All categories'
      }}</span>
      <svg
        viewBox="0 0 20 20"
        width="18"
        height="18"
        fill="none"
        stroke="currentColor"
        stroke-width="1.5"
        aria-hidden="true"
      >
        <path :d="open ? 'm5 12 5-5 5 5' : 'm5 8 5 5 5-5'" />
      </svg>
    </button>
    <Teleport to="body">
      <div
        v-if="open"
        :id="`${id}-categories`"
        ref="menu"
        class="category-menu management-category-menu"
        :style="menuStyle"
        role="dialog"
        aria-label="Filter by categories"
        @keydown="escape"
      >
        <input
          v-model="query"
          type="search"
          class="management-category-menu-search"
          aria-label="Find categories"
          placeholder="Find categories"
        />
        <div class="management-category-menu-options">
          <button
            v-for="category in choices"
            :key="category.id"
            type="button"
            class="management-category-option"
            :aria-pressed="modelValue.includes(category.id)"
            @click="toggle(category.id)"
          >
            <span lang="mn">{{ category.name }}</span>
          </button>
          <p v-if="!choices.length" class="management-category-menu-empty">
            {{
              categories.length
                ? 'No matching categories.'
                : 'No categories yet.'
            }}
          </p>
        </div>
        <div class="management-category-menu-footer">
          <button type="button" class="button secondary" @click="create">
            + Create category
          </button>
        </div>
      </div>
    </Teleport>
  </div>
</template>
