<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import {
  ApiError,
  getCategories,
  getMonastery,
  removeBookFromCategory,
  type Book,
  type Category,
  type Monastery,
} from '../api'
import { canCreateBook, type Session } from '../session'
import BookFormDialog from './BookFormDialog.vue'
import DeleteBookDialog from './DeleteBookDialog.vue'
import CreateCategoryDialog from './CreateCategoryDialog.vue'
import CategoryAssignmentDialog from './CategoryAssignmentDialog.vue'
import ManagementBooks from './ManagementBooks.vue'
import './book-management.css'

const props = defineProps<{ session: Session }>()
const emit = defineEmits<{ sessionExpired: []; changed: [] }>()
const monasteryId = props.session.monasteryId!
const monastery = ref<Monastery>()
const categories = ref<Category[]>([])
const loading = ref(true)
const error = ref('')
const forbidden = ref(false)
const creatingBook = ref(false)
const editingBook = ref<Book>()
const deletingBook = ref<Book>()
const removingBookId = ref<number>()
const removalError = ref('')
const creatingCategory = ref(false)
const assignmentCategory = ref<Category>()
const latestBook = ref<Book>()
const notice = ref('')
const revision = ref(0)
const hash = ref(location.hash)
const tab = computed(() =>
  hash.value.startsWith('#book-management/categories') ? 'categories' : 'books',
)
const selectedId = computed(() => {
  const match = /^#book-management\/categories\/(\d+)$/.exec(hash.value)
  return match ? Number(match[1]) : undefined
})
const selected = computed(() =>
  categories.value.find((c) => c.id === selectedId.value),
)
const categoryQuery = ref('')
const visibleCategories = computed(() =>
  categories.value.filter((c) =>
    c.name
      .toLocaleLowerCase()
      .includes(categoryQuery.value.trim().toLocaleLowerCase()),
  ),
)
let controller: AbortController | undefined
let disposed = false
function sync() {
  hash.value = location.hash
  creatingBook.value = false
  editingBook.value = undefined
  deletingBook.value = undefined
  creatingCategory.value = false
  assignmentCategory.value = undefined
  removalError.value = ''
}
async function load() {
  controller?.abort()
  const request = new AbortController()
  controller = request
  loading.value = true
  error.value = ''
  try {
    const [site, groups] = await Promise.all([
      getMonastery(monasteryId, request.signal),
      getCategories(monasteryId, request.signal),
    ])
    if (request.signal.aborted) return
    monastery.value = site
    categories.value = groups
  } catch {
    if (!request.signal.aborted)
      error.value = 'Book management could not be loaded. Please try again.'
  } finally {
    if (controller === request) loading.value = false
  }
}
function changed(message = 'Category memberships updated.') {
  revision.value++
  notice.value = message
  emit('changed')
}
function bookCreated(book: Book) {
  creatingBook.value = false
  latestBook.value = book
  changed(`“${book.name}” created.`)
}
function closeBookForm() {
  creatingBook.value = false
  editingBook.value = undefined
}
function bookUpdated(book: Book) {
  editingBook.value = undefined
  if (latestBook.value?.id === book.id) latestBook.value = book
  changed(`"${book.name}" updated.`)
}
async function removeFromCategory(book: Book) {
  const category = selected.value
  if (!category || removingBookId.value !== undefined) return
  if (!canCreateBook(props.session, monasteryId)) {
    deny()
    return
  }
  removingBookId.value = book.id
  removalError.value = ''
  try {
    await removeBookFromCategory(
      monasteryId,
      category.id,
      book.id,
      props.session.accessToken,
    )
    if (!disposed) changed(`"${book.name}" removed from "${category.name}".`)
  } catch (failure) {
    if (disposed) return
    if (failure instanceof ApiError && failure.status === 401)
      emit('sessionExpired')
    else if (failure instanceof ApiError && failure.status === 403) deny()
    else if (selectedId.value === category.id)
      removalError.value = `"${book.name}" could not be removed from this category. Please try again.`
  } finally {
    if (!disposed) removingBookId.value = undefined
  }
}
function bookDeleted(book: Book) {
  deletingBook.value = undefined
  if (latestBook.value?.id === book.id) latestBook.value = undefined
  changed(`"${book.name}" deleted.`)
}
function bookUnavailable() {
  latestBook.value = undefined
  changed('The book is no longer available. The list has been refreshed.')
}
function categoryCreated(category: Category) {
  creatingCategory.value = false
  categories.value = [...categories.value, category]
  location.hash = `#book-management/categories/${category.id}`
  changed(`“${category.name}” created. You can now add books to it.`)
}
function deny() {
  forbidden.value = true
  creatingBook.value = false
  editingBook.value = undefined
  deletingBook.value = undefined
  creatingCategory.value = false
  assignmentCategory.value = undefined
}
function closeAssignment() {
  assignmentCategory.value = undefined
}
onMounted(() => {
  window.addEventListener('hashchange', sync)
  void load()
})
onUnmounted(() => {
  disposed = true
  controller?.abort()
  window.removeEventListener('hashchange', sync)
})
</script>

<template>
  <section class="book-management" aria-labelledby="book-management-title">
    <header class="requests-heading">
      <div>
        <h1 id="book-management-title">Book Management</h1>
        <p>{{ monastery?.name ?? 'Your monastery' }}</p>
      </div>
    </header>
    <div v-if="forbidden" class="state-panel" role="alert">
      <h2>Access is unavailable</h2>
      <p>You no longer have permission to manage this monastery.</p>
    </div>
    <template v-else>
      <nav class="management-tabs" aria-label="Book management sections">
        <a
          href="#book-management"
          :aria-current="tab === 'books' ? 'page' : undefined"
          >Books</a
        >
        <a
          href="#book-management/categories"
          :aria-current="tab === 'categories' ? 'page' : undefined"
          >Categories</a
        >
      </nav>
      <p v-if="loading" role="status">Loading monastery and categories…</p>
      <div v-if="error" class="state-panel" role="alert">
        <p>{{ error }}</p>
        <button class="button secondary" @click="load">Try again</button>
      </div>
      <template v-if="monastery && !loading && !error">
        <div v-if="notice" class="management-notice" role="status">
          <span>{{ notice }}</span>
          <button
            v-if="latestBook && tab === 'books'"
            class="button secondary"
            @click="editingBook = latestBook"
          >
            Edit {{ latestBook.name }}
          </button>
        </div>
        <template v-if="tab === 'books'">
          <div class="management-section-heading">
            <h2>Books</h2>
            <button class="button primary" @click="creatingBook = true">
              Create book
            </button>
          </div>
          <ManagementBooks
            :monastery-id="monasteryId"
            :access-token="session.accessToken"
            :revision="revision"
            @edit="editingBook = $event"
            @delete="deletingBook = $event"
          />
        </template>
        <template v-else>
          <div class="management-section-heading">
            <h2>Categories</h2>
            <button class="button primary" @click="creatingCategory = true">
              Create category
            </button>
          </div>
          <div v-if="categories.length" class="management-category-layout">
            <aside class="management-category-sidebar" aria-label="Categories">
              <label class="management-search"
                >Search categories<input
                  v-model="categoryQuery"
                  type="search"
                  placeholder="Category name"
              /></label>
              <nav
                class="management-category-list"
                aria-label="Choose a category"
              >
                <a
                  v-for="category in visibleCategories"
                  :key="category.id"
                  :href="`#book-management/categories/${category.id}`"
                  :aria-current="
                    selectedId === category.id ? 'page' : undefined
                  "
                  >{{ category.name }}</a
                >
              </nav>
              <p v-if="!visibleCategories.length">No matching categories.</p>
            </aside>
            <section
              v-if="selected"
              :aria-label="selected.name"
              class="management-category-content"
            >
              <div class="management-section-heading">
                <h3>{{ selected.name }}</h3>
                <button
                  class="button primary"
                  @click="assignmentCategory = selected"
                >
                  Add books
                </button>
              </div>
              <ManagementBooks
                :monastery-id="monasteryId"
                :access-token="session.accessToken"
                :category-id="selected.id"
                :revision="revision"
                :removing-book-id="removingBookId"
                :removal-error="removalError"
                @remove-from-category="removeFromCategory"
              />
            </section>
            <div v-else class="state-panel">
              <h3>
                {{ selectedId ? 'Category unavailable' : 'Choose a category' }}
              </h3>
              <p>Select a category to view its books and add more.</p>
            </div>
          </div>
          <div v-else class="state-panel">
            <h3>No categories yet</h3>
            <p>Create a category, then add books from your monastery.</p>
          </div>
        </template>
        <BookFormDialog
          v-if="creatingBook || editingBook"
          :key="editingBook?.id ?? 'create'"
          :session="session"
          :monastery="monastery"
          :book="editingBook"
          @close="closeBookForm"
          @created="bookCreated"
          @updated="bookUpdated"
          @unavailable="bookUnavailable"
          @session-expired="emit('sessionExpired')"
          @forbidden="deny"
        />
        <DeleteBookDialog
          v-if="deletingBook"
          :session="session"
          :monastery-id="monasteryId"
          :book="deletingBook"
          @close="deletingBook = undefined"
          @deleted="bookDeleted"
          @unavailable="bookUnavailable"
          @session-expired="emit('sessionExpired')"
          @forbidden="deny"
        />
        <CreateCategoryDialog
          v-if="creatingCategory"
          :session="session"
          :monastery="monastery"
          @close="creatingCategory = false"
          @created="categoryCreated"
          @session-expired="emit('sessionExpired')"
          @forbidden="deny"
        />
        <CategoryAssignmentDialog
          v-if="assignmentCategory"
          :session="session"
          :monastery-id="monasteryId"
          :category="assignmentCategory"
          @close="closeAssignment"
          @changed="changed()"
          @session-expired="emit('sessionExpired')"
          @forbidden="deny"
        />
      </template>
    </template>
  </section>
</template>
