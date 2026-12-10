import { defineStore } from 'pinia'
import { ref } from 'vue'

/** Explicit successful user saves only; loading and backend events stay silent. */
export const useSettingsFeedbackStore = defineStore('settingsFeedback', () => {
  const revision = ref(0)
  function saved(): void {
    revision.value += 1
  }
  return { revision, saved }
})
