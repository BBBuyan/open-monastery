<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import {
  ApiError,
  createBook,
  updateBook,
  type Book,
  type Monastery,
} from '../api'
import { canCreateBook, type Session } from '../session'

const props = defineProps<{
  monastery: Monastery
  session: Session
  book?: Book
}>()
const emit = defineEmits<{
  close: []
  created: [book: Book]
  updated: [book: Book]
  unavailable: []
  sessionExpired: []
  forbidden: []
}>()
const dialog = ref<HTMLDialogElement>()
const name = ref(props.book?.name ?? '')
const description = ref(props.book?.description ?? '')
const price = ref<number | ''>(props.book?.price ?? '')
const dirty = computed(
  () =>
    !props.book ||
    name.value.trim() !== props.book.name ||
    description.value.trim() !== props.book.description ||
    price.value !== props.book.price,
)
const saving = ref(false)
const error = ref('')
const forbidden = ref(false)
const unavailable = ref(false)
let disposed = false

onMounted(() => dialog.value?.showModal())
onUnmounted(() => {
  disposed = true
  dialog.value?.close()
})

async function submit() {
  if (saving.value || forbidden.value || unavailable.value || !dirty.value)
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
  try {
    const values = {
      name: name.value.trim(),
      description: description.value.trim(),
      price: price.value,
    }
    const book = props.book
      ? await updateBook(
          props.monastery.id,
          props.book.id,
          values,
          props.session.accessToken,
        )
      : await createBook(props.monastery.id, values, props.session.accessToken)
    if (!disposed) {
      if (props.book) emit('updated', book)
      else emit('created', book)
    }
  } catch (failure) {
    if (disposed) return
    if (failure instanceof ApiError && failure.status === 401) {
      emit('sessionExpired')
    } else if (failure instanceof ApiError && failure.status === 403) {
      forbidden.value = true
      emit('forbidden')
    } else if (
      failure instanceof ApiError &&
      failure.status === 404 &&
      props.book
    ) {
      unavailable.value = true
      error.value =
        'This book is no longer available. Close this dialog to return to the updated list.'
      emit('unavailable')
    } else {
      error.value = props.book
        ? 'The book could not be updated. Please try again.'
        : 'The book could not be created. Please try again.'
    }
  } finally {
    saving.value = false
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
      <p v-if="error" role="alert">{{ error }}</p>
      <div class="create-book-actions">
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
          :disabled="saving || forbidden || unavailable || !dirty"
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
input,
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
.create-book-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.75rem;
  margin-top: 0.5rem;
}
</style>
