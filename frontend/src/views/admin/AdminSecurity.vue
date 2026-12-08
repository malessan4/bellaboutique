<template>
  <div class="admin-layout">
    <AdminSidebar />
    <main class="admin-main">
      <h1 class="display-title" style="font-size:2rem; margin-bottom:var(--sp-8)">Seguridad</h1>

      <div class="sec-grid">
        <!-- Cambiar contraseña -->
        <section class="sec-card glass">
          <h2 class="sec-card__title">Cambiar contraseña</h2>
          <p class="sec-card__sub">
            Requisitos: mínimo 10 caracteres, al menos 1 mayúscula, 1 minúscula y 1 número.
          </p>
          <form @submit.prevent="submitPassword" class="sec-form">
            <div class="form-group">
              <label class="form-label">Contraseña actual</label>
              <div class="pass-wrap">
                <input :type="showCurrent ? 'text' : 'password'" class="form-input pass-input" v-model="pwdForm.current" required autocomplete="current-password" />
                <button
                  type="button"
                  class="pass-toggle"
                  @click="showCurrent = !showCurrent"
                  :aria-label="showCurrent ? 'Ocultar contraseña' : 'Mostrar contraseña'"
                  :title="showCurrent ? 'Ocultar contraseña' : 'Mostrar contraseña'"
                >
                  <svg v-if="showCurrent" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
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
            <div class="form-group">
              <label class="form-label">Nueva contraseña</label>
              <div class="pass-wrap">
                <input :type="showNext ? 'text' : 'password'" class="form-input pass-input" v-model="pwdForm.next" required autocomplete="new-password" />
                <button
                  type="button"
                  class="pass-toggle"
                  @click="showNext = !showNext"
                  :aria-label="showNext ? 'Ocultar contraseña' : 'Mostrar contraseña'"
                  :title="showNext ? 'Ocultar contraseña' : 'Mostrar contraseña'"
                >
                  <svg v-if="showNext" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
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
            <div class="form-group">
              <label class="form-label">Confirmar nueva contraseña</label>
              <div class="pass-wrap">
                <input :type="showConfirm ? 'text' : 'password'" class="form-input pass-input" v-model="pwdForm.confirm" required autocomplete="new-password" />
                <button
                  type="button"
                  class="pass-toggle"
                  @click="showConfirm = !showConfirm"
                  :aria-label="showConfirm ? 'Ocultar contraseña' : 'Mostrar contraseña'"
                  :title="showConfirm ? 'Ocultar contraseña' : 'Mostrar contraseña'"
                >
                  <svg v-if="showConfirm" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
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
            <p class="form-error" v-if="pwdError">{{ pwdError }}</p>
            <button type="submit" class="btn btn-primary" :disabled="savingPwd">
              {{ savingPwd ? 'Guardando...' : 'Actualizar contraseña' }}
            </button>
          </form>
        </section>

        <!-- Sesión actual -->
        <section class="sec-card glass sec-card--session">
          <div>
            <h2 class="sec-card__title">Sesión activa</h2>
            <p class="sec-card__sub" style="margin-bottom:var(--sp-4)">
              Conectado como <strong style="color:var(--c-text)">{{ auth.user?.email }}</strong>
            </p>
            <ul class="sec-bullets">
              <li>Cookie segura <code>HttpOnly</code> con expiración automática cada 2 horas.</li>
              <li>Bloqueo automático de 15 minutos tras 5 intentos fallidos.</li>
              <li>Al cambiar tu contraseña o cerrar sesión, todos los tokens anteriores se revocan al instante.</li>
            </ul>
          </div>
          <button type="button" class="btn btn-outline" @click="revokeAll" :disabled="revoking">
            {{ revoking ? 'Cerrando...' : 'Cerrar todas las sesiones' }}
          </button>
        </section>
      </div>

      <!-- Historial de accesos -->
      <h2 class="section-title" style="font-size:1.5rem; margin:var(--sp-12) 0 var(--sp-6)">
        Historial de accesos (últimos 30 intentos)
      </h2>
      <div class="table-wrap glass">
        <table class="admin-table">
          <thead>
            <tr>
              <th>Fecha y hora</th>
              <th>Email</th>
              <th>IP</th>
              <th>Estado</th>
              <th>Navegador / Dispositivo</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="log in logs" :key="log.ID">
              <td>{{ formatDateTime(log.CreatedAt) }}</td>
              <td>{{ log.email }}</td>
              <td><code>{{ log.ip }}</code></td>
              <td><span class="badge" :class="statusBadge(log.status)">{{ log.status }}</span></td>
              <td class="ua-cell" :title="log.user_agent">{{ log.user_agent || '-' }}</td>
            </tr>
            <tr v-if="!loadingLogs && logs.length === 0">
              <td colspan="5" style="text-align:center;color:var(--c-text-muted)">No hay registros de acceso todavía</td>
            </tr>
          </tbody>
        </table>
      </div>
    </main>
  </div>
</template>

<script setup>
import { ref, onMounted, inject } from 'vue'
import { useRouter } from 'vue-router'
import AdminSidebar from '@/components/admin/AdminSidebar.vue'
import { authApi } from '@/api'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()
const toast = inject('toast', null)

const pwdForm = ref({ current: '', next: '', confirm: '' })
const showCurrent = ref(false)
const showNext = ref(false)
const showConfirm = ref(false)
const pwdError = ref('')
const savingPwd = ref(false)
const revoking = ref(false)
const logs = ref([])
const loadingLogs = ref(true)

function formatDateTime(d) {
  if (!d) return '-'
  return new Date(d).toLocaleString('es-AR', {
    dateStyle: 'short',
    timeStyle: 'short'
  })
}

function statusBadge(s) {
  if (s === 'success') return 'badge-paid'
  if (s === 'locked') return 'badge-pending'
  return 'badge-cancelled'
}

async function submitPassword() {
  pwdError.value = ''
  if (pwdForm.value.next !== pwdForm.value.confirm) {
    pwdError.value = 'Las contraseñas nuevas no coinciden'
    return
  }
  savingPwd.value = true
  try {
    const res = await authApi.changePassword(pwdForm.value.current, pwdForm.value.next)
    toast?.success(res.data?.message || 'Contraseña actualizada')
    pwdForm.value = { current: '', next: '', confirm: '' }
  } catch (e) {
    pwdError.value = e.response?.data?.error || 'Error al actualizar la contraseña'
  } finally {
    savingPwd.value = false
  }
}

async function revokeAll() {
  revoking.value = true
  await auth.logout()
  toast?.info('Todas las sesiones fueron cerradas')
  router.push('/admin/login')
}

onMounted(async () => {
  try {
    const res = await authApi.getLoginLogs()
    logs.value = res.data?.logs || []
  } catch (e) {
    console.error(e)
  } finally {
    loadingLogs.value = false
  }
})
</script>

<style scoped>
.admin-layout { display: flex; min-height: 100vh; }
.admin-main { flex: 1; padding: var(--sp-8); overflow-y: auto; background: var(--c-bg); }
.sec-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: var(--sp-6); }
@media (max-width: 900px) { .sec-grid { grid-template-columns: 1fr; } }

.sec-card { padding: var(--sp-6); border-radius: var(--r-lg); }
.sec-card--session { display: flex; flex-direction: column; justify-content: space-between; gap: var(--sp-6); }
.sec-card__title { font-size: 1.25rem; margin-bottom: var(--sp-2); }
.sec-card__sub { font-size: 0.85rem; color: var(--c-text-muted); margin-bottom: var(--sp-6); }
.sec-form { display: flex; flex-direction: column; gap: var(--sp-4); }
.pass-wrap { position: relative; }
.pass-input { padding-right: 2.75rem; }
.pass-toggle { position: absolute; right: 0.75rem; top: 50%; transform: translateY(-50%); display: flex; align-items: center; justify-content: center; color: var(--c-text-muted); padding: 0.25rem; }
.pass-toggle:hover { color: var(--c-text); }
.sec-bullets { padding-left: 1.2rem; display: flex; flex-direction: column; gap: var(--sp-2); font-size: 0.85rem; color: var(--c-text-muted); }

.table-wrap { border-radius: var(--r-lg); overflow-x: auto; }
.admin-table { width: 100%; border-collapse: collapse; }
.admin-table th, .admin-table td { padding: var(--sp-4); text-align: left; border-bottom: 1px solid var(--c-border); font-size: 0.9rem; }
.admin-table th { color: var(--c-text-muted); font-weight: 500; text-transform: uppercase; font-size: 0.8rem; letter-spacing: 0.05em; }
.ua-cell { max-width: 280px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; color: var(--c-text-muted); font-size: 0.8rem; }
</style>
