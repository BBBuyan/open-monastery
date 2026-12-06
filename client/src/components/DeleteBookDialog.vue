<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { ApiError, deleteBook, type Book } from '../api'
import { canCreateBook, type Session } from '../session'

const props = defineProps<{
  monasteryId: number
  session: Session
  book: Book
}>()
const emit = defineEmits<{
  close: []
  deleted: [book: Book]
  unavailable: []
  sessionExpired: []
  forbidden: []
}>()
const dialog = ref<HTMLDialogElement>()
const deleting = ref(false)
const error = ref('')
const blocked = ref(false)
let disposed = false

onMounted(() => dialog.value?.showModal())
onUnmounted(() => {
  disposed = true
  dialog.value?.close()
})

async function submit() {
  if (deleting.value || blocked.value) return
  if (!canCreateBook(props.session, props.monasteryId)) {
    emit('forbidden')
    return
  }
  deleting.value = true
  error.value = ''
  try {
    await deleteBook(
      props.monasteryId,
      props.book.id,
      props.session.accessToken,
    )
    if (!disposed) emit('deleted', props.book)
  } catch (failure) {
    if (disposed) return
    if (failure instanceof ApiError && failure.status === 401) {
      emit('sessionExpired')
    } else if (failure instanceof ApiError && failure.status === 403) {
      emit('forbidden')
    } else if (failure instanceof ApiError && failure.status === 404) {
      blocked.value = true
      error.value =
        'This book is no longer available. Close this dialog to return to the updated list.'
      emit('unavailable')
    } else if (failure instanceof ApiError && failure.status === 422) {
      blocked.value = true
      error.value =
        'This book cannot be deleted because it is still referenced by other records, such as readings or category memberships.'
    } else {
      error.value = 'The book could not be deleted. Please try again.'
    }
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <dialog
    ref="dialog"
    class="catalog-dialog"
    aria-labelledby="delete-book-title"
    aria-describedby="delete-book-description"
    @cancel="deleting ? $event.preventDefault() : undefined"
    @close="emit('close')"
  >
    <form :aria-busy="deleting" @submit.prevent="submit">
      <h2 id="delete-book-title">Delete book?</h2>
      <p id="delete-book-description">
        Delete “{{ book.name }}” from this monastery? This action cannot be
        undone.
      </p>
      <p v-if="error" role="alert">{{ error }}</p>
      <div class="catalog-dialog-actions">
        <button
          type="button"
          class="button secondary"
          :disabled="deleting"
          autofocus
          @click="dialog?.close()"
        >
          Cancel
        </button>
        <button
          type="submit"
          class="button danger"
          :disabled="deleting || blocked"
        >
          {{ deleting ? 'Deleting…' : 'Delete book' }}
        </button>
      </div>
    </form>
  </dialog>
</template>
