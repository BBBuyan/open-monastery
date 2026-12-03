<script setup lang="ts">
import { computed } from 'vue'
import { basket, basketBookKey } from '../basket'
import { monasteryCatalogLink } from '../monasteries'
import { formatPrice } from '../money'
import BasketQuantity from './BasketQuantity.vue'
import type { Session } from '../session'
import {
  submittingReadings,
  submissionError,
  submittedCount,
  submitBasket,
} from '../checkout'

const props = defineProps<{ checkout?: boolean; session: Session | null }>()
const emit = defineEmits<{ loginRequested: []; sessionExpired: [] }>()
async function submit() {
  if (!props.session) {
    emit('loginRequested')
    return
  }
  const result = await submitBasket(props.session)
  if (result === 'unauthorized') emit('sessionExpired')
}
const { items, count, total, persistent } = basket
const lines = computed(() =>
  items.value.map((item) => ({
    ...item,
    monastery: item.book.monasteryId
      ? {
          id: item.book.monasteryId,
          name: `Monastery #${item.book.monasteryId}`,
        }
      : undefined,
  })),
)
</script>

<template>
  <section :aria-labelledby="checkout ? 'checkout-title' : 'basket-title'">
    <div class="basket-heading">
      <h1 :id="checkout ? 'checkout-title' : 'basket-title'">
        {{ checkout ? 'Checkout' : 'Your basket' }}
      </h1>
      <p>{{ count }} {{ count === 1 ? 'book' : 'books' }}</p>
    </div>
    <p v-if="submissionError" class="basket-notice" role="alert">
      {{ submissionError }}
    </p>
    <div
      v-if="submittedCount && !submittingReadings"
      class="state-panel"
      role="status"
    >
      <h2>
        {{ submittedCount }}
        {{ submittedCount === 1 ? 'reading created' : 'readings created' }}
      </h2>
      <p v-if="items.length">The remaining books are still in your basket.</p>
      <a class="button primary" href="#requests">View My Readings</a>
    </div>
    <div v-if="!items.length && !submittedCount" class="state-panel">
      <h2>Your basket is empty</h2>
      <p>Add books to review them here.</p>
      <a class="button primary" href="#readings">Browse monasteries</a>
    </div>
    <template v-if="items.length">
      <p v-if="!persistent" class="basket-notice" role="status">
        Your basket is saved for this visit only.
      </p>
      <div class="basket-layout">
        <ul class="basket-list">
          <li
            v-for="item in lines"
            :key="basketBookKey(item.book.id, item.book.monasteryId)"
          >
            <div class="book-heading">
              <h2 lang="mn">{{ item.book.name }}</h2>
              <p class="book-price">
                {{ formatPrice(item.book.price * item.quantity) }}
              </p>
            </div>
            <p class="unit-price">
              {{ formatPrice(item.book.price) }} each
              <span aria-hidden="true"> · </span>
              <a
                v-if="item.monastery"
                :href="monasteryCatalogLink(item.monastery.id)"
              >
                {{ item.monastery.name }}
              </a>
              <span v-else>Monastery unspecified</span>
            </p>
            <div class="basket-line-actions">
              <BasketQuantity
                :book="item.book"
                :disabled="submittingReadings"
              />
              <button
                type="button"
                class="remove-book"
                :disabled="submittingReadings"
                :aria-label="`Remove ${item.book.name}${item.monastery ? ` from ${item.monastery.name}` : ''} from basket`"
                @click="basket.remove(item.book.id, item.book.monasteryId)"
              >
                Remove
              </button>
            </div>
          </li>
        </ul>
        <aside class="basket-summary" aria-label="Basket summary">
          <h2>{{ checkout ? 'Review your selection' : 'Summary' }}</h2>
          <div class="basket-total">
            <span>Total</span><strong>{{ formatPrice(total) }}</strong>
          </div>
          <template v-if="checkout">
            <button
              type="button"
              class="button primary"
              :disabled="submittingReadings"
              @click="submit"
            >
              {{
                submittingReadings
                  ? 'Submitting readings…'
                  : session
                    ? 'Submit readings'
                    : 'Log in to submit readings'
              }}
            </button>
            <a class="basket-secondary-link" href="#readings"
              >Continue browsing</a
            >
          </template>
          <template v-else>
            <a class="button primary" href="#checkout"
              >Go to checkout <span aria-hidden="true">→</span></a
            >
          </template>
        </aside>
      </div>
    </template>
  </section>
</template>
