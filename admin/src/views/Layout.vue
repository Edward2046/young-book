<script setup>
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { getStats } from '../api/stats'

const router = useRouter()
const route = useRoute()
const auth = useAuthStore()
const pendingCount = ref(0)

const activeMenu = computed(() => {
  if (route.path.startsWith('/bloggers')) return '/bloggers'
  return route.path
})

async function fetchPendingCount() {
  try {
    const res = await getStats()
    pendingCount.value = res.data?.pending_verify || 0
  } catch {
    pendingCount.value = 0
  }
}

watch(
  () => route.fullPath,
  () => {
    fetchPendingCount()
  },
  { immediate: true },
)

function logout() {
  auth.logout()
  router.push('/login')
}
</script>

<template>
  <el-container class="layout-shell">
    <el-aside width="220px" class="sidebar">
      <div class="logo-area">
        <span class="logo-text">📖 Young Book</span>
      </div>
      <el-menu
        :default-active="activeMenu"
        background-color="#001529"
        text-color="rgba(255,255,255,0.75)"
        active-text-color="#ffffff"
        router
      >
        <el-menu-item index="/dashboard">
          <el-icon><DataAnalysis /></el-icon>
          <span>数据概览</span>
        </el-menu-item>
        <el-menu-item index="/bloggers">
          <el-icon><User /></el-icon>
          <span class="menu-with-badge">
            <span>博主管理</span>
            <el-badge v-if="pendingCount > 0" :value="pendingCount" :max="99" />
          </span>
        </el-menu-item>
        <el-menu-item index="/orders">
          <el-icon><Document /></el-icon>
          <span>商单管理</span>
        </el-menu-item>
      </el-menu>
    </el-aside>

    <el-container>
      <el-header class="page-header">
        <span class="page-title">{{ route.meta.title || 'Young Book 管理后台' }}</span>
        <div class="header-right">
          <el-avatar size="small" class="avatar-chip">
            <el-icon><UserFilled /></el-icon>
          </el-avatar>
          <span class="admin-name">管理员</span>
          <el-button text type="danger" @click="logout">退出</el-button>
        </div>
      </el-header>
      <el-main class="page-main">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<style scoped>
.layout-shell {
  height: 100vh;
}

.sidebar {
  background: #001529;
}

.logo-area {
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
}

.logo-text {
  color: #fff;
  font-size: 18px;
  font-weight: 700;
  letter-spacing: 0.5px;
}

.menu-with-badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
  background: #fff;
  border-bottom: 1px solid #e8e8e8;
}

.page-title {
  font-size: 18px;
  font-weight: 600;
  color: #303133;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.avatar-chip {
  background: #ecf5ff;
  color: #409eff;
}

.admin-name {
  color: #606266;
}

.page-main {
  overflow-y: auto;
  background: #f5f7fa;
}
</style>
