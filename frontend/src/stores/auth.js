import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { authApi } from '@/api'

// Limpiar posibles restos antiguos en localStorage
try {
  localStorage.removeItem('bb_token')
  localStorage.removeItem('bb_user')
} catch {}

export const useAuthStore = defineStore('auth', () => {
  const user = ref(null)
  const checked = ref(false)
  const isAuthenticated = computed(() => !!user.value)

  async function checkSession(force = false) {
    if (checked.value && !force) return isAuthenticated.value
    try {
      const res = await authApi.me()
      user.value = res.data?.user || null
    } catch {
      user.value = null
    } finally {
      checked.value = true
    }
    return isAuthenticated.value
  }

  async function login(email, password) {
    const res = await authApi.login(email, password)
    user.value = res.data?.user || null
    checked.value = true
    return !!user.value
  }

  async function logout() {
    try {
      await authApi.logout()
    } catch {}
    user.value = null
    checked.value = false
  }

  return { user, checked, isAuthenticated, checkSession, login, logout }
})
