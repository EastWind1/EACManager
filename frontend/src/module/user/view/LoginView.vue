<template>
  <v-main class="grid place-items-center">
    <v-card class="mx-4 w-full max-w-md p-6 sm:p-10">
      <v-card-title class="text-center">服务单管理系统</v-card-title>
      <v-form ref="form" v-model="valid" @submit.prevent="login">
        <v-text-field
          v-model="username"
          autocomplete="username"
          autofocus
          :prepend-inner-icon="mdiAccount"
          :rules="[required]"
          label="用户名"
        />
        <v-text-field
          v-model="password"
          autocomplete="current-password"
          :append-inner-icon="showPassword ? mdiEye : mdiEyeOff"
          :prepend-inner-icon="mdiLock"
          :rules="[required]"
          :type="showPassword ? 'text' : 'password'"
          label="密码"
          @click:append-inner="showPassword = !showPassword"
        ></v-text-field>
        <v-btn
          :disabled="loading"
          :loading="loading"
          block
          class="mt-2"
          color="primary"
          size="large"
          type="submit"
          >登录</v-btn
        >
      </v-form>
    </v-card>
  </v-main>
</template>

<script lang="ts" setup>
import { onMounted, ref, useTemplateRef } from 'vue'
import { mdiAccount, mdiEye, mdiEyeOff, mdiLock } from '@mdi/js'
import UserApi from '../api/UserApi'
import { useRoute, useRouter } from 'vue-router'
import { storeToRefs } from 'pinia'
import { useUIStore } from '@/store/UIStore'
import { useUserStore } from '../store/UserStore'

const store = useUIStore()
const { success } = store
const { loading } = storeToRefs(store)
const router = useRouter()
const route = useRoute()
const { setUser } = useUserStore()
const form = useTemplateRef('form')

// 用户名
const username = ref('')
// 密码
const password = ref('')
// 是否显示密码
const showPassword = ref(false)
// 表单验证
const valid = ref(true)

// 必填
const required = (value: string) => !!value || '不能为空'

// 登陆
async function login() {
  if (loading.value) {
    return
  }
  await form.value?.validate()
  if (!valid.value) {
    return
  }
  const user = await UserApi.login(username.value, password.value)
  setUser(user)
  success('登录成功')
  if (route.query.redirect) {
    await router.push(route.query.redirect as string)
  } else {
    await router.push('/')
  }
}

onMounted(async () => {
  const status = await UserApi.getInitializationStatus()
  if (status.required) {
    await router.replace('/init')
  }
})
</script>
