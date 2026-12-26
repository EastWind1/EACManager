<template>
  <!-- 条数大于 10 时才显示分页 -->
  <v-data-table
    :headers="detailHeaders"
    :hide-default-footer="reimbursement!.details.length <= 10"
    :items="reimbursement!.details"
    item-key="id"
    mobile-breakpoint="sm"
  >
    <!-- 最后一列显示操作按钮 -->
    <!-- 使用字符串表示插槽名称，防止 ESLint 报错 -->
    <template #[`item.actions`]="{ item }">
      <div class="flex gap-2">
        <v-icon :icon="mdiPencil" size="small" @click="editDetail(item)"></v-icon>
        <v-icon :icon="mdiDelete" size="small" @click="deleteDetail(item)"></v-icon>
      </div>
    </template>

    <!-- 最后一行添加加号按钮 -->
    <template v-if="!readonly" #[`body.append`]>
      <tr>
        <td :colspan="detailHeaders.length" class="align-middle">
          <v-btn :disabled="readonly" block variant="plain" @click="addDetail">
            <v-icon :icon="mdiPlus"></v-icon>
          </v-btn>
        </td>
      </tr>
    </template>
  </v-data-table>
  <!-- 模态框，用于新增或编辑时更改数据 -->
  <v-dialog v-model="showDialog" width="50rem">
    <v-card>
      <template #title>
        <v-icon :icon="mdiListBox" class="me-2"></v-icon>
        明细
      </template>
      <template #text>
        <v-form ref="form" v-model="valid">
          <v-container>
            <v-row>
              <v-col cols="12" md="4" sm="6" xl="3">
                <v-text-field
                  v-model="dialogData.name"
                  :rules="[requiredRule]"
                  label="项目名称"
                ></v-text-field>
              </v-col>
              <v-col cols="12" md="4" sm="6" xl="3">
                <v-number-input
                  v-model="dialogData.amount"
                  :precision="2"
                  label="金额"
                  prefix="￥"
                ></v-number-input>
              </v-col>
            </v-row>
          </v-container>
        </v-form>
      </template>
      <template #actions>
        <v-btn color="primary" text="保存" @click="saveDialog"></v-btn>
      </template>
    </v-card>
  </v-dialog>
</template>

<script lang="ts" setup>
import { mdiDelete, mdiListBox, mdiPencil, mdiPlus } from '@mdi/js'
import { type ReimburseDetail, type Reimburse } from '../model/Reimburse'
import { computed, ref, toRefs, useTemplateRef } from 'vue'

// 当前订单数据
const reimbursement = defineModel<Reimburse>()
// 是否可编辑
const props = defineProps<{
  readonly: boolean
}>()
const { readonly } = toRefs(props)

// 是否显示模态框
const showDialog = ref(false)
const form = useTemplateRef('form')
const valid = ref(false)
// 模态框默认值
const DEFAULT_VALUE = {
  name: '',
  amount: 0,
}
// 模态框当前数据
const dialogData = ref<ReimburseDetail>({ ...DEFAULT_VALUE })
// 当前编辑项，用于 save 时判断是否是新增项
let curEditItem: ReimburseDetail | undefined = undefined

// 表单标题
const detailHeaders = computed(() => {
  const base: { title: string; key: string; sortable?: boolean }[] = [
    { title: '项目名称', key: 'name' },
    { title: '金额', key: 'amount' },
  ]
  if (!readonly.value) {
    base.push({ title: '操作', key: 'actions', sortable: false })
  }
  return base
})

// 必填验证
const requiredRule = (v: unknown) => !!v || '此项为必填项'

// 添加明细
function addDetail() {
  curEditItem = undefined
  dialogData.value = { ...DEFAULT_VALUE }
  showDialog.value = true
}

// 编辑明细
function editDetail(item: ReimburseDetail) {
  curEditItem = item
  dialogData.value = { ...item }
  showDialog.value = true
}

// 保存
async function saveDialog() {
  await form.value?.validate()
  if (!valid.value) {
    return
  }
  // 单独处理新增
  if (!curEditItem) {
    reimbursement.value!.details.push({
      ...dialogData.value,
    })
  } else {
    Object.assign(curEditItem, dialogData.value)
  }

  showDialog.value = false

  calTotalAmount()
}

// 重新计算总金额
function calTotalAmount() {
  let totalAmount = 0
  reimbursement.value!.details.forEach((detail) => {
    if (detail.amount) {
      totalAmount += detail.amount
    }
  })
  reimbursement.value!.totalAmount = totalAmount
}

// 删除明细
function deleteDetail(item: ReimburseDetail) {
  reimbursement.value?.details.splice(
    reimbursement.value.details.findIndex((i) => i === item),
    1,
  )
  calTotalAmount()
}
</script>
