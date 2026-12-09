<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
import {
  ApiError,
  assignReading,
  claimReading,
  getMonks,
  getMonkReadings,
  getManagerReadings,
  getReadingBookName,
  type Monk,
  type Reading,
} from '../api'
import { requestDate, requestStatus } from '../prayer-requests'
import type { Session } from '../session'

const props = defineProps<{ session: Session }>()
const emit = defineEmits<{ sessionExpired: [] }>()
const manager = computed(() => props.session.role === 'manager')
const records = ref<(Reading & { book_name: string })[]>([])
const loading = ref(false)
const loaded = ref(false)
const error = ref('')
const forbidden = ref(false)
const notice = ref('')
const hasMore = ref(false)
const busyId = ref<number>()
const monks = ref<Monk[]>([])
const monksLoading = ref(false)
const monksError = ref('')
const monksMore = ref(false)
const monksLoaded = ref(false)
const monkQuery = ref('')
const monkSearchPending = ref(false)
const knownMonks = ref(new Map<number, Monk>())
const dialog = ref<HTMLDialogElement>()
const assigning = ref<Reading>()
const selectedMonk = ref<number>()
const assignmentError = ref('')
let cursor: string | undefined
let monkCursor: string | undefined
let controller: AbortController | undefined
let monkController: AbortController | undefined
let monkGeneration = 0
let monkSearchTimer: ReturnType<typeof setTimeout> | undefined
let generation = 0
let disposed = false
const monkName = (id: number | null) => {
  if (!id) return 'Unassigned'
  if (!manager.value && id === props.session.userId) return 'You'
  const monk = knownMonks.value.get(id)
  return monk ? `${monk.first_name} ${monk.last_name}` : `Monk #${id}`
}

function handleAuth(failure: unknown) {
  if (failure instanceof ApiError && failure.status === 401) {
    emit('sessionExpired')
    return true
  }
  return false
}

async function load(append = false) {
  if (loading.value || forbidden.value) return
  const current = generation
  controller = new AbortController()
  const signal = controller.signal
  loading.value = true
  error.value = ''
  try {
    const fetchReadings = manager.value ? getManagerReadings : getMonkReadings
    const page = await fetchReadings(props.session.accessToken, {
      cursor: append ? cursor : undefined,
      signal,
    })
    const next = await Promise.all(
      page.data.map(async (r) => ({
        ...r,
        book_name: await getReadingBookName(r, signal),
      })),
    )
    if (signal.aborted || current !== generation) return
    const existing = new Set(append ? records.value.map((r) => r.id) : [])
    records.value = [
      ...(append ? records.value : []),
      ...next.filter((r) => !existing.has(r.id)),
    ]
    cursor = page.pagination.nextCursor ?? undefined
    hasMore.value = page.pagination.hasMore
    loaded.value = true
  } catch (failure) {
    if (signal.aborted || current !== generation || handleAuth(failure)) return
    if (failure instanceof ApiError && failure.status === 403) {
      forbidden.value = true
      records.value = []
      hasMore.value = false
      error.value = 'You no longer have access to reading management.'
    } else error.value = 'Readings could not be loaded. Please try again.'
  } finally {
    if (current === generation) loading.value = false
  }
}

function reset() {
  generation++
  controller?.abort()
  loading.value = false
  records.value = []
  hasMore.value = false
  loaded.value = false
  cursor = undefined
  void load()
}

async function loadMonks() {
  if (monksLoading.value || disposed) return
  const current = monkGeneration
  const request = new AbortController()
  monkController = request
  monksLoading.value = true
  monksError.value = ''
  try {
    const page = await getMonks(props.session.accessToken, {
      cursor: monkCursor,
      query: monkQuery.value,
      signal: request.signal,
    })
    if (disposed || request.signal.aborted || current !== monkGeneration) return
    const existing = new Set(monks.value.map((m) => m.id))
    monks.value.push(...page.data.filter((m) => !existing.has(m.id)))
    for (const monk of page.data) knownMonks.value.set(monk.id, monk)
    monkCursor = page.pagination.nextCursor ?? undefined
    monksMore.value = page.pagination.hasMore
    monksLoaded.value = true
  } catch (failure) {
    if (
      !disposed &&
      !request.signal.aborted &&
      current === monkGeneration &&
      !handleAuth(failure)
    )
      monksError.value = 'Monks could not be loaded. Please try again.'
  } finally {
    if (current === monkGeneration) monksLoading.value = false
  }
}

function resetMonks() {
  clearTimeout(monkSearchTimer)
  monkGeneration++
  monkController?.abort()
  monksLoading.value = false
  monkSearchPending.value = false
  monks.value = []
  monksLoaded.value = false
  monksMore.value = false
  monksError.value = ''
  selectedMonk.value = undefined
  monkCursor = undefined
}

watch(
  monkQuery,
  () => {
    resetMonks()
    if (!assigning.value) return
    monkSearchPending.value = true
    monkSearchTimer = setTimeout(() => {
      monkSearchPending.value = false
      void loadMonks()
    }, 250)
  },
  { flush: 'sync' },
)

function closeAssignment() {
  assigning.value = undefined
  resetMonks()
}

async function openAssignment(reading: Reading) {
  assigning.value = reading
  monkQuery.value = ''
  resetMonks()
  selectedMonk.value = undefined
  assignmentError.value = ''
  await nextTick()
  dialog.value?.showModal()
  void loadMonks()
}

async function submit(reading: Reading, monk?: number) {
  if (busyId.value || loading.value || forbidden.value) return
  busyId.value = reading.id
  notice.value = ''
  assignmentError.value = ''
  try {
    if (manager.value) {
      if (!monk) return
      await assignReading(reading.id, monk, props.session.accessToken)
    } else await claimReading(reading.id, props.session.accessToken)
    if (disposed) return
    dialog.value?.close()
    notice.value = manager.value
      ? `Reading #${reading.id} assigned.`
      : `Reading #${reading.id} claimed.`
    // Drop the stale queue and refresh after every mutation.
    reset()
  } catch (failure) {
    if (disposed || handleAuth(failure)) return
    if (
      failure instanceof ApiError &&
      (failure.status === 409 || failure.status === 404)
    ) {
      dialog.value?.close()
      notice.value =
        'This reading is no longer available for assignment. The list has been refreshed.'
      reset()
    } else if (failure instanceof ApiError && failure.status === 403) {
      dialog.value?.close()
      forbidden.value = true
      records.value = []
      hasMore.value = false
      error.value = 'You no longer have permission to perform this action.'
    } else {
      const message = 'The reading could not be assigned. Please try again.'
      if (manager.value) assignmentError.value = message
      else notice.value = 'The reading could not be claimed. Please try again.'
    }
  } finally {
    busyId.value = undefined
  }
}

void load()
onUnmounted(() => {
  disposed = true
  generation++
  controller?.abort()
  resetMonks()
  dialog.value?.close()
})
</script>

<template>
  <section class="management-page" aria-labelledby="management-title">
    <div class="requests-heading">
      <div>
        <h1 id="management-title">Reading Management</h1>
        <p v-if="!manager">
          View readings assigned to you and claim pending readings in your monastery.
        </p>
      </div>
      <button
        class="button secondary"
        :disabled="loading || !!busyId || forbidden"
        @click="reset"
      >
        {{ loading ? 'Refreshing…' : 'Refresh' }}
      </button>
    </div>

    <p v-if="notice" role="status" aria-live="polite">{{ notice }}</p>
    <div v-if="error" class="state-panel" role="alert">
      <p>{{ error }}</p>
      <button
        v-if="!forbidden"
        class="button secondary"
        :disabled="loading"
        @click="load(records.length > 0 && hasMore)"
      >
        Try again
      </button>
    </div>
    <div :aria-busy="loading">
      <ul
        v-if="loading && !records.length"
        class="reading-list catalog-skeleton"
        aria-hidden="true"
      >
        <li v-for="i in 3" :key="i">
          <article>
            <span class="skeleton-line skeleton-title"></span
            ><span class="skeleton-line"></span>
          </article>
        </li>
      </ul>
      <div v-else-if="records.length" class="management-table-wrap">
        <table class="management-table">
          <caption class="visually-hidden">
            {{
              manager
                ? 'Monastery readings'
                : 'Available readings and readings assigned to you'
            }}
          </caption>
          <thead>
            <tr>
              <th scope="col">Reading</th>
              <th scope="col">Status</th>
              <th scope="col">Requester</th>
              <th scope="col">Monk</th>
              <th scope="col">Dates</th>
              <th scope="col">Action</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in records" :key="r.id">
              <td data-label="Reading">
                <strong lang="mn">{{ r.book_name }}</strong
                ><small>Reading #{{ r.id }}</small>
              </td>
              <td data-label="Status">
                <span class="request-status">{{
                  requestStatus(r.status).label
                }}</span>
              </td>
              <td data-label="Requester">User #{{ r.customer_id }}</td>
              <td data-label="Monk">{{ monkName(r.monk_id) }}</td>
              <td data-label="Dates">
                <span>Requested {{ requestDate(r.created_at) ?? '—' }}</span
                ><small v-if="r.assigned_at"
                  >Assigned {{ requestDate(r.assigned_at) ?? '—' }}</small
                >
              </td>
              <td data-label="Action">
                <button
                  v-if="r.status === 'pending' && r.monk_id === null"
                  class="button primary"
                  :disabled="!!busyId || loading"
                  :aria-label="`${manager ? 'Assign monk to' : 'Claim'} reading ${r.id}`"
                  @click="manager ? openAssignment(r) : submit(r)"
                >
                  {{
                    busyId === r.id ? 'Saving…' : manager ? 'Assign' : 'Claim'
                  }}
                </button>
                <span v-else>{{
                  !manager && r.monk_id === session.userId
                    ? 'Assigned to you'
                    : '-'
                }}</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else-if="loaded && !error" class="state-panel">
        <h2>
          {{
            manager ? 'No readings yet' : 'No available or assigned readings'
          }}
        </h2>
        <p>
          {{
            manager
              ? 'Refresh later to check for new requests.'
              : 'There are no pending readings to claim or readings assigned to you. Refresh later to check again.'
          }}
        </p>
      </div>
      <div v-if="hasMore" class="catalog-pagination">
        <button
          class="button secondary"
          :disabled="loading || !!busyId"
          @click="load(true)"
        >
          {{ loading ? 'Loading…' : 'Load more readings' }}
        </button>
      </div>
    </div>

    <dialog
      ref="dialog"
      class="assignment-dialog"
      aria-labelledby="assign-title"
      aria-describedby="assign-description"
      @cancel="busyId ? $event.preventDefault() : undefined"
      @close="closeAssignment"
    >
      <form v-if="assigning" @submit.prevent="submit(assigning, selectedMonk)">
        <h2 id="assign-title">Assign reading #{{ assigning.id }}</h2>
        <p id="assign-description">
          <strong lang="mn">{{
            records.find((r) => r.id === assigning?.id)?.book_name
          }}</strong>
          <span class="assignment-hint"
            >Select a monk from your monastery.</span
          >
        </p>
        <label for="monk-search">Search by name</label>
        <input
          id="monk-search"
          v-model="monkQuery"
          type="search"
          placeholder="Search monks"
          autocomplete="off"
          autofocus
          :disabled="!!busyId"
        />
        <div
          class="monk-results"
          :aria-busy="monksLoading || monkSearchPending"
        >
          <fieldset
            v-if="monks.length"
            class="monk-choices"
            :disabled="!!busyId || monkSearchPending"
          >
            <legend class="visually-hidden">Choose a monk</legend>
            <label
              v-for="monk in monks"
              :key="monk.id"
              class="monk-choice"
              :class="{ 'is-selected': selectedMonk === monk.id }"
            >
              <input
                v-model="selectedMonk"
                type="radio"
                name="assigned-monk"
                :value="monk.id"
              />
              <span
                ><strong>{{ monk.first_name }} {{ monk.last_name }}</strong
                ><small>{{ monk.email || 'Email unavailable' }}</small></span
              >
            </label>
          </fieldset>
          <p
            v-if="monksLoading || monkSearchPending"
            class="monk-list-state"
            role="status"
          >
            Loading monks…
          </p>
          <p
            v-else-if="monksLoaded && !monks.length && !monksError"
            class="monk-list-state"
            role="status"
          >
            {{
              monkQuery.trim()
                ? 'No monks found. Try another name.'
                : 'No monks are registered in your monastery.'
            }}
          </p>
          <div v-if="monksError" class="monk-list-state" role="alert">
            <p>{{ monksError }}</p>
            <button
              type="button"
              class="button secondary"
              :disabled="monksLoading || !!busyId"
              @click="loadMonks"
            >
              Retry
            </button>
          </div>
          <button
            v-else-if="monksMore && !monkSearchPending"
            type="button"
            class="button secondary monk-load-more"
            :disabled="monksLoading || !!busyId"
            @click="loadMonks"
          >
            Load more monks
          </button>
        </div>
        <p v-if="assignmentError" role="alert">{{ assignmentError }}</p>
        <div class="assignment-actions">
          <button
            type="button"
            class="button secondary"
            :disabled="!!busyId"
            @click="dialog?.close()"
          >
            Cancel
          </button>
          <button
            type="submit"
            class="button primary"
            :disabled="
              !selectedMonk || !!busyId || loading || monkSearchPending
            "
          >
            {{ busyId ? 'Assigning…' : 'Assign monk' }}
          </button>
        </div>
      </form>
    </dialog>
  </section>
</template>

<style scoped>
.management-page {
  width: 100%;
}
.management-page .requests-heading {
  margin-block: 0.75rem 1rem;
}
.management-page .requests-heading h1 {
  margin-bottom: 0.25rem;
  font-size: 1.5rem;
}
.management-table-wrap {
  width: 100%;
  overflow-x: auto;
}
.management-table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
}
.management-table th,
.management-table td {
  padding: 1rem 0.75rem;
  border-bottom: 1px solid color-mix(in srgb, currentColor 18%, transparent);
  vertical-align: middle;
}
.management-table th {
  font-size: 0.85rem;
}
.management-table td:first-child {
  min-width: 170px;
}
.management-table small {
  display: block;
  opacity: 0.7;
  margin-top: 0.4rem;
}
.assignment-dialog {
  position: fixed;
  inset: 0;
  margin: auto;
  color: inherit;
  background: var(--surface, Canvas);
  border: 1px solid color-mix(in srgb, currentColor 25%, transparent);
  border-radius: 1rem;
  padding: 2rem;
  width: min(540px, calc(100vw - 2rem));
  max-height: calc(100dvh - 2rem);
  overflow-y: auto;
}
.assignment-dialog::backdrop {
  background: rgb(0 0 0 / 0.6);
}
.assignment-dialog form {
  display: grid;
  gap: 1rem;
}
.assignment-dialog h2,
.assignment-dialog p {
  margin: 0;
}
.assignment-hint {
  display: block;
  color: var(--muted);
}
.assignment-dialog input[type='search'] {
  width: 100%;
  min-height: 46px;
  border: 1px solid var(--line);
  border-radius: 0.6rem;
  padding: 0.6rem 0.8rem;
  background: var(--grouped);
  color: var(--content);
  font: inherit;
}
.monk-results {
  min-height: 120px;
  max-height: min(40dvh, 360px);
  overflow-y: auto;
  border: 1px solid var(--line);
  border-radius: 0.6rem;
}
.monk-choices {
  margin: 0;
  padding: 0;
  border: 0;
  min-width: 0;
}
.monk-choice {
  display: flex;
  align-items: center;
  gap: 0.8rem;
  padding: 0.9rem 1rem;
  border-bottom: 1px solid var(--line);
  cursor: pointer;
}
.monk-choice:last-child {
  border-bottom: 0;
}
.monk-choice:hover,
.monk-choice.is-selected {
  background: var(--grouped);
}
.monk-choice:focus-within {
  outline: 2px solid var(--accent);
  outline-offset: -2px;
}
.monk-choice input {
  flex-shrink: 0;
  width: 18px;
  height: 18px;
  accent-color: var(--accent);
}
.monk-choice span {
  min-width: 0;
  overflow-wrap: anywhere;
}
.monk-choice strong,
.monk-choice small {
  display: block;
}
.monk-choice small {
  color: var(--muted);
}
.monk-list-state {
  padding: 1rem;
}
.monk-load-more {
  margin: 0.75rem;
}
.assignment-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.75rem;
  margin-top: 1rem;
  position: sticky;
  bottom: -2rem;
  background: var(--surface);
  padding-block: 0.5rem;
}
@media (max-width: 700px) {
  .management-table thead {
    display: none;
  }
  .management-table,
  .management-table tbody {
    display: block;
  }
  .management-table tr {
    display: block;
    border: 1px solid color-mix(in srgb, currentColor 18%, transparent);
    border-radius: 1rem;
    margin-bottom: 1rem;
    padding: 0.75rem;
  }
  .management-table td {
    display: grid;
    grid-template-columns: 90px minmax(0, 1fr);
    gap: 0.4rem;
    border: 0;
    padding: 0.5rem;
    overflow-wrap: anywhere;
  }
  .management-table td::before {
    content: attr(data-label);
    font-size: 0.85rem;
    opacity: 0.7;
  }
  .management-table td small {
    grid-column: 2;
  }
  .management-table td .button {
    justify-self: start;
  }
}
</style>
