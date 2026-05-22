<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Search } from '@element-plus/icons-vue'
import { getBloggers } from '../../api/blogger'

const router = useRouter()
const route = useRoute()

const loading = ref(false)
const list = ref([])
const total = ref(0)
const page = ref(Number(route.query.page) || 1)
const pageSize = ref(20)
const activeStatus = ref(route.query.status || '')
const searchNickname = ref(route.query.nickname || '')

const statusTabs = [
  { label: '全部', value: '' },
  { label: '待审核', value: 'pending' },
  { label: '已通过', value: 'approved' },
  { label: '已拒绝', value: 'rejected' },
]

const statusMap = {
  pending: { label: '待审核', type: 'warning' },
  approved: { label: '已通过', type: 'success' },
  rejected: { label: '已拒绝', type: 'danger' },
}

const platformMap = {
  xiaohongshu: '小红书',
  douyin: '抖音',
  weibo: '微博',
  bilibili: 'B站',
}

const filteredList = computed(() => {
  const keyword = searchNickname.value.trim().toLowerCase()
  if (!keyword) return list.value

  return list.value.filter((item) => String(item.nickname || '').toLowerCase().includes(keyword))
})

async function fetchList() {
  loading.value = true
  try {
    const res = await getBloggers({
      status: activeStatus.value,
      nickname: searchNickname.value.trim() || undefined,
      page: page.value,
      page_size: pageSize.value,
    })
    list.value = res.data?.list || []
    total.value = res.data?.total ?? filteredList.value.length
  } finally {
    loading.value = false
  }
}

function syncQuery() {
  router.replace({
    path: '/bloggers',
    query: {
      ...(activeStatus.value ? { status: activeStatus.value } : {}),
      ...(searchNickname.value.trim() ? { nickname: searchNickname.value.trim() } : {}),
      ...(page.value > 1 ? { page: String(page.value) } : {}),
    },
  })
}

function onTabChange(val) {
  activeStatus.value = val
  page.value = 1
  syncQuery()
  fetchList()
}

function handleSearch() {
  page.value = 1
  syncQuery()
  fetchList()
}

function handleReset() {
  searchNickname.value = ''
  page.value = 1
  syncQuery()
  fetchList()
}

function handlePageChange(nextPage) {
  page.value = nextPage
  syncQuery()
  fetchList()
}

function viewDetail(userId) {
  router.push(`/bloggers/${userId}`)
}

watch(
  () => route.query,
  (query) => {
    activeStatus.value = query.status || ''
    searchNickname.value = query.nickname || ''
    page.value = Number(query.page) || 1
  },
)

onMounted(fetchList)
</script>

<template>
  <el-card>
    <template #header>
      <div class="list-header">
        <span class="title">博主管理</span>
        <div class="actions">
          <el-input
            v-model="searchNickname"
            placeholder="搜索昵称"
            clearable
            style="width: 220px"
            :prefix-icon="Search"
            @keyup.enter="handleSearch"
            @clear="handleReset"
          />
          <el-button type="primary" @click="handleSearch">搜索</el-button>
        </div>
      </div>
    </template>

    <div class="tabs-wrap">
      <el-radio-group v-model="activeStatus" @change="onTabChange">
        <el-radio-button v-for="tab in statusTabs" :key="tab.value" :label="tab.value">
          {{ tab.label }}
        </el-radio-button>
      </el-radio-group>
    </div>

    <el-table :data="filteredList" v-loading="loading" stripe border style="width: 100%">
      <el-table-column label="博主信息" min-width="200">
        <template #default="{ row }">
          <div class="blogger-info">
            <el-avatar :src="row.avatar" size="36">{{ row.nickname?.charAt(0) }}</el-avatar>
            <div>
              <div class="nickname">{{ row.nickname || '未设置昵称' }}</div>
              <div class="sub-text">ID: {{ row.user_id }}</div>
            </div>
          </div>
        </template>
      </el-table-column>
      <el-table-column prop="phone" label="手机号" width="130">
        <template #default="{ row }">{{ row.phone || '-' }}</template>
      </el-table-column>
      <el-table-column label="平台" width="100">
        <template #default="{ row }">{{ platformMap[row.platform] || row.platform || '-' }}</template>
      </el-table-column>
      <el-table-column label="粉丝数" width="110">
        <template #default="{ row }">
          {{ row.followers_count ? (row.followers_count >= 10000 ? `${(row.followers_count / 10000).toFixed(1)}w` : row.followers_count) : '-' }}
        </template>
      </el-table-column>
      <el-table-column prop="city" label="所在城市" width="110">
        <template #default="{ row }">{{ row.city || '-' }}</template>
      </el-table-column>
      <el-table-column label="认证状态" width="100">
        <template #default="{ row }">
          <el-tag :type="statusMap[row.verify_status]?.type" size="small">
            {{ statusMap[row.verify_status]?.label || row.verify_status || '-' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="提交时间" width="180">
        <template #default="{ row }">
          {{ row.created_at ? new Date(row.created_at).toLocaleString('zh-CN') : '-' }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="120" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" size="small" @click="viewDetail(row.user_id)">查看详情</el-button>
        </template>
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
.list-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 16px;
}

.title {
  font-weight: 600;
}

.actions {
  display: flex;
  gap: 12px;
}

.tabs-wrap {
  margin-bottom: 16px;
}

.blogger-info {
  display: flex;
  align-items: center;
  gap: 10px;
}

.nickname {
  font-weight: 500;
}

.sub-text {
  font-size: 12px;
  color: #909399;
}

.pagination-wrap {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}
</style>
