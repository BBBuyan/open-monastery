<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import {
  ApiError,
  addBookToCategory,
  getCategoriesByBookId,
  type Category,
  type ManagerBook,
} from '../api'
import { canCreateBook, type Session } from '../session'

const props = defineProps<{
  session: Session
  monasteryId: number
  book: ManagerBook
  categories: Category[]
}>()
const emit = defineEmits<{
  close: []
  updated: [categories: Category[]]
  createCategory: []
  sessionExpired: []
  forbidden: []
}>()
const dialog = ref<HTMLDialogElement>()
const query = ref('')
const selected = ref(new Set<number>())
const saving = ref(false)
const error = ref('')
const choices = computed(() =>
  props.categories.filter((category) =>
    category.name
      .toLocaleLowerCase()
      .includes(query.value.trim().toLocaleLowerCase()),
  ),
)
const included = computed(
  () => new Set(props.book.categories.map((category) => category.id)),
)
let disposed = false
onMounted(() => dialog.value?.showModal())
onUnmounted(() => {
  disposed = true
  dialog.value?.close()
})
function toggle(id: number) {
  if (selected.value.has(id)) selected.value.delete(id)
  else selected.value.add(id)
}
async function submit() {
  if (saving.value || !selected.value.size) return
  if (!canCreateBook(props.session, props.monasteryId)) return emit('forbidden')
  saving.value = true
  error.value = ''
  const added: Category[] = []
  try {
    for (const id of [...selected.value]) {
      const category = props.categories.find((category) => category.id === id)
      if (!category || included.value.has(id)) {
        selected.value.delete(id)
        continue
      }
      try {
        await addBookToCategory(
          props.monasteryId,
          id,
          props.book.id,
          props.session.accessToken,
        )
      } catch (failure) {
        if (!(failure instanceof ApiError) || failure.status !== 409)
          throw failure
        const current = await getCategoriesByBookId(
          props.monasteryId,
          props.book.id,
        )
        if (!current.some((category) => category.id === id)) throw failure
      }
      if (disposed) return
      added.push(category)
      selected.value.delete(id)
    }
    if (!disposed) {
      if (added.length) emit('updated', [...props.book.categories, ...added])
      emit('close')
    }
  } catch (failure) {
    if (disposed) return
    if (added.length) emit('updated', [...props.book.categories, ...added])
    if (failure instanceof ApiError && failure.status === 401)
      emit('sessionExpired')
    else if (failure instanceof ApiError && failure.status === 403)
      emit('forbidden')
    else
      error.value = `${added.length ? `${added.length} added. ` : ''}The remaining categories could not be assigned. Please retry.`
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <dialog
    ref="dialog"
    class="catalog-dialog"
    aria-labelledby="book-assignment-title"
    @close="emit('close')"
    @cancel="saving ? $event.preventDefault() : undefined"
  >
    <form :aria-busy="saving" @submit.prevent="submit">
      <h2 id="book-assignment-title">Assign categories</h2>
      <p lang="mn">{{ book.name }}</p>
      <input
        v-model="query"
        type="search"
        aria-label="Search categories"
        placeholder="Search categories"
        autofocus
        :disabled="saving"
      />
      <div class="assignment-choices">
        <label
          v-for="category in choices"
          :key="category.id"
          class="assignment-choice"
        >
          <input
            type="checkbox"
            :checked="included.has(category.id) || selected.has(category.id)"
            :disabled="included.has(category.id) || saving"
            @change="toggle(category.id)"
          />
          <span
            >{{ category.name
            }}<small v-if="included.has(category.id)"
              >Already assigned</small
            ></span
          >
        </label>
        <p v-if="!choices.length">
          {{
            categories.length ? 'No matching categories.' : 'No categories yet.'
          }}
        </p>
      </div>
      <button
        type="button"
        class="button secondary"
        :disabled="saving"
        @click="emit('createCategory')"
      >
        + Create category
      </button>
      <p v-if="error" role="alert">{{ error }}</p>
      <div class="catalog-dialog-actions">
        <button
          type="button"
          class="button secondary"
          :disabled="saving"
          @click="dialog?.close()"
        >
          Cancel
        </button>
        <button
          type="submit"
          class="button primary"
          :disabled="saving || !selected.size"
        >
          {{ saving ? 'Assigning…' : `Assign selected (${selected.size})` }}
        </button>
      </div>
    </form>
  </dialog>
</template>
