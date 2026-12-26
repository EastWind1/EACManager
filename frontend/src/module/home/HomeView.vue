<!-- 首页 -->
<template>
  <v-responsive>
    <!-- 标题栏 -->
    <v-app-bar scroll-behavior="hide">
      <template #prepend>
        <!-- 左侧导航抽屉 -->
        <v-app-bar-nav-icon @click.stop="drawer = !drawer"></v-app-bar-nav-icon>
        <!-- 标题 -->
        <img alt="" height="25" src="/favicon.ico" width="50" class="dark:invert-100" />
        <h2 class="ml-1">服务单管理</h2>
      </template>
      <!-- 暗色模式切换 -->
      <v-btn @click="isDark = !isDark" :icon="isDark ? mdiWeatherSunny : mdiWeatherNight"></v-btn>
      <!-- 登录用户图标 -->
      <v-menu>
        <template #activator="{ props }">
          <v-avatar :icon="mdiAccount" v-bind="props"></v-avatar>
        </template>

        <v-list>
          <v-list-item>
            <template v-slot:prepend>
              <v-icon :icon="mdiAccount"></v-icon>
            </template>
            <v-list-item-title> {{ userStore.getUser()?.name }}</v-list-item-title>
          </v-list-item>
          <v-list-item @click="logout">
            <template v-slot:prepend>
              <v-icon :icon="mdiLogout"></v-icon>
            </template>
            <v-list-item-title>退出登录</v-list-item-title>
          </v-list-item>
        </v-list>
      </v-menu>
    </v-app-bar>
    <!-- 左侧导航栏 -->
    <v-navigation-drawer v-model="drawer">
      <v-list :items="menuItems" density="compact" nav slim></v-list>
    </v-navigation-drawer>
    <v-main class="bg-background">
      <div class="mx-auto max-w-screen-xl">
        <RouterView />
      </div>
    </v-main>
    <!-- 全局确认框 -->
    <ConfirmDialog />
    <!-- 全局日期选择框 -->
    <DatePickerDialog />
    <!-- 全局批量结果显示弹窗 -->
    <BatchResultDialog />
  </v-responsive>
</template>

<script lang="ts" setup>
import { RouterView, useRouter } from 'vue-router'
import { computed, ref } from 'vue'
import {
  mdiAccount,
  mdiCash,
  mdiDomain,
  mdiLogout,
  mdiMenu,
  mdiMonitorDashboard,
  mdiShieldAccount,
  mdiWeatherNight,
  mdiWeatherSunny,
} from '@mdi/js'
import { useUserStore } from '@/module/user/store/UserStore'
import { useTheme } from 'vuetify/framework'
import { THEME_STORAGE_KEY } from '@/plugins/vuetify'
import UserApi from '@/module/user/api/UserApi'
import { Permission as UserPermission } from '@/module/user/model/Permission'
import { Permission as CompanyPermission } from '@/module/company/model/Permission'
import { Permission as ServiceBillPermission } from '@/module/service-bill/model/Permission'
import { Permission as ReimbursePermission } from '@/module/reimburse/model/Permission'
import { Permission as ConfigPermission } from '@/module/permission/model/PermissionCode'
import ConfirmDialog from '@/component/ConfirmDialog.vue'
import DatePickerDialog from '@/component/DatePickerDialog.vue'
import BatchResultDialog from '@/component/BatchResultDialog.vue'

// 当前路由
const router = useRouter()
// 主题切换
const theme = useTheme()
// 当前用户
const userStore = useUserStore()
// 移除
const { removeUser } = useUserStore()

// 左侧抽屉是否显示
const drawer = ref(true)

const isDark = computed({
  get: () => theme.current.value.dark,
  set: (value) => {
    const nextTheme = value ? 'dark' : 'light'
    theme.change(nextTheme)
    localStorage.setItem(THEME_STORAGE_KEY, nextTheme)
  },
})

const allMenuItems: {
  title: string
  props: { prependIcon: string; to: string }
  permission?: string
}[] = [
  {
    title: '仪表盘',
    props: {
      prependIcon: mdiMonitorDashboard,
      to: '/dashboard',
    },
  },
  {
    title: '权限配置',
    props: {
      prependIcon: mdiShieldAccount,
      to: '/permission',
    },
    permission: ConfigPermission.PERMISSION_QUERY,
  },
  {
    title: '用户管理',
    props: {
      prependIcon: mdiAccount,
      to: '/user',
    },
    permission: UserPermission.USER_QUERY,
  },
  {
    title: '公司管理',
    props: {
      prependIcon: mdiDomain,
      to: '/company',
    },
    permission: CompanyPermission.COMPANY_QUERY,
  },
  {
    title: '服务单',
    props: {
      prependIcon: mdiMenu,
      to: '/services',
    },
    permission: ServiceBillPermission.SERVICE_BILL_QUERY,
  },
  {
    title: '报销单',
    props: {
      prependIcon: mdiCash,
      to: '/reimburses',
    },
    permission: ReimbursePermission.REIMBURSE_QUERY,
  },
]

// 根据动作权限过滤菜单
const menuItems = computed(() =>
  allMenuItems
    .filter((item) => !item.permission || userStore.hasPermission(item.permission))
    .map((item) => ({ title: item.title, props: item.props })),
)

// 退出登录
async function logout() {
  await UserApi.logout()
  removeUser()
  router.push('/login')
}
</script>
