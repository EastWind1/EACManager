import { createRouter, createWebHistory } from 'vue-router'
import { Permission as UserPermission } from '@/module/user/model/Permission'
import { Permission as CompanyPermission } from '@/module/company/model/Permission'
import { Permission as ServiceBillPermission } from '@/module/service-bill/model/Permission'
import { Permission as ReimbursePermission } from '@/module/reimburse/model/Permission'
import { Permission as ConfigPermission } from '@/module/permission/model/PermissionCode'
import { useUserStore } from '@/module/user/store/UserStore'

declare module 'vue-router' {
  interface RouteMeta {
    /** 需要的动作权限，满足任意一个即可访问 */
    permissions?: string[]
    /** 无需登录即可访问 */
    public?: boolean
  }
}

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      component: () => import('@/module/home/HomeView.vue'),
      redirect: '/dashboard',
      children: [
        {
          path: 'dashboard',
          component: () => import('@/module/statistic/DashboardView.vue'),
        },
        {
          path: 'permission',
          component: () => import('@/module/permission/view/PermissionView.vue'),
          meta: { permissions: [ConfigPermission.PERMISSION_QUERY] },
        },
        {
          path: 'user',
          component: () => import('@/module/user/view/UserView.vue'),
          meta: { permissions: [UserPermission.USER_QUERY] },
        },
        {
          path: 'company',
          component: () => import('@/module/company/view/CompanyView.vue'),
          meta: { permissions: [CompanyPermission.COMPANY_QUERY] },
        },
        {
          path: 'services',
          component: () => import('@/module/service-bill/view/ServiceBillListView.vue'),
          meta: { permissions: [ServiceBillPermission.SERVICE_BILL_QUERY] },
        },
        {
          path: 'service/:id?',
          component: () => import('@/module/service-bill/view/ServiceBillFormView.vue'),
          props: true,
          meta: {
            permissions: [
              ServiceBillPermission.SERVICE_BILL_DETAIL,
              ServiceBillPermission.SERVICE_BILL_CREATE,
            ],
          },
        },
        {
          path: 'reimburses',
          component: () => import('@/module/reimburse/view/ReimburseListView.vue'),
          meta: { permissions: [ReimbursePermission.REIMBURSE_QUERY] },
        },
        {
          path: 'reimburse/:id?',
          component: () => import('@/module/reimburse/view/ReimburseFormView.vue'),
          props: true,
          meta: {
            permissions: [
              ReimbursePermission.REIMBURSE_DETAIL,
              ReimbursePermission.REIMBURSE_CREATE,
            ],
          },
        },
      ],
    },
    {
      path: '/login',
      component: () => import('@/module/user/view/LoginView.vue'),
      meta: { public: true },
    },
    {
      path: '/init',
      component: () => import('@/module/user/view/InitView.vue'),
      meta: { public: true },
    },
    {
      path: '/:pathMatch(.*)*',
      component: () => import('@/module/home/NotFoundView.vue'),
      meta: { public: true },
    },
  ],
})

router.beforeEach((to) => {
  if (to.meta.public) {
    return true
  }

  const userStore = useUserStore()
  if (!userStore.getUser()) {
    return {
      path: '/login',
      query: { redirect: to.fullPath },
    }
  }

  const required = to.meta.permissions
  if (required?.length && !userStore.hasAnyPermission(required)) {
    return to.path === '/dashboard' ? false : { path: '/dashboard' }
  }

  return true
})

export default router
