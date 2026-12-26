<!-- 公司管理 -->
<template>
  <v-container>
    <v-card>
      <template #subtitle>
        <div class="flex" v-permission="Permission.COMPANY_CREATE">
          <v-spacer></v-spacer>
          <v-btn color="primary" @click="add">
            <template #prepend>
              <v-icon :icon="mdiPlus"></v-icon>
            </template>
            新增
          </v-btn>
        </div>
      </template>
      <template #text>
        <v-data-table-server
          :headers="headers"
          :items="data.items"
          :items-length="data.totalCount"
          :items-per-page="data.pageSize ? data.pageSize : 25"
          :items-per-page-options="[
            { value: 10, title: '10' },
            { value: 25, title: '25' },
            { value: 50, title: '50' },
            { value: 100, title: '100' },
          ]"
          mobile-breakpoint="sm"
          @update:options="loadItems"
        >
          <template #[`item.actions`]="{ item }">
            <v-btn
              v-permission="Permission.COMPANY_UPDATE"
              :icon="mdiPencil"
              size="small"
              variant="plain"
              @click="edit(item)"
            ></v-btn>
            <v-btn
              v-permission="Permission.COMPANY_DISABLE"
              :icon="mdiClose"
              size="small"
              variant="plain"
              @click="disable(item)"
            ></v-btn>
          </template>
        </v-data-table-server>
      </template>
    </v-card>
    <!-- 编辑用户弹窗 -->
    <v-dialog v-model="dialogData.show" max-width="500">
      <v-card v-if="dialogData.company">
        <template #title>
          <v-icon :icon="dialogData.company.id ? mdiPencil : mdiPlus" class="me-2"></v-icon>
          {{ dialogData.title }}
        </template>
        <template #text>
          <v-form ref="form" v-model="dialogData.valid">
            <v-text-field
              v-model="dialogData.company.name"
              :rules="[required]"
              label="名称"
            ></v-text-field>
            <v-text-field v-model="dialogData.company.contactName" label="联系人"></v-text-field>
            <v-text-field v-model="dialogData.company.contactPhone" label="电话"></v-text-field>
            <v-text-field
              v-model="dialogData.company.email"
              :rules="[emailValid]"
              label="邮箱"
            ></v-text-field>
            <v-text-field v-model="dialogData.company.address" label="地址"></v-text-field>
            <div class="text-right">
              <v-btn color="primary" @click="save">保存</v-btn>
              <v-btn @click="dialogData.show = false">取消</v-btn>
            </div>
          </v-form>
        </template>
      </v-card>
    </v-dialog>
  </v-container>
</template>

<script lang="ts" setup>
import { ref, useTemplateRef } from 'vue'
import { Permission } from '../model/Permission'
import { mdiClose, mdiPencil, mdiPlus } from '@mdi/js'
import { useUIStore } from '@/store/UIStore'
import type { Company } from '../model/Company'
import CompanyApi from '../api/CompanyApi'
import type { PageResult } from '@/model/PageResult'

// 表头
const headers = [
  { title: '名称', key: 'name', sortable: false },
  { title: '联系人', key: 'contactName', sortable: false },
  { title: '电话', key: 'contactPhone', sortable: false },
  { title: '地址', key: 'address', sortable: false },
  { title: '操作', key: 'actions', sortable: false },
]
// 新增默认值
const COMPANY_DEFAULT = {
  name: '',
  contactName: '',
  contactPhone: '',
  email: '',
  address: '',
}

// 列表数据
const data = ref<PageResult<Company>>({
  pageIndex: 0,
  totalPages: 0,
  items: [],
  totalCount: 0,
  pageSize: 25,
})
// 弹窗内容
const dialogData = ref<{
  show: boolean
  title: string
  valid: boolean
  company: Company
}>({
  // 是否显示
  show: false,
  // 标题
  title: '新增',
  // 表单是否合法
  valid: true,
  // 表单当前公司
  company: { ...COMPANY_DEFAULT },
})
const form = useTemplateRef('form')

// 必填
const required = (v: string) => !!v || '必填'
// 邮箱验证
const emailValid = (v: string) =>
  !v || /^[a-zA-Z0-9_-]+@[a-zA-Z0-9_-]+(\.[a-zA-Z0-9_-]+)+$/.test(v) || '邮箱格式错误'

// 初始化
async function loadItems(options: {
  page: number
  itemsPerPage: number
  sortBy: { key: string; order: 'asc' | 'desc' | boolean }[]
}) {
  const res = await CompanyApi.getAll({
    pageIndex: options.page - 1,
    pageSize: options.itemsPerPage,
  })
  if (res) {
    data.value = res
  }
}

// 添加
function add() {
  dialogData.value.company = { ...COMPANY_DEFAULT }
  dialogData.value.title = '新增'
  dialogData.value.show = true
}

// 编辑
function edit(company: Company) {
  dialogData.value.company = { ...company }
  dialogData.value.title = '编辑'
  dialogData.value.show = true
}

// 保存公司信息
async function save() {
  await form.value?.validate()
  if (!dialogData.value.valid) {
    return
  }
  // 上传公司信息，复制一份避免修改影响界面
  const postCompany = { ...dialogData.value.company }
  // 修改
  if (postCompany.id) {
    const index = data.value.items.findIndex((u) => u.id === postCompany.id)
    data.value.items[index] = await CompanyApi.update(postCompany)
  } else {
    // 创建
    data.value.items.push(await CompanyApi.create(postCompany))
  }

  dialogData.value.show = false
}

// 禁用
async function disable(company: Company) {
  const { confirm } = useUIStore()
  if (company.id && (await confirm('确认', '确定要禁用该公司吗？'))) {
    await CompanyApi.disable(company.id)
    const index = data.value.items.findIndex((u) => u.id === company.id)
    data.value.items.splice(index, 1)
  }
}
</script>
