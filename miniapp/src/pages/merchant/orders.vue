<template>
  <view class="container">
    <view class="hero-card">
      <view>
        <view class="hero-title">我的商单</view>
        <view class="hero-desc">管理发布进度，快速查看达人申请</view>
      </view>
      <button class="post-mini-btn" @tap="goPost">+ 发布</button>
    </view>

    <view class="tabs-card">
      <view v-for="tab in tabs" :key="tab.value" class="tab-item" :class="{ active: activeStatus === tab.value }" @tap="activeStatus = tab.value">
        {{ tab.label }}
      </view>
    </view>

    <view v-if="filteredOrders.length" class="list-wrap">
      <view v-for="item in filteredOrders" :key="item.id" class="order-card" @tap="goDetail(item.id)">
        <view class="card-top">
          <view class="card-title">{{ item.title }}</view>
          <text class="status-badge" :style="{ background: statusColor(item.status) }">{{ statusLabel(item.status) }}</text>
        </view>
        <view class="info-row">
          <text class="budget">¥{{ formatBudget(item.budget) }}</text>
          <text class="deadline">截止：{{ formatDate(item.deadline) }}</text>
        </view>
        <view class="info-row secondary-row">
          <text class="app-count">申请人数：{{ applicationCount(item) }}</text>
          <button class="view-btn" @tap.stop="goApplicants(item.id)">查看申请</button>
        </view>
      </view>
    </view>

    <view v-else class="empty-card">
      <view class="empty-icon">📦</view>
      <view class="empty-title">暂无商单</view>
      <view class="empty-desc">发布第一条商单，开始招募达人吧</view>
    </view>

    <view class="fab" @tap="goPost">+</view>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onPullDownRefresh, onShow } from '@dcloudio/uni-app'
import { api, type OrderItem } from '../../utils/request'

const activeStatus = ref('all')
const orderList = ref<OrderItem[]>([])

const tabs = [
  { label: '全部', value: 'all' },
  { label: '招募中', value: 'open' },
  { label: '进行中', value: 'in_progress' },
  { label: '已完成', value: 'completed' },
]

const filteredOrders = computed(() => {
  if (activeStatus.value === 'all') return orderList.value
  return orderList.value.filter((item) => item.status === activeStatus.value)
})

function normalizeList(payload: any): OrderItem[] {
  const source = payload?.data ?? payload
  if (Array.isArray(source)) return source
  return source?.list || source?.items || source?.records || []
}

async function loadOrders() {
  try {
    const res = await api.listMyOrders()
    orderList.value = normalizeList(res)
  } catch {
    uni.showToast({ title: '加载失败', icon: 'none' })
  } finally {
    uni.stopPullDownRefresh()
  }
}

function goPost() {
  uni.navigateTo({ url: '/pages/merchant/post' })
}

function goDetail(id: number) {
  uni.navigateTo({ url: `/pages/order/detail?id=${id}` })
}

function goApplicants(orderId: number) {
  uni.navigateTo({ url: `/pages/merchant/applicants?order_id=${orderId}` })
}

function statusLabel(value?: string) {
  return {
    open: '招募中',
    in_progress: '进行中',
    completed: '已完成',
    cancelled: '已取消',
  }[value || ''] || '未知状态'
}

function statusColor(value?: string) {
  return {
    open: '#67c23a',
    in_progress: '#e6a23c',
    completed: '#909399',
    cancelled: '#f56c6c',
  }[value || ''] || '#909399'
}

function formatBudget(value?: number) {
  const amount = Number(value || 0)
  return Number.isInteger(amount) ? String(amount) : amount.toFixed(2)
}

function formatDate(value?: string) {
  return value ? `${value}`.slice(0, 10) : '待定'
}

function applicationCount(item: Record<string, any>) {
  return item.application_count || item.applications_count || item.applicants_count || item.applications?.length || 0
}

onShow(loadOrders)
onPullDownRefresh(loadOrders)
</script>

<style scoped>
.container { min-height: 100vh; background: #f5f7fa; padding: 24rpx 24rpx 120rpx; }
.hero-card, .tabs-card, .order-card, .empty-card { background: #fff; border-radius: 20rpx; box-shadow: 0 2rpx 16rpx rgba(0,0,0,0.06); }
.hero-card { background: linear-gradient(135deg, #667eea, #764ba2); padding: 32rpx; color: #fff; display: flex; justify-content: space-between; align-items: center; }
.hero-title { font-size: 38rpx; font-weight: 700; }
.hero-desc { font-size: 24rpx; opacity: 0.88; margin-top: 8rpx; }
.post-mini-btn { margin: 0; padding: 0 28rpx; height: 68rpx; line-height: 68rpx; border-radius: 34rpx; background: rgba(255,255,255,0.18); color: #fff; border: 2rpx solid rgba(255,255,255,0.35); font-size: 26rpx; }
.post-mini-btn::after, .view-btn::after { border: none; }
.tabs-card { display: flex; padding: 10rpx; margin: 24rpx 0; }
.tab-item { flex: 1; text-align: center; padding: 18rpx 0; border-radius: 16rpx; font-size: 26rpx; color: #606266; }
.tab-item.active { background: #f3f0ff; color: #764ba2; font-weight: 700; }
.order-card { padding: 28rpx; margin-bottom: 20rpx; }
.card-top, .info-row { display: flex; align-items: center; justify-content: space-between; gap: 16rpx; }
.card-title { flex: 1; font-size: 32rpx; font-weight: 700; color: #303133; }
.status-badge { color: #fff; font-size: 22rpx; padding: 8rpx 18rpx; border-radius: 24rpx; }
.info-row { margin-top: 18rpx; }
.secondary-row { padding-top: 18rpx; border-top: 1rpx solid #f5f7fa; }
.budget { color: #f56c6c; font-size: 36rpx; font-weight: 700; }
.deadline, .app-count { color: #909399; font-size: 24rpx; }
.view-btn { margin: 0; min-width: 180rpx; height: 64rpx; line-height: 64rpx; border-radius: 32rpx; background: #f3f0ff; color: #764ba2; font-size: 24rpx; }
.empty-card { padding: 80rpx 32rpx; text-align: center; }
.empty-icon { font-size: 88rpx; }
.empty-title { font-size: 32rpx; color: #303133; font-weight: 700; margin-top: 16rpx; }
.empty-desc { font-size: 24rpx; color: #909399; margin-top: 8rpx; }
.fab { position: fixed; right: 32rpx; bottom: 40rpx; width: 96rpx; height: 96rpx; border-radius: 50%; background: linear-gradient(135deg, #667eea, #764ba2); color: #fff; font-size: 56rpx; line-height: 96rpx; text-align: center; box-shadow: 0 8rpx 24rpx rgba(118,75,162,0.35); }
</style>
