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
const removalDialog = ref<HTMLDialogElement>()
const pendingRemoval = ref<{ book: Book; category: Category }>()
const creatingCategory = ref(false)
const assignmentCategory = ref<Category>()
const latestBook = ref<Book>()
const bookList = ref<InstanceType<typeof ManagementBooks>>()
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
let noticeTimer: ReturnType<typeof setTimeout> | undefined
let disposed = false
function dismissNotice() {
  clearTimeout(noticeTimer)
  notice.value = ''
}
function pauseNotice() {
  clearTimeout(noticeTimer)
}
function scheduleNotice() {
  clearTimeout(noticeTimer)
  if (notice.value) noticeTimer = setTimeout(dismissNotice, 6000)
}
function sync() {
  removalDialog.value?.close()
  pendingRemoval.value = undefined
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
function changed(message = 'Category memberships updated.', refresh = true) {
  if (refresh) revision.value++
  notice.value = message
  scheduleNotice()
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
function editLatestBook() {
  editingBook.value = latestBook.value
  dismissNotice()
}
function bookUpdated(book: Book) {
  editingBook.value = undefined
  if (latestBook.value?.id === book.id) latestBook.value = book
  bookList.value?.updateBook(book)
  changed(`"${book.name}" updated.`, false)
}
function removeFromCategory(book: Book) {
  const category = selected.value
  if (!category || removingBookId.value !== undefined) return
  pendingRemoval.value = { book, category }
  removalError.value = ''
  removalDialog.value?.showModal()
}
async function confirmRemoval() {
  if (!pendingRemoval.value || removingBookId.value !== undefined) return
  const { book, category } = pendingRemoval.value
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
    if (!disposed) {
      if (selectedId.value === category.id) bookList.value?.removeBook(book.id)
      changed(
        `"${book.name}" removed from "${category.name}".`,
        selectedId.value !== category.id,
      )
      removalDialog.value?.close()
    }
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
  bookList.value?.removeBook(book.id)
  changed(`"${book.name}" deleted.`, false)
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
  removalDialog.value?.close()
  pendingRemoval.value = undefined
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
  clearTimeout(noticeTimer)
  removalDialog.value?.close()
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
        <template v-if="tab === 'books'">
          <ManagementBooks
            ref="bookList"
            :monastery-id="monasteryId"
            :access-token="session.accessToken"
            :revision="revision"
            @edit="editingBook = $event"
            @delete="deletingBook = $event"
          >
            <template #actions>
              <button
                type="button"
                class="button primary management-add-button"
                aria-label="Create book"
                title="Create book"
                @click="creatingBook = true"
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
                  <path d="M12 5v14M5 12h14" />
                </svg>
              </button>
            </template>
          </ManagementBooks>
        </template>
        <template v-else>
          <div class="management-toolbar management-category-toolbar">
            <label class="management-search"
              >Search categories<input
                v-model="categoryQuery"
                type="search"
                placeholder="Category name"
            /></label>
            <button
              type="button"
              class="button primary management-add-button"
              aria-label="Create category"
              title="Create category"
              @click="creatingCategory = true"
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
                <path d="M12 5v14M5 12h14" />
              </svg>
            </button>
          </div>
          <div v-if="categories.length" class="management-category-layout">
            <aside class="management-category-sidebar" aria-label="Categories">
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
                <h2>{{ selected.name }}</h2>
              </div>
              <ManagementBooks
                ref="bookList"
                :monastery-id="monasteryId"
                :access-token="session.accessToken"
                :category-id="selected.id"
                :revision="revision"
                :removing-book-id="removingBookId"
                @remove-from-category="removeFromCategory"
              >
                <template #actions>
                  <button
                    class="button primary"
                    @click="assignmentCategory = selected"
                  >
                    Add books
                  </button>
                </template>
              </ManagementBooks>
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
        <dialog
          ref="removalDialog"
          class="catalog-dialog"
          aria-labelledby="remove-category-book-title"
          aria-describedby="remove-category-book-description"
          @cancel="
            removingBookId !== undefined ? $event.preventDefault() : undefined
          "
          @close="pendingRemoval = undefined"
        >
          <form
            :aria-busy="removingBookId !== undefined"
            @submit.prevent="confirmRemoval"
          >
            <h2 id="remove-category-book-title">Remove book from category?</h2>
            <p id="remove-category-book-description">
              Remove "{{ pendingRemoval?.book.name }}" from "{{
                pendingRemoval?.category.name
              }}"? The book will remain in your monastery's catalog.
            </p>
            <p v-if="removalError" role="alert">{{ removalError }}</p>
            <div class="catalog-dialog-actions">
              <button
                type="button"
                class="button secondary"
                :disabled="removingBookId !== undefined"
                autofocus
                @click="removalDialog?.close()"
              >
                Cancel
              </button>
              <button
                type="submit"
                class="button danger"
                :disabled="removingBookId !== undefined || !pendingRemoval"
              >
                {{
                  removingBookId !== undefined
                    ? 'Removing…'
                    : 'Remove from category'
                }}
              </button>
            </div>
          </form>
        </dialog>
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
    <div
      class="management-toast-region"
      role="status"
      aria-live="polite"
      aria-atomic="true"
    >
      <Transition name="management-toast">
        <div
          v-if="notice"
          class="management-toast"
          @mouseenter="pauseNotice"
          @mouseleave="scheduleNotice"
          @focusin="pauseNotice"
          @focusout="scheduleNotice"
        >
          <div class="management-toast-content">
            <p>{{ notice }}</p>
            <button
              v-if="latestBook && tab === 'books'"
              class="button secondary"
              @click="editLatestBook"
            >
              Edit {{ latestBook.name }}
            </button>
          </div>
          <button
            type="button"
            class="management-toast-dismiss"
            aria-label="Dismiss notification"
            @click="dismissNotice"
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
              <path d="m6 6 12 12M18 6 6 18" />
            </svg>
          </button>
        </div>
      </Transition>
    </div>
  </section>
</template>
