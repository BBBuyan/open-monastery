<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { ApiError, createCategory, type Category, type Monastery } from '../api'
import type { Session } from '../session'
const props = defineProps<{ session: Session; monastery: Monastery }>()
const emit = defineEmits<{
  close: []
  created: [category: Category]
  sessionExpired: []
  forbidden: []
}>()
const dialog = ref<HTMLDialogElement>()
const name = ref('')
const saving = ref(false)
const error = ref('')
let disposed = false
onMounted(() => dialog.value?.showModal())
onUnmounted(() => {
  disposed = true
  dialog.value?.close()
})
async function submit() {
  if (saving.value) return
  if (!name.value.trim()) {
    error.value = 'Enter a category name.'
    return
  }
  saving.value = true
  error.value = ''
  try {
    const category = await createCategory(
      props.monastery.id,
      name.value.trim(),
      props.session.accessToken,
    )
    if (!disposed) emit('created', category)
  } catch (failure) {
    if (disposed) return
    if (failure instanceof ApiError && failure.status === 401)
      emit('sessionExpired')
    else if (failure instanceof ApiError && failure.status === 403)
      emit('forbidden')
    else error.value = 'The category could not be created. Please try again.'
  } finally {
    saving.value = false
  }
}
</script>
<template>
  <dialog
    ref="dialog"
    class="catalog-dialog"
    aria-labelledby="create-category-title"
    @close="emit('close')"
    @cancel="saving ? $event.preventDefault() : undefined"
  >
    <form :aria-busy="saving" @submit.prevent="submit">
      <h2 id="create-category-title">Create category</h2>
      <p class="management-muted">{{ monastery.name }}</p>
      <label for="category-name">Name</label>
      <input
        id="category-name"
        v-model="name"
        required
        maxlength="255"
        autofocus
        :disabled="saving"
      />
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
        <button type="submit" class="button primary" :disabled="saving">
          {{ saving ? 'Creating…' : 'Create category' }}
        </button>
      </div>
    </form>
  </dialog>
</template>
