<template>
  <div id="app-wrapper">
    <template v-if="showLayout">
      <Navbar />
      <main class="main-content">
        <div v-if="configStore.demoMode && !bannerDismissed" class="demo-banner">
          <div class="container demo-banner__inner">
            <span>
              ✨ <strong>Modo Demo</strong> — Podés simular compras al instante o probar la conexión real con MercadoPago Sandbox
            </span>
            <div class="demo-banner__actions">
              <router-link to="/admin/login" class="demo-banner__link">Ver Panel Admin →</router-link>
              <button class="demo-banner__close" @click="bannerDismissed = true" aria-label="Cerrar aviso">✕</button>
            </div>
          </div>
        </div>
        <RouterView v-slot="{ Component }">
          <Transition name="page" mode="out-in">
            <component :is="Component" />
          </Transition>
        </RouterView>
      </main>
      <AppFooter />
    </template>
    <template v-else>
      <RouterView />
    </template>
    <ToastContainer ref="toast" />
  </div>
</template>

<script setup>
import { computed, onMounted, provide, ref } from 'vue'
import { useRoute } from 'vue-router'
import Navbar from '@/components/layout/Navbar.vue'
import AppFooter from '@/components/layout/AppFooter.vue'
import ToastContainer from '@/components/ui/ToastContainer.vue'
import { useConfigStore } from '@/stores/config'

const route = useRoute()
const toast = ref(null)
const configStore = useConfigStore()
const bannerDismissed = ref(false)
const showLayout = computed(() => !(route.path.startsWith('/admin') && route.path !== '/admin/login'))

onMounted(() => {
  configStore.load()
})

provide('toast', {
  success: (msg) => toast.value?.add(msg, 'success'),
  error: (msg) => toast.value?.add(msg, 'error'),
  info: (msg) => toast.value?.add(msg, 'info'),
})
</script>

<style>
.main-content { padding-top: 72px; min-height: calc(100vh - 72px); }
.demo-banner {
  background: linear-gradient(90deg, rgba(201,132,122,0.18), rgba(201,169,110,0.16));
  border-bottom: 1px solid var(--c-border-rose);
  padding: 0.5rem 0;
  font-size: 0.82rem;
  color: var(--c-text);
}
.demo-banner__inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-4);
  flex-wrap: wrap;
}
.demo-banner__actions {
  display: flex;
  align-items: center;
  gap: var(--sp-3);
}
.demo-banner__link {
  color: var(--c-rose-light);
  font-weight: 600;
  white-space: nowrap;
}
.demo-banner__link:hover { text-decoration: underline; }
.demo-banner__close {
  color: var(--c-text-muted);
  font-size: 0.9rem;
  padding: 0.15rem 0.35rem;
}
.demo-banner__close:hover { color: var(--c-text); }
</style>
