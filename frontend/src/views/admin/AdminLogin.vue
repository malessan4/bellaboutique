<template>
  <div class="login-wrapper">
    <div class="login-card glass">
      <h1 class="login-logo">Bella Boutique</h1>
      <p class="login-sub">Panel Administrativo</p>
      
      <form @submit.prevent="login" class="login-form">
        <div class="form-group">
          <label class="form-label">Email</label>
          <input type="email" class="form-input" v-model="email" required>
        </div>
        <div class="form-group">
          <label class="form-label">Contraseña</label>
          <div class="pass-wrap">
            <input :type="showPass?'text':'password'" class="form-input pass-input" v-model="password" required>
            <button
              type="button"
              class="pass-toggle"
              @click="showPass=!showPass"
              :aria-label="showPass ? 'Ocultar contraseña' : 'Mostrar contraseña'"
              :title="showPass ? 'Ocultar contraseña' : 'Mostrar contraseña'"
            >
              <svg v-if="showPass" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94"/>
                <path d="M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19"/>
                <line x1="1" y1="1" x2="23" y2="23"/>
              </svg>
              <svg v-else width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/>
                <circle cx="12" cy="12" r="3"/>
              </svg>
            </button>
          </div>
        </div>
        
        <p class="form-error" v-if="error">{{ error }}</p>
        
        <button type="submit" class="btn btn-primary btn-full" :disabled="loading" style="margin-top:var(--sp-4)">
          {{ loading ? 'Iniciando...' : 'Iniciar sesión' }}
        </button>

        <router-link to="/" class="btn btn-ghost btn-full back-home">
          ← Volver a la tienda
        </router-link>
      </form>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const auth = useAuthStore()
const email = ref('')
const password = ref('')
const showPass = ref(false)
const loading = ref(false)
const error = ref('')

async function login() {
  loading.value = true
  error.value = ''
  try {
    const success = await auth.login(email.value, password.value)
    if (success) {
      router.push('/admin')
    } else {
      error.value = 'Credenciales incorrectas'
    }
  } catch (e) {
    if (e.response?.data?.error) {
      error.value = e.response.data.error
    } else if (e.response && e.response.status === 401) {
      error.value = 'Credenciales incorrectas'
    } else {
      error.value = 'Error al conectar con el servidor'
    }
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-wrapper { min-height: 100vh; display: flex; align-items: center; justify-content: center; background: radial-gradient(circle at center, var(--c-bg-2) 0%, var(--c-bg) 100%); padding: var(--sp-6); }
.login-card { width: 100%; max-width: 400px; padding: var(--sp-12); border-radius: var(--r-xl); text-align: center; }
.login-logo { font-family: var(--font-display); font-size: 2.5rem; color: var(--c-rose); margin-bottom: var(--sp-1); }
.login-sub { font-size: 0.85rem; text-transform: uppercase; letter-spacing: 0.1em; color: var(--c-text-muted); margin-bottom: var(--sp-8); }
.login-form { text-align: left; }
.pass-wrap { position: relative; }
.pass-input { padding-right: 2.75rem; }
.pass-toggle { position: absolute; right: 0.75rem; top: 50%; transform: translateY(-50%); display: flex; align-items: center; justify-content: center; color: var(--c-text-muted); padding: 0.25rem; }
.pass-toggle:hover { color: var(--c-text); }
.back-home { margin-top: var(--sp-3); font-size: 0.85rem; }
</style>
