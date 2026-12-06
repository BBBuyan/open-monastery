<script setup lang="ts">
import { onUnmounted, ref, watch } from 'vue'
import {
  getBooks,
  getCategoriesByBookId,
  type Book,
  type Category,
} from '../api'
import { createCatalog } from '../catalog'
import { formatPrice } from '../money'

const props = defineProps<{
  monasteryId: number
  categoryId?: number
  revision: number
}>()
const emit = defineEmits<{
  edit: [book: Book]
  delete: [book: Book]
}>()
const query = ref('')
const searching = ref(false)
const { books, loading, error, hasMore, loadMore, reset, dispose } =
  createCatalog((options) =>
    getBooks(props.monasteryId, props.categoryId, options),
  )
const memberships = ref(new Map<number, Category[] | null>())
let timer: ReturnType<typeof setTimeout> | undefined
let controller: AbortController | undefined
watch(
  [() => props.categoryId, () => props.revision, query],
  () => {
    clearTimeout(timer)
    void reset(query.value, false)
    searching.value = true
    timer = setTimeout(() => {
      searching.value = false
      void loadMore()
    }, 250)
  },
  { immediate: true },
)
watch(books, async (rows) => {
  controller?.abort()
  const request = new AbortController()
  controller = request
  memberships.value = new Map()
  await Promise.allSettled(
    rows.map(async (book) => {
      try {
        const categories = await getCategoriesByBookId(
          props.monasteryId,
          book.id,
          request.signal,
        )
        if (!request.signal.aborted) memberships.value.set(book.id, categories)
      } catch {
        if (!request.signal.aborted) memberships.value.set(book.id, null)
      }
    }),
  )
})
onUnmounted(() => {
  clearTimeout(timer)
  controller?.abort()
  dispose()
})
</script>

<template>
  <div class="management-books">
    <label class="management-search"
      >Search books
      <input
        v-model="query"
        type="search"
        placeholder="Search by name or description"
      />
    </label>
    <p v-if="loading || searching" role="status">Loading books…</p>
    <div v-if="error" role="alert" class="state-panel">
      <p>Books could not be loaded.</p>
      <button class="button secondary" :disabled="loading" @click="loadMore">
        Try again
      </button>
    </div>
    <div v-if="books.length" class="book-table-wrap" :aria-busy="loading">
      <table class="book-management-table">
        <caption class="visually-hidden">
          Books and category memberships
        </caption>
        <thead>
          <tr>
            <th scope="col">Book</th>
            <th scope="col">Price</th>
            <th scope="col">Categories</th>
            <th scope="col">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="book in books" :key="book.id">
            <td>
              <strong lang="mn">{{ book.name }}</strong
              ><small>Book #{{ book.id }}</small>
            </td>
            <td>{{ formatPrice(book.price) }}</td>
            <td>
              <span v-if="!memberships.has(book.id)">Loading…</span>
              <span v-else-if="memberships.get(book.id) === null"
                >Could not load categories. Open Edit to retry.</span
              >
              <span
                v-else-if="!memberships.get(book.id)?.length"
                class="management-muted"
                >Uncategorized</span
              >
              <div v-else class="category-tags">
                <span
                  v-for="category in memberships.get(book.id)"
                  :key="category.id"
                  class="category-tag"
                  >{{ category.name }}</span
                >
              </div>
            </td>
            <td>
              <div class="management-book-actions">
                <button
                  class="button secondary"
                  :aria-label="`Edit ${book.name}`"
                  @click="emit('edit', book)"
                >
                  Edit
                </button>
                <button
                  class="button secondary danger-link"
                  :aria-label="`Delete ${book.name}`"
                  @click="emit('delete', book)"
                >
                  Delete
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-else-if="!loading && !searching && !error" class="state-panel">
      <h3>
        {{
          query.trim()
            ? 'No matching books'
            : categoryId
              ? 'No books in this category'
              : 'No books yet'
        }}
      </h3>
      <p>
        {{
          query.trim()
            ? 'Try another search.'
            : categoryId
              ? 'Use Add books to choose books from your monastery.'
              : 'Create your first book to start your catalog.'
        }}
      </p>
    </div>
    <button
      v-if="hasMore && books.length"
      class="button secondary"
      :disabled="loading"
      @click="loadMore"
    >
      {{ loading ? 'Loading…' : 'Load more books' }}
    </button>
  </div>
</template>
