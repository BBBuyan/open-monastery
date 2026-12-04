<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  ApiError,
  addBookToCategory,
  getBooks,
  getCategoriesByBookId,
  type Book,
  type Category,
} from '../api'
import type { Session } from '../session'

const props = defineProps<{
  session: Session
  monasteryId: number
  categories: Category[]
  book?: Book
  category?: Category
}>()
const emit = defineEmits<{
  close: []
  changed: []
  sessionExpired: []
  forbidden: []
}>()
const dialog = ref<HTMLDialogElement>()
const query = ref('')
const choices = ref<{ id: number; name: string; included: boolean }[]>([])
const selected = ref(new Set<number>())
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const loadError = ref('')
const hasMore = ref(false)
const loaded = ref(false)
let cursor: string | undefined
let controller: AbortController | undefined
let timer: ReturnType<typeof setTimeout> | undefined
let disposed = false
const visibleChoices = computed(() =>
  props.book
    ? choices.value.filter((c) =>
        c.name
          .toLocaleLowerCase()
          .includes(query.value.trim().toLocaleLowerCase()),
      )
    : choices.value,
)
function auth(failure: unknown) {
  if (failure instanceof ApiError && failure.status === 401) {
    emit('sessionExpired')
    return true
  }
  if (failure instanceof ApiError && failure.status === 403) {
    emit('forbidden')
    return true
  }
  return false
}
async function load(append = false) {
  controller?.abort()
  const request = new AbortController()
  controller = request
  loading.value = true
  loadError.value = ''
  try {
    if (props.book) {
      const current = await getCategoriesByBookId(
        props.monasteryId,
        props.book.id,
        request.signal,
      )
      if (request.signal.aborted) return
      const included = new Set(current.map((c) => c.id))
      choices.value = props.categories.map((c) => ({
        ...c,
        included: included.has(c.id),
      }))
    } else if (props.category) {
      const page = await getBooks(props.monasteryId, undefined, {
        cursor: append ? cursor : undefined,
        query: query.value,
        signal: request.signal,
      })
      if (
        page.pagination.hasMore &&
        (!page.data.length ||
          page.pagination.nextCursor === (append ? cursor : undefined))
      )
        throw new Error('Invalid continuation')
      const rows = await Promise.all(
        page.data.map(async (book) => ({
          id: book.id,
          name: book.name,
          included: (
            await getCategoriesByBookId(
              props.monasteryId,
              book.id,
              request.signal,
            )
          ).some((c) => c.id === props.category!.id),
        })),
      )
      if (request.signal.aborted) return
      const existing = new Set(append ? choices.value.map((c) => c.id) : [])
      choices.value = [
        ...(append ? choices.value : []),
        ...rows.filter((c) => !existing.has(c.id)),
      ]
      cursor = page.pagination.nextCursor ?? undefined
      hasMore.value = page.pagination.hasMore
    }
    for (const choice of choices.value)
      if (choice.included) selected.value.delete(choice.id)
    loaded.value = true
  } catch (failure) {
    if (!request.signal.aborted && !disposed && !auth(failure))
      loadError.value = 'Choices could not be loaded. Please try again.'
  } finally {
    if (controller === request) loading.value = false
  }
}
function toggle(id: number, event: Event) {
  if ((event.target as HTMLInputElement).checked) selected.value.add(id)
  else selected.value.delete(id)
}
watch(query, () => {
  if (props.book) return
  clearTimeout(timer)
  controller?.abort()
  choices.value = []
  loaded.value = false
  hasMore.value = false
  loading.value = true
  timer = setTimeout(() => void load(), 250)
})
async function submit() {
  if (saving.value || loading.value || loadError.value || !selected.value.size)
    return
  saving.value = true
  error.value = ''
  let added = 0
  try {
    for (const id of [...selected.value]) {
      const bookId = props.book?.id ?? id
      const categoryId = props.category?.id ?? id
      try {
        await addBookToCategory(
          props.monasteryId,
          categoryId,
          bookId,
          props.session.accessToken,
        )
      } catch (failure) {
        // A concurrent addition or retry after a lost response may already be saved.
        if (!(failure instanceof ApiError) || failure.status !== 409)
          throw failure
        const current = await getCategoriesByBookId(props.monasteryId, bookId)
        if (!current.some((c) => c.id === categoryId)) throw failure
      }
      if (disposed) return
      added++
      selected.value.delete(id)
      const choice = choices.value.find((c) => c.id === id)
      if (choice) choice.included = true
    }
    emit('close')
  } catch (failure) {
    if (!disposed && !auth(failure))
      error.value = `${added ? `${added} added. ` : ''}The remaining selections could not be added. Please retry.`
  } finally {
    if (!disposed) {
      saving.value = false
      if (added) emit('changed')
    }
  }
}
onMounted(() => {
  dialog.value?.showModal()
  void load()
})
onUnmounted(() => {
  disposed = true
  clearTimeout(timer)
  controller?.abort()
  dialog.value?.close()
})
</script>

<template>
  <dialog
    ref="dialog"
    class="catalog-dialog"
    aria-labelledby="assignment-title"
    @close="emit('close')"
    @cancel="saving ? $event.preventDefault() : undefined"
  >
    <form :aria-busy="loading || saving" @submit.prevent="submit">
      <h2 id="assignment-title">
        {{ book ? 'Manage categories' : 'Add books' }}
      </h2>
      <p>
        <strong>{{ book?.name ?? category?.name }}</strong>
      </p>
      <p class="management-muted">
        {{
          book
            ? 'Select categories to add this book to.'
            : 'Select books from your monastery.'
        }}
        Existing memberships are checked and cannot be removed here.
      </p>
      <label for="assignment-search">{{
        book ? 'Search categories' : 'Search books'
      }}</label>
      <input
        id="assignment-search"
        v-model="query"
        type="search"
        autofocus
        :disabled="saving"
      />
      <div class="assignment-choices">
        <label
          v-for="choice in visibleChoices"
          :key="choice.id"
          class="assignment-choice"
        >
          <input
            type="checkbox"
            :checked="choice.included || selected.has(choice.id)"
            :disabled="choice.included || saving || loading"
            @change="toggle(choice.id, $event)"
          />
          <span
            >{{ choice.name
            }}<small v-if="choice.included">Already included</small></span
          >
        </label>
        <p v-if="loading" role="status">Loading…</p>
        <p v-else-if="loaded && !visibleChoices.length && !loadError">
          {{
            query.trim()
              ? 'No matches found.'
              : book
                ? 'Create a category first from the Categories tab.'
                : 'Create a book first from the Books tab.'
          }}
        </p>
        <div v-if="loadError" role="alert">
          <p>{{ loadError }}</p>
          <button
            type="button"
            class="button secondary"
            :disabled="saving || loading"
            @click="load(choices.length > 0)"
          >
            Retry
          </button>
        </div>
        <button
          v-if="hasMore && !loadError"
          type="button"
          class="button secondary"
          :disabled="loading || saving"
          @click="load(true)"
        >
          Load more books
        </button>
      </div>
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
          :disabled="saving || loading || !!loadError || !selected.size"
        >
          {{ saving ? 'Adding…' : `Add selected (${selected.size})` }}
        </button>
      </div>
    </form>
  </dialog>
</template>
