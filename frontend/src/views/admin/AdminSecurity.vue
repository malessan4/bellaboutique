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
              <input type="password" class="form-input" v-model="pwdForm.current" required autocomplete="current-password" />
            </div>
            <div class="form-group">
              <label class="form-label">Nueva contraseña</label>
              <input type="password" class="form-input" v-model="pwdForm.next" required autocomplete="new-password" />
            </div>
            <div class="form-group">
              <label class="form-label">Confirmar nueva contraseña</label>
              <input type="password" class="form-input" v-model="pwdForm.confirm" required autocomplete="new-password" />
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
.sec-bullets { padding-left: 1.2rem; display: flex; flex-direction: column; gap: var(--sp-2); font-size: 0.85rem; color: var(--c-text-muted); }

.table-wrap { border-radius: var(--r-lg); overflow-x: auto; }
.admin-table { width: 100%; border-collapse: collapse; }
.admin-table th, .admin-table td { padding: var(--sp-4); text-align: left; border-bottom: 1px solid var(--c-border); font-size: 0.9rem; }
.admin-table th { color: var(--c-text-muted); font-weight: 500; text-transform: uppercase; font-size: 0.8rem; letter-spacing: 0.05em; }
.ua-cell { max-width: 280px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; color: var(--c-text-muted); font-size: 0.8rem; }
</style>
