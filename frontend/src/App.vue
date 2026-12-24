<script setup lang="ts">
import { defineAsyncComponent, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterView } from 'vue-router'

import { onWindowRelease } from '@/api/windowResume'
import { pageHoldReason, savedSettingsInput } from '@/lib/windowResume'
import { fatalError } from '@/lib/fatalError'
import { setNativeUiLabels } from '@/api/native'
import { setStatusItemLabels } from '@/api/recording'
import ErrorBoundary from '@/components/ErrorBoundary.vue'
import FatalErrorOverlay from '@/components/FatalErrorOverlay.vue'
import LaunchSplash from '@/components/LaunchSplash.vue'
import AppShell from '@/layout/AppShell.vue'
import { useOnboardingStore } from '@/stores/onboarding'
import { useTestToolsStore } from '@/stores/testTools'
import { useTokenUsageVisibilityStore } from '@/stores/tokenUsageVisibility'
import { useUIVisibilityStore } from '@/stores/uiVisibility'

const uiVisibility = useUIVisibilityStore()
uiVisibility.start()
onBeforeUnmount(() => uiVisibility.stop())

// Root-level init: the shell never unmounts, so the subscription needs no teardown.
// Only wire up the test-tools store in builds that actually ship the test page.
const testTools = useTestToolsStore()
if (__DAYGO_TEST_TOOLS__) void testTools.initialize()

// The reports read this gate on mount, so resolve it before the first paint of
// a report rather than reacting to a late default.
const tokenUsageVisibility = useTokenUsageVisibilityStore()
void tokenUsageVisibility.initialize()

// The first-run guide decides behind the launch splash, so the splash lifts
// onto whichever of the two is due rather than flashing the shell first.
const OnboardingFlow = defineAsyncComponent(() => import('@/views/Onboarding/OnboardingFlow.vue'))
const onboarding = useOnboardingStore()
void onboarding.initialize()
const props = defineProps<{ resumed?: boolean }>()
const showSplash = ref(!props.resumed)
const stopWindowRelease = onWindowRelease(() => uiVisibility.visible, (snapshot) => pageHoldReason(
  snapshot.route,
  !showSplash.value && onboarding.status === 'done' && !fatalError.value,
  (selector) => document.querySelector(selector) !== null,
  () => Array.from(document.querySelectorAll('input')).every(savedSettingsInput),
))
onBeforeUnmount(stopWindowRelease)

// Native surfaces (the menu-bar item, the application picker, the update
// window) render outside the webview, so vue-i18n cannot reach them.
// Push the translated bundles to the backend on load and whenever the locale
// changes, so they follow the app's language. The shell never unmounts, so the
// watcher needs no teardown.
const { t, locale } = useI18n()
watch(
  locale,
  () => {
    void setStatusItemLabels({
      open: t('recording.menuBar.open'),
      recordings: t('recording.menuBar.recordings'),
      quit: t('recording.menuBar.quit'),
      pauseMenu: t('recording.menuBar.pauseMenu'),
      pause15: t('recording.menuBar.pause15'),
      pause30: t('recording.menuBar.pause30'),
      pause60: t('recording.menuBar.pause60'),
      pauseIndefinite: t('recording.menuBar.pauseIndefinite'),
      start: t('recording.menuBar.start'),
      resume: t('recording.menuBar.resume'),
      tooltip: t('recording.menuBar.tooltip'),
      titleRecording: t('recording.menuBar.titleRecording'),
      titlePaused: t('recording.menuBar.titlePaused'),
      titleIdle: t('recording.menuBar.titleIdle'),
      titleStarting: t('recording.menuBar.titleStarting'),
      titleReadOnly: t('recording.menuBar.titleReadOnly'),
      titleUnavailable: t('recording.menuBar.titleUnavailable'),
      titleError: t('recording.menuBar.titleError'),
      titleSystemPaused: t('recording.menuBar.titleSystemPaused'),
      pausedUntil: t('recording.menuBar.pausedUntil', { time: '{time}' }),
      actionFailedTitle: t('recording.menuBar.actionFailedTitle'),
      errorOwner: t('recording.menuBar.errorOwner'),
      errorPermission: t('recording.menuBar.errorPermission'),
      errorUnavailable: t('recording.menuBar.errorUnavailable'),
      errorFailed: t('recording.menuBar.errorFailed'),
      errorDock: t('recording.menuBar.errorDock'),
      quitFailed: t('recording.menuBar.quitFailed'),
      keepOpen: t('recording.menuBar.keepOpen'),
      quitAnyway: t('recording.menuBar.quitAnyway'),
      ok: t('recording.menuBar.ok'),
      panelToday: t('recording.menuBar.panelToday', { date: '{date}' }),
      panelPause15: t('recording.menuBar.panelPause15'),
      panelPause30: t('recording.menuBar.panelPause30'),
      panelPause60: t('recording.menuBar.panelPause60'),
      panelPauseIndefinite: t('recording.menuBar.panelPauseIndefinite'),
      panelFocus: t('recording.menuBar.panelFocus'),
      panelDistraction: t('recording.menuBar.panelDistraction'),
      panelTracked: t('recording.menuBar.panelTracked'),
      panelPlanTitle: t('recording.menuBar.panelPlanTitle'),
      panelPlanActive: t('recording.menuBar.panelPlanActive'),
      panelMorePlans: t('recording.menuBar.panelMorePlans', { count: '{count}' }),
      panelQuitShort: t('recording.menuBar.panelQuitShort'),
      panelDurationMinutes: t('common.duration.minutes', { count: '{count}' }),
      panelDurationHours: t('common.duration.hours', { count: '{count}' }),
      panelDurationHoursMinutes: t('common.duration.hoursMinutes', { hours: '{hours}', minutes: '{minutes}' }),
    })
    void setNativeUiLabels({
      applicationPickerTitle: t('native.applicationPicker.title'),
      applicationPickerFilter: t('native.applicationPicker.filterExecutable'),
      updateOwnerRequired: t('native.updater.ownerRequired'),
      updateWindow: {
        windowTitle: t('native.updater.window.windowTitle'),
        permissionTitle: t('native.updater.window.permissionTitle'),
        permissionBody: t('native.updater.window.permissionBody'),
        permissionAllow: t('native.updater.window.permissionAllow'),
        permissionDeny: t('native.updater.window.permissionDeny'),
        checkingTitle: t('native.updater.window.checkingTitle'),
        availableTitle: t('native.updater.window.availableTitle'),
        availableBody: t('native.updater.window.availableBody'),
        downloadedBody: t('native.updater.window.downloadedBody'),
        manualBody: t('native.updater.window.manualBody'),
        releaseNotes: t('native.updater.window.releaseNotes'),
        autoDownload: t('native.updater.window.autoDownload'),
        download: t('native.updater.window.download'),
        install: t('native.updater.window.install'),
        installRelaunch: t('native.updater.window.installRelaunch'),
        later: t('native.updater.window.later'),
        installOnQuit: t('native.updater.window.installOnQuit'),
        skip: t('native.updater.window.skip'),
        downloadingTitle: t('native.updater.window.downloadingTitle'),
        extractingTitle: t('native.updater.window.extractingTitle'),
        readyTitle: t('native.updater.window.readyTitle'),
        readyBody: t('native.updater.window.readyBody'),
        installingTitle: t('native.updater.window.installingTitle'),
        upToDateTitle: t('native.updater.window.upToDateTitle'),
        unavailableTitle: t('native.updater.window.unavailableTitle'),
        errorTitle: t('native.updater.window.errorTitle'),
        errorBody: t('native.updater.window.errorBody'),
        saveFailedBody: t('native.updater.window.saveFailedBody'),
        cancel: t('native.updater.window.cancel'),
        close: t('native.updater.window.close'),
      },
      journalReminderTitle: t('native.journalReminder.title'),
      journalReminderBody: t('native.journalReminder.body'),
      // Plan notifications: each placeholder is passed its own name so the
      // pushed copy keeps "{title}" etc. for Go to fill in (plan_reminder.go).
      planStartTitle: t('native.plan.startTitle', { title: '{title}' }),
      planStartBody: t('native.plan.startBody', { start: '{start}', end: '{end}' }),
      planDistractionTitle: t('native.plan.distractionTitle'),
      planDistractionBody: t('native.plan.distractionBody', { title: '{title}', minutes: '{minutes}' }),
      dayDistractionTitle: t('native.plan.dayDistractionTitle'),
      dayDistractionBody: t('native.plan.dayDistractionBody', { minutes: '{minutes}', limit: '{limit}' }),
      applicationMenu: {
        hide: t('native.applicationMenu.hide'),
        hideOthers: t('native.applicationMenu.hideOthers'),
        showAll: t('native.applicationMenu.showAll'),
        quit: t('native.applicationMenu.quit'),
        edit: t('native.applicationMenu.edit'),
        undo: t('native.applicationMenu.undo'),
        redo: t('native.applicationMenu.redo'),
        cut: t('native.applicationMenu.cut'),
        copy: t('native.applicationMenu.copy'),
        paste: t('native.applicationMenu.paste'),
        pasteMatch: t('native.applicationMenu.pasteMatch'),
        delete: t('native.applicationMenu.delete'),
        selectAll: t('native.applicationMenu.selectAll'),
        speech: t('native.applicationMenu.speech'),
        startSpeaking: t('native.applicationMenu.startSpeaking'),
        stopSpeaking: t('native.applicationMenu.stopSpeaking'),
        window: t('native.applicationMenu.window'),
        minimize: t('native.applicationMenu.minimize'),
        zoom: t('native.applicationMenu.zoom'),
        fullScreen: t('native.applicationMenu.fullScreen'),
      },
    })
  },
  { immediate: true },
)
</script>

<template>
  <AppShell>
    <!--
      No page <Transition> here, deliberately. A `mode="out-in"` transition
      around lazily-loaded routes wedges: an interrupted leave can drop the
      incoming view, leaving <main> empty — a blank content area that persists
      across further navigation. Correctness beats a 200ms fade. The per-route
      key gives each route a clean instance; ErrorBoundary keeps a thrown page
      from tearing down the shell.
    -->
    <RouterView v-slot="{ Component, route }">
      <ErrorBoundary :key="route.path">
        <component :is="Component" />
      </ErrorBoundary>
    </RouterView>
  </AppShell>
  <OnboardingFlow v-if="onboarding.status === 'pending'" />
  <LaunchSplash v-if="showSplash" @done="showSplash = false" />
  <FatalErrorOverlay />
</template>
