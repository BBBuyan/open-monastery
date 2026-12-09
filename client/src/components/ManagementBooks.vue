<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import {
  getManagerBooks,
  type Book,
  type Category,
  type ManagerBook,
} from '../api'
import CategoryMultiSelect from './CategoryMultiSelect.vue'
import { createCatalog } from '../catalog'
import { formatPrice } from '../money'

const props = defineProps<{
  monasteryId: number
  accessToken: string
  categories: Category[]
  revision: number
  removingBookId?: number
}>()
const emit = defineEmits<{
  edit: [book: Book]
  delete: [book: Book]
  removeFromCategory: [book: ManagerBook, category: Category]
  assignCategories: [book: ManagerBook]
  createCategory: []
}>()
const query = ref('')
const selectedCategoryIds = ref<number[]>([])
const selectedCategories = computed(() =>
  props.categories.filter((category) =>
    selectedCategoryIds.value.includes(category.id),
  ),
)
function removeFilter(id: number) {
  selectedCategoryIds.value = selectedCategoryIds.value.filter(
    (categoryId) => categoryId !== id,
  )
}
const searching = ref(false)
const expandedCategories = ref(new Set<number>())
const visibleCategoryCount = 2
function toggleCategories(bookId: number) {
  if (expandedCategories.value.has(bookId))
    expandedCategories.value.delete(bookId)
  else expandedCategories.value.add(bookId)
}
const { books, loading, error, hasMore, loadMore, reset, dispose } =
  createCatalog((options) =>
    getManagerBooks(props.monasteryId, props.accessToken, {
      ...options,
      categoryIds: selectedCategoryIds.value,
    }),
  )
let timer: ReturnType<typeof setTimeout> | undefined
watch(
  [
    () => props.monasteryId,
    () => props.accessToken,
    () => selectedCategoryIds.value.join(','),
    () => props.revision,
    query,
  ],
  (values, previous) => {
    clearTimeout(timer)
    const scopeChanged =
      previous.length > 0 &&
      values.slice(0, 2).some((value, i) => value !== previous[i])
    const categoriesChanged = values[2] !== previous[2]
    const searchChanged = values[4] !== previous[4]
    if (scopeChanged || searchChanged || categoriesChanged)
      expandedCategories.value.clear()
    void reset(
      query.value,
      false,
      undefined,
      !scopeChanged,
      !scopeChanged && !searchChanged && !categoriesChanged,
    )
    searching.value = true
    timer = setTimeout(() => {
      searching.value = false
      void loadMore()
    }, 250)
  },
  { immediate: true },
)
function updateBook(book: Book) {
  const search = query.value.trim().toLocaleLowerCase()
  books.value = books.value.flatMap((current) => {
    if (current.id !== book.id) return [current]
    if (
      search &&
      !`${book.name} ${book.description}`.toLocaleLowerCase().includes(search)
    )
      return []
    return [{ ...current, ...book }]
  })
  if (!books.value.length && hasMore.value) void loadMore()
}
function removeBook(bookId: number) {
  expandedCategories.value.delete(bookId)
  books.value = books.value.filter((book) => book.id !== bookId)
  if (!books.value.length && hasMore.value) void loadMore()
}
function updateCategories(bookId: number, assigned: Category[]) {
  books.value = books.value.flatMap((book) => {
    if (book.id !== bookId) return [book]
    if (
      selectedCategoryIds.value.length &&
      !assigned.some((category) =>
        selectedCategoryIds.value.includes(category.id),
      )
    )
      return []
    return [{ ...book, categories: assigned }]
  })
  if (!books.value.length && hasMore.value) void loadMore()
}
defineExpose({ updateBook, removeBook, updateCategories })
onUnmounted(() => {
  clearTimeout(timer)
  dispose()
})
</script>

<template>
  <div class="management-books">
    <div class="management-toolbar">
      <label class="management-search">
        <span class="visually-hidden">Search books</span>
        <input
          v-model="query"
          type="search"
          placeholder="Search by name or description"
        />
      </label>
      <CategoryMultiSelect
        v-model="selectedCategoryIds"
        :categories="categories"
        @create="emit('createCategory')"
      />
      <div v-if="$slots.actions" class="management-toolbar-actions">
        <slot name="actions" />
      </div>
    </div>
    <div
      v-if="selectedCategories.length"
      class="management-filter-chips"
      aria-label="Selected category filters"
    >
      <span
        v-for="category in selectedCategories"
        :key="category.id"
        class="category-tag management-filter-chip"
      >
        <button
          type="button"
          class="category-chip-remove"
          :aria-label="`Remove ${category.name} filter`"
          @click="removeFilter(category.id)"
        >
          <svg
            viewBox="0 0 24 24"
            width="14"
            height="14"
            fill="none"
            stroke="currentColor"
            stroke-width="1.75"
            stroke-linecap="round"
            aria-hidden="true"
          >
            <path d="m6 6 12 12M18 6 6 18" />
          </svg>
        </button>
        <span class="category-chip-name" :title="category.name">{{
          category.name
        }}</span>
      </span>
      <button
        type="button"
        class="category-expand-button"
        @click="selectedCategoryIds = []"
      >
        Clear all
      </button>
    </div>
    <p class="management-list-status" role="status">
      {{
        loading || searching
          ? books.length
            ? 'Updating books…'
            : 'Loading books…'
          : '\u00a0'
      }}
    </p>
    <div v-if="error" role="alert" class="state-panel">
      <p>Books could not be loaded.</p>
      <button class="button secondary" :disabled="loading" @click="loadMore">
        Try again
      </button>
    </div>
    <div
      v-if="books.length"
      class="book-table-wrap"
      :aria-busy="loading || searching"
    >
      <table class="book-management-table has-category-column">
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
            <td class="management-book-details">
              <strong lang="mn" :title="book.name">{{ book.name }}</strong>
            </td>
            <td class="management-book-price">{{ formatPrice(book.price) }}</td>
            <td class="management-book-categories">
              <div class="management-category-cell-content">
                <span v-if="!book.categories.length" class="management-muted"
                  >Uncategorized</span
                >
                <div
                  v-else
                  :id="`book-categories-${book.id}`"
                  class="category-tags"
                >
                  <span
                    v-for="category in expandedCategories.has(book.id)
                      ? book.categories
                      : book.categories.slice(0, visibleCategoryCount)"
                    :key="category.id"
                    class="category-tag"
                    :title="category.name"
                    ><button
                      type="button"
                      class="category-chip-remove"
                      :aria-label="`Remove ${book.name} from ${category.name}`"
                      :disabled="
                        removingBookId !== undefined || loading || searching
                      "
                      @click="emit('removeFromCategory', book, category)"
                    >
                      <svg
                        viewBox="0 0 24 24"
                        width="14"
                        height="14"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="1.75"
                        stroke-linecap="round"
                        aria-hidden="true"
                      >
                        <path d="m6 6 12 12M18 6 6 18" />
                      </svg></button
                    ><span class="category-chip-name">{{
                      category.name
                    }}</span></span
                  >
                  <button
                    v-if="book.categories.length > visibleCategoryCount"
                    type="button"
                    class="category-expand-button"
                    :aria-expanded="expandedCategories.has(book.id)"
                    :aria-controls="`book-categories-${book.id}`"
                    :aria-label="`${expandedCategories.has(book.id) ? 'Show fewer' : 'Show all'} categories for ${book.name}`"
                    @click="toggleCategories(book.id)"
                  >
                    {{
                      expandedCategories.has(book.id)
                        ? 'See less'
                        : `See more (${book.categories.length - visibleCategoryCount})`
                    }}
                  </button>
                </div>
                <button
                  type="button"
                  class="button secondary management-assign-button"
                  :aria-label="`Assign categories to ${book.name}`"
                  title="Assign categories"
                  :disabled="
                    loading || searching || removingBookId !== undefined
                  "
                  @click="emit('assignCategories', book)"
                >
                  <svg
                    viewBox="0 0 24 24"
                    width="18"
                    height="18"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.75"
                    stroke-linecap="round"
                    aria-hidden="true"
                  >
                    <path d="M12 5v14M5 12h14" />
                  </svg>
                </button>
              </div>
            </td>
            <td>
              <div class="management-book-actions">
                <button
                  class="button secondary management-icon-button"
                  :aria-label="`Edit ${book.name}`"
                  title="Edit book"
                  :disabled="loading || searching"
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
                  class="button secondary danger-link management-icon-button"
                  :aria-label="`Delete ${book.name}`"
                  title="Delete book"
                  :disabled="loading || searching"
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
            : selectedCategoryIds.length
              ? 'No matching books'
              : 'No books yet'
        }}
      </h3>
      <p>
        {{
          query.trim()
            ? 'Try another search.'
            : selectedCategoryIds.length
              ? 'Try other categories or clear the selected filters.'
              : 'Create your first book to start your catalog.'
        }}
      </p>
    </div>
    <button
      v-if="hasMore && books.length"
      class="button secondary"
      :disabled="loading || searching"
      @click="loadMore"
    >
      {{ loading ? 'Loading…' : 'Load more books' }}
    </button>
  </div>
</template>
