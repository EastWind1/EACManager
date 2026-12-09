import router from '../router'
import { createPinia } from 'pinia'
import type { App } from 'vue'
import vuetify from './vuetify'
import permission from './permission'

export function registerPlugins(app: App) {
  app.directive('permission', permission)
  app.use(vuetify)
  app.use(createPinia())
  app.use(router)
}
