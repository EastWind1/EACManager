<!-- 首次管理员初始化 -->
<template>
  <v-main class="grid place-items-center">
    <v-card class="w-full" elevation="4" max-width="560">
      <template #title>初始化管理员</template>
      <template #subtitle>
        系统尚未创建管理员账号，请先创建首个管理员。创建完成后即可使用该账号登录系统。
      </template>
      <template #text>
        <v-alert class="mb-4" type="info" variant="tonal">
          用户名、密码和姓名为必填项；手机号和邮箱选填。
        </v-alert>

        <v-form ref="form" v-model="valid" @submit.prevent="submit">
          <v-text-field
            v-model="formValue.username"
            autocomplete="username"
            label="用户名"
            :rules="[usernameRule]"
            variant="outlined"
          ></v-text-field>

          <v-text-field
            v-model="formValue.name"
            autocomplete="name"
            label="姓名"
            :rules="[nameRule]"
            variant="outlined"
          ></v-text-field>

          <v-text-field
            v-model="formValue.phone"
            autocomplete="tel"
            label="手机号（选填）"
            :rules="[phoneRule]"
            variant="outlined"
          ></v-text-field>

          <v-text-field
            v-model="formValue.email"
            autocomplete="email"
            label="邮箱（选填）"
            :rules="[emailRule]"
            variant="outlined"
          ></v-text-field>

          <v-text-field
            v-model="formValue.password"
            autocomplete="new-password"
            label="密码"
            :rules="[passwordRule]"
            type="password"
            variant="outlined"
          ></v-text-field>

          <v-text-field
            v-model="formValue.passwordAgain"
            autocomplete="new-password"
            label="再次输入密码"
            :rules="[passwordAgainRule(formValue.password)]"
            type="password"
            variant="outlined"
          ></v-text-field>

          <v-btn block color="primary" :loading="saving" size="large" type="submit" variant="flat">
            创建管理员
          </v-btn>
          <v-btn block class="mt-2" to="/login" variant="text">返回登录</v-btn>
        </v-form>
      </template>
    </v-card>
  </v-main>
</template>

<script lang="ts" setup>
import { ref, useTemplateRef } from 'vue'
import { useRouter } from 'vue-router'
import UserApi from '../api/UserApi'
import {
  emailRule,
  nameRule,
  passwordAgainRule,
  passwordRule,
  phoneRule,
  USER_INIT_DEFAULT,
  type UserInitForm,
  usernameRule,
} from '../model/UserInitValidation'
import { useUIStore } from '@/store/UIStore'

const router = useRouter()
const { success } = useUIStore()
const formValue = ref<UserInitForm>({ ...USER_INIT_DEFAULT })
const valid = ref(false)
const saving = ref(false)
const form = useTemplateRef('form')

async function submit() {
  await form.value?.validate()
  if (!valid.value || saving.value) {
    return
  }
  saving.value = true
  try {
    await UserApi.initialize({
      username: formValue.value.username.trim(),
      password: formValue.value.password,
      name: formValue.value.name.trim(),
      phone: formValue.value.phone.trim() || undefined,
      email: formValue.value.email.trim() || undefined,
    })
    success('管理员创建成功，请登录')
    await router.push('/login')
  } finally {
    saving.value = false
  }
}
</script>
