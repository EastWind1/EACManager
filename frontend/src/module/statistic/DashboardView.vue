<template>
  <v-container>
    <v-alert v-if="!canBillStatistic && !canReimburseStatistic" type="info" variant="tonal">
      当前账号没有统计权限，请联系管理员配置。
    </v-alert>
    <!-- 服务单统计 -->
    <v-row v-if="canBillStatistic">
      <!-- 待处理单据与处理中单据 -->
      <v-col cols="12" md="6">
        <v-card class="h-full">
          <template #title>
            <v-icon :icon="mdiMonitorDashboard" color="primary" class="me-2"></v-icon>
            <span>服务单统计</span>
          </template>
          <template #text>
            <v-row>
              <v-hover v-slot="{ isHovering, props }">
                <v-col
                  v-bind="props"
                  :class="{ 'bg-primary/5': isHovering }"
                  class="cursor-pointer text-center"
                  cols="6"
                  @click="billStateClick(ServiceBillState.CREATED.value)"
                >
                  <div>待处理</div>
                  <h1>{{ countByState?.CREATED ?? 0 }}</h1>
                </v-col>
              </v-hover>
              <v-hover v-slot="{ isHovering, props }">
                <v-col
                  v-bind="props"
                  :class="{ 'bg-primary/5': isHovering }"
                  class="cursor-pointer text-center"
                  cols="6"
                  @click="billStateClick(ServiceBillState.PROCESSING.value)"
                >
                  <div>处理中</div>
                  <h1>{{ countByState?.PROCESSING ?? 0 }}</h1>
                </v-col>
              </v-hover>
              <v-hover v-slot="{ isHovering, props }">
                <v-col
                  v-bind="props"
                  :class="{ 'bg-primary/5': isHovering }"
                  class="cursor-pointer text-center"
                  cols="6"
                  @click="billStateClick(ServiceBillState.PROCESSED.value)"
                >
                  <div>处理完成</div>
                  <h1>{{ countByState?.PROCESSED ?? 0 }}</h1>
                </v-col>
              </v-hover>
            </v-row>
          </template>
        </v-card>
      </v-col>

      <v-col cols="12" md="6">
        <v-card class="h-full">
          <template #title>
            <v-icon :icon="mdiCash" color="primary" class="me-2"></v-icon>
            <span>近一年收入</span>
          </template>
          <template #text>
            <v-sparkline
              :labels="amountLabel"
              :model-value="amountValue"
              color="primary"
              line-width="2"
              smooth
              :padding="16"
              label-size="10"
              interactive
              tooltip
            >
              <template #tooltip="{ index, value }">
                {{ amountGroupByMonth[index]?.month }}：{{ value.toLocaleString() }}
              </template>
            </v-sparkline>
          </template>
        </v-card>
      </v-col>
    </v-row>

    <!-- 报销单统计 -->
    <v-row v-if="canReimburseStatistic">
      <v-col cols="12" md="6">
        <v-card class="h-full">
          <template #title>
            <v-icon :icon="mdiReceipt" color="primary" class="me-2"></v-icon>
            <span>报销单统计</span>
          </template>
          <template #text>
            <v-row>
              <v-hover v-slot="{ isHovering, props }">
                <v-col
                  v-bind="props"
                  :class="{ 'bg-primary/5': isHovering }"
                  class="cursor-pointer text-center"
                  cols="6"
                  @click="reimburseStateClick(ReimburseState.CREATED.value)"
                >
                  <div>待提交</div>
                  <h1>
                    {{ reimburseCountByState?.CREATED ?? 0 }}
                  </h1>
                </v-col>
              </v-hover>
              <v-hover v-slot="{ isHovering, props }">
                <v-col
                  v-bind="props"
                  :class="{ 'bg-primary/5': isHovering }"
                  class="cursor-pointer text-center"
                  cols="6"
                  @click="reimburseStateClick(ReimburseState.PROCESSING.value)"
                >
                  <div>处理中</div>
                  <h1>
                    {{ reimburseCountByState?.PROCESSING ?? 0 }}
                  </h1>
                </v-col>
              </v-hover>
              <v-hover v-slot="{ isHovering, props }">
                <v-col
                  v-bind="props"
                  :class="{ 'bg-primary/5': isHovering }"
                  class="cursor-pointer text-center"
                  cols="6"
                  @click="reimburseStateClick(ReimburseState.FINISHED.value)"
                >
                  <div>已完成</div>
                  <h1>
                    {{ reimburseCountByState?.FINISHED ?? 0 }}
                  </h1>
                </v-col>
              </v-hover>
            </v-row>
          </template>
        </v-card>
      </v-col>

      <v-col cols="12" md="6">
        <v-card class="h-full">
          <template #title>
            <v-icon :icon="mdiCurrencyUsd" color="primary" class="me-2"></v-icon>
            <span>近一年报销金额</span>
          </template>
          <template #text>
            <v-sparkline
              :labels="reimburseAmountLabel"
              :model-value="reimburseAmountValue"
              color="primary"
              line-width="2"
              smooth
              :padding="16"
              label-size="10"
              interactive
              tooltip
            >
              <template #tooltip="{ index, value }">
                {{ reimburseAmountGroupByMonth[index]?.month }}：{{ value.toLocaleString() }}
              </template>
            </v-sparkline>
          </template>
        </v-card>
      </v-col>
    </v-row>
  </v-container>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue'
import {
  ServiceBillState,
  type ServiceBillStateValue,
} from '@/module/service-bill/model/ServiceBill'
import { ReimburseState, type ReimburseStateValue } from '@/module/reimburse/model/Reimburse'
import ServiceBillApi from '@/module/service-bill/api/ServiceBillApi'
import ReimburseApi from '@/module/reimburse/api/ReimburseApi'
import { useRouter } from 'vue-router'
import { mdiCash, mdiCurrencyUsd, mdiMonitorDashboard, mdiReceipt } from '@mdi/js'
import { useUserStore } from '@/module/user/store/UserStore'
import { Permission as ServiceBillPermission } from '@/module/service-bill/model/Permission'
import { Permission as ReimbursePermission } from '@/module/reimburse/model/Permission'

const router = useRouter()
const userStore = useUserStore()

// 统计权限
const canBillStatistic = userStore.hasPermission(ServiceBillPermission.SERVICE_BILL_STATISTIC)
const canReimburseStatistic = userStore.hasPermission(ReimbursePermission.REIMBURSE_STATISTIC)

// 服务单数量
const countByState = ref<{ [key in ServiceBillStateValue]?: number }>({
  CREATED: 0,
  PROCESSING: 0,
  PROCESSED: 0,
})
// 服务单金额统计
const amountGroupByMonth = ref<{ month: string; amount: number }[]>([])
// 图表底部使用短月份，避免 12 个 YYYY-MM 标签挤在一起
function toMonthLabel(month: string) {
  const monthPart = month.split('-')[1]
  return monthPart ? `${Number(monthPart)}月` : month
}
// 服务单图表标签
const amountLabel = computed(() => amountGroupByMonth.value.map((item) => toMonthLabel(item.month)))
// 服务单图表值
const amountValue = computed(() => amountGroupByMonth.value.map((item) => item.amount))

// 报销单数量
const reimburseCountByState = ref<{ [key in ReimburseStateValue]?: number }>({
  CREATED: 0,
  PROCESSING: 0,
  FINISHED: 0,
})
// 报销单金额统计
const reimburseAmountGroupByMonth = ref<{ month: string; amount: number }[]>([])
// 报销单图表标签
const reimburseAmountLabel = computed(() =>
  reimburseAmountGroupByMonth.value.map((item) => toMonthLabel(item.month)),
)
// 报销单图表值
const reimburseAmountValue = computed(() => reimburseAmountGroupByMonth.value.map((item) => item.amount))

// 服务单统计数量点击跳转
async function billStateClick(state: ServiceBillStateValue) {
  const queryParam = JSON.stringify({
    states: [state],
  })
  await router.push(`/services?query=${queryParam}`)
}

// 报销单统计数量点击跳转
async function reimburseStateClick(state: ReimburseStateValue) {
  const queryParam = JSON.stringify({
    states: [state],
  })
  await router.push(`/reimburses?query=${queryParam}`)
}

// 初始化
async function init() {
  if (canBillStatistic) {
    ServiceBillApi.countByState().then((res) => {
      if (res) countByState.value = res
    })
    ServiceBillApi.sumTotalAmountByMonth().then((res) => {
      if (res) amountGroupByMonth.value = res
    })
  }
  if (canReimburseStatistic) {
    ReimburseApi.countByState().then((res) => {
      if (res) reimburseCountByState.value = res
    })
    ReimburseApi.sumTotalAmountByMonth().then((res) => {
      if (res) reimburseAmountGroupByMonth.value = res
    })
  }
}

init()
</script>
