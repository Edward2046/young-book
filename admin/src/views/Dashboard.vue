<script setup>
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  Connection,
  Document,
  Promotion,
  Shop,
  Star,
  UserFilled,
  Warning,
} from '@element-plus/icons-vue'
import { getStats } from '../api/stats'

const router = useRouter()
const loading = ref(true)
const stats = ref({})

const cards = [
  { key: 'total_users', label: '总用户数', icon: UserFilled, color: '#409EFF' },
  { key: 'total_merchants', label: '商家数', icon: Shop, color: '#67C23A' },
  { key: 'total_bloggers', label: '博主数', icon: Star, color: '#E6A23C' },
  { key: 'pending_verify', label: '待审核认证', icon: Warning, color: '#F56C6C' },
  { key: 'total_orders', label: '商单总数', icon: Document, color: '#909399' },
  { key: 'active_orders', label: '活跃商单', icon: Promotion, color: '#7c3aed' },
  { key: 'total_applications', label: '接单申请数', icon: Connection, color: '#14b8a6' },
]

async function fetchStats() {
  loading.value = true
  try {
    const res = await getStats()
    stats.value = res.data || {}
  } finally {
    loading.value = false
  }
}

onMounted(fetchStats)
</script>

<template>
  <div>
    <el-row :gutter="16" v-loading="loading">
      <el-col v-for="card in cards" :key="card.key" :xs="24" :sm="12" :lg="8" class="card-col">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-inner">
            <div class="stat-icon" :style="{ background: card.color }">
              <el-icon :size="24" color="#fff"><component :is="card.icon" /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats[card.key] ?? '-' }}</div>
              <div class="stat-label">{{ card.label }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-alert
      v-if="stats.pending_verify > 0"
      type="warning"
      show-icon
      :closable="false"
      class="pending-alert"
    >
      <template #title>
        有 <strong>{{ stats.pending_verify }}</strong> 位博主的实名认证待审核，
        <el-link type="warning" @click="router.push('/bloggers?status=pending')">立即处理 →</el-link>
      </template>
    </el-alert>
  </div>
</template>

<style scoped>
.card-col {
  margin-bottom: 16px;
}

.stat-card {
  border-radius: 8px;
}

.stat-inner {
  display: flex;
  align-items: center;
  gap: 16px;
}

.stat-icon {
  width: 56px;
  height: 56px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.stat-value {
  font-size: 28px;
  font-weight: 700;
  color: #303133;
  line-height: 1;
}

.stat-label {
  margin-top: 4px;
  font-size: 13px;
  color: #909399;
}

.pending-alert {
  margin-top: 8px;
}
</style>
