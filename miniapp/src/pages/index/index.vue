<template>
  <view class="container">
    <view class="header">
      <view class="header-title">发现优质商单</view>
      <view class="header-subtitle">按城市、类型和预算快速筛选</view>
    </view>

    <view class="filter-card">
      <view class="filter-row">
        <input v-model="filters.city" class="filter-input" placeholder="输入城市，如上海" confirm-type="search" @confirm="handleSearch" />
      </view>
      <view class="category-list">
        <view
          v-for="item in categoryOptions"
          :key="item.value"
          class="category-chip"
          :class="{ active: filters.category === item.value }"
          @tap="selectCategory(item.value)"
        >
          {{ item.label }}
        </view>
      </view>
      <view class="budget-row">
        <input v-model="filters.minBudget" class="budget-input" type="number" placeholder="最低预算" />
        <text class="budget-separator">-</text>
        <input v-model="filters.maxBudget" class="budget-input" type="number" placeholder="最高预算" />
      </view>
      <view class="filter-actions">
        <button class="ghost-btn" @tap="handleReset">重置</button>
        <button class="primary-btn" @tap="handleSearch">筛选商单</button>
      </view>
    </view>

    <view v-if="orderList.length" class="list-wrap">
      <view v-for="item in orderList" :key="item.id" class="order-card" @tap="goDetail(item.id)">
        <view class="card-top">
          <view class="title-wrap">
            <view class="order-title">{{ item.title }}</view>
            <view class="meta-row">
              <text class="category-tag">{{ categoryLabel(item.category) }}</text>
              <text class="city-text">{{ item.city || '城市待定' }}</text>
            </view>
          </view>
          <text class="status-badge" :style="{ background: statusColor(item.status) }">{{ statusLabel(item.status) }}</text>
        </view>
        <view class="card-middle">
          <view class="budget">¥{{ formatBudget(item.budget) }}</view>
          <view class="deadline">截止：{{ formatDate(item.deadline) }}</view>
        </view>
        <view class="card-bottom">
          <text class="location-text">{{ item.location || '具体地址沟通后确认' }}</text>
          <text class="arrow">›</text>
        </view>
      </view>

      <view class="list-footer">{{ loadingMore ? '加载中...' : noMore ? '没有更多商单了' : '上拉加载更多' }}</view>
    </view>

    <view v-else-if="!loading" class="empty-card">
      <view class="empty-icon">📭</view>
      <view class="empty-title">暂无匹配商单</view>
      <view class="empty-desc">换个城市、类型或预算条件试试</view>
    </view>

    <view v-if="loading && !orderList.length" class="loading-box">正在加载商单...</view>
  </view>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { onLoad, onPullDownRefresh, onReachBottom, onShow } from '@dcloudio/uni-app'
import { api, type OrderItem } from '../../utils/request'

const PAGE_SIZE = 10
const loading = ref(false)
const loadingMore = ref(false)
const noMore = ref(false)
const initialized = ref(false)
const hasShownOnce = ref(false)
const page = ref(1)
const total = ref(0)
const orderList = ref<OrderItem[]>([])

const filters = reactive({
  city: '',
  category: '',
  minBudget: '',
  maxBudget: '',
})

const categoryOptions = [
  { label: '全部', value: '' },
  { label: '餐饮', value: 'restaurant' },
  { label: '住宿', value: 'hotel' },
  { label: '美妆', value: 'beauty' },
  { label: '娱乐', value: 'entertainment' },
  { label: '其他', value: 'other' },
]

const queryParams = computed(() => ({
  city: filters.city || undefined,
  category: filters.category || undefined,
  min_budget: filters.minBudget ? Number(filters.minBudget) : undefined,
  max_budget: filters.maxBudget ? Number(filters.maxBudget) : undefined,
  page: page.value,
  page_size: PAGE_SIZE,
}))

function normalizeList(payload: any): { list: OrderItem[]; total?: number } {
  const source = payload?.data ?? payload
  if (Array.isArray(source)) {
    return { list: source }
  }
  const list = source?.list || source?.items || source?.records || []
  const total = source?.total ?? source?.count
  return { list, total: total !== undefined ? Number(total) : undefined }
}

async function loadOrders(reset = false) {
  if (loading.value || loadingMore.value) return

  if (reset) {
    page.value = 1
    noMore.value = false
  }

  const currentLoading = reset ? loading : loadingMore
  currentLoading.value = true
  try {
    const res = await api.listOrders(queryParams.value)
    const { list, total: nextTotal } = normalizeList(res)
    total.value = Number(nextTotal || 0)
    orderList.value = reset ? list : orderList.value.concat(list)
    noMore.value = nextTotal ? orderList.value.length >= nextTotal : list.length < PAGE_SIZE
  } catch {
    uni.showToast({ title: '商单加载失败', icon: 'none' })
  } finally {
    currentLoading.value = false
    uni.stopPullDownRefresh()
  }
}

function handleSearch() {
  loadOrders(true)
}

function handleReset() {
  filters.city = ''
  filters.category = ''
  filters.minBudget = ''
  filters.maxBudget = ''
  loadOrders(true)
}

function selectCategory(value: string) {
  filters.category = value
  loadOrders(true)
}

function goDetail(id: number) {
  uni.navigateTo({ url: `/pages/order/detail?id=${id}` })
}

function categoryLabel(value?: string) {
  return categoryOptions.find((item) => item.value === value)?.label || '其他'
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
  if (!value) return '待定'
  return `${value}`.slice(0, 10)
}

onLoad(() => {
  initialized.value = true
  loadOrders(true)
})

onShow(() => {
  if (!initialized.value) return
  if (!hasShownOnce.value) {
    hasShownOnce.value = true
    return
  }
  loadOrders(true)
})

onPullDownRefresh(() => loadOrders(true))

onReachBottom(() => {
  if (noMore.value || loading.value || loadingMore.value) return
  page.value += 1
  loadOrders(false)
})
</script>

<style scoped>
.container { min-height: 100vh; background: #f5f7fa; padding: 24rpx; }
.header { background: linear-gradient(135deg, #667eea, #764ba2); border-radius: 24rpx; padding: 36rpx 32rpx 44rpx; margin-bottom: 24rpx; color: #fff; }
.header-title { font-size: 40rpx; font-weight: 700; }
.header-subtitle { font-size: 24rpx; opacity: 0.88; margin-top: 10rpx; }
.filter-card, .order-card, .empty-card { background: #fff; border-radius: 20rpx; box-shadow: 0 2rpx 16rpx rgba(0,0,0,0.06); }
.filter-card { padding: 24rpx; margin-top: -36rpx; position: relative; z-index: 2; margin-bottom: 24rpx; }
.filter-row { margin-bottom: 20rpx; }
.filter-input, .budget-input { width: 100%; height: 84rpx; background: #f5f7fa; border-radius: 14rpx; padding: 0 24rpx; font-size: 28rpx; box-sizing: border-box; }
.category-list { display: flex; flex-wrap: wrap; gap: 12rpx; margin-bottom: 20rpx; }
.category-chip { padding: 12rpx 24rpx; border-radius: 32rpx; background: #f5f7fa; color: #606266; font-size: 24rpx; border: 2rpx solid #eceff5; }
.category-chip.active { color: #764ba2; background: #f3f0ff; border-color: #d9c8ff; }
.budget-row { display: flex; align-items: center; gap: 16rpx; margin-bottom: 20rpx; }
.budget-input { flex: 1; }
.budget-separator { color: #909399; }
.filter-actions { display: flex; gap: 16rpx; }
.ghost-btn, .primary-btn { flex: 1; height: 80rpx; line-height: 80rpx; border-radius: 40rpx; font-size: 28rpx; border: none; }
.ghost-btn { background: #f5f7fa; color: #606266; }
.primary-btn { background: linear-gradient(135deg, #667eea, #764ba2); color: #fff; }
.ghost-btn::after, .primary-btn::after { border: none; }
.order-card { padding: 28rpx; margin-bottom: 20rpx; }
.card-top { display: flex; justify-content: space-between; gap: 16rpx; }
.title-wrap { flex: 1; min-width: 0; }
.order-title { font-size: 32rpx; font-weight: 700; color: #303133; line-height: 1.4; }
.meta-row { display: flex; align-items: center; gap: 12rpx; margin-top: 12rpx; flex-wrap: wrap; }
.category-tag { background: #f3f0ff; color: #764ba2; padding: 6rpx 18rpx; border-radius: 24rpx; font-size: 22rpx; }
.city-text, .location-text, .deadline { color: #909399; font-size: 24rpx; }
.status-badge { color: #fff; border-radius: 24rpx; padding: 8rpx 18rpx; font-size: 22rpx; height: fit-content; }
.card-middle { display: flex; align-items: center; justify-content: space-between; margin-top: 22rpx; }
.budget { font-size: 38rpx; font-weight: 700; color: #f56c6c; }
.card-bottom { display: flex; align-items: center; justify-content: space-between; margin-top: 20rpx; padding-top: 20rpx; border-top: 1rpx solid #f5f7fa; }
.arrow { font-size: 34rpx; color: #c0c4cc; }
.list-footer, .loading-box { text-align: center; color: #909399; font-size: 24rpx; padding: 12rpx 0 32rpx; }
.empty-card { padding: 72rpx 32rpx; text-align: center; }
.empty-icon { font-size: 88rpx; }
.empty-title { font-size: 32rpx; color: #303133; font-weight: 700; margin-top: 18rpx; }
.empty-desc { font-size: 24rpx; color: #909399; margin-top: 10rpx; }
</style>
