import { defineStore } from 'pinia'
import { ref, watch } from 'vue'

import { getDiagnostics, type DiagnosticsDTO } from '@/api/diagnostics'

export const useDiagnosticsStore = defineStore('diagnostics', () => {
  const diagnostics = ref<DiagnosticsDTO | null>(null)
  const loading = ref(false)
  const loadFailed = ref(false)

  async function load(): Promise<void> {
    if (loading.value) return
    loading.value = true
    loadFailed.value = false
    try {
      diagnostics.value = await getDiagnostics()
    } catch {
      loadFailed.value = true
    } finally {
      loading.value = false
    }
  }

  return { diagnostics, loading, loadFailed, load }
})

// Scoped to the storage pane. A retained WebView does not mount again on
// reopen. Wait for any previous read to settle before requesting fresh data.
export function useVisibleDiagnostics(visible: () => boolean) {
  const store = useDiagnosticsStore()
  let refreshDue = true
  watch([visible, () => store.loading], ([shown, loading]) => {
    if (!shown) {
      refreshDue = true
    } else if (refreshDue && !loading) {
      refreshDue = false
      void store.load()
    }
  }, { immediate: true })
  return store
}
