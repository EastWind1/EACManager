import 'vuetify/styles'
import { createVuetify } from 'vuetify'
import { zhHans } from 'vuetify/locale'
import { aliases, mdi } from 'vuetify/iconsets/mdi-svg'

export const THEME_STORAGE_KEY = 'theme'

const savedTheme = localStorage.getItem(THEME_STORAGE_KEY)
const defaultTheme =
  savedTheme === 'light' || savedTheme === 'dark'
    ? savedTheme
    : matchMedia('(prefers-color-scheme: dark)').matches
      ? 'dark'
      : 'light'

export default createVuetify({
  // 中文
  locale: {
    locale: 'zhHans',
    messages: { zhHans },
  },
  // 图标
  icons: {
    aliases,
    sets: {
      mdi,
    },
  },
  // 主题
  theme: {
    defaultTheme,
    utilities: false,
  },
  // 覆盖 TailWind CSS 默认断点
  display: {
    mobileBreakpoint: 'md',
    thresholds: {
      xs: 0,
      sm: 600,
      md: 840,
      lg: 1145,
      xl: 1545,
      xxl: 2138,
    },
  },
  // UI 默认样式
  defaults: {
    global: {
      density: 'comfortable',
      rounded: 'lg',
    },
    VContainer: {
      fluid: true,
    },
    VTextField: {
      variant: 'outlined',
    },
    VCheckbox: {
      variant: 'outlined',
      density: 'compact',
      color: 'primary',
    },
    VSelect: {
      variant: 'outlined',
    },
    VSwitch: {
      inset: 'material',
    },
    VTextarea: {
      variant: 'outlined',
    },
    VNumberInput: {
      variant: 'outlined',
      controlVariant: 'stacked',
    },
    VDateInput: {
      variant: 'outlined',
    },
    VDataTable: {
      hover: true,
    },
    VDataTableServer: {
      hover: true,
    },
  },
})
