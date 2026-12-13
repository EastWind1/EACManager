<template>
  <v-app>
    <!-- 全局进度条 -->
    <LoadingBar />
    <!-- 全局通知 -->
    <NotifySnackbar />

    <RouterView />
  </v-app>
</template>

<script lang="ts" setup>
import { onUnmounted } from 'vue'
import { useUIStore } from '@/store/UIStore'
import LoadingBar from '@/component/LoadingBar.vue'
import NotifySnackbar from '@/component/NotifySnackbar.vue'

const uiStore = useUIStore()

onUnmounted(() => {
  uiStore.cancelAll()
})
</script>
