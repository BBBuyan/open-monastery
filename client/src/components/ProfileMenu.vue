<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'

defineProps<{
  theme: 'light' | 'dark'
  active: string
  loggedIn: boolean
  canManage?: boolean
  canManageBooks?: boolean
}>()
const emit = defineEmits<{ toggleTheme: []; signOut: [] }>()
const disclosure = ref<HTMLDetailsElement>()
const trigger = ref<HTMLElement>()
function close() {
  if (disclosure.value) disclosure.value.open = false
}
function endSession() {
  close()
  emit('signOut')
}
function escape(event: KeyboardEvent) {
  if (!disclosure.value?.open) return
  event.preventDefault()
  close()
  trigger.value?.focus()
}
function focusout(event: FocusEvent) {
  if (!disclosure.value?.contains(event.relatedTarget as Node | null)) close()
}
function outside(event: PointerEvent) {
  if (!disclosure.value?.contains(event.target as Node)) close()
}
onMounted(() => document.addEventListener('pointerdown', outside))
onUnmounted(() => document.removeEventListener('pointerdown', outside))
</script>

<template>
  <details
    ref="disclosure"
    class="profile-menu"
    @keydown.esc="escape"
    @focusout="focusout"
  >
    <summary
      ref="trigger"
      class="profile-link"
      aria-label="Account options"
      title="Account options"
    >
      <svg
        viewBox="0 0 32 32"
        width="24"
        height="24"
        fill="none"
        stroke="currentColor"
        stroke-width="1.5"
        aria-hidden="true"
      >
        <circle cx="16" cy="11" r="5" />
        <path d="M6 28v-3a10 10 0 0 1 20 0v3" />
      </svg>
    </summary>
    <!-- Keep focus inside the disclosure when its padding or dividers are clicked. -->
    <div class="profile-menu-panel" tabindex="-1">
      <nav aria-label="Account">
        <a
          v-if="loggedIn"
          href="#profile"
          :aria-current="active === 'profile' ? 'page' : undefined"
          @click="close"
          >Profile</a
        >
        <a
          v-else
          href="#login"
          :aria-current="
            active === 'login' || active === 'signup' ? 'page' : undefined
          "
          @click="close"
          >Login / Sign up</a
        >
        <a
          v-if="loggedIn"
          href="#requests"
          :aria-current="active === 'requests' ? 'page' : undefined"
          @click="close"
          >My Readings</a
        >
        <a
          v-if="canManage"
          href="#reading-management"
          :aria-current="active === 'management' ? 'page' : undefined"
          @click="close"
          >Reading Management</a
        >
        <a
          v-if="canManageBooks"
          href="#book-management"
          :aria-current="active === 'books' ? 'page' : undefined"
          @click="close"
          >Book Management</a
        >
      </nav>
      <button v-if="loggedIn" type="button" @click="endSession">
        Sign out
      </button>
      <button
        type="button"
        :aria-pressed="theme === 'dark'"
        @click="$emit('toggleTheme')"
      >
        <span>Dark mode</span
        ><span
          class="theme-switch"
          :class="{ 'is-on': theme === 'dark' }"
          aria-hidden="true"
          ><span></span
        ></span>
      </button>
    </div>
  </details>
</template>
