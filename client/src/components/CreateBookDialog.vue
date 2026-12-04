<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { ApiError, createBook, type Book, type Monastery } from '../api'
import { canCreateBook, type Session } from '../session'

const props = defineProps<{ monastery: Monastery; session: Session }>()
const emit = defineEmits<{
  close: []
  created: [book: Book]
  sessionExpired: []
  forbidden: []
}>()
const dialog = ref<HTMLDialogElement>()
const name = ref('')
const description = ref('')
const price = ref<number | ''>('')
const saving = ref(false)
const error = ref('')
const forbidden = ref(false)
let disposed = false

onMounted(() => dialog.value?.showModal())
onUnmounted(() => {
  disposed = true
  dialog.value?.close()
})

async function submit() {
  if (saving.value || forbidden.value) return
  if (!canCreateBook(props.session, props.monastery.id)) {
    forbidden.value = true
    error.value = 'You do not have permission to add books to this monastery.'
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
    const book = await createBook(
      props.monastery.id,
      {
        name: name.value.trim(),
        description: description.value.trim(),
        price: price.value,
      },
      props.session.accessToken,
    )
    if (!disposed) emit('created', book)
  } catch (failure) {
    if (disposed) return
    if (failure instanceof ApiError && failure.status === 401) {
      emit('sessionExpired')
    } else if (failure instanceof ApiError && failure.status === 403) {
      forbidden.value = true
      emit('forbidden')
      error.value =
        'You no longer have permission to add books to this monastery.'
    } else {
      error.value = 'The book could not be created. Please try again.'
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
      <h2 id="create-book-title">Create book</h2>
      <p id="create-book-monastery">Monastery: {{ monastery.name }}</p>
      <fieldset :disabled="saving || forbidden">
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
          :disabled="saving || forbidden"
        >
          {{ saving ? 'Creating…' : 'Create book' }}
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
.create-book-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.75rem;
  margin-top: 0.5rem;
}
</style>
