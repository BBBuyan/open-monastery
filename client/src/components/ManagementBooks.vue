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
  removingBookId?: number
  removalError?: string
}>()
const emit = defineEmits<{
  edit: [book: Book]
  delete: [book: Book]
  removeFromCategory: [book: Book]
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
    <p v-if="removalError" role="alert">{{ removalError }}</p>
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
                >Could not load categories.</span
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
                  v-if="!categoryId"
                  class="button secondary management-icon-button"
                  :aria-label="`Edit ${book.name}`"
                  title="Edit book"
                  @click="emit('edit', book)"
                >
                  <svg
                    viewBox="0 0 24 24"
                    width="20"
                    height="20"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.75"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    aria-hidden="true"
                    focusable="false"
                  >
                    <path
                      d="M10 4H5a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h13a2 2 0 0 0 2-2v-5"
                    />
                    <path d="m17 3 4 4-10 10-5 1 1-5L17 3Z" />
                    <path d="m14 6 4 4" />
                  </svg>
                </button>
                <button
                  v-if="!categoryId"
                  class="button secondary danger-link management-icon-button"
                  :aria-label="`Delete ${book.name}`"
                  title="Delete book"
                  @click="emit('delete', book)"
                >
                  <svg
                    viewBox="0 0 24 24"
                    width="20"
                    height="20"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.75"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    aria-hidden="true"
                    focusable="false"
                  >
                    <path d="M3 6h18M9 6V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2" />
                    <path
                      d="m5 6 1 14a1 1 0 0 0 1 1h10a1 1 0 0 0 1-1l1-14M10 10v7M14 10v7"
                    />
                  </svg>
                </button>
                <button
                  v-else
                  class="button secondary management-icon-button"
                  :aria-label="`Remove ${book.name} from this category`"
                  title="Remove from category"
                  :disabled="removingBookId !== undefined"
                  :aria-busy="removingBookId === book.id"
                  @click="emit('removeFromCategory', book)"
                >
                  <svg
                    viewBox="0 0 24 24"
                    width="20"
                    height="20"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.75"
                    stroke-linecap="round"
                    aria-hidden="true"
                    focusable="false"
                  >
                    <path d="m6 6 12 12M18 6 6 18" />
                  </svg>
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
