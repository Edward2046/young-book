<script setup>
import { onMounted, ref } from 'vue'
import { getOrders } from '../../api/order'

const loading = ref(false)
const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)

const statusMap = {
  draft: { label: '草稿', type: 'info' },
  published: { label: '已发布', type: 'success' },
  in_progress: { label: '进行中', type: 'warning' },
  completed: { label: '已完成', type: '' },
  cancelled: { label: '已取消', type: 'danger' },
}

const categoryMap = {
  restaurant: '餐厅',
  hotel: '酒店',
  shopping: '购物',
  beauty: '美容',
  fitness: '健身',
  travel: '旅游',
  other: '其他',
}

async function fetchList() {
  loading.value = true
  try {
    const res = await getOrders({ page: page.value, page_size: pageSize.value })
    list.value = res.data?.list || []
    total.value = res.data?.total || 0
  } finally {
    loading.value = false
  }
}

function handlePageChange(nextPage) {
  page.value = nextPage
  fetchList()
}

onMounted(fetchList)
</script>

<template>
  <el-card>
    <template #header>
      <span class="title">商单管理</span>
    </template>
    <el-table :data="list" v-loading="loading" stripe border>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="title" label="商单标题" min-width="220" show-overflow-tooltip />
      <el-table-column label="类别" width="90">
        <template #default="{ row }">{{ categoryMap[row.category] || row.category || '-' }}</template>
      </el-table-column>
      <el-table-column prop="city" label="城市" width="100">
        <template #default="{ row }">{{ row.city || '-' }}</template>
      </el-table-column>
      <el-table-column label="预算" width="100">
        <template #default="{ row }">¥ {{ row.budget ?? '-' }}</template>
      </el-table-column>
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="statusMap[row.status]?.type" size="small">{{ statusMap[row.status]?.label || row.status }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="发布时间" width="180">
        <template #default="{ row }">{{ row.created_at ? new Date(row.created_at).toLocaleString('zh-CN') : '-' }}</template>
      </el-table-column>
    </el-table>
    <div class="pagination-wrap">
      <el-pagination
        v-model:current-page="page"
        :page-size="pageSize"
        :total="total"
        layout="total, prev, pager, next"
        background
        @current-change="handlePageChange"
      />
    </div>
  </el-card>
</template>

<style scoped>
.title {
  font-weight: 600;
}

.pagination-wrap {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}
</style>
