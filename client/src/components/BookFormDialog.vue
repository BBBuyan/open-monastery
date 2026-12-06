<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import {
  ApiError,
  createBook,
  addBookToCategory,
  removeBookFromCategory,
  getCategoriesByBookId,
  updateBook,
  type Book,
  type Category,
  type Monastery,
} from '../api'
import { canCreateBook, type Session } from '../session'

const props = defineProps<{
  monastery: Monastery
  session: Session
  book?: Book
  categories: Category[]
}>()
const emit = defineEmits<{
  close: []
  created: [book: Book]
  updated: [book: Book]
  changed: [book: Book]
  unavailable: []
  sessionExpired: []
  forbidden: []
}>()
const dialog = ref<HTMLDialogElement>()
const name = ref(props.book?.name ?? '')
const description = ref(props.book?.description ?? '')
const price = ref<number | ''>(props.book?.price ?? '')
const savedBook = ref(props.book)
const savedCategories = ref(new Set<number>())
const selectedCategories = ref<number[]>([])
const categoryQuery = ref('')
const categoriesLoading = ref(!!props.book)
const categoryError = ref('')
const categoriesLoaded = ref(!props.book)
const visibleCategories = computed(() =>
  props.categories.filter((category) =>
    category.name
      .toLocaleLowerCase()
      .includes(categoryQuery.value.trim().toLocaleLowerCase()),
  ),
)
const detailsDirty = computed(
  () =>
    !savedBook.value ||
    name.value.trim() !== savedBook.value.name ||
    description.value.trim() !== savedBook.value.description ||
    price.value !== savedBook.value.price,
)
const categoriesDirty = computed(
  () =>
    categoriesLoaded.value &&
    (selectedCategories.value.length !== savedCategories.value.size ||
      selectedCategories.value.some((id) => !savedCategories.value.has(id))),
)
const dirty = computed(() => detailsDirty.value || categoriesDirty.value)
const saving = ref(false)
const error = ref('')
const forbidden = ref(false)
const unavailable = ref(false)
const hasSavedChanges = ref(false)
let disposed = false
const controller = new AbortController()

async function loadCategories() {
  if (!props.book) return
  categoriesLoading.value = true
  categoryError.value = ''
  try {
    const categories = await getCategoriesByBookId(
      props.monastery.id,
      props.book.id,
      controller.signal,
    )
    if (disposed) return
    savedCategories.value = new Set(categories.map((category) => category.id))
    selectedCategories.value = [...savedCategories.value]
    categoriesLoaded.value = true
  } catch (failure) {
    if (!disposed && !handleAuth(failure))
      categoryError.value = 'Categories could not be loaded. Please try again.'
  } finally {
    if (!disposed) categoriesLoading.value = false
  }
}
function handleAuth(failure: unknown) {
  if (failure instanceof ApiError && failure.status === 401) {
    emit('sessionExpired')
    return true
  }
  if (failure instanceof ApiError && failure.status === 403) {
    forbidden.value = true
    emit('forbidden')
    return true
  }
  return false
}
onMounted(() => {
  dialog.value?.showModal()
  if (props.book) void loadCategories()
})
onUnmounted(() => {
  disposed = true
  controller.abort()
  dialog.value?.close()
})

async function submit() {
  if (
    saving.value ||
    forbidden.value ||
    unavailable.value ||
    !dirty.value ||
    categoriesLoading.value ||
    !categoriesLoaded.value ||
    categoryError.value
  )
    return
  if (!canCreateBook(props.session, props.monastery.id)) {
    forbidden.value = true
    emit('forbidden')
    return
  }
  if (!name.value.trim()) {
    error.value = 'Enter a book name.'
    return
  }
  if (
    price.value === '' ||
    !Number.isSafeInteger(price.value) ||
    price.value < 0 ||
    price.value > 4294967295
  ) {
    error.value = 'Enter a whole-number price between 0 and 4,294,967,295 MNT.'
    return
  }
  saving.value = true
  error.value = ''
  let changed = false
  let completed = false
  let savingCategories = false
  try {
    const values = {
      name: name.value.trim(),
      description: description.value.trim(),
      price: price.value,
    }
    if (!props.book) {
      const book = await createBook(
        props.monastery.id,
        values,
        props.session.accessToken,
      )
      if (!disposed) emit('created', book)
      return
    }
    if (detailsDirty.value) {
      savedBook.value = await updateBook(
        props.monastery.id,
        props.book.id,
        values,
        props.session.accessToken,
      )
      changed = true
      if (disposed) return
    }
    savingCategories = true
    const selected = new Set(selectedCategories.value)
    const additions = [...selected].filter(
      (id) => !savedCategories.value.has(id),
    )
    const removals = [...savedCategories.value].filter(
      (id) => !selected.has(id),
    )
    for (const id of additions) {
      try {
        await addBookToCategory(
          props.monastery.id,
          id,
          props.book.id,
          props.session.accessToken,
        )
      } catch (failure) {
        if (!(failure instanceof ApiError) || failure.status !== 409)
          throw failure
        const current = await getCategoriesByBookId(
          props.monastery.id,
          props.book.id,
        )
        if (!current.some((category) => category.id === id)) throw failure
      }
      savedCategories.value.add(id)
      changed = true
      if (disposed) return
    }
    for (const id of removals) {
      await removeBookFromCategory(
        props.monastery.id,
        id,
        props.book.id,
        props.session.accessToken,
      )
      savedCategories.value.delete(id)
      changed = true
      if (disposed) return
    }
    completed = true
    if (!disposed) emit('updated', savedBook.value!)
  } catch (failure) {
    if (disposed) return
    if (handleAuth(failure)) return
    if (
      failure instanceof ApiError &&
      failure.status === 404 &&
      props.book &&
      !savingCategories
    ) {
      unavailable.value = true
      error.value =
        'This book is no longer available. Close this dialog to return to the updated list.'
      emit('unavailable')
    } else if (savingCategories) {
      error.value = changed
        ? 'Some changes were saved. The remaining category changes could not be saved. Retry Save changes to finish, or close to keep the saved changes.'
        : 'Category changes could not be saved. Please try again.'
    } else {
      error.value = props.book
        ? 'The book could not be updated. Please try again.'
        : 'The book could not be created. Please try again.'
    }
  } finally {
    saving.value = false
    if (!disposed && changed && savedBook.value && !completed) {
      hasSavedChanges.value = true
      emit('changed', savedBook.value)
    }
  }
}
</script>

<template>
  <dialog
    ref="dialog"
    class="create-book-dialog"
    aria-labelledby="create-book-title"
    aria-describedby="create-book-monastery"
    @cancel="saving ? $event.preventDefault() : undefined"
    @close="emit('close')"
  >
    <form :aria-busy="saving" @submit.prevent="submit">
      <h2 id="create-book-title">{{ book ? 'Edit book' : 'Create book' }}</h2>
      <p id="create-book-monastery">Monastery: {{ monastery.name }}</p>
      <fieldset :disabled="saving || forbidden || unavailable">
        <legend v-if="book">Book details</legend>
        <label for="create-book-name">Name</label>
        <input
          id="create-book-name"
          v-model="name"
          type="text"
          required
          maxlength="255"
          autofocus
        />
        <label for="create-book-description">Description</label>
        <textarea
          id="create-book-description"
          v-model="description"
          rows="5"
        ></textarea>
        <label for="create-book-price">Price (MNT)</label>
        <input
          id="create-book-price"
          v-model.number="price"
          type="number"
          min="0"
          max="4294967295"
          step="1"
          required
        />
      </fieldset>
      <fieldset v-if="book" :disabled="saving || forbidden || unavailable">
        <legend>Categories</legend>
        <p class="management-muted">
          Select the categories this book belongs to.
        </p>
        <label for="edit-book-category-search">Search categories</label>
        <input
          id="edit-book-category-search"
          v-model="categoryQuery"
          type="search"
        />
        <p v-if="categoriesLoading" role="status">Loading categories…</p>
        <div v-else-if="categoryError" role="alert">
          <p>{{ categoryError }}</p>
          <button
            type="button"
            class="button secondary"
            @click="loadCategories"
          >
            Try again
          </button>
        </div>
        <div v-else class="assignment-choices">
          <label
            v-for="category in visibleCategories"
            :key="category.id"
            class="assignment-choice"
          >
            <input
              v-model="selectedCategories"
              type="checkbox"
              :value="category.id"
            />
            <span>{{ category.name }}</span>
          </label>
          <p v-if="!categories.length">
            No categories yet. Create one from the Categories tab.
          </p>
          <p v-else-if="!visibleCategories.length">No matching categories.</p>
        </div>
      </fieldset>
      <p v-if="error" role="alert">{{ error }}</p>
      <div class="create-book-actions">
        <button
          type="button"
          class="button secondary"
          :disabled="saving"
          @click="dialog?.close()"
        >
          {{ hasSavedChanges ? 'Close' : 'Cancel' }}
        </button>
        <button
          type="submit"
          class="button primary"
          :disabled="
            saving ||
            forbidden ||
            unavailable ||
            !dirty ||
            categoriesLoading ||
            !categoriesLoaded ||
            !!categoryError
          "
        >
          {{
            saving
              ? book
                ? 'Saving…'
                : 'Creating…'
              : book
                ? 'Save changes'
                : 'Create book'
          }}
        </button>
      </div>
    </form>
  </dialog>
</template>

<style scoped>
.create-book-dialog {
  position: fixed;
  inset: 0;
  margin: auto;
  width: min(560px, calc(100vw - 2rem));
  max-height: calc(100dvh - 2rem);
  overflow-y: auto;
  padding: 2rem;
  border: 1px solid var(--line);
  border-radius: 1rem;
  background: var(--surface);
  color: var(--content);
}
.create-book-dialog::backdrop {
  background: rgb(0 0 0 / 0.6);
}
form,
fieldset {
  display: grid;
  gap: 1rem;
}
fieldset {
  min-width: 0;
  margin: 0;
  padding: 0;
  border: 0;
}
h2,
p {
  margin: 0;
}
input:not([type='checkbox']),
textarea {
  width: 100%;
  padding: 0.7rem 0.8rem;
  border: 1px solid var(--line);
  border-radius: 0.6rem;
  background: var(--grouped);
  color: var(--content);
  font: inherit;
}
textarea {
  resize: vertical;
}
legend {
  margin-bottom: 0.75rem;
  padding: 0;
  font-weight: 600;
}
fieldset + fieldset {
  padding-top: 1.25rem;
  border-top: 1px solid var(--line);
}
.create-book-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.75rem;
  margin-top: 0.5rem;
}
</style>
