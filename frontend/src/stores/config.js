import { defineStore } from 'pinia'
import { ref } from 'vue'
import { configApi } from '@/api'

export const useConfigStore = defineStore('config', () => {
  const demoMode = ref(false)
  const loaded = ref(false)

  async function load() {
    if (loaded.value) return
    try {
      const res = await configApi.getPublic()
      demoMode.value = Boolean(res.data?.demo_mode)
    } catch {
      demoMode.value = false
    } finally {
      loaded.value = true
    }
  }

  return { demoMode, loaded, load }
})
